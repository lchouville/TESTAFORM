package sessions

import (
	"database/sql"
	"errors"
	"fmt"
	"math"
	"net/http"

	"github.com/lchouville/testaform/backend/internal/httpx"
	"github.com/lchouville/testaform/backend/internal/scoring"
)

// shortcut: no PDF, QR code or e-mail of the sheet (result_sheet.pdf_url,
// qr_code, sent_at stay empty), it is only served as JSON; add them when the
// sending flow is built.

type SheetLevel struct {
	Label string `json:"label"`
	Order int    `json:"order"`
	Color string `json:"color"`
}

type SheetTest struct {
	Name           string      `json:"name"`
	Performance    float64     `json:"performance"`
	Unit           string      `json:"unit"`
	Level          *SheetLevel `json:"level"` // nil when no rule applies
	Recommendation string      `json:"recommendation"`
}

type SheetQuality struct {
	Name  string      `json:"name"`
	Level *SheetLevel `json:"level"` // average of the tests' levels, rounded
	Tests []SheetTest `json:"tests"`
}

// Sheet is the result sheet of one participant. It holds no e-mail nor birth
// date: it is served to anyone owning the participant's link.
type Sheet struct {
	Participant struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Session   string `json:"session"`
	} `json:"participant"`
	Stars     *int           `json:"stars"` // nil without any scored result
	Qualities []SheetQuality `json:"qualities"`
}

// BuildSheet gathers a participant's results by physical quality and
// refreshes their result_sheet row (stars, summary, generated_at).
func BuildSheet(db *sql.DB, participantID string) (Sheet, error) {
	sheet := Sheet{Qualities: []SheetQuality{}}
	var band, sex, sessionID string
	err := db.QueryRow(`
		SELECT p.first_name, p.last_name, s.name, s.id, p.sex, `+participantBandSQL+`
		FROM participant p
		JOIN LATERAL (SELECT ts.id, ts.name, ts.session_date FROM session_participant sp
		              JOIN test_session ts ON ts.id = sp.session_id
		              WHERE sp.participant_id = p.id
		              ORDER BY EXISTS (SELECT 1 FROM result r WHERE r.participant_id = p.id AND r.session_id = ts.id) DESC,
		                       ts.session_date DESC LIMIT 1) s
		JOIN LATERAL (SELECT TIMESTAMPDIFF(YEAR, p.birth_date, s.session_date) AS age) a
		WHERE p.id = ?
	`, participantID).Scan(&sheet.Participant.FirstName, &sheet.Participant.LastName, &sheet.Participant.Session, &sessionID, &sex, &band)
	if err != nil {
		return sheet, err
	}

	levels := map[int]SheetLevel{}
	lrows, err := db.Query(`SELECT level_order, label, COALESCE(color, '') FROM level`)
	if err != nil {
		return sheet, err
	}
	for lrows.Next() {
		var l SheetLevel
		if err := lrows.Scan(&l.Order, &l.Label, &l.Color); err != nil {
			lrows.Close()
			return sheet, err
		}
		levels[l.Order] = l
	}
	lrows.Close()

	rows, err := db.Query(`
		SELECT q.name, t.name, t.unit, r.performance,
		       COALESCE(l.level_order, 0), COALESCE(l.label, ''), COALESCE(l.color, ''), COALESCE(sg.recommendations, '')
		FROM result r
		JOIN physical_test t ON t.id = r.test_id
		JOIN physical_quality q ON q.id = t.physical_quality_id
		LEFT JOIN level l ON l.id = r.level_id
		LEFT JOIN scoring_grid sg ON sg.test_id = r.test_id AND sg.level_id = r.level_id AND sg.sex = ? AND sg.age_band_code = ?
		WHERE r.participant_id = ? AND r.session_id = ?
		ORDER BY q.display_order, q.name, t.name
	`, sex, band, participantID, sessionID)
	if err != nil {
		return sheet, err
	}
	defer rows.Close()
	var sum, scored []int // per quality, parallel to sheet.Qualities
	tests := 0
	for rows.Next() {
		var (
			quality string
			t       SheetTest
			l       SheetLevel
		)
		if err := rows.Scan(&quality, &t.Name, &t.Unit, &t.Performance, &l.Order, &l.Label, &l.Color, &t.Recommendation); err != nil {
			return sheet, err
		}
		if n := len(sheet.Qualities); n == 0 || sheet.Qualities[n-1].Name != quality {
			sheet.Qualities = append(sheet.Qualities, SheetQuality{Name: quality, Tests: []SheetTest{}})
			sum, scored = append(sum, 0), append(scored, 0)
		}
		i := len(sheet.Qualities) - 1
		if l.Order > 0 {
			t.Level = &l
			sum[i] += l.Order
			scored[i]++
		}
		tests++
		sheet.Qualities[i].Tests = append(sheet.Qualities[i].Tests, t)
	}
	if err := rows.Err(); err != nil {
		return sheet, err
	}
	for i := range sheet.Qualities {
		if scored[i] > 0 {
			if l, ok := levels[int(math.Round(float64(sum[i])/float64(scored[i])))]; ok {
				sheet.Qualities[i].Level = &l
			}
		}
	}

	stars, ok, err := scoring.ParticipantStars(db, participantID, sessionID)
	if err != nil {
		return sheet, err
	}
	var dbStars any // NULL when not scored
	if ok {
		sheet.Stars = &stars
		dbStars = stars
	}
	_, err = db.Exec(`
		INSERT INTO result_sheet (participant_id, session_id, stars, summary) VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE stars = VALUES(stars), summary = VALUES(summary), generated_at = NOW()
	`, participantID, sessionID, dbStars, fmt.Sprintf("%d tests passés", tests))
	return sheet, err
}

func writeSheet(w http.ResponseWriter, db *sql.DB, participantID string) {
	sheet, err := BuildSheet(db, participantID)
	if err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return
	}
	httpx.WriteJSON(w, http.StatusOK, sheet)
}

// GetParticipantSheet returns GET /api/participants/{id}/sheet for staff of
// the participant's structure. Wrap it with RequireRole.
func GetParticipantSheet(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if p, ok := findParticipant(w, r, db, r.PathValue("id")); ok {
			writeSheet(w, db, p.ID)
		}
	}
}

// PublicSheet returns GET /api/p/{token}/sheet, without session: the secret
// link of the participant is the credential. Unknown token: generic 404.
func PublicSheet(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := ParticipantIDByToken(db, r.PathValue("token"))
		if errors.Is(err, sql.ErrNoRows) {
			httpx.WriteJSONError(w, http.StatusNotFound, "not found")
			return
		}
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		writeSheet(w, db, id)
	}
}
