package sessions

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/lchouville/testaform/backend/internal/httpx"
)

type memberInput struct {
	ParticipantID string `json:"participant_id"`
}

// AddSessionParticipant handles POST /api/sessions/{id}/participants: an
// existing participant of the session's structure joins the session. Refused
// (400) on a finished session. Wrap it with RequireRole.
func AddSessionParticipant(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in memberInput
		if !httpx.DecodeJSON(w, r, &in) {
			return
		}
		s, ok := findSession(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		if s.Status == "closed" {
			httpx.WriteJSONError(w, http.StatusBadRequest, "Cette session est terminée")
			return
		}
		var inOrg bool
		if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM participant WHERE id = ? AND organization_id = ?)`, in.ParticipantID, s.OrganizationID).Scan(&inOrg); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if !inOrg {
			httpx.WriteJSONError(w, http.StatusBadRequest, "Participant introuvable dans la structure de la session")
			return
		}
		if _, err := db.Exec(`INSERT IGNORE INTO session_participant (session_id, participant_id) VALUES (?, ?)`, s.ID, in.ParticipantID); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// RemoveSessionParticipant handles DELETE /api/sessions/{id}/participants/{pid}:
// the participant leaves the session. Refused on a finished session (400), and
// (409) when they already have results in it. Wrap it with RequireRole.
func RemoveSessionParticipant(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, ok := findSession(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		if s.Status == "closed" {
			httpx.WriteJSONError(w, http.StatusBadRequest, "Cette session est terminée")
			return
		}
		pid := r.PathValue("pid")
		var tested bool
		err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM result WHERE participant_id = ? AND session_id = ?)`, pid, s.ID).Scan(&tested)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if tested {
			httpx.WriteJSONError(w, http.StatusConflict, "Ce participant a des résultats dans cette session")
			return
		}
		res, err := db.Exec(`DELETE FROM session_participant WHERE session_id = ? AND participant_id = ?`, s.ID, pid)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if n, _ := res.RowsAffected(); n == 0 {
			httpx.WriteJSONError(w, http.StatusNotFound, "participant not in the session")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
