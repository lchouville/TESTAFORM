package sessions

import (
	"database/sql"
	"net/http"
	"strings"
	"time"

	"github.com/lchouville/testaform/backend/internal/auth"
	"github.com/lchouville/testaform/backend/internal/dataio"
	"github.com/lchouville/testaform/backend/internal/httpx"
)

// Exports of the participant and session lists, and the session import. The
// column labels are the ones the import files use, so an export can be
// imported again as it is.

var categoryLabels = map[string]string{"event": "Événementiel", "group": "Groupe", "education": "Éducation"}
var statusLabels = map[string]string{"draft": "Planifiée", "in_progress": "En cours", "closed": "Terminée"}

// ExportParticipants returns GET /api/participants/export.{csv,xlsx}: one row
// per person of the visible structures, without access token. Staff only:
// wrap it with RequireRole (admin, delegate).
func ExportParticipants(db *sql.DB, ext string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limited, orgID := auth.CurrentUser(r).Scope()
		rows, err := db.Query(`
			SELECT p.last_name, p.first_name, p.birth_date, p.sex, p.height_cm, p.weight_kg, COALESCE(p.email, ''),
			       COALESCE(p.organization_label, o.name), COALESCE(g.name, ''), p.is_licensed, COALESCE(p.sport, '')
			FROM participant p
			JOIN organization o ON o.id = p.organization_id
			LEFT JOIN participant_group g ON g.id = p.group_id
			WHERE (? = FALSE OR p.organization_id = ?)
			ORDER BY o.name, p.last_name, p.first_name
		`, limited, orgID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()
		out := [][]any{{"Nom", "Prénom", "Date de naissance", "Sexe", "Taille (cm)", "Poids (kg)", "Email", "Structure", "Groupe", "Licencié", "Sport"}}
		for rows.Next() {
			var (
				last, first, sex, email, structure, group, sport string
				birth                                            time.Time
				height, weight                                   float64
				licensed                                         sql.NullBool
			)
			if err := rows.Scan(&last, &first, &birth, &sex, &height, &weight, &email, &structure, &group, &licensed, &sport); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			lic := ""
			if licensed.Valid {
				lic = map[bool]string{true: "oui", false: "non"}[licensed.Bool]
			}
			out = append(out, []any{last, first, birth.Format(dateLayout), sex, height, weight, email, structure, group, lic, sport})
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		dataio.ServeTable(w, ext, "participants", out)
	}
}

// ExportSessions returns GET /api/sessions/export.{csv,xlsx}: the visible
// sessions with their structure and the tests they offer.
func ExportSessions(db *sql.DB, ext string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limited, orgID := auth.CurrentUser(r).Scope()
		rows, err := db.Query(`
			SELECT s.name, s.session_date, COALESCE(s.location, ''), s.category, s.status, COALESCE(s.staff, ''), o.name,
			       COALESCE((SELECT GROUP_CONCAT(t.name ORDER BY t.name SEPARATOR '; ')
			                 FROM session_entry_test e JOIN physical_test t ON t.id = e.test_id WHERE e.session_id = s.id), ''),
			       (SELECT COUNT(*) FROM session_participant sp WHERE sp.session_id = s.id)
			FROM test_session s JOIN organization o ON o.id = s.organization_id
			WHERE (? = FALSE OR s.organization_id = ?)
			ORDER BY s.session_date DESC, s.name
		`, limited, orgID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()
		out := [][]any{{"Nom", "Date", "Lieu", "Catégorie", "Statut", "Encadrants", "Structure", "Tests", "Participants"}}
		for rows.Next() {
			var (
				name, location, category, status, staff, org, tests string
				date                                                time.Time
				count                                               int
			)
			if err := rows.Scan(&name, &date, &location, &category, &status, &staff, &org, &tests, &count); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			out = append(out, []any{name, date.Format(dateLayout), location, categoryLabels[category], statusLabels[status], staff, org, tests, float64(count)})
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		dataio.ServeTable(w, ext, "sessions", out)
	}
}

// fold lowercases and strips accents so "Événementiel" and "evenementiel" match.
func fold(s string) string {
	return strings.ToLower(strings.NewReplacer("é", "e", "è", "e", "ê", "e", "É", "e", "à", "a", "ï", "i", "î", "i", "ô", "o", "ç", "c", "û", "u", "ù", "u").Replace(strings.TrimSpace(s)))
}

// codeFor finds the stored code of a label or of the code itself.
func codeFor(labels map[string]string, s string) string {
	for code, label := range labels {
		if fold(s) == fold(label) || fold(s) == code {
			return code
		}
	}
	return ""
}

// ImportSessions handles POST /api/sessions/import. A session is identified
// by its structure, name and date; an existing one is left alone or updated
// (a finished one never is). A delegate imports into their own structure, the
// "Structure" column is ignored for them. Tests are listed by name, separated
// by ";" or "|". Wrap it with RequireRole.
func ImportSessions(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		limited, ownOrg := auth.CurrentUser(r).Scope()
		dataio.RunImport(w, r, db, func(tx *sql.Tx, row dataio.Row, update bool) (dataio.Line, error) {
			fail := func(msg string) (dataio.Line, error) { return dataio.Line{Status: "error", Message: msg}, nil }

			s := newSession{
				Name: row["name"], Date: normalizeDate(row["date"]), Location: row["location"], Staff: row["staff"],
				Category: codeFor(categoryLabels, row["category"]), Status: codeFor(statusLabels, row["status"]),
			}
			if strings.TrimSpace(row["status"]) == "" {
				s.Status = "draft"
			}
			if strings.TrimSpace(row["date"]) != "" && s.Date == "" {
				return fail("Date illisible (JJ/MM/AAAA attendu)")
			}
			if strings.TrimSpace(row["category"]) != "" && s.Category == "" {
				return fail("Catégorie invalide (Événementiel, Groupe ou Éducation)")
			}
			if strings.TrimSpace(row["status"]) != "" && s.Status == "" {
				return fail("Statut invalide (Planifiée, En cours ou Terminée)")
			}
			if msg := s.validate(); msg != "" {
				return fail(msg)
			}

			org := ownOrg
			if !limited {
				name := strings.TrimSpace(row["structure"])
				if name == "" {
					return fail("La structure est obligatoire")
				}
				err := tx.QueryRow(`SELECT id FROM organization WHERE name = ? LIMIT 1`, name).Scan(&org)
				if err == sql.ErrNoRows {
					return fail("Structure inconnue : " + name)
				}
				if err != nil {
					return dataio.Line{}, err
				}
			}

			var testIDs []string
			for _, n := range strings.FieldsFunc(row["tests"], func(r rune) bool { return r == ';' || r == '|' || r == '\n' }) {
				n = strings.TrimSpace(n)
				if n == "" {
					continue
				}
				var id string
				err := tx.QueryRow(`SELECT id FROM physical_test WHERE name = ? LIMIT 1`, n).Scan(&id)
				if err == sql.ErrNoRows {
					return fail("Test inconnu : " + n)
				}
				if err != nil {
					return dataio.Line{}, err
				}
				testIDs = append(testIDs, id)
			}

			var id, status string
			err := tx.QueryRow(`SELECT id, status FROM test_session WHERE organization_id = ? AND name = ? AND session_date = ? LIMIT 1`, org, s.Name, s.Date).Scan(&id, &status)
			if err != nil && err != sql.ErrNoRows {
				return dataio.Line{}, err
			}
			if id != "" {
				if !update {
					return dataio.Line{Status: "duplicate", Message: "Session déjà existante"}, nil
				}
				if status == "closed" {
					return fail("Session terminée : elle n'est plus modifiable")
				}
				if _, err := tx.Exec(`
					UPDATE test_session SET location = NULLIF(?, ''), category = ?, staff = NULLIF(?, ''), status = ? WHERE id = ?
				`, s.Location, s.Category, s.Staff, s.Status, id); err != nil {
					return dataio.Line{}, err
				}
				if testIDs != nil {
					if msg, err := setSessionTests(tx, id, testIDs); err != nil {
						return dataio.Line{}, err
					} else if msg != "" {
						return fail(msg)
					}
				}
				return dataio.Line{Status: "updated"}, nil
			}

			if err := tx.QueryRow(`SELECT UUID()`).Scan(&id); err != nil {
				return dataio.Line{}, err
			}
			if _, err := tx.Exec(`
				INSERT INTO test_session (id, name, session_date, location, category, staff, status, organization_id)
				VALUES (?, ?, ?, NULLIF(?, ''), ?, NULLIF(?, ''), ?, ?)
			`, id, s.Name, s.Date, s.Location, s.Category, s.Staff, s.Status, org); err != nil {
				return dataio.Line{}, err
			}
			if testIDs != nil {
				if msg, err := setSessionTests(tx, id, testIDs); err != nil {
					return dataio.Line{}, err
				} else if msg != "" {
					return fail(msg)
				}
			}
			return dataio.Line{Status: "new"}, nil
		})
	}
}
