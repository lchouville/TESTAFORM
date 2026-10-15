package tests

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"github.com/go-sql-driver/mysql"
	"github.com/lchouville/testaform/backend/internal/httpx"
)

// comparatorFor returns the scoring rule comparator of a test direction:
// a level is reached at or above the threshold when higher is better, at
// or below it otherwise. Grids never pick it themselves.
func comparatorFor(direction string) string {
	if direction == "lower_is_better" {
		return "<="
	}
	return ">="
}

type levelOption struct {
	ID    string `json:"id"`
	Order int    `json:"level_order"`
	Label string `json:"label"`
	Badge string `json:"badge"`
}

type gridOptions struct {
	Levels   []levelOption `json:"levels"`
	AgeBands []string      `json:"age_bands"`
}

// GridOptions returns GET /api/grid-options: active levels and age bands,
// the choices of the scoring rule form. Wrap it with RequireRole.
func GridOptions(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		res := gridOptions{Levels: []levelOption{}, AgeBands: []string{}}

		rows, err := db.Query(`SELECT id, level_order, label, COALESCE(badge, '') FROM level WHERE is_active ORDER BY level_order`)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer rows.Close()
		for rows.Next() {
			var l levelOption
			if err := rows.Scan(&l.ID, &l.Order, &l.Label, &l.Badge); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			res.Levels = append(res.Levels, l)
		}
		if err := rows.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		bands, err := db.Query(`SELECT code FROM age_band ORDER BY age_min`)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		defer bands.Close()
		for bands.Next() {
			var code string
			if err := bands.Scan(&code); err != nil {
				httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
				return
			}
			res.AgeBands = append(res.AgeBands, code)
		}
		if err := bands.Err(); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}

		httpx.WriteJSON(w, http.StatusOK, res)
	}
}

type newGrid struct {
	Sex             string  `json:"sex"`
	AgeBand         string  `json:"age_band"`
	LevelID         string  `json:"level_id"`
	Threshold       float64 `json:"threshold"`
	Recommendations string  `json:"recommendations"`
}

// validate trims the fields and returns a French message for the first
// invalid one ("" when everything is fine).
func (g *newGrid) validate() string {
	g.Recommendations = strings.TrimSpace(g.Recommendations)
	switch {
	case g.Sex != "F" && g.Sex != "M":
		return "Genre invalide"
	case g.AgeBand == "":
		return "Choisissez une tranche d'âge"
	case g.LevelID == "":
		return "Choisissez un niveau"
	case g.Threshold < 0 || g.Threshold >= 1e8: // DECIMAL(10,2)
		return "Seuil invalide"
	}
	return ""
}

// checkGridRefs writes a 400 and returns false when the level is not an
// active level or the age band does not exist.
func checkGridRefs(w http.ResponseWriter, db *sql.DB, g newGrid) bool {
	var levelOK, bandOK bool
	err := db.QueryRow(`
		SELECT EXISTS (SELECT 1 FROM level WHERE id = ? AND is_active),
		       EXISTS (SELECT 1 FROM age_band WHERE code = ?)
	`, g.LevelID, g.AgeBand).Scan(&levelOK, &bandOK)
	if err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return false
	}
	if !levelOK {
		httpx.WriteJSONError(w, http.StatusBadRequest, "Niveau introuvable")
		return false
	}
	if !bandOK {
		httpx.WriteJSONError(w, http.StatusBadRequest, "Tranche d'âge introuvable")
		return false
	}
	return true
}

// writeGridSaveError turns the unique key (test, age band, sex, level)
// violation into a readable 409.
func writeGridSaveError(w http.ResponseWriter, err error) {
	var me *mysql.MySQLError
	if errors.As(err, &me) && me.Number == 1062 {
		httpx.WriteJSONError(w, http.StatusConflict, "Une règle existe déjà pour ce genre, cet âge et ce niveau")
		return
	}
	httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
}

// CreateGrid handles POST /api/tests/{id}/grids: adds a scoring rule to a
// test, its comparator following the test direction. League admin only.
func CreateGrid(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var g newGrid
		if !httpx.DecodeJSON(w, r, &g) {
			return
		}
		if msg := g.validate(); msg != "" {
			httpx.WriteJSONError(w, http.StatusBadRequest, msg)
			return
		}

		testID := r.PathValue("id")
		var direction string
		err := db.QueryRow(`SELECT direction FROM physical_test WHERE id = ?`, testID).Scan(&direction)
		if errors.Is(err, sql.ErrNoRows) {
			httpx.WriteJSONError(w, http.StatusNotFound, "test not found")
			return
		}
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if !checkGridRefs(w, db, g) {
			return
		}

		var id string
		if err := db.QueryRow(`SELECT UUID()`).Scan(&id); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		_, err = db.Exec(`
			INSERT INTO scoring_grid (id, sex, threshold, comparator, recommendations, test_id, level_id, age_band_code)
			VALUES (?, ?, ?, ?, NULLIF(?, ''), ?, ?, ?)
		`, id, g.Sex, g.Threshold, comparatorFor(direction), g.Recommendations, testID, g.LevelID, g.AgeBand)
		if err != nil {
			writeGridSaveError(w, err)
			return
		}

		httpx.WriteJSON(w, http.StatusCreated, map[string]string{"id": id})
	}
}

// UpdateGrid handles PUT /api/grids/{id}: replaces a scoring rule (same
// fields as CreateGrid). League admin only.
func UpdateGrid(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var g newGrid
		if !httpx.DecodeJSON(w, r, &g) {
			return
		}
		if msg := g.validate(); msg != "" {
			httpx.WriteJSONError(w, http.StatusBadRequest, msg)
			return
		}

		// Existence checked first: MySQL counts only changed rows.
		id := r.PathValue("id")
		var exists bool
		if err := db.QueryRow(`SELECT EXISTS (SELECT 1 FROM scoring_grid WHERE id = ?)`, id).Scan(&exists); err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if !exists {
			httpx.WriteJSONError(w, http.StatusNotFound, "scoring rule not found")
			return
		}
		if !checkGridRefs(w, db, g) {
			return
		}

		_, err := db.Exec(`
			UPDATE scoring_grid
			SET sex = ?, threshold = ?, recommendations = NULLIF(?, ''), level_id = ?, age_band_code = ?
			WHERE id = ?
		`, g.Sex, g.Threshold, g.Recommendations, g.LevelID, g.AgeBand, id)
		if err != nil {
			writeGridSaveError(w, err)
			return
		}

		httpx.WriteJSON(w, http.StatusOK, map[string]string{"id": id})
	}
}

// DeleteGrid handles DELETE /api/grids/{id}. Results keep their level:
// they point to the level, not to the rule. League admin only.
func DeleteGrid(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		res, err := db.Exec(`DELETE FROM scoring_grid WHERE id = ?`, r.PathValue("id"))
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		if n, err := res.RowsAffected(); err != nil || n == 0 {
			httpx.WriteJSONError(w, http.StatusNotFound, "scoring rule not found")
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
