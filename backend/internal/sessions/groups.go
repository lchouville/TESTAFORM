package sessions

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/lchouville/testaform/backend/internal/auth"
	"github.com/lchouville/testaform/backend/internal/httpx"
)

// A group (class, team…) belongs to a structure and gathers participants.
// It is assigned to one or more sessions: its members take part in them.
// Assigning copies the members into the session (session_participant) and
// keeps the assignment (session_group); finished sessions are never touched.

type groupRow struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	OrganizationID string `json:"organization_id"`
	Organization   string `json:"organization"`
	Participants   int    `json:"participants"`
	Sessions       int    `json:"sessions"`
}

type groupInput struct {
	Name           string `json:"name"`
	OrganizationID string `json:"organization_id"` // admin only, a delegate's own structure is used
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

// groupNameTaken tells whether the structure already has a group with this
// name (ignoring case), other than exceptID.
func groupNameTaken(db *sql.DB, orgID, name, exceptID string) (bool, error) {
	var taken bool
	err := db.QueryRow(`
		SELECT EXISTS (SELECT 1 FROM participant_group WHERE organization_id = ? AND name = ? AND id <> ?)
	`, orgID, name, exceptID).Scan(&taken)
	return taken, err
}

// ListGroups returns GET /api/groups: the groups of every structure the user
// can see, with their number of participants and sessions. Wrap it with
// RequireRole.
func ListGroups(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limited, orgID := auth.CurrentUser(r).Scope()
		rows, err := db.Query(`
			SELECT g.id, g.name, g.organization_id, o.name,
			       (SELECT COUNT(*) FROM participant p WHERE p.group_id = g.id),
			       (SELECT COUNT(*) FROM session_group sg WHERE sg.group_id = g.id)
			FROM participant_group g
			JOIN organization o ON o.id = g.organization_id
			WHERE (? = FALSE OR g.organization_id = ?)
			ORDER BY o.name, g.name
		`, limited, orgID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()
		res := []groupRow{}
		for rows.Next() {
			var g groupRow
			if err := rows.Scan(&g.ID, &g.Name, &g.OrganizationID, &g.Organization, &g.Participants, &g.Sessions); err != nil {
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

// ListSessionGroups returns GET /api/sessions/{id}/groups: the groups assigned
// to a visible session. Wrap it with RequireRole.
func ListSessionGroups(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, ok := findSession(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		rows, err := db.Query(`
			SELECT g.id, g.name, g.organization_id, '',
			       (SELECT COUNT(*) FROM participant p WHERE p.group_id = g.id),
			       (SELECT COUNT(*) FROM session_group x WHERE x.group_id = g.id)
			FROM session_group sg
			JOIN participant_group g ON g.id = sg.group_id
			WHERE sg.session_id = ?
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
			if err := rows.Scan(&g.ID, &g.Name, &g.OrganizationID, &g.Organization, &g.Participants, &g.Sessions); err != nil {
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

// CreateGroup handles POST /api/groups. A delegate creates it in their
// structure; an admin must name one. Wrap it with RequireRole.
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
		org := g.OrganizationID
		if limited, own := auth.CurrentUser(r).Scope(); limited {
			org = own
		}
		var exists bool
		if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM organization WHERE id = ?)`, org).Scan(&exists); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if !exists {
			httpx.WriteJSONError(w, http.StatusBadRequest, "Choisissez une structure")
			return
		}
		taken, err := groupNameTaken(db, org, g.Name, "")
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if taken {
			httpx.WriteJSONError(w, http.StatusConflict, "Un groupe porte déjà ce nom dans cette structure")
			return
		}
		var id string
		if err := db.QueryRow(`SELECT UUID()`).Scan(&id); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if _, err := db.Exec(`INSERT INTO participant_group (id, name, organization_id) VALUES (?, ?, ?)`, id, g.Name, org); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		httpx.WriteJSON(w, http.StatusCreated, map[string]string{"id": id})
	}
}

type groupDetail struct {
	ID             string
	OrganizationID string
}

// findGroup loads a group of a structure the current user can see. Otherwise
// it writes the error (404 when not found) and returns false.
func findGroup(w http.ResponseWriter, r *http.Request, db *sql.DB, id string) (groupDetail, bool) {
	limited, orgID := auth.CurrentUser(r).Scope()
	var g groupDetail
	err := db.QueryRow(`
		SELECT id, organization_id FROM participant_group
		WHERE id = ? AND (? = FALSE OR organization_id = ?)
	`, id, limited, orgID).Scan(&g.ID, &g.OrganizationID)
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

// UpdateGroup handles PUT /api/groups/{id}: rename a group. Wrap it with
// RequireRole.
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
		taken, err := groupNameTaken(db, g.OrganizationID, in.Name, g.ID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if taken {
			httpx.WriteJSONError(w, http.StatusConflict, "Un groupe porte déjà ce nom dans cette structure")
			return
		}
		if _, err := db.Exec(`UPDATE participant_group SET name = ? WHERE id = ?`, in.Name, g.ID); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"id": g.ID})
	}
}

// DeleteGroup handles DELETE /api/groups/{id}. Its participants stay in their
// sessions, just without a group (ON DELETE SET NULL). Wrap it with
// RequireRole.
func DeleteGroup(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		g, ok := findGroup(w, r, db, r.PathValue("id"))
		if !ok {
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
// group of the structure orgID.
func checkGroup(w http.ResponseWriter, db *sql.DB, groupID, orgID string) bool {
	if groupID == "" {
		return true
	}
	var ok bool
	if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM participant_group WHERE id = ? AND organization_id = ?)`, groupID, orgID).Scan(&ok); err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return false
	}
	if !ok {
		httpx.WriteJSONError(w, http.StatusBadRequest, "Ce groupe n'appartient pas à la structure du participant")
		return false
	}
	return true
}

// dbExec is what *sql.DB and *sql.Tx share.
type dbExec interface {
	Exec(query string, args ...any) (sql.Result, error)
}

// syncGroupToOpenSessions adds the members of a group to every not finished
// session the group is assigned to. Finished sessions keep their participants.
func syncGroupToOpenSessions(x dbExec, groupID string) error {
	_, err := x.Exec(`
		INSERT IGNORE INTO session_participant (session_id, participant_id)
		SELECT sg.session_id, p.id
		FROM session_group sg
		JOIN test_session s ON s.id = sg.session_id AND s.status <> 'closed'
		JOIN participant p ON p.group_id = sg.group_id
		WHERE sg.group_id = ?
	`, groupID)
	return err
}

type memberRow struct {
	ID        string `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Member    bool   `json:"member"`
	Group     string `json:"group"` // name of the group the participant is in now, "" if none
}

// ListGroupMembers returns GET /api/groups/{id}/members: every participant
// of the group's structure, flagged when they belong to this group. Wrap it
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
			WHERE p.organization_id = ?
			ORDER BY p.last_name, p.first_name
		`, g.ID, g.OrganizationID)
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
// participants (all from the group's structure) become the group's members.
// Those who were members and are not listed leave the group; those who were
// in another group move. New members join the not finished sessions the group
// is assigned to. Wrap it with RequireRole.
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
			res, err := tx.Exec(`UPDATE participant SET group_id = ? WHERE id = ? AND organization_id = ?`, g.ID, id, g.OrganizationID)
			if err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			if n, _ := res.RowsAffected(); n == 0 {
				var inOrg bool
				if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM participant WHERE id = ? AND organization_id = ?)`, id, g.OrganizationID).Scan(&inOrg); err != nil {
					httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
					return
				}
				if !inOrg {
					httpx.WriteJSONError(w, http.StatusBadRequest, "Un des participants n'appartient pas à la structure du groupe")
					return
				}
			}
		}
		if err := syncGroupToOpenSessions(tx, g.ID); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if err := tx.Commit(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

type sessionGroupsInput struct {
	GroupIDs []string `json:"group_ids"`
}

// SetSessionGroups handles PUT /api/sessions/{id}/groups: the listed groups
// (of the session's structure) become the groups assigned to the session. The
// members of a newly assigned group join the session; when a group is removed,
// its members leave it unless they already have results there. Refused (400)
// on a finished session. Wrap it with RequireRole.
func SetSessionGroups(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in sessionGroupsInput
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
		ids := dedupe(in.GroupIDs)
		for _, id := range ids {
			var ok bool
			if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM participant_group WHERE id = ? AND organization_id = ?)`, id, s.OrganizationID).Scan(&ok); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			if !ok {
				httpx.WriteJSONError(w, http.StatusBadRequest, "Un des groupes n'appartient pas à la structure de la session")
				return
			}
		}

		tx, err := db.Begin()
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer tx.Rollback()

		// Removed groups: drop the assignment and the members without results.
		args := []any{s.ID}
		keep := ""
		if len(ids) > 0 {
			keep = " AND group_id NOT IN (?" + strings.Repeat(",?", len(ids)-1) + ")"
			for _, id := range ids {
				args = append(args, id)
			}
		}
		_, err = tx.Exec(`
			DELETE sp FROM session_participant sp
			JOIN participant p ON p.id = sp.participant_id
			WHERE sp.session_id = ? AND p.group_id IN (SELECT group_id FROM session_group WHERE session_id = sp.session_id`+keep+`)
			  AND NOT EXISTS (SELECT 1 FROM result r WHERE r.participant_id = p.id AND r.session_id = sp.session_id)
		`, args...)
		if err == nil {
			_, err = tx.Exec(`DELETE FROM session_group WHERE session_id = ?`+keep, args...)
		}
		for _, id := range ids {
			if err != nil {
				break
			}
			_, err = tx.Exec(`INSERT IGNORE INTO session_group (session_id, group_id) VALUES (?, ?)`, s.ID, id)
			if err == nil {
				_, err = tx.Exec(`
					INSERT IGNORE INTO session_participant (session_id, participant_id)
					SELECT ?, id FROM participant WHERE group_id = ?
				`, s.ID, id)
			}
		}
		if err == nil {
			err = tx.Commit()
		}
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
