package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/http"
	"time"

	"github.com/lchouville/testaform/backend/internal/httpx"
)

// SessionCookie is the name of the HttpOnly cookie carrying the session token.
const SessionCookie = "testaform_session"

// SessionTTL is how long a session stays valid after login.
const SessionTTL = 12 * time.Hour

// ErrNoSession is returned when the request carries no valid session.
var ErrNoSession = errors.New("no valid session")

// hashToken is what gets stored: the raw token only ever lives in the
// user's cookie, so a database leak does not expose usable sessions.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// CreateSession stores a new session for userID and returns the raw token
// (256 bits from crypto/rand) to send to the client.
func CreateSession(db *sql.DB, userID string) (string, time.Time, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", time.Time{}, err
	}
	token := base64.RawURLEncoding.EncodeToString(buf)
	expires := time.Now().Add(SessionTTL).UTC()

	// Opportunistic cleanup, so expired rows do not pile up.
	if _, err := db.Exec(`DELETE FROM user_session WHERE expires_at < UTC_TIMESTAMP()`); err != nil {
		return "", time.Time{}, err
	}
	if _, err := db.Exec(
		`INSERT INTO user_session (token_hash, user_id, expires_at) VALUES (?, ?, ?)`,
		hashToken(token), userID, expires,
	); err != nil {
		return "", time.Time{}, err
	}
	if _, err := db.Exec(`UPDATE app_user SET last_login_at = UTC_TIMESTAMP() WHERE id = ?`, userID); err != nil {
		return "", time.Time{}, err
	}
	return token, expires, nil
}

// UserFromSession returns the active user owning token, or ErrNoSession.
func UserFromSession(db *sql.DB, token string) (User, error) {
	var (
		u       User
		orgID   sql.NullString
		orgName sql.NullString
	)
	err := db.QueryRow(`
		SELECT u.id, u.first_name, u.last_name, u.email, r.name, o.id, o.name
		FROM user_session s
		JOIN app_user u ON u.id = s.user_id
		JOIN role r ON r.id = u.role_id
		LEFT JOIN organization o ON o.id = u.organization_id
		WHERE s.token_hash = ? AND s.expires_at > UTC_TIMESTAMP() AND u.is_active
	`, hashToken(token)).Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, &u.Role, &orgID, &orgName)
	if errors.Is(err, sql.ErrNoRows) {
		return User{}, ErrNoSession
	}
	u.OrganizationID, u.OrganizationName = orgID.String, orgName.String
	return u, err
}

// DeleteSession revokes token (logout).
func DeleteSession(db *sql.DB, token string) error {
	_, err := db.Exec(`DELETE FROM user_session WHERE token_hash = ?`, hashToken(token))
	return err
}

// CookieOptions controls the session cookie flags.
type CookieOptions struct {
	// Secure must be true in production (HTTPS). It can be turned off for a
	// local http:// setup where some browsers refuse Secure cookies.
	Secure bool
}

// SetSessionCookie writes the session cookie. HttpOnly keeps it out of
// reach of JavaScript (an XSS cannot steal it) and SameSite=Strict means
// browsers never attach it to cross-site requests (CSRF).
func (o CookieOptions) SetSessionCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookie,
		Value:    token,
		Path:     "/api",
		Expires:  expires,
		MaxAge:   int(time.Until(expires).Seconds()),
		HttpOnly: true,
		Secure:   o.Secure,
		SameSite: http.SameSiteStrictMode,
	})
}

// ClearSessionCookie removes the session cookie from the browser.
func (o CookieOptions) ClearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookie,
		Value:    "",
		Path:     "/api",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   o.Secure,
		SameSite: http.SameSiteStrictMode,
	})
}

type userKey struct{}

// RequireSession rejects requests without a valid session and makes the
// logged-in user available to the next handler through CurrentUser.
func RequireSession(db *sql.DB, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(SessionCookie)
		if err != nil || c.Value == "" {
			httpx.WriteJSONError(w, http.StatusUnauthorized, "not authenticated")
			return
		}
		user, err := UserFromSession(db, c.Value)
		if errors.Is(err, ErrNoSession) {
			httpx.WriteJSONError(w, http.StatusUnauthorized, "not authenticated")
			return
		}
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	})
}

// RequireRole wraps RequireSession and also rejects users whose role is
// not one of roles.
func RequireRole(db *sql.DB, next http.Handler, roles ...string) http.Handler {
	return RequireSession(db, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := CurrentUser(r)
		for _, role := range roles {
			if user.Role == role {
				next.ServeHTTP(w, r)
				return
			}
		}
		httpx.WriteJSONError(w, http.StatusForbidden, "forbidden")
	}))
}

// CurrentUser returns the user set by RequireSession.
func CurrentUser(r *http.Request) User {
	u, _ := r.Context().Value(userKey{}).(User)
	return u
}
