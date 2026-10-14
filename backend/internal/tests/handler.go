// Package tests serves the physical test catalog and its scoring grids
// (read-only for now: editing is reserved to the league admin, later).
package tests

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/lchouville/testaform/backend/internal/httpx"
)

type testRow struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Quality   string `json:"quality"`
	Unit      string `json:"unit"`
	Direction string `json:"direction"`
	Rules     int    `json:"rules"`
}

type gridRow struct {
	Sex        string  `json:"sex"`
	AgeBand    string  `json:"age_band"`
	Level      string  `json:"level"`
	LevelOrder int     `json:"level_order"`
	LevelBadge string  `json:"level_badge"`
	Comparator string  `json:"comparator"`
	Threshold  float64 `json:"threshold"`
}

type testDetail struct {
	testRow
	Description  string    `json:"description"`
	Instructions string    `json:"instructions"`
	Equipment    string    `json:"equipment"`
	VideoURL     string    `json:"video_url"`
	Grids        []gridRow `json:"grids"`
}

// List returns GET /api/tests: the catalog with the number of scoring
// rules per test. Wrap it with RequireRole.
func List(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		rows, err := db.Query(`
			SELECT t.id, t.name, q.name, t.unit, t.direction,
			       (SELECT COUNT(*) FROM scoring_grid g WHERE g.test_id = t.id)
			FROM physical_test t
			JOIN physical_quality q ON q.id = t.physical_quality_id
			ORDER BY q.display_order, t.name
		`)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()

		res := []testRow{}
		for rows.Next() {
			var t testRow
			if err := rows.Scan(&t.ID, &t.Name, &t.Quality, &t.Unit, &t.Direction, &t.Rules); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			res = append(res, t)
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, res)
	}
}

// Detail returns GET /api/tests/{id}: the test sheet and its scoring
// grids, sorted by age band, sex then level.
func Detail(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			httpx.WriteJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		res := testDetail{Grids: []gridRow{}}
		err := db.QueryRow(`
			SELECT t.id, t.name, q.name, t.unit, t.direction,
			       (SELECT COUNT(*) FROM scoring_grid g WHERE g.test_id = t.id),
			       COALESCE(t.description, ''), COALESCE(t.instructions, ''),
			       COALESCE(t.equipment, ''), COALESCE(t.video_url, '')
			FROM physical_test t
			JOIN physical_quality q ON q.id = t.physical_quality_id
			WHERE t.id = ?
		`, r.PathValue("id")).Scan(&res.ID, &res.Name, &res.Quality, &res.Unit, &res.Direction, &res.Rules,
			&res.Description, &res.Instructions, &res.Equipment, &res.VideoURL)
		if errors.Is(err, sql.ErrNoRows) {
			httpx.WriteJSONError(w, http.StatusNotFound, "test not found")
			return
		}
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		rows, err := db.Query(`
			SELECT g.sex, g.age_band_code, l.label, l.level_order, COALESCE(l.badge, ''), g.comparator, g.threshold
			FROM scoring_grid g
			JOIN level l ON l.id = g.level_id
			JOIN age_band a ON a.code = g.age_band_code
			WHERE g.test_id = ?
			ORDER BY a.age_min, g.sex DESC, l.level_order
		`, res.ID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()

		for rows.Next() {
			var g gridRow
			if err := rows.Scan(&g.Sex, &g.AgeBand, &g.Level, &g.LevelOrder, &g.LevelBadge, &g.Comparator, &g.Threshold); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			res.Grids = append(res.Grids, g)
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, res)
	}
}
