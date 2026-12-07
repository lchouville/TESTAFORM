package sessions

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/lchouville/testaform/backend/internal/auth"
	"github.com/lchouville/testaform/backend/internal/httpx"
)

// ParticipantIDByToken returns the participant owning a clear access token
// (sql.ErrNoRows when unknown). Used by the public, session-less routes.
func ParticipantIDByToken(db *sql.DB, token string) (string, error) {
	var id string
	err := db.QueryRow(`SELECT id FROM participant WHERE access_token_hash = ?`,
		auth.HashAccessToken(token)).Scan(&id)
	return id, err
}

// NewAccessToken handles POST /api/participants/{id}/access-token: it
// replaces the participant's token (the old link stops working) and returns
// the clear token and its URL on the frontend origin. Wrap it with RequireRole.
func NewAccessToken(db *sql.DB, frontOrigin string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := findParticipant(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		token, hash, err := auth.NewAccessToken()
		if err == nil {
			_, err = db.Exec(`UPDATE participant SET access_token_hash = ? WHERE id = ?`, hash, p.ID)
		}
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"token": token, "url": frontOrigin + "/#/p/" + token})
	}
}

// ParticipantByToken handles GET /api/p/{token}: the minimal identity shown
// on a participant's own link, readable without a session.
// shortcut: no rate limit, the 256-bit token is not guessable; add one if
// the token ever gets shorter.
func ParticipantByToken(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := ParticipantIDByToken(db, r.PathValue("token"))
		var first, last, session string
		if err == nil {
			err = db.QueryRow(`
				SELECT p.first_name, p.last_name,
				       COALESCE((SELECT s.name FROM session_participant sp JOIN test_session s ON s.id = sp.session_id
				                 WHERE sp.participant_id = p.id ORDER BY s.session_date DESC LIMIT 1), '')
				FROM participant p
				WHERE p.id = ?`, id).Scan(&first, &last, &session)
		}
		if errors.Is(err, sql.ErrNoRows) {
			httpx.WriteJSONError(w, http.StatusNotFound, "not found")
			return
		}
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"first_name": first, "last_name": last, "session": session})
	}
}
