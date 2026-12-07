package sessions

import (
	"bytes"
	"database/sql"
	"errors"
	"net/http"

	"github.com/lchouville/testaform/backend/internal/dataio"
	"github.com/lchouville/testaform/backend/internal/httpx"
)

// shortcut: the CSV separator is fixed to ";" (French spreadsheet software),
// add a query parameter if a "," variant is asked.

var exportHeader = []any{"Nom", "Prénom", "Sexe", "Âge", "Groupe", "Qualité", "Test", "Unité", "Performance", "Niveau"}

// sessionExportRows lists, for each participant of the session and each test
// offered, the result entered so far (empty when none). It holds no e-mail,
// birth date nor token.
func sessionExportRows(db *sql.DB, sessionID string) ([][]any, error) {
	rows, err := db.Query(`
		SELECT p.last_name, p.first_name, p.sex, TIMESTAMPDIFF(YEAR, p.birth_date, s.session_date),
		       COALESCE(g.name, ''), q.name, t.name, t.unit, r.performance, COALESCE(l.label, '')
		FROM session_participant sp
		JOIN test_session s ON s.id = sp.session_id
		JOIN participant p ON p.id = sp.participant_id
		JOIN session_entry_test e ON e.session_id = sp.session_id
		JOIN physical_test t ON t.id = e.test_id
		JOIN physical_quality q ON q.id = t.physical_quality_id
		LEFT JOIN participant_group g ON g.id = p.group_id
		LEFT JOIN result r ON r.participant_id = p.id AND r.test_id = t.id AND r.session_id = sp.session_id
		LEFT JOIN level l ON l.id = r.level_id
		WHERE sp.session_id = ?
		ORDER BY p.last_name, p.first_name, q.display_order, t.name
	`, sessionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := [][]any{exportHeader}
	for rows.Next() {
		var (
			last, first, sex, group, quality, test, unit, level string
			age                                                 int
			perf                                                sql.NullFloat64
		)
		if err := rows.Scan(&last, &first, &sex, &age, &group, &quality, &test, &unit, &perf, &level); err != nil {
			return nil, err
		}
		var performance any
		if perf.Valid {
			performance = perf.Float64
		}
		out = append(out, []any{last, first, sex, float64(age), group, quality, test, unit, performance, level})
	}
	return out, rows.Err()
}

func serveExport(w http.ResponseWriter, r *http.Request, db *sql.DB, ext string) {
	s, ok := findSession(w, r, db, r.PathValue("id"))
	if !ok {
		return
	}
	data, err := sessionExportRows(db, s.ID)
	if err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return
	}
	dataio.ServeTable(w, ext, s.Name+"-"+s.Date, data)
}

// ExportSessionCSV returns GET /api/sessions/{id}/export.csv. Wrap it with
// RequireRole (any role that can see the session).
func ExportSessionCSV(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { serveExport(w, r, db, "csv") }
}

// ExportSessionXLSX returns GET /api/sessions/{id}/export.xlsx.
func ExportSessionXLSX(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { serveExport(w, r, db, "xlsx") }
}

func writePDF(w http.ResponseWriter, db *sql.DB, participantID string) {
	sheet, err := BuildSheet(db, participantID)
	var buf bytes.Buffer
	if err == nil {
		err = writeSheetPDF(&buf, sheet)
	}
	if err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return
	}
	name := dataio.Filename("fiche-"+sheet.Participant.FirstName+"-"+sheet.Participant.LastName, "pdf")
	dataio.Download(w, "application/pdf", name, buf.Bytes())
}

// GetParticipantSheetPDF returns GET /api/participants/{id}/sheet.pdf for the
// staff of the participant's structure. Wrap it with RequireRole.
func GetParticipantSheetPDF(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if p, ok := findParticipant(w, r, db, r.PathValue("id")); ok {
			writePDF(w, db, p.ID)
		}
	}
}

// PublicSheetPDF returns GET /api/p/{token}/sheet.pdf: the secret link is the
// credential. Unknown token: generic 404.
func PublicSheetPDF(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := ParticipantIDByToken(db, r.PathValue("token"))
		if errors.Is(err, sql.ErrNoRows) {
			httpx.WriteJSONError(w, http.StatusNotFound, "not found")
			return
		}
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		writePDF(w, db, id)
	}
}
