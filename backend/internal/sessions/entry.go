package sessions

import (
	"database/sql"
	"net/http"

	"github.com/lchouville/testaform/backend/internal/auth"
	"github.com/lchouville/testaform/backend/internal/httpx"
	"github.com/lchouville/testaform/backend/internal/scoring"
)

const maxPerformance = 1000000

type levelInfo struct {
	Label string `json:"label"`
	Badge string `json:"badge"`
	Order int    `json:"order"`
}

type entryTest struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Quality   string `json:"quality"`
	Unit      string `json:"unit"`
	Direction string `json:"direction"`
}

type entryParticipant struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Group     string `json:"group"`
	AgeBand   string `json:"age_band"`
	sex       string
}

type entryResult struct {
	ParticipantID string     `json:"participant_id"`
	TestID        string     `json:"test_id"`
	Performance   float64    `json:"performance"`
	Level         *levelInfo `json:"level"` // nil when no rule applies
}

type entrySheet struct {
	Session      entrySession       `json:"session"`
	Tests        []entryTest        `json:"tests"`
	Participants []entryParticipant `json:"participants"`
	Results      []entryResult      `json:"results"`
}

type entrySession struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Date   string `json:"date"`
	Status string `json:"status"`
}

// gridKey identifies the scoring rules of one test for one kind of participant.
type gridKey struct{ test, band, sex string }

type grids struct {
	rules  map[gridKey][]scoring.Rule
	levels map[string]levelInfo // by level id
}

// loadGrids reads the scoring rules of the given tests.
func loadGrids(db *sql.DB, testIDs []string) (grids, error) {
	g := grids{rules: map[gridKey][]scoring.Rule{}, levels: map[string]levelInfo{}}
	for _, id := range testIDs {
		rows, err := db.Query(`
			SELECT sg.age_band_code, sg.sex, sg.comparator, sg.threshold, l.id, l.level_order, l.label, COALESCE(l.badge, '')
			FROM scoring_grid sg JOIN level l ON l.id = sg.level_id
			WHERE sg.test_id = ?
		`, id)
		if err != nil {
			return g, err
		}
		for rows.Next() {
			var (
				band, sex, cmp, levelID, label, badge string
				threshold                             float64
				order                                 int
			)
			if err := rows.Scan(&band, &sex, &cmp, &threshold, &levelID, &order, &label, &badge); err != nil {
				rows.Close()
				return g, err
			}
			k := gridKey{id, band, sex}
			g.rules[k] = append(g.rules[k], scoring.Rule{LevelID: levelID, LevelOrder: order, Comparator: cmp, Threshold: threshold})
			g.levels[levelID] = levelInfo{Label: label, Badge: badge, Order: order}
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return g, err
		}
	}
	return g, nil
}

// level computes the level of a performance, nil when no rule applies.
func (g grids) level(testID, band, sex string, performance float64) (string, *levelInfo) {
	rule, ok := scoring.LevelFor(g.rules[gridKey{testID, band, sex}], performance)
	if !ok {
		return "", nil
	}
	info := g.levels[rule.LevelID]
	return rule.LevelID, &info
}

// participantBand is the scoring age band ("" under the youngest) of a
// participant on the session date.
const participantBandSQL = `
	COALESCE((SELECT b.code FROM age_band b
	          WHERE a.age >= b.age_min AND (b.age_max IS NULL OR a.age <= b.age_max) LIMIT 1), '')`

// GetEntrySheet returns GET /api/sessions/{id}/entry: the tests chosen for
// the session, its participants and the results entered so far, each with
// the level computed from the scoring grid. Wrap it with RequireRole.
func GetEntrySheet(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, ok := findSession(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		fail := func() { httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error") }
		sheet := entrySheet{
			Session:      entrySession{ID: s.ID, Name: s.Name, Date: s.Date, Status: s.Status},
			Tests:        []entryTest{},
			Participants: []entryParticipant{},
			Results:      []entryResult{},
		}

		rows, err := db.Query(`
			SELECT t.id, t.name, q.name, t.unit, t.direction
			FROM session_entry_test e
			JOIN physical_test t ON t.id = e.test_id
			JOIN physical_quality q ON q.id = t.physical_quality_id
			WHERE e.session_id = ?
			ORDER BY q.display_order, t.name
		`, s.ID)
		if err != nil {
			fail()
			return
		}
		for rows.Next() {
			var t entryTest
			if err := rows.Scan(&t.ID, &t.Name, &t.Quality, &t.Unit, &t.Direction); err != nil {
				rows.Close()
				fail()
				return
			}
			sheet.Tests = append(sheet.Tests, t)
		}
		rows.Close()

		rows, err = db.Query(`
			SELECT p.id, p.first_name, p.last_name, COALESCE(g.name, ''), `+participantBandSQL+`, p.sex
			FROM participant p
			JOIN session_participant sp ON sp.participant_id = p.id
			JOIN test_session s ON s.id = sp.session_id
			LEFT JOIN participant_group g ON g.id = p.group_id
			JOIN LATERAL (SELECT TIMESTAMPDIFF(YEAR, p.birth_date, s.session_date) AS age) a
			WHERE sp.session_id = ?
			ORDER BY p.last_name, p.first_name
		`, s.ID)
		if err != nil {
			fail()
			return
		}
		people := map[string]entryParticipant{}
		for rows.Next() {
			var p entryParticipant
			if err := rows.Scan(&p.ID, &p.FirstName, &p.LastName, &p.Group, &p.AgeBand, &p.sex); err != nil {
				rows.Close()
				fail()
				return
			}
			people[p.ID] = p
			sheet.Participants = append(sheet.Participants, p)
		}
		rows.Close()

		testIDs := make([]string, len(sheet.Tests))
		for i, t := range sheet.Tests {
			testIDs[i] = t.ID
		}
		g, err := loadGrids(db, testIDs)
		if err != nil {
			fail()
			return
		}

		rows, err = db.Query(`SELECT participant_id, test_id, performance FROM result WHERE session_id = ?`, s.ID)
		if err != nil {
			fail()
			return
		}
		defer rows.Close()
		for rows.Next() {
			var res entryResult
			if err := rows.Scan(&res.ParticipantID, &res.TestID, &res.Performance); err != nil {
				fail()
				return
			}
			p := people[res.ParticipantID]
			_, res.Level = g.level(res.TestID, p.AgeBand, p.sex, res.Performance)
			sheet.Results = append(sheet.Results, res)
		}
		if err := rows.Err(); err != nil {
			fail()
			return
		}
		httpx.WriteJSON(w, http.StatusOK, sheet)
	}
}

type resultInput struct {
	ParticipantID string   `json:"participant_id"`
	TestID        string   `json:"test_id"`
	Performance   *float64 `json:"performance"` // null removes the result
}

// SaveResult handles PUT /api/sessions/{id}/results: stores (or, with a null
// performance, removes) one participant's result on one of the session's
// tests, and answers with the level computed from the scoring grid. The
// session must not be closed. Wrap it with RequireRole.
func SaveResult(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in resultInput
		if !httpx.DecodeJSON(w, r, &in) {
			return
		}
		s, ok := findSession(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		fail := func() { httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error") }

		switch {
		case s.Status == "closed":
			httpx.WriteJSONError(w, http.StatusBadRequest, "Cette session est terminée")
			return
		case in.Performance != nil && (*in.Performance < 0 || *in.Performance > maxPerformance):
			httpx.WriteJSONError(w, http.StatusBadRequest, "Performance invalide")
			return
		}
		chosen := false
		for _, id := range s.TestIDs {
			chosen = chosen || id == in.TestID
		}
		if !chosen {
			httpx.WriteJSONError(w, http.StatusBadRequest, "Ce test n'est pas proposé dans la session")
			return
		}

		var band, sex string
		err := db.QueryRow(`
			SELECT `+participantBandSQL+`, p.sex
			FROM participant p
			JOIN session_participant sp ON sp.participant_id = p.id
			JOIN test_session s ON s.id = sp.session_id
			JOIN LATERAL (SELECT TIMESTAMPDIFF(YEAR, p.birth_date, s.session_date) AS age) a
			WHERE p.id = ? AND sp.session_id = ?
		`, in.ParticipantID, s.ID).Scan(&band, &sex)
		if err == sql.ErrNoRows {
			httpx.WriteJSONError(w, http.StatusBadRequest, "Ce participant n'appartient pas à la session")
			return
		}
		if err != nil {
			fail()
			return
		}

		if in.Performance == nil {
			if _, err := db.Exec(`DELETE FROM result WHERE participant_id = ? AND test_id = ? AND session_id = ?`, in.ParticipantID, in.TestID, s.ID); err != nil {
				fail()
				return
			}
			httpx.WriteJSON(w, http.StatusOK, entryResult{ParticipantID: in.ParticipantID, TestID: in.TestID})
			return
		}

		g, err := loadGrids(db, []string{in.TestID})
		if err != nil {
			fail()
			return
		}
		levelID, level := g.level(in.TestID, band, sex, *in.Performance)
		_, err = db.Exec(`
			INSERT INTO result (participant_id, test_id, session_id, performance, level_id, status, entered_by, validated_at, validated_by_id)
			VALUES (?, ?, ?, ?, NULLIF(?, ''), 'validated', 'staff', NOW(), ?)
			ON DUPLICATE KEY UPDATE performance = VALUES(performance), level_id = VALUES(level_id),
			    status = 'validated', entered_by = 'staff', validated_at = NOW(), validated_by_id = VALUES(validated_by_id)
		`, in.ParticipantID, in.TestID, s.ID, *in.Performance, levelID, auth.CurrentUser(r).ID)
		if err != nil {
			fail()
			return
		}
		httpx.WriteJSON(w, http.StatusOK, entryResult{
			ParticipantID: in.ParticipantID, TestID: in.TestID, Performance: *in.Performance, Level: level,
		})
	}
}
