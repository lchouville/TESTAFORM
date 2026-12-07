package sessions

import (
	"database/sql"
	"errors"
	"net/http"
	"time"

	"github.com/lchouville/testaform/backend/internal/httpx"
)

// HistoryPoint is one result of the person in one session.
type HistoryPoint struct {
	Date        string  `json:"date"`
	Session     string  `json:"session"`
	Performance float64 `json:"performance"`
}

// HistoryTest groups the points of one test, oldest first.
type HistoryTest struct {
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Unit      string         `json:"unit"`
	Direction string         `json:"direction"` // higher_is_better | lower_is_better
	Points    []HistoryPoint `json:"points"`
}

// PublicHistory handles GET /api/p/{token}/history, without session: the
// secret link of the participant is the credential. It returns the results of
// the same person (same name and birth date) in the sessions of the same
// structure, per test and oldest first, for the evolution charts. A
// participant belongs to a single session, so this is the only link between
// sessions; staying in one structure limits mistaken matches between
// namesakes. Unknown token: generic 404.
func PublicHistory(db *sql.DB) http.HandlerFunc {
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
		rows, err := db.Query(`
			SELECT t.id, t.name, t.unit, t.direction, s.session_date, s.name, r.performance
			FROM participant ref
			JOIN participant q ON LOWER(q.last_name) = LOWER(ref.last_name)
			                  AND LOWER(q.first_name) = LOWER(ref.first_name)
			                  AND q.birth_date = ref.birth_date
			JOIN test_session s ON s.id = q.session_id
			JOIN result r ON r.participant_id = q.id AND r.status <> 'rejected'
			JOIN physical_test t ON t.id = r.test_id
			WHERE ref.id = ?
			  AND s.organization_id = (SELECT rs.organization_id FROM test_session rs WHERE rs.id = ref.session_id)
			ORDER BY t.name, s.session_date
		`, id)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()

		res := struct {
			Tests []HistoryTest `json:"tests"`
		}{Tests: []HistoryTest{}}
		for rows.Next() {
			var (
				t    HistoryTest
				pt   HistoryPoint
				date time.Time
			)
			if err := rows.Scan(&t.ID, &t.Name, &t.Unit, &t.Direction, &date, &pt.Session, &pt.Performance); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			pt.Date = date.Format(dateLayout)
			if n := len(res.Tests); n == 0 || res.Tests[n-1].ID != t.ID {
				t.Points = []HistoryPoint{}
				res.Tests = append(res.Tests, t)
			}
			last := &res.Tests[len(res.Tests)-1]
			last.Points = append(last.Points, pt)
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, res)
	}
}
