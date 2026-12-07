package sessions

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lchouville/testaform/backend/internal/auth"
	"github.com/lchouville/testaform/backend/internal/httpx"
)

const maxImportRows = 2000

// importRow is one line of the file. Every value is text: the file may
// hold "1,75", "12/03/2012" or "Féminin" and the server normalizes them.
type importRow struct {
	LastName  string `json:"last_name"`
	FirstName string `json:"first_name"`
	BirthDate string `json:"birth_date"`
	Sex       string `json:"sex"`
	HeightCm  string `json:"height_cm"`
	WeightKg  string `json:"weight_kg"`
	Email     string `json:"email"`
	Group     string `json:"group"`     // class or team, created when missing
	Structure string `json:"structure"` // free label of the participant's club/school
	Licensed  string `json:"licensed"`
	Sport     string `json:"sport"`
}

type importRequest struct {
	Rows        []importRow `json:"rows"`
	DryRun      bool        `json:"dry_run"`
	OnDuplicate string      `json:"on_duplicate"` // "skip" (default) or "update"
	// OrganizationID: the structure, for an import without a session (admin only).
	OrganizationID string `json:"organization_id"`
}

type importLine struct {
	Index   int    `json:"index"`
	Status  string `json:"status"` // new, updated, duplicate, error
	Message string `json:"message,omitempty"`
}

type importReport struct {
	DryRun  bool         `json:"dry_run"`
	Created int          `json:"created"`
	Updated int          `json:"updated"`
	Skipped int          `json:"skipped"`
	Errors  int          `json:"errors"`
	Lines   []importLine `json:"lines"`
}

// normalizeSex maps the usual spellings to the stored "F" / "M".
func normalizeSex(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "f", "féminin", "feminin", "femme", "fille", "female":
		return "F"
	case "m", "masculin", "homme", "garçon", "garcon", "male":
		return "M"
	}
	return ""
}

// normalizeDate accepts YYYY-MM-DD and DD/MM/YYYY (or with dashes/dots).
func normalizeDate(s string) string {
	s = strings.TrimSpace(s)
	if t, err := time.Parse(dateLayout, s); err == nil {
		return t.Format(dateLayout)
	}
	for _, layout := range []string{"02/01/2006", "02-01-2006", "02.01.2006", "2/1/2006"} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Format(dateLayout)
		}
	}
	return ""
}

// parseNumber reads "1,75" or "62.5"; ok is false when it is not a number.
// A height written in meters ("1,75") is converted to centimeters.
func parseNumber(s string) (float64, bool) {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", ".")
	f, err := strconv.ParseFloat(s, 64)
	return f, err == nil
}

// parseLicensed returns the stored value for "oui/non"; ok is false for
// anything else (an empty cell is "unknown", not an error).
func parseLicensed(s string) (value sql.NullBool, ok bool) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "":
		return value, true
	case "oui", "o", "yes", "y", "true", "1", "x":
		return sql.NullBool{Bool: true, Valid: true}, true
	case "non", "n", "no", "false", "0":
		return sql.NullBool{Bool: false, Valid: true}, true
	}
	return value, false
}

// toParticipant converts a row to a validated newParticipant (without the
// group), or returns a French message.
func (r *importRow) toParticipant(sessionID string) (newParticipant, sql.NullBool, string) {
	p := newParticipant{
		SessionID: sessionID,
		LastName:  r.LastName,
		FirstName: r.FirstName,
		BirthDate: normalizeDate(r.BirthDate),
		Sex:       normalizeSex(r.Sex),
		Email:     r.Email,
	}
	if h, ok := parseNumber(r.HeightCm); ok {
		if h > 0 && h < 3 {
			h *= 100
		}
		p.HeightCm = h
	}
	if w, ok := parseNumber(r.WeightKg); ok {
		p.WeightKg = w
	}
	licensed, ok := parseLicensed(r.Licensed)
	switch {
	case strings.TrimSpace(r.BirthDate) != "" && p.BirthDate == "":
		return p, licensed, "Date de naissance illisible (JJ/MM/AAAA attendu)"
	case strings.TrimSpace(r.Sex) != "" && p.Sex == "":
		return p, licensed, "Sexe invalide (F ou M attendu)"
	case !ok:
		return p, licensed, "Licencié : oui ou non attendu"
	}
	if msg := p.validate(); msg != "" {
		return p, licensed, msg
	}
	r.Group, r.Structure, r.Sport = strings.TrimSpace(r.Group), strings.TrimSpace(r.Structure), strings.TrimSpace(r.Sport)
	switch {
	case utf8.RuneCountInString(r.Group) > 100:
		return p, licensed, "Groupe trop long (100 caractères maximum)"
	case utf8.RuneCountInString(r.Structure) > 150:
		return p, licensed, "Structure trop longue (150 caractères maximum)"
	case utf8.RuneCountInString(r.Sport) > 100:
		return p, licensed, "Sport trop long (100 caractères maximum)"
	}
	return p, licensed, ""
}

// validImport writes a 400 and returns false for an unusable request.
func validImport(w http.ResponseWriter, req importRequest) bool {
	switch {
	case len(req.Rows) == 0:
		httpx.WriteJSONError(w, http.StatusBadRequest, "Le fichier ne contient aucune ligne")
	case len(req.Rows) > maxImportRows:
		httpx.WriteJSONError(w, http.StatusBadRequest, "Trop de lignes (2000 maximum par import)")
	case req.OnDuplicate != "" && req.OnDuplicate != "skip" && req.OnDuplicate != "update":
		httpx.WriteJSONError(w, http.StatusBadRequest, "Choix de doublon invalide")
	default:
		return true
	}
	return false
}

// ImportParticipants handles POST /api/sessions/{id}/participants/import.
// The file is parsed by the browser; each row is validated, matched to an
// existing person of the session's structure (same name and birth date, which
// also catches duplicates inside the file), its group is found or created, and
// the person joins the session. With dry_run the work is done in a transaction
// that is rolled back, so the preview is exactly what the real import would
// do. Wrap it with RequireRole.
func ImportParticipants(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req importRequest
		if !httpx.DecodeJSON(w, r, &req) || !validImport(w, req) {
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
		runParticipantImport(w, db, req, s.ID, s.OrganizationID)
	}
}

// ImportStructureParticipants handles POST /api/participants/import: the same
// import without a session, into a structure (a delegate's own, else the one in
// organization_id). Wrap it with RequireRole.
func ImportStructureParticipants(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req importRequest
		if !httpx.DecodeJSON(w, r, &req) || !validImport(w, req) {
			return
		}
		org := req.OrganizationID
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
		runParticipantImport(w, db, req, "", org)
	}
}

func runParticipantImport(w http.ResponseWriter, db *sql.DB, req importRequest, sessionID, orgID string) {
	tx, err := db.Begin()
	if err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer tx.Rollback()

	report := importReport{DryRun: req.DryRun, Lines: make([]importLine, 0, len(req.Rows))}
	groups := map[string]string{} // lowercase name -> id
	for i := range req.Rows {
		line, err := importOne(tx, sessionID, orgID, &req.Rows[i], req.OnDuplicate == "update", groups)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		line.Index = i
		switch line.Status {
		case "new":
			report.Created++
		case "updated":
			report.Updated++
		case "duplicate":
			report.Skipped++
		default:
			report.Errors++
		}
		report.Lines = append(report.Lines, line)
	}

	if !req.DryRun {
		if err := tx.Commit(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
	}
	httpx.WriteJSON(w, http.StatusOK, report)
}

// importOne validates and stores one row. A person already in the structure
// (same name and birth date) is reused and only added to the session; a row
// refused for a data reason is reported in the returned line; err is only for
// database failures.
func importOne(tx *sql.Tx, sessionID, orgID string, row *importRow, update bool, groups map[string]string) (importLine, error) {
	p, licensed, msg := row.toParticipant(sessionID)
	if msg != "" {
		return importLine{Status: "error", Message: msg}, nil
	}

	groupID, err := importGroup(tx, orgID, row.Group, groups)
	if err != nil {
		return importLine{}, err
	}

	var existing string
	err = tx.QueryRow(`
		SELECT id FROM participant
		WHERE organization_id = ? AND last_name = ? AND first_name = ? AND birth_date = ?
		LIMIT 1
	`, orgID, p.LastName, p.FirstName, p.BirthDate).Scan(&existing)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return importLine{}, err
	}

	if existing != "" {
		inSession := false
		if sessionID != "" {
			if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM session_participant WHERE session_id = ? AND participant_id = ?)`, sessionID, existing).Scan(&inSession); err != nil {
				return importLine{}, err
			}
		}
		if !update && (sessionID == "" || inSession) {
			msg := "Déjà dans la session"
			if sessionID == "" {
				msg = "Déjà dans la structure"
			}
			return importLine{Status: "duplicate", Message: msg}, nil
		}
		if sessionID != "" {
			if _, err := tx.Exec(`INSERT IGNORE INTO session_participant (session_id, participant_id) VALUES (?, ?)`, sessionID, existing); err != nil {
				return importLine{}, err
			}
		}
		if !update {
			return importLine{Status: "updated", Message: "Personne existante ajoutée à la session"}, nil
		}
		_, err := tx.Exec(`
			UPDATE participant
			SET sex = ?, height_cm = ?, weight_kg = ?, email = NULLIF(?, ''), organization_label = NULLIF(?, ''),
			    is_licensed = ?, sport = NULLIF(?, ''), group_id = COALESCE(NULLIF(?, ''), group_id), class_label = NULLIF(?, '')
			WHERE id = ?
		`, p.Sex, p.HeightCm, p.WeightKg, p.Email, row.Structure, licensed, row.Sport, groupID, row.Group, existing)
		return importLine{Status: "updated", Message: "Fiche mise à jour"}, err
	}

	_, hash, err := auth.NewAccessToken()
	if err != nil {
		return importLine{}, err
	}
	var id string
	if err := tx.QueryRow(`SELECT UUID()`).Scan(&id); err != nil {
		return importLine{}, err
	}
	_, err = tx.Exec(`
		INSERT INTO participant (id, last_name, first_name, birth_date, sex, email, height_cm, weight_kg,
		                         organization_label, class_label, is_licensed, sport,
		                         access_token_hash, entry_source, organization_id, group_id)
		VALUES (?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?, NULLIF(?, ''), NULLIF(?, ''), ?, NULLIF(?, ''),
		        ?, 'excel_import', ?, NULLIF(?, ''))
	`, id, p.LastName, p.FirstName, p.BirthDate, p.Sex, p.Email, p.HeightCm, p.WeightKg,
		row.Structure, row.Group, licensed, row.Sport, hash, orgID, groupID)
	if err == nil && sessionID != "" {
		_, err = tx.Exec(`INSERT INTO session_participant (session_id, participant_id) VALUES (?, ?)`, sessionID, id)
	}
	return importLine{Status: "new"}, err
}

// importGroup returns the id of the structure's group called name, creating
// it when missing ("" for an empty name). cache avoids one query per row.
func importGroup(tx *sql.Tx, orgID, name string, cache map[string]string) (string, error) {
	if name == "" {
		return "", nil
	}
	key := strings.ToLower(name)
	if id, ok := cache[key]; ok {
		return id, nil
	}
	var id string
	err := tx.QueryRow(`SELECT id FROM participant_group WHERE organization_id = ? AND name = ?`, orgID, name).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		if err = tx.QueryRow(`SELECT UUID()`).Scan(&id); err == nil {
			_, err = tx.Exec(`INSERT INTO participant_group (id, name, organization_id) VALUES (?, ?, ?)`, id, name, orgID)
		}
	}
	if err != nil {
		return "", err
	}
	cache[key] = id
	return id, nil
}
