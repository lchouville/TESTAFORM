// Package dashboard serves the league admin home page data.
package dashboard

import (
	"database/sql"
	"net/http"

	"github.com/lchouville/testaform/backend/internal/httpx"
)

// Number of users listed on the home page ("voir tout" will lead to the
// full list once the users page exists).
const recentUsersLimit = 5

type userRow struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	IsActive  bool   `json:"is_active"`
}

type response struct {
	Delegates     int       `json:"delegates"`
	Organizations int       `json:"organizations"`
	Users         []userRow `json:"users"`
}

// Handler returns GET /api/dashboard. Only data that exists in the schema
// today is returned (sessions/participants will be added with their tables).
// Wrap it with auth.RequireRole(..., "league_admin").
func Handler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		res := response{Users: []userRow{}}

		if err := db.QueryRow(`
			SELECT
				(SELECT COUNT(*) FROM app_user u JOIN role r ON r.id = u.role_id
				 WHERE r.name = 'delegate_user' AND u.is_active),
				(SELECT COUNT(*) FROM organization)
		`).Scan(&res.Delegates, &res.Organizations); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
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
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()

		for rows.Next() {
			var u userRow
			if err := rows.Scan(&u.FirstName, &u.LastName, &u.Email, &u.Role, &u.IsActive); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			res.Users = append(res.Users, u)
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, res)
	}
}
