// Package sessions serves test sessions (manage.go) and their participants
// (manual entry; Excel import comes later).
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

const dateLayout = "2006-01-02"

type sessionRow struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Date         string `json:"date"`
	Location     string `json:"location"`
	Category     string `json:"category"`
	Status       string `json:"status"`
	Organization string `json:"organization"`
	Participants int    `json:"participants"`
	Tests        int    `json:"tests"`
}

type participantRow struct {
	ID             string `json:"id"`
	FirstName      string `json:"first_name"`
	LastName       string `json:"last_name"`
	OrganizationID string `json:"organization_id"`
	Sex            string `json:"sex"`
	Age            int    `json:"age"`
	AgeLabel       string `json:"age_label"`
	AgeBand        string `json:"age_band"`
	// Session is the most recent session of the participant ("" when none),
	// SessionCount how many sessions they take part in.
	Session      string `json:"session"`
	SessionID    string `json:"session_id"`
	SessionCount int    `json:"session_count"`
	Group        string `json:"group"`
	GroupID      string `json:"group_id"`
	Tested       bool   `json:"tested"`
}

// ListSessions returns GET /api/sessions, newest first. Delegates only get
// their structure's sessions (auth.User.Scope). Wrap it with RequireRole.
func ListSessions(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		limited, orgID := auth.CurrentUser(r).Scope()

		rows, err := db.Query(`
			SELECT s.id, s.name, s.session_date, COALESCE(s.location, ''), s.category, s.status, o.name,
			       (SELECT COUNT(*) FROM session_participant m WHERE m.session_id = s.id),
			       (SELECT COUNT(*) FROM session_entry_test e WHERE e.session_id = s.id)
			FROM test_session s
			JOIN organization o ON o.id = s.organization_id
			WHERE (? = FALSE OR s.organization_id = ?)
			ORDER BY s.session_date DESC, s.name
		`, limited, orgID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()

		res := []sessionRow{}
		for rows.Next() {
			var (
				s    sessionRow
				date time.Time
			)
			if err := rows.Scan(&s.ID, &s.Name, &date, &s.Location, &s.Category, &s.Status, &s.Organization, &s.Participants, &s.Tests); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			s.Date = date.Format(dateLayout)
			res = append(res, s)
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, res)
	}
}

// latestSessionJoin attaches to participant p its most recent session s (NULL
// columns when it has none); the age is then taken on that session date.
const latestSessionJoin = `
	LEFT JOIN LATERAL (SELECT rs.id, rs.name, rs.session_date FROM session_participant sm
	                   JOIN test_session rs ON rs.id = sm.session_id
	                   WHERE sm.participant_id = p.id ORDER BY rs.session_date DESC LIMIT 1) s ON TRUE`

// queryParticipants lists the visible participants, or the members of one
// session when sessionID is set (age taken on that session date).
func queryParticipants(db *sql.DB, limited bool, orgID, sessionID string) ([]participantRow, error) {
	join, ref, session := latestSessionJoin, "s.session_date", "COALESCE(s.name, ''), COALESCE(s.id, '')"
	args := []any{}
	if sessionID != "" {
		join = `JOIN test_session s ON s.id = ? JOIN session_participant sm ON sm.session_id = s.id AND sm.participant_id = p.id`
		args = append(args, sessionID)
		session = "s.name, s.id"
	}
	args = append(args, limited, orgID)
	rows, err := db.Query(`
		SELECT p.id, p.first_name, p.last_name, p.organization_id, p.sex, a.age,
		       COALESCE((SELECT l.label FROM age_display_label l
		                 WHERE a.age BETWEEN l.age_min AND l.age_max LIMIT 1), ''),
		       COALESCE((SELECT b.code FROM age_band b
		                 WHERE a.age >= b.age_min AND (b.age_max IS NULL OR a.age <= b.age_max) LIMIT 1), ''),
		       `+session+`,
		       (SELECT COUNT(*) FROM session_participant m WHERE m.participant_id = p.id),
		       COALESCE(g.name, ''), COALESCE(p.group_id, ''),
		       EXISTS (SELECT 1 FROM result res WHERE res.participant_id = p.id)
		FROM participant p
		`+join+`
		LEFT JOIN participant_group g ON g.id = p.group_id
		JOIN LATERAL (SELECT TIMESTAMPDIFF(YEAR, p.birth_date, COALESCE(`+ref+`, CURDATE())) AS age) a
		WHERE (? = FALSE OR p.organization_id = ?)
		ORDER BY p.last_name, p.first_name
	`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := []participantRow{}
	for rows.Next() {
		var p participantRow
		if err := rows.Scan(&p.ID, &p.FirstName, &p.LastName, &p.OrganizationID, &p.Sex, &p.Age, &p.AgeLabel, &p.AgeBand, &p.Session, &p.SessionID,
			&p.SessionCount, &p.Group, &p.GroupID, &p.Tested); err != nil {
			return nil, err
		}
		res = append(res, p)
	}
	return res, rows.Err()
}

// ListParticipants returns GET /api/participants: one row per person. The age
// is computed on the date of their most recent session (today when none);
// age_label is the club category (U14…) when one matches, age_band the scoring
// age band ("" under the youngest band). A participant counts as tested once
// they have a result. Wrap it with RequireRole.
func ListParticipants(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}
		limited, orgID := auth.CurrentUser(r).Scope()
		res, err := queryParticipants(db, limited, orgID, "")
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, res)
	}
}

// ListSessionParticipants returns GET /api/sessions/{id}/participants: the
// participants of a visible session (individual ones and members of its
// groups). Wrap it with RequireRole.
func ListSessionParticipants(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, ok := findSession(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		limited, orgID := auth.CurrentUser(r).Scope()
		res, err := queryParticipants(db, limited, orgID, s.ID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, res)
	}
}

type newParticipant struct {
	// OrganizationID: the structure of the participant. Ignored for a delegate
	// (their own structure) and deduced from SessionID when it is given.
	OrganizationID string `json:"organization_id"`
	// SessionID (optional): also add the participant to this session.
	SessionID string  `json:"session_id"`
	FirstName string  `json:"first_name"`
	LastName  string  `json:"last_name"`
	BirthDate string  `json:"birth_date"`
	Sex       string  `json:"sex"`
	HeightCm  float64 `json:"height_cm"`
	WeightKg  float64 `json:"weight_kg"`
	Email     string  `json:"email"`
	GroupID   string  `json:"group_id"` // optional, a group of the participant's structure
}

// validate trims the fields and returns a French message for the first
// invalid one ("" when everything is fine).
func (p *newParticipant) validate() string {
	p.FirstName, p.LastName, p.Email = strings.TrimSpace(p.FirstName), strings.TrimSpace(p.LastName), strings.TrimSpace(p.Email)
	birth, err := time.Parse(dateLayout, p.BirthDate)
	switch {
	case p.FirstName == "" || p.LastName == "":
		return "Le nom et le prénom sont obligatoires"
	case utf8.RuneCountInString(p.FirstName) > 100 || utf8.RuneCountInString(p.LastName) > 100:
		return "Nom ou prénom trop long (100 caractères maximum)"
	case err != nil || birth.After(time.Now()) || birth.Year() < 1900:
		return "Date de naissance invalide"
	case p.Sex != "F" && p.Sex != "M":
		return "Sexe invalide"
	case p.HeightCm < 50 || p.HeightCm > 250:
		return "La taille doit être comprise entre 50 et 250 cm"
	case p.WeightKg < 10 || p.WeightKg > 300:
		return "Le poids doit être compris entre 10 et 300 kg"
	case len(p.Email) > 150 || (p.Email != "" && !strings.Contains(p.Email, "@")):
		return "Adresse e-mail invalide"
	}
	return ""
}

// participantOrg tells the structure a new participant belongs to: the
// delegate's own, else the one of the session when given, else the requested
// one. It writes a 400 and returns false when none can be found.
func participantOrg(w http.ResponseWriter, r *http.Request, db *sql.DB, p *newParticipant) (string, bool) {
	user := auth.CurrentUser(r)
	if limited, orgID := user.Scope(); limited {
		return orgID, true
	}
	if p.SessionID != "" {
		var org string
		err := db.QueryRow(`SELECT organization_id FROM test_session WHERE id = ?`, p.SessionID).Scan(&org)
		if err == nil {
			return org, true
		}
		if !errors.Is(err, sql.ErrNoRows) {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return "", false
		}
		httpx.WriteJSONError(w, http.StatusBadRequest, "Session introuvable")
		return "", false
	}
	var exists bool
	if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM organization WHERE id = ?)`, p.OrganizationID).Scan(&exists); err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return "", false
	}
	if !exists {
		httpx.WriteJSONError(w, http.StatusBadRequest, "Choisissez une structure")
		return "", false
	}
	return p.OrganizationID, true
}

// CreateParticipant handles POST /api/participants: manual entry of a person
// in a structure, optionally added at once to a visible session that is not
// closed. The access token is a random placeholder, like the demo data: the
// real one is issued with the link/QR. Wrap it with RequireRole.
func CreateParticipant(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p newParticipant
		if !httpx.DecodeJSON(w, r, &p) {
			return
		}
		if msg := p.validate(); msg != "" {
			httpx.WriteJSONError(w, http.StatusBadRequest, msg)
			return
		}
		if p.SessionID != "" {
			status, ok := visibleSessionStatus(w, r, db, p.SessionID)
			if !ok {
				return
			}
			if status == "closed" {
				httpx.WriteJSONError(w, http.StatusBadRequest, "Cette session est terminée")
				return
			}
		}
		org, ok := participantOrg(w, r, db, &p)
		if !ok {
			return
		}
		if !checkGroup(w, db, p.GroupID, org) {
			return
		}

		_, tokenHash, err := auth.NewAccessToken()
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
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
			INSERT INTO participant (id, last_name, first_name, birth_date, sex, email, height_cm, weight_kg,
			                         access_token_hash, entry_source, organization_id, group_id)
			VALUES (?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?, 'manual', ?, NULLIF(?, ''))
		`, id, p.LastName, p.FirstName, p.BirthDate, p.Sex, p.Email, p.HeightCm, p.WeightKg, tokenHash, org, p.GroupID)
		if err == nil && p.SessionID != "" {
			_, err = tx.Exec(`INSERT INTO session_participant (session_id, participant_id) VALUES (?, ?)`, p.SessionID, id)
		}
		if err == nil {
			err = tx.Commit()
		}
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusCreated, map[string]string{"id": id})
	}
}

// visibleSessionStatus returns the status of a session the current user
// can see. Otherwise it writes the error (400 when not found) and returns
// false.
func visibleSessionStatus(w http.ResponseWriter, r *http.Request, db *sql.DB, sessionID string) (string, bool) {
	limited, orgID := auth.CurrentUser(r).Scope()
	var status string
	err := db.QueryRow(`
		SELECT status FROM test_session
		WHERE id = ? AND (? = FALSE OR organization_id = ?)
	`, sessionID, limited, orgID).Scan(&status)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteJSONError(w, http.StatusBadRequest, "Session introuvable")
		return "", false
	}
	if err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return "", false
	}
	return status, true
}

type participantDetail struct {
	ID             string  `json:"id"`
	OrganizationID string  `json:"organization_id"`
	FirstName      string  `json:"first_name"`
	LastName       string  `json:"last_name"`
	BirthDate      string  `json:"birth_date"`
	Sex            string  `json:"sex"`
	HeightCm       float64 `json:"height_cm"`
	WeightKg       float64 `json:"weight_kg"`
	Email          string  `json:"email"`
	GroupID        string  `json:"group_id"`
	Tested         bool    `json:"tested"`
	// inClosed: the participant has results in a finished session.
	inClosed bool
}

// errSessionClosed explains why a finished session cannot be changed.
const errSessionClosed = "Cette session est terminée : elle n'est plus modifiable"

// findParticipant loads a participant the current user can see. Otherwise
// it writes the error (404 when not found) and returns false.
func findParticipant(w http.ResponseWriter, r *http.Request, db *sql.DB, id string) (participantDetail, bool) {
	limited, orgID := auth.CurrentUser(r).Scope()
	var (
		p     participantDetail
		birth time.Time
	)
	err := db.QueryRow(`
		SELECT p.id, p.organization_id, p.first_name, p.last_name, p.birth_date, p.sex,
		       p.height_cm, p.weight_kg, COALESCE(p.email, ''), COALESCE(p.group_id, ''),
		       EXISTS (SELECT 1 FROM result res WHERE res.participant_id = p.id),
		       EXISTS (SELECT 1 FROM result res JOIN test_session s ON s.id = res.session_id
		               WHERE res.participant_id = p.id AND s.status = 'closed')
		FROM participant p
		WHERE p.id = ? AND (? = FALSE OR p.organization_id = ?)
	`, id, limited, orgID).Scan(&p.ID, &p.OrganizationID, &p.FirstName, &p.LastName, &birth, &p.Sex,
		&p.HeightCm, &p.WeightKg, &p.Email, &p.GroupID, &p.Tested, &p.inClosed)
	if errors.Is(err, sql.ErrNoRows) {
		httpx.WriteJSONError(w, http.StatusNotFound, "participant not found")
		return p, false
	}
	if err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return p, false
	}
	p.BirthDate = birth.Format(dateLayout)
	return p, true
}

// GetParticipant returns GET /api/participants/{id}: the editable fields of
// a participant, for the edit form. Wrap it with RequireRole.
func GetParticipant(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if p, ok := findParticipant(w, r, db, r.PathValue("id")); ok {
			httpx.WriteJSON(w, http.StatusOK, p)
		}
	}
}

// UpdateParticipant handles PUT /api/participants/{id} (same fields as
// CreateParticipant; the structure and the sessions do not change here, see
// members.go). Wrap it with RequireRole.
func UpdateParticipant(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var p newParticipant
		if !httpx.DecodeJSON(w, r, &p) {
			return
		}
		if msg := p.validate(); msg != "" {
			httpx.WriteJSONError(w, http.StatusBadRequest, msg)
			return
		}
		current, ok := findParticipant(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		if current.inClosed {
			httpx.WriteJSONError(w, http.StatusConflict, errSessionClosed)
			return
		}
		if !checkGroup(w, db, p.GroupID, current.OrganizationID) {
			return
		}
		_, err := db.Exec(`
			UPDATE participant
			SET last_name = ?, first_name = ?, birth_date = ?, sex = ?, email = NULLIF(?, ''),
			    height_cm = ?, weight_kg = ?, group_id = NULLIF(?, '')
			WHERE id = ?
		`, p.LastName, p.FirstName, p.BirthDate, p.Sex, p.Email, p.HeightCm, p.WeightKg, p.GroupID, current.ID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"id": current.ID})
	}
}

// DeleteParticipant handles DELETE /api/participants/{id}. Results, result
// sheets and consents go with the participant (ON DELETE CASCADE): this is
// also how their personal data is erased. Refused (409) when they have
// results in a finished session. Wrap it with RequireRole.
func DeleteParticipant(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := findParticipant(w, r, db, r.PathValue("id"))
		if !ok {
			return
		}
		if p.inClosed {
			httpx.WriteJSONError(w, http.StatusConflict, "Ce participant a des résultats dans une session terminée : il ne peut pas être supprimé")
			return
		}
		if _, err := db.Exec(`DELETE FROM participant WHERE id = ?`, p.ID); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
