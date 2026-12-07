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

type organizationRow struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Organizations returns GET /api/organizations: the structures a session
// can belong to (choices of the league admin's session form).
func Organizations(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(`SELECT id, name FROM organization ORDER BY name`)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()

		res := []organizationRow{}
		for rows.Next() {
			var o organizationRow
			if err := rows.Scan(&o.ID, &o.Name); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			res = append(res, o)
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, res)
	}
}

type newSession struct {
	Name           string `json:"name"`
	Date           string `json:"date"`
	Location       string `json:"location"`
	Category       string `json:"category"`
	Status         string `json:"status"`
	Staff          string `json:"staff"`
	OrganizationID string `json:"organization_id"`
	// TestIDs are the tests offered in the session. nil leaves them
	// unchanged on update (and empty on create).
	TestIDs *[]string `json:"test_ids"`
}

var (
	categories = map[string]bool{"event": true, "group": true, "education": true}
	statuses   = map[string]bool{"draft": true, "in_progress": true, "closed": true}
)

// validate trims the fields and returns a French message for the first
// invalid one ("" when everything is fine).
func (s *newSession) validate() string {
	s.Name, s.Location, s.Staff = strings.TrimSpace(s.Name), strings.TrimSpace(s.Location), strings.TrimSpace(s.Staff)
	date, err := time.Parse(dateLayout, s.Date)
	switch {
	case s.Name == "":
		return "Le nom de la session est obligatoire"
	case utf8.RuneCountInString(s.Name) > 150:
		return "Nom trop long (150 caractères maximum)"
	case err != nil || date.Year() < 2000 || date.Year() > 2100:
		return "Date invalide"
	case utf8.RuneCountInString(s.Location) > 200:
		return "Lieu trop long (200 caractères maximum)"
	case !categories[s.Category]:
		return "Catégorie invalide"
	case !statuses[s.Status]:
		return "Statut invalide"
	}
	return ""
}

// resolveOrganization sets s.OrganizationID to the structure the session
// belongs to: always the delegate's own, an existing one chosen by the
// league admin. Otherwise it writes the error and returns false.
func resolveOrganization(w http.ResponseWriter, r *http.Request, db *sql.DB, s *newSession) bool {
	if limited, orgID := auth.CurrentUser(r).Scope(); limited {
		if orgID == "" {
			httpx.WriteJSONError(w, http.StatusForbidden, "Aucune structure n'est rattachée à votre compte")
			return false
		}
		s.OrganizationID = orgID
		return true
	}

	var exists bool
	if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM organization WHERE id = ?)`, s.OrganizationID).Scan(&exists); err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return false
	}
	if !exists {
		httpx.WriteJSONError(w, http.StatusBadRequest, "Choisissez une structure")
		return false
	}
	return true
}

type sessionDetail struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Date           string `json:"date"`
	Location       string `json:"location"`
	Category       string `json:"category"`
	Status         string `json:"status"`
	Staff          string `json:"staff"`
	OrganizationID string `json:"organization_id"`
	Participants   int    `json:"participants"`
	HasResults     bool   `json:"has_results"`
	// TestIDs are the tests offered in the session (session_entry_test).
	TestIDs []string `json:"test_ids"`
}

// findSession loads a session the current user can see. Otherwise it
// writes the error (404 when not found) and returns false.
func findSession(w http.ResponseWriter, r *http.Request, db *sql.DB, id string) (sessionDetail, bool) {
	limited, orgID := auth.CurrentUser(r).Scope()
	var (
		s    sessionDetail
		date time.Time
	)
	err := db.QueryRow(`
		SELECT s.id, s.name, s.session_date, COALESCE(s.location, ''), s.category, s.status,
		       COALESCE(s.staff, ''), s.organization_id,
		       (SELECT COUNT(*) FROM session_participant p WHERE p.session_id = s.id),
		       EXISTS (SELECT 1 FROM result res WHERE res.session_id = s.id)
		FROM test_session s
		WHERE s.id = ? AND (? = FALSE OR s.organization_id = ?)
	`, id, limited, orgID).Scan(&s.ID, &s.Name, &date, &s.Location, &s.Category, &s.Status,
		&s.Staff, &s.OrganizationID, &s.Participants, &s.HasResults)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteJSONError(w, http.StatusNotFound, "session not found")
		return s, false
	}
	if err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return s, false
	}
	s.Date = date.Format(dateLayout)

	rows, err := db.Query(`SELECT test_id FROM session_entry_test WHERE session_id = ? ORDER BY test_id`, s.ID)
	if err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return s, false
	}
	defer rows.Close()
	s.TestIDs = []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return s, false
		}
		s.TestIDs = append(s.TestIDs, id)
	}
	if err := rows.Err(); err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return s, false
	}
	return s, true
}

// dedupe returns ids without duplicates, in their original order.
func dedupe(ids []string) []string {
	seen := map[string]bool{}
	res := make([]string, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			res = append(res, id)
		}
	}
	return res
}

// setSessionTests replaces the tests offered in a session inside tx. It
// returns a French message when the choice is refused ("" when saved):
// an unknown test, or removing a test that already has results here.
func setSessionTests(tx *sql.Tx, sessionID string, ids []string) (string, error) {
	ids = dedupe(ids)
	for _, id := range ids {
		var exists bool
		if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM physical_test WHERE id = ?)`, id).Scan(&exists); err != nil {
			return "", err
		}
		if !exists {
			return "Un des tests choisis n'existe pas", nil
		}
	}

	keep := map[string]bool{}
	for _, id := range ids {
		keep[id] = true
	}
	rows, err := tx.Query(`
		SELECT DISTINCT t.id, t.name FROM result r JOIN physical_test t ON t.id = r.test_id
		WHERE r.session_id = ?`, sessionID)
	if err != nil {
		return "", err
	}
	var blocked string
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return "", err
		}
		if !keep[id] && blocked == "" {
			blocked = name
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", err
	}
	if blocked != "" {
		return "Le test « " + blocked + " » a déjà des résultats dans cette session : il ne peut pas être retiré", nil
	}

	if _, err := tx.Exec(`DELETE FROM session_entry_test WHERE session_id = ?`, sessionID); err != nil {
		return "", err
	}
	for _, id := range ids {
		if _, err := tx.Exec(`INSERT INTO session_entry_test (session_id, test_id) VALUES (?, ?)`, sessionID, id); err != nil {
			return "", err
		}
	}
	return "", nil
}

// GetSession returns GET /api/sessions/{id}: the editable fields of a
// visible session. Wrap it with RequireRole.
func GetSession(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s, ok := findSession(w, r, db, r.PathValue("id")); ok {
			httpx.WriteJSON(w, http.StatusOK, s)
		}
	}
}

// CreateSession handles POST /api/sessions. A delegate's session always
// belongs to their structure. Wrap it with RequireRole.
func CreateSession(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var s newSession
		if !httpx.DecodeJSON(w, r, &s) {
			return
		}
		if msg := s.validate(); msg != "" {
			httpx.WriteJSONError(w, http.StatusBadRequest, msg)
			return
		}
		if !resolveOrganization(w, r, db, &s) {
			return
		}

		var id string
		if err := db.QueryRow(`SELECT UUID()`).Scan(&id); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		tx, err := db.Begin()
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer tx.Rollback()
		_, err = tx.Exec(`
			INSERT INTO test_session (id, name, session_date, location, category, staff, status, organization_id)
			VALUES (?, ?, ?, NULLIF(?, ''), ?, NULLIF(?, ''), ?, ?)
		`, id, s.Name, s.Date, s.Location, s.Category, s.Staff, s.Status, s.OrganizationID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if s.TestIDs != nil {
			msg, err := setSessionTests(tx, id, *s.TestIDs)
			if err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			if msg != "" {
				httpx.WriteJSONError(w, http.StatusBadRequest, msg)
				return
			}
		}
		if err := tx.Commit(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusCreated, map[string]string{"id": id})
	}
}

// UpdateSession handles PUT /api/sessions/{id} (same fields as
// CreateSession) on a visible session. Wrap it with RequireRole.
func UpdateSession(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var s newSession
		if !httpx.DecodeJSON(w, r, &s) {
			return
		}
		if msg := s.validate(); msg != "" {
			httpx.WriteJSONError(w, http.StatusBadRequest, msg)
			return
		}
		current, ok := findSession(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		if current.Status == "closed" {
			httpx.WriteJSONError(w, http.StatusConflict, errSessionClosed)
			return
		}
		if !resolveOrganization(w, r, db, &s) {
			return
		}

		tx, err := db.Begin()
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer tx.Rollback()
		if s.OrganizationID != current.OrganizationID {
			// Groups and people belong to a structure: those of the old one leave with it.
			if current.HasResults {
				httpx.WriteJSONError(w, http.StatusConflict, "Cette session a déjà des résultats enregistrés : sa structure ne peut pas changer")
				return
			}
			for _, table := range []string{"session_group", "session_participant"} {
				if _, err := tx.Exec(`DELETE FROM `+table+` WHERE session_id = ?`, current.ID); err != nil {
					httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
					return
				}
			}
		}
		_, err = tx.Exec(`
			UPDATE test_session
			SET name = ?, session_date = ?, location = NULLIF(?, ''), category = ?, staff = NULLIF(?, ''),
			    status = ?, organization_id = ?
			WHERE id = ?
		`, s.Name, s.Date, s.Location, s.Category, s.Staff, s.Status, s.OrganizationID, current.ID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if s.TestIDs != nil {
			msg, err := setSessionTests(tx, current.ID, *s.TestIDs)
			if err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			if msg != "" {
				httpx.WriteJSONError(w, http.StatusBadRequest, msg)
				return
			}
		}
		if err := tx.Commit(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, map[string]string{"id": current.ID})
	}
}

// DeleteSession handles DELETE /api/sessions/{id}. Its participants go
// with it (ON DELETE CASCADE), but a session that already has results is
// kept: they are the participants' history. Wrap it with RequireRole.
func DeleteSession(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, ok := findSession(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		if s.HasResults {
			httpx.WriteJSONError(w, http.StatusConflict, "Cette session a déjà des résultats enregistrés : elle ne peut pas être supprimée")
			return
		}
		if _, err := db.Exec(`DELETE FROM test_session WHERE id = ?`, s.ID); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
