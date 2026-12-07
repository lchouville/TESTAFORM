// Package settings serves the site settings the league admin edits on the
// settings page (table app_setting, one row per key).
package settings

import (
	"database/sql"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/lchouville/testaform/backend/internal/auth"
	"github.com/lchouville/testaform/backend/internal/httpx"
)

// kind tells how a setting value is checked.
type kind int

const (
	text kind = iota
	url
	email
	phone
	monthDay // "MM-DD"
	months   // whole number of months
)

type field struct {
	key      string
	kind     kind
	required bool
	max      int // in characters, for text
}

// fields are the only keys stored in app_setting. Missing rows read as "".
var fields = []field{
	{key: "site_url", kind: url, required: true},
	{key: "contact_email", kind: email},
	{key: "contact_phone", kind: phone},
	{key: "contact_address", kind: text, max: 300},
	{key: "footer_mention", kind: text, max: 300},
	{key: "legal_notice", kind: text, max: 5000},
	{key: "club_finder_url", kind: url},
	{key: "season_start", kind: monthDay, required: true},
	{key: "data_retention_months", kind: months},
}

// check returns a French message when v is not a valid value for f.
func (f field) check(v string) string {
	if v == "" {
		if f.required {
			return "Ce champ est obligatoire"
		}
		return ""
	}
	switch f.kind {
	case url:
		if len(v) > 500 || !(strings.HasPrefix(v, "https://") || strings.HasPrefix(v, "http://")) || strings.ContainsAny(v, " \n") {
			return "Adresse invalide (http:// ou https://)"
		}
	case email:
		if a, err := mail.ParseAddress(v); err != nil || a.Address != v || len(v) > 150 {
			return "Adresse e-mail invalide"
		}
	case phone:
		if len(v) > 30 || strings.Trim(v, "+0123456789 .-()") != "" {
			return "Numéro de téléphone invalide"
		}
	case monthDay:
		if _, err := time.Parse("01-02", v); err != nil {
			return "Date invalide (MM-JJ, ex. 09-01)"
		}
	case months:
		if n, err := strconv.Atoi(v); err != nil || n < 1 || n > 240 {
			return "Nombre de mois invalide (1 à 240)"
		}
	default:
		if utf8.RuneCountInString(v) > f.max {
			return "Texte trop long (" + strconv.Itoa(f.max) + " caractères maximum)"
		}
	}
	return ""
}

type response struct {
	Values    map[string]string `json:"values"`
	UpdatedAt string            `json:"updated_at"` // "" when never edited
	UpdatedBy string            `json:"updated_by"`
}

// Get returns GET /api/settings: every setting, plus the date and author
// of the last change made in the app (seed values have no author). Nothing secret here: every signed-in role may read
// it (footer mention, contact…). Wrap it with RequireRole.
func Get(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		res := response{Values: map[string]string{}}
		for _, f := range fields {
			res.Values[f.key] = ""
		}

		rows, err := db.Query(`SELECT setting_key, COALESCE(value, '') FROM app_setting`)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()
		for rows.Next() {
			var k, v string
			if err := rows.Scan(&k, &v); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			if _, known := res.Values[k]; known {
				res.Values[k] = v
			}
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		var (
			at time.Time
			by string
		)
		err = db.QueryRow(`
			SELECT s.updated_at, COALESCE(CONCAT(u.first_name, ' ', u.last_name), '')
			FROM app_setting s
			LEFT JOIN app_user u ON u.id = s.updated_by_id
			WHERE s.updated_by_id IS NOT NULL
			ORDER BY s.updated_at DESC
			LIMIT 1
		`).Scan(&at, &by)
		switch {
		case err == sql.ErrNoRows:
		case err != nil:
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		default:
			res.UpdatedAt, res.UpdatedBy = at.Format(time.RFC3339), by
		}

		httpx.WriteJSON(w, http.StatusOK, res)
	}
}

type fieldError struct {
	Error string `json:"error"`
	// Fields maps a setting key to its French error message.
	Fields map[string]string `json:"fields"`
}

// Update handles PUT /api/settings with every key at once ({key: value}).
// Unknown keys are refused; invalid values come back per field. Only
// changed rows get the new author and date. League admin only.
func Update(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in map[string]string
		if !httpx.DecodeJSON(w, r, &in) {
			return
		}

		known := map[string]bool{}
		errs := map[string]string{}
		for _, f := range fields {
			known[f.key] = true
			v := strings.TrimSpace(in[f.key])
			in[f.key] = v
			if msg := f.check(v); msg != "" {
				errs[f.key] = msg
			}
		}
		for k := range in {
			if !known[k] {
				httpx.WriteJSONError(w, http.StatusBadRequest, "Paramètre inconnu : "+k)
				return
			}
		}
		if len(errs) > 0 {
			httpx.WriteJSON(w, http.StatusBadRequest, fieldError{Error: "Certains paramètres sont invalides", Fields: errs})
			return
		}

		tx, err := db.Begin()
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer tx.Rollback()
		userID := auth.CurrentUser(r).ID
		for _, f := range fields {
			// updated_by_id is assigned before value, so it still compares
			// with the old value (MySQL applies assignments left to right).
			_, err = tx.Exec(`
				INSERT INTO app_setting (setting_key, value, updated_by_id)
				VALUES (?, NULLIF(?, ''), ?) AS new
				ON DUPLICATE KEY UPDATE
					updated_by_id = IF(app_setting.value <=> new.value, app_setting.updated_by_id, new.updated_by_id),
					value = new.value
			`, f.key, in[f.key], userID)
			if err != nil {
				break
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
