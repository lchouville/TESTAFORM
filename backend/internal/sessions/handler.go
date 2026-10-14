// Package sessions serves test sessions and their participants (read-only
// for now: creation and import arrive in S3).
package sessions

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/lchouville/testaform/backend/internal/auth"
	"github.com/lchouville/testaform/backend/internal/httpx"
)

const dateLayout = "2006-01-02"

type sessionRow struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Date         string `json:"date"`
	Location     string `json:"location"`
	Category     string `json:"category"`
	Status       string `json:"status"`
	Organization string `json:"organization"`
	Participants int    `json:"participants"`
}

type participantRow struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Sex       string `json:"sex"`
	Age       int    `json:"age"`
	AgeLabel  string `json:"age_label"`
	Session   string `json:"session"`
	Tested    bool   `json:"tested"`
}

// ListSessions returns GET /api/sessions, newest first. Delegates only get
// their structure's sessions (auth.User.Scope). Wrap it with RequireRole.
func ListSessions(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		limited, orgID := auth.CurrentUser(r).Scope()

		rows, err := db.Query(`
			SELECT s.id, s.name, s.session_date, COALESCE(s.location, ''), s.category, s.status, o.name,
			       (SELECT COUNT(*) FROM participant p WHERE p.session_id = s.id)
			FROM test_session s
			JOIN organization o ON o.id = s.organization_id
			WHERE (? = FALSE OR s.organization_id = ?)
			ORDER BY s.session_date DESC, s.name
		`, limited, orgID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()

		res := []sessionRow{}
		for rows.Next() {
			var (
				s    sessionRow
				date time.Time
			)
			if err := rows.Scan(&s.ID, &s.Name, &date, &s.Location, &s.Category, &s.Status, &s.Organization, &s.Participants); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			s.Date = date.Format(dateLayout)
			res = append(res, s)
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, res)
	}
}

// ListParticipants returns GET /api/participants. The age is computed at
// the session date; age_label is the club category (U14…) when one
// matches. A participant counts as tested once they have a result.
func ListParticipants(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		limited, orgID := auth.CurrentUser(r).Scope()

		rows, err := db.Query(`
			SELECT p.id, p.first_name, p.last_name, p.sex, a.age,
			       COALESCE((SELECT l.label FROM age_display_label l
			                 WHERE a.age BETWEEN l.age_min AND l.age_max LIMIT 1), ''),
			       s.name,
			       EXISTS (SELECT 1 FROM result res WHERE res.participant_id = p.id)
			FROM participant p
			JOIN test_session s ON s.id = p.session_id
			JOIN LATERAL (SELECT TIMESTAMPDIFF(YEAR, p.birth_date, s.session_date) AS age) a
			WHERE (? = FALSE OR s.organization_id = ?)
			ORDER BY s.session_date DESC, p.last_name, p.first_name
		`, limited, orgID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()

		res := []participantRow{}
		for rows.Next() {
			var p participantRow
			if err := rows.Scan(&p.ID, &p.FirstName, &p.LastName, &p.Sex, &p.Age, &p.AgeLabel, &p.Session, &p.Tested); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			res = append(res, p)
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, res)
	}
}
