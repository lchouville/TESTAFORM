package dashboard

import (
	"database/sql"
	"net/http"

	"github.com/lchouville/testaform/backend/internal/httpx"
)

type publicResponse struct {
	Sessions           int `json:"sessions"`
	Participants       int `json:"participants"`
	TestedParticipants int `json:"tested_participants"`
}

// PublicHandler returns GET /api/progress: platform-wide totals only (no
// names, no emails), readable without a session.
func PublicHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var res publicResponse
		if err := db.QueryRow(`
			SELECT
				(SELECT COUNT(*) FROM test_session),
				(SELECT COUNT(*) FROM participant),
				(SELECT COUNT(DISTINCT participant_id) FROM result)
		`).Scan(&res.Sessions, &res.Participants, &res.TestedParticipants); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, res)
	}
}
