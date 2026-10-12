package auth

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"

	"github.com/lchouville/testaform/backend/internal/httpx"
)

// Max size of a login request body. A login payload is tiny; anything
// bigger is abuse, not a legitimate request.
const maxLoginBodyBytes = 1 << 10 // 1 KiB

var emailPattern = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
}

// LoginHandler returns an http.HandlerFunc for POST /api/login.
// It only checks credentials for now — session/JWT handling is the next
// increment, not implemented yet.
//
// Security notes:
//   - SQL injection: Login() (service.go) only ever talks to the database
//     through parameterized queries (? placeholders) — the request's email
//     and password are passed as query arguments, never concatenated into
//     SQL. Keep that invariant for every future query.
//   - XSS: this handler never writes request data back as HTML, only as a
//     JSON field (httpx.WriteJSON sets Content-Type: application/json and
//     X-Content-Type-Options: nosniff via the SecurityHeaders middleware),
//     so there is nothing here a browser would execute as script.
//   - CSRF: this endpoint requires application/json (enforced by the
//     httpx.RequireJSON middleware), which a cross-site HTML form cannot
//     send — see that middleware's comment for the full reasoning.
func LoginHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			httpx.WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxLoginBodyBytes)

		var req loginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.WriteJSONError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		email := strings.TrimSpace(strings.ToLower(req.Email))
		if !emailPattern.MatchString(email) || req.Password == "" {
			httpx.WriteJSONError(w, http.StatusBadRequest, "invalid email or password")
			return
		}

		user, err := Login(db, email, req.Password)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusUnauthorized, "invalid credentials")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, loginResponse{
			ID:        user.ID,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Email:     user.Email,
			Role:      user.Role,
		})
	}
}
