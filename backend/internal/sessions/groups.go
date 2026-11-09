package sessions

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lchouville/testaform/backend/internal/auth"
	"github.com/lchouville/testaform/backend/internal/httpx"
)

type groupRow struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Participants int    `json:"participants"`
}

type groupInput struct {
	Name string `json:"name"`
}

// validate trims the name and returns a French message ("" when valid).
func (g *groupInput) validate() string {
	g.Name = strings.TrimSpace(g.Name)
	switch {
	case g.Name == "":
		return "Le nom du groupe est obligatoire"
	case utf8.RuneCountInString(g.Name) > 100:
		return "Nom trop long (100 caractères maximum)"
	}
	return ""
}

// groupNameTaken tells whether the session already has a group with this
// name (ignoring case), other than exceptID.
func groupNameTaken(db *sql.DB, sessionID, name, exceptID string) (bool, error) {
	var taken bool
	err := db.QueryRow(`
		SELECT EXISTS (SELECT 1 FROM participant_group WHERE session_id = ? AND name = ? AND id <> ?)
	`, sessionID, name, exceptID).Scan(&taken)
	return taken, err
}

// ListGroups returns GET /api/sessions/{id}/groups: the groups of a visible
// session with their number of participants. Wrap it with RequireRole.
func ListGroups(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, ok := findSession(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		rows, err := db.Query(`
			SELECT g.id, g.name, (SELECT COUNT(*) FROM participant p WHERE p.group_id = g.id)
			FROM participant_group g
			WHERE g.session_id = ?
			ORDER BY g.name
		`, s.ID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()

		res := []groupRow{}
		for rows.Next() {
			var g groupRow
			if err := rows.Scan(&g.ID, &g.Name, &g.Participants); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			res = append(res, g)
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, res)
	}
}

// CreateGroup handles POST /api/sessions/{id}/groups on a visible session
// that is not closed. Wrap it with RequireRole.
func CreateGroup(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var g groupInput
		if !httpx.DecodeJSON(w, r, &g) {
			return
		}
		if msg := g.validate(); msg != "" {
			httpx.WriteJSONError(w, http.StatusBadRequest, msg)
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
		taken, err := groupNameTaken(db, s.ID, g.Name, "")
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if taken {
			httpx.WriteJSONError(w, http.StatusConflict, "Un groupe porte déjà ce nom dans cette session")
			return
		}

		var id string
		if err := db.QueryRow(`SELECT UUID()`).Scan(&id); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if _, err := db.Exec(`INSERT INTO participant_group (id, name, session_id) VALUES (?, ?, ?)`, id, g.Name, s.ID); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, map[string]string{"id": id})
	}
}

type groupDetail struct {
	ID        string
	SessionID string
	Status    string
}

// findGroup loads a group of a session the current user can see. Otherwise
// it writes the error (404 when not found) and returns false.
func findGroup(w http.ResponseWriter, r *http.Request, db *sql.DB, id string) (groupDetail, bool) {
	limited, orgID := auth.CurrentUser(r).Scope()
	var g groupDetail
	err := db.QueryRow(`
		SELECT g.id, g.session_id, s.status
		FROM participant_group g
		JOIN test_session s ON s.id = g.session_id
		WHERE g.id = ? AND (? = FALSE OR s.organization_id = ?)
	`, id, limited, orgID).Scan(&g.ID, &g.SessionID, &g.Status)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteJSONError(w, http.StatusNotFound, "group not found")
		return g, false
	}
	if err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return g, false
	}
	return g, true
}

// UpdateGroup handles PUT /api/groups/{id}: rename a group of a visible,
// not closed session. Wrap it with RequireRole.
func UpdateGroup(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in groupInput
		if !httpx.DecodeJSON(w, r, &in) {
			return
		}
		if msg := in.validate(); msg != "" {
			httpx.WriteJSONError(w, http.StatusBadRequest, msg)
			return
		}
		g, ok := findGroup(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		if g.Status == "closed" {
			httpx.WriteJSONError(w, http.StatusBadRequest, "Cette session est terminée")
			return
		}
		taken, err := groupNameTaken(db, g.SessionID, in.Name, g.ID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if taken {
			httpx.WriteJSONError(w, http.StatusConflict, "Un groupe porte déjà ce nom dans cette session")
			return
		}
		if _, err := db.Exec(`UPDATE participant_group SET name = ? WHERE id = ?`, in.Name, g.ID); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"id": g.ID})
	}
}

// DeleteGroup handles DELETE /api/groups/{id}. Its participants stay in the
// session, just without a group (ON DELETE SET NULL). Wrap it with
// RequireRole.
func DeleteGroup(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		g, ok := findGroup(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		if g.Status == "closed" {
			httpx.WriteJSONError(w, http.StatusBadRequest, "Cette session est terminée")
			return
		}
		if _, err := db.Exec(`DELETE FROM participant_group WHERE id = ?`, g.ID); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// checkGroup writes a 400 and returns false when groupID (if any) is not a
// group of sessionID.
func checkGroup(w http.ResponseWriter, db *sql.DB, groupID, sessionID string) bool {
	if groupID == "" {
		return true
	}
	var ok bool
	if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM participant_group WHERE id = ? AND session_id = ?)`, groupID, sessionID).Scan(&ok); err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return false
	}
	if !ok {
		httpx.WriteJSONError(w, http.StatusBadRequest, "Ce groupe n'appartient pas à la session choisie")
		return false
	}
	return true
}

type groupListRow struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	SessionID     string `json:"session_id"`
	Session       string `json:"session"`
	SessionDate   string `json:"session_date"`
	SessionStatus string `json:"session_status"`
	Organization  string `json:"organization"`
	Participants  int    `json:"participants"`
}

// ListAllGroups returns GET /api/groups: the groups of every session the
// user can see, newest session first. Wrap it with RequireRole.
func ListAllGroups(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limited, orgID := auth.CurrentUser(r).Scope()
		rows, err := db.Query(`
			SELECT g.id, g.name, s.id, s.name, s.session_date, s.status, o.name,
			       (SELECT COUNT(*) FROM participant p WHERE p.group_id = g.id)
			FROM participant_group g
			JOIN test_session s ON s.id = g.session_id
			JOIN organization o ON o.id = s.organization_id
			WHERE (? = FALSE OR s.organization_id = ?)
			ORDER BY s.session_date DESC, s.name, g.name
		`, limited, orgID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()

		res := []groupListRow{}
		for rows.Next() {
			var (
				g    groupListRow
				date time.Time
			)
			if err := rows.Scan(&g.ID, &g.Name, &g.SessionID, &g.Session, &date, &g.SessionStatus, &g.Organization, &g.Participants); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			g.SessionDate = date.Format(dateLayout)
			res = append(res, g)
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, res)
	}
}

type memberRow struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Member    bool   `json:"member"`
	Group     string `json:"group"` // name of the group the participant is in now, "" if none
}

// ListGroupMembers returns GET /api/groups/{id}/members: every participant
// of the group's session, flagged when they belong to this group. Wrap it
// with RequireRole.
func ListGroupMembers(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		g, ok := findGroup(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		rows, err := db.Query(`
			SELECT p.id, p.first_name, p.last_name, COALESCE(p.group_id = ?, FALSE), COALESCE(pg.name, '')
			FROM participant p
			LEFT JOIN participant_group pg ON pg.id = p.group_id
			WHERE p.session_id = ?
			ORDER BY p.last_name, p.first_name
		`, g.ID, g.SessionID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()

		res := []memberRow{}
		for rows.Next() {
			var m memberRow
			if err := rows.Scan(&m.ID, &m.FirstName, &m.LastName, &m.Member, &m.Group); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			res = append(res, m)
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, res)
	}
}

type membersInput struct {
	ParticipantIDs []string `json:"participant_ids"`
}

// SetGroupMembers handles PUT /api/groups/{id}/members: the listed
// participants (all from the group's session) become the group's members.
// Those who were members and are not listed leave the group; those who
// were in another group of the session move. Wrap it with RequireRole.
func SetGroupMembers(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in membersInput
		if !httpx.DecodeJSON(w, r, &in) {
			return
		}
		g, ok := findGroup(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		if g.Status == "closed" {
			httpx.WriteJSONError(w, http.StatusBadRequest, "Cette session est terminée")
			return
		}

		tx, err := db.Begin()
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer tx.Rollback()

		if _, err := tx.Exec(`UPDATE participant SET group_id = NULL WHERE group_id = ?`, g.ID); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		for _, id := range dedupe(in.ParticipantIDs) {
			res, err := tx.Exec(`UPDATE participant SET group_id = ? WHERE id = ? AND session_id = ?`, g.ID, id, g.SessionID)
			if err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			if n, _ := res.RowsAffected(); n == 0 {
				var inSession bool
				if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM participant WHERE id = ? AND session_id = ?)`, id, g.SessionID).Scan(&inSession); err != nil {
					httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
					return
				}
				if !inSession {
					httpx.WriteJSONError(w, http.StatusBadRequest, "Un des participants n'appartient pas à la session du groupe")
					return
				}
			}
		}
		if err := tx.Commit(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
