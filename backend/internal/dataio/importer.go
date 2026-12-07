package dataio

import (
	"database/sql"
	"net/http"

	"github.com/lchouville/testaform/backend/internal/httpx"
)

const maxImportRows = 2000

// Row is one line of an import file: column key -> text. The browser only
// reads the file; the server validates and normalises every value.
type Row map[string]string

// Line reports what happened to one row (Status: new, updated, duplicate, error).
type Line struct {
	Index   int    `json:"index"`
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

// Report is the answer of an import (or of its dry run).
type Report struct {
	DryRun  bool   `json:"dry_run"`
	Created int    `json:"created"`
	Updated int    `json:"updated"`
	Skipped int    `json:"skipped"`
	Errors  int    `json:"errors"`
	Lines   []Line `json:"lines"`
}

type request struct {
	Rows        []Row  `json:"rows"`
	DryRun      bool   `json:"dry_run"`
	OnDuplicate string `json:"on_duplicate"` // "skip" (default) or "update"
}

// RowHandler stores one row in tx. A row refused for a data reason is
// reported in the returned Line; err is only for database failures.
type RowHandler func(tx *sql.Tx, row Row, update bool) (Line, error)

// RunImport decodes the request and applies handle to each row in a single
// transaction. With dry_run the transaction is rolled back, so the preview
// is exactly what the real import would do.
func RunImport(w http.ResponseWriter, r *http.Request, db *sql.DB, handle RowHandler) {
	var req request
	if !httpx.DecodeJSON(w, r, &req) {
		return
	}
	switch {
	case len(req.Rows) == 0:
		httpx.WriteJSONError(w, http.StatusBadRequest, "Le fichier ne contient aucune ligne")
		return
	case len(req.Rows) > maxImportRows:
		httpx.WriteJSONError(w, http.StatusBadRequest, "Trop de lignes (2000 maximum par import)")
		return
	case req.OnDuplicate != "" && req.OnDuplicate != "skip" && req.OnDuplicate != "update":
		httpx.WriteJSONError(w, http.StatusBadRequest, "Choix de doublon invalide")
		return
	}
	tx, err := db.Begin()
	if err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer tx.Rollback()

	report := Report{DryRun: req.DryRun, Lines: make([]Line, 0, len(req.Rows))}
	for i, row := range req.Rows {
		line, err := handle(tx, row, req.OnDuplicate == "update")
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
