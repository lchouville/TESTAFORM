// Package tests serves the physical test catalog and its scoring grids.
// Only the league admin edits tests and their scoring rules (grids.go).
package tests

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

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
	ID              string  `json:"id"`
	Sex             string  `json:"sex"`
	AgeBand         string  `json:"age_band"`
	LevelID         string  `json:"level_id"`
	Level           string  `json:"level"`
	LevelOrder      int     `json:"level_order"`
	LevelBadge      string  `json:"level_badge"`
	Comparator      string  `json:"comparator"`
	Threshold       float64 `json:"threshold"`
	Recommendations string  `json:"recommendations"`
}

type testDetail struct {
	testRow
	QualityID    string    `json:"quality_id"`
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
			       q.id, COALESCE(t.description, ''), COALESCE(t.instructions, ''),
			       COALESCE(t.equipment, ''), COALESCE(t.video_url, '')
			FROM physical_test t
			JOIN physical_quality q ON q.id = t.physical_quality_id
			WHERE t.id = ?
		`, r.PathValue("id")).Scan(&res.ID, &res.Name, &res.Quality, &res.Unit, &res.Direction, &res.Rules,
			&res.QualityID, &res.Description, &res.Instructions, &res.Equipment, &res.VideoURL)
		if errors.Is(err, sql.ErrNoRows) {
			httpx.WriteJSONError(w, http.StatusNotFound, "test not found")
			return
		}
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		rows, err := db.Query(`
			SELECT g.id, g.sex, g.age_band_code, l.id, l.label, l.level_order, COALESCE(l.badge, ''),
			       g.comparator, g.threshold, COALESCE(g.recommendations, '')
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
			if err := rows.Scan(&g.ID, &g.Sex, &g.AgeBand, &g.LevelID, &g.Level, &g.LevelOrder, &g.LevelBadge,
				&g.Comparator, &g.Threshold, &g.Recommendations); err != nil {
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

type qualityRow struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Qualities returns GET /api/qualities: active physical qualities, in
// display order (choices of the new test form). Wrap it with RequireRole.
func Qualities(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(`SELECT id, name FROM physical_quality WHERE is_active ORDER BY display_order, name`)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()

		res := []qualityRow{}
		for rows.Next() {
			var q qualityRow
			if err := rows.Scan(&q.ID, &q.Name); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			res = append(res, q)
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, res)
	}
}

// units are the measurement units the frontend knows how to label.
var units = map[string]bool{"nbre": true, "sec": true, "cm": true, "m": true, "kg": true}

type newTest struct {
	Name         string `json:"name"`
	QualityID    string `json:"quality_id"`
	Unit         string `json:"unit"`
	Direction    string `json:"direction"`
	Description  string `json:"description"`
	Instructions string `json:"instructions"`
	Equipment    string `json:"equipment"`
	VideoURL     string `json:"video_url"`
}

// validate trims the fields and returns a French message for the first
// invalid one ("" when everything is fine).
func (t *newTest) validate() string {
	t.Name = strings.TrimSpace(t.Name)
	t.Description, t.Instructions = strings.TrimSpace(t.Description), strings.TrimSpace(t.Instructions)
	t.Equipment, t.VideoURL = strings.TrimSpace(t.Equipment), strings.TrimSpace(t.VideoURL)
	switch {
	case t.Name == "":
		return "Le nom du test est obligatoire"
	case utf8.RuneCountInString(t.Name) > 150:
		return "Nom trop long (150 caractères maximum)"
	case t.QualityID == "":
		return "Choisissez une qualité physique"
	case !units[t.Unit]:
		return "Unité invalide"
	case t.Direction != "higher_is_better" && t.Direction != "lower_is_better":
		return "Sens de notation invalide"
	case len(t.VideoURL) > 500 || (t.VideoURL != "" && !strings.HasPrefix(t.VideoURL, "https://") && !strings.HasPrefix(t.VideoURL, "http://")):
		return "Lien vidéo invalide (http:// ou https://)"
	}
	return ""
}

// checkQuality writes a 400 and returns false when qualityID is not an
// active physical quality.
func checkQuality(w http.ResponseWriter, db *sql.DB, qualityID string) bool {
	var exists bool
	if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM physical_quality WHERE id = ? AND is_active)`, qualityID).Scan(&exists); err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return false
	}
	if !exists {
		httpx.WriteJSONError(w, http.StatusBadRequest, "Qualité physique introuvable")
		return false
	}
	return true
}

// Create handles POST /api/tests: adds a test to the catalog, without
// scoring grids yet. Reserved to the league admin by RequireRole.
func Create(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var t newTest
		if !httpx.DecodeJSON(w, r, &t) {
			return
		}
		if msg := t.validate(); msg != "" {
			httpx.WriteJSONError(w, http.StatusBadRequest, msg)
			return
		}

		if !checkQuality(w, db, t.QualityID) {
			return
		}

		var id string
		if err := db.QueryRow(`SELECT UUID()`).Scan(&id); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		_, err := db.Exec(`
			INSERT INTO physical_test (id, name, description, instructions, equipment, unit, direction, video_url, physical_quality_id)
			VALUES (?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), ?, ?, NULLIF(?, ''), ?)
		`, id, t.Name, t.Description, t.Instructions, t.Equipment, t.Unit, t.Direction, t.VideoURL, t.QualityID)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusCreated, map[string]string{"id": id})
	}
}

// Update handles PUT /api/tests/{id}: replaces the test sheet (same fields
// as Create). Scoring rules are kept, their comparator following the new
// direction. League admin only.
func Update(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var t newTest
		if !httpx.DecodeJSON(w, r, &t) {
			return
		}
		if msg := t.validate(); msg != "" {
			httpx.WriteJSONError(w, http.StatusBadRequest, msg)
			return
		}
		if !checkQuality(w, db, t.QualityID) {
			return
		}

		// MySQL counts only changed rows, so an unchanged save would look
		// like a missing test: check existence first.
		id := r.PathValue("id")
		var exists bool
		if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM physical_test WHERE id = ?)`, id).Scan(&exists); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if !exists {
			httpx.WriteJSONError(w, http.StatusNotFound, "test not found")
			return
		}

		tx, err := db.Begin()
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer tx.Rollback()
		_, err = tx.Exec(`
			UPDATE physical_test
			SET name = ?, description = NULLIF(?, ''), instructions = NULLIF(?, ''), equipment = NULLIF(?, ''),
			    unit = ?, direction = ?, video_url = NULLIF(?, ''), physical_quality_id = ?
			WHERE id = ?
		`, t.Name, t.Description, t.Instructions, t.Equipment, t.Unit, t.Direction, t.VideoURL, t.QualityID, id)
		if err == nil {
			_, err = tx.Exec(`UPDATE scoring_grid SET comparator = ? WHERE test_id = ?`, comparatorFor(t.Direction), id)
		}
		if err == nil {
			err = tx.Commit()
		}
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, map[string]string{"id": id})
	}
}

// Delete handles DELETE /api/tests/{id}. Scoring grids and session
// entries go with it (ON DELETE CASCADE), but a test that already has
// results is kept: they are the participants' history. League admin only.
func Delete(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var hasResults bool
		if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM result WHERE test_id = ?)`, id).Scan(&hasResults); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if hasResults {
			httpx.WriteJSONError(w, http.StatusConflict, "Ce test a déjà des résultats enregistrés : il ne peut pas être supprimé")
			return
		}

		res, err := db.Exec(`DELETE FROM physical_test WHERE id = ?`, id)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			httpx.WriteJSONError(w, http.StatusNotFound, "test not found")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
