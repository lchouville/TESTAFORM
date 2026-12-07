// Package dashboard serves the home page data (league admin and delegate).
package dashboard

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/lchouville/testaform/backend/internal/auth"
	"github.com/lchouville/testaform/backend/internal/httpx"
)

// Number of rows listed in each home page block ("voir tout" leads to the
// full list page).
const (
	recentUsersLimit        = 5
	recentSessionsLimit     = 3
	recentParticipantsLimit = 4
)

type userRow struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	IsActive  bool   `json:"is_active"`
}

type adminResponse struct {
	ActiveSessions     int       `json:"active_sessions"`
	TestedParticipants int       `json:"tested_participants"`
	Delegates          int       `json:"delegates"`
	Organizations      int       `json:"organizations"`
	Users              []userRow `json:"users"`
}

type sessionRow struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Date         string `json:"date"`
	Status       string `json:"status"`
	Participants int    `json:"participants"`
}

type participantRow struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	AgeLabel  string `json:"age_label"`
	Session   string `json:"session"`
	Tested    bool   `json:"tested"`
}

type delegateResponse struct {
	Sessions           int              `json:"sessions"`
	Participants       int              `json:"participants"`
	PendingTests       int              `json:"pending_tests"`
	RecentSessions     []sessionRow     `json:"recent_sessions"`
	RecentParticipants []participantRow `json:"recent_participants"`
}

// Handler returns GET /api/dashboard. The payload depends on the role:
// platform-wide figures for the league admin, the delegate's own structure
// otherwise. Wrap it with auth.RequireRole(..., "league_admin", "delegate_user").
func Handler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		var (
			res any
			err error
		)
		if user := auth.CurrentUser(r); user.Role == "league_admin" {
			res, err = adminData(db)
		} else {
			res, err = delegateData(db, user)
		}
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, res)
	}
}

func adminData(db *sql.DB) (adminResponse, error) {
	res := adminResponse{Users: []userRow{}}

	if err := db.QueryRow(`
		SELECT
			(SELECT COUNT(*) FROM test_session WHERE status <> 'closed'),
			(SELECT COUNT(DISTINCT participant_id) FROM result),
			(SELECT COUNT(*) FROM app_user u JOIN role r ON r.id = u.role_id
			 WHERE r.name = 'delegate_user' AND u.is_active),
			(SELECT COUNT(*) FROM organization)
	`).Scan(&res.ActiveSessions, &res.TestedParticipants, &res.Delegates, &res.Organizations); err != nil {
		return res, err
	}

	rows, err := db.Query(`
		SELECT u.first_name, u.last_name, u.email, r.name, u.is_active
		FROM app_user u
		JOIN role r ON r.id = u.role_id
		WHERE r.name <> 'participant'
		ORDER BY u.created_at DESC
		LIMIT ?
	`, recentUsersLimit)
	if err != nil {
		return res, err
	}
	defer rows.Close()

	for rows.Next() {
		var u userRow
		if err := rows.Scan(&u.FirstName, &u.LastName, &u.Email, &u.Role, &u.IsActive); err != nil {
			return res, err
		}
		res.Users = append(res.Users, u)
	}
	return res, rows.Err()
}

func delegateData(db *sql.DB, user auth.User) (delegateResponse, error) {
	res := delegateResponse{RecentSessions: []sessionRow{}, RecentParticipants: []participantRow{}}
	limited, orgID := user.Scope()

	if err := db.QueryRow(`
		SELECT
			(SELECT COUNT(*) FROM test_session s WHERE (? = FALSE OR s.organization_id = ?)),
			COUNT(*),
			COALESCE(SUM(NOT EXISTS (SELECT 1 FROM result res WHERE res.participant_id = p.id)), 0)
		FROM participant p
		WHERE (? = FALSE OR p.organization_id = ?)
	`, limited, orgID, limited, orgID).Scan(&res.Sessions, &res.Participants, &res.PendingTests); err != nil {
		return res, err
	}

	rows, err := db.Query(`
		SELECT s.id, s.name, s.session_date, s.status,
		       (SELECT COUNT(*) FROM session_participant p WHERE p.session_id = s.id)
		FROM test_session s
		WHERE (? = FALSE OR s.organization_id = ?)
		ORDER BY s.session_date DESC
		LIMIT ?
	`, limited, orgID, recentSessionsLimit)
	if err != nil {
		return res, err
	}
	defer rows.Close()
	for rows.Next() {
		var (
			s    sessionRow
			date time.Time
		)
		if err := rows.Scan(&s.ID, &s.Name, &date, &s.Status, &s.Participants); err != nil {
			return res, err
		}
		s.Date = date.Format("2006-01-02")
		res.RecentSessions = append(res.RecentSessions, s)
	}
	if err := rows.Err(); err != nil {
		return res, err
	}

	prows, err := db.Query(`
		SELECT p.id, p.first_name, p.last_name,
		       COALESCE((SELECT l.label FROM age_display_label l
		                 WHERE TIMESTAMPDIFF(YEAR, p.birth_date, s.session_date) BETWEEN l.age_min AND l.age_max
		                 LIMIT 1), ''),
		       COALESCE(s.name, ''),
		       EXISTS (SELECT 1 FROM result res WHERE res.participant_id = p.id)
		FROM participant p
		LEFT JOIN LATERAL (SELECT ts.name, ts.session_date FROM session_participant sp
		                   JOIN test_session ts ON ts.id = sp.session_id
		                   WHERE sp.participant_id = p.id ORDER BY ts.session_date DESC LIMIT 1) s ON TRUE
		WHERE (? = FALSE OR p.organization_id = ?)
		ORDER BY s.session_date DESC, p.last_name
		LIMIT ?
	`, limited, orgID, recentParticipantsLimit)
	if err != nil {
		return res, err
	}
	defer prows.Close()
	for prows.Next() {
		var p participantRow
		if err := prows.Scan(&p.ID, &p.FirstName, &p.LastName, &p.AgeLabel, &p.Session, &p.Tested); err != nil {
			return res, err
		}
		res.RecentParticipants = append(res.RecentParticipants, p)
	}
	return res, prows.Err()
}
