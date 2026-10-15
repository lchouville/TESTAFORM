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
		       (SELECT COUNT(*) FROM participant p WHERE p.session_id = s.id),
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
	return s, true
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
		_, err := db.Exec(`
			INSERT INTO test_session (id, name, session_date, location, category, staff, status, organization_id)
			VALUES (?, ?, ?, NULLIF(?, ''), ?, NULLIF(?, ''), ?, ?)
		`, id, s.Name, s.Date, s.Location, s.Category, s.Staff, s.Status, s.OrganizationID)
		if err != nil {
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
		if !resolveOrganization(w, r, db, &s) {
			return
		}

		_, err := db.Exec(`
			UPDATE test_session
			SET name = ?, session_date = ?, location = NULLIF(?, ''), category = ?, staff = NULLIF(?, ''),
			    status = ?, organization_id = ?
			WHERE id = ?
		`, s.Name, s.Date, s.Location, s.Category, s.Staff, s.Status, s.OrganizationID, current.ID)
		if err != nil {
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
