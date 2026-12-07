package tests

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"

	"github.com/lchouville/testaform/backend/internal/dataio"
	"github.com/lchouville/testaform/backend/internal/httpx"
)

// Exports and imports of the test catalog and of the scoring grids. The
// column labels of the exports are the ones the imports read, so a file can
// be imported again as it is. Imports are league admin only: the grids
// decide the level every participant gets.

var directionLabels = map[string]string{"higher_is_better": "Plus grand = meilleur", "lower_is_better": "Plus petit = meilleur"}

func fold(s string) string {
	return strings.ToLower(strings.NewReplacer("é", "e", "è", "e", "ê", "e", "É", "e", "à", "a", "ï", "i", "ô", "o", "ç", "c").Replace(strings.TrimSpace(s)))
}

// directionFor reads the stored value from a label or the code itself.
func directionFor(s string) string {
	switch f := fold(s); {
	case f == "higher_is_better" || strings.Contains(f, "grand") || strings.Contains(f, "higher"):
		return "higher_is_better"
	case f == "lower_is_better" || strings.Contains(f, "petit") || strings.Contains(f, "lower"):
		return "lower_is_better"
	}
	return ""
}

func serveQuery(w http.ResponseWriter, db *sql.DB, ext, title string, header []any, query string, scan func(*sql.Rows) ([]any, error)) {
	rows, err := db.Query(query)
	if err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return
	}
	defer rows.Close()
	out := [][]any{header}
	for rows.Next() {
		r, err := scan(rows)
		if err != nil {
			httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
			return
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		httpx.WriteJSONError(w, http.StatusInternalServerError, "internal error")
		return
	}
	dataio.ServeTable(w, ext, title, out)
}

// ExportTests returns GET /api/tests/export.{csv,xlsx}: the test catalog.
func ExportTests(db *sql.DB, ext string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		serveQuery(w, db, ext, "tests",
			[]any{"Nom", "Qualité", "Unité", "Sens", "Description", "Consignes", "Matériel", "Vidéo"},
			`SELECT t.name, q.name, t.unit, t.direction, COALESCE(t.description, ''), COALESCE(t.instructions, ''),
			        COALESCE(t.equipment, ''), COALESCE(t.video_url, '')
			 FROM physical_test t JOIN physical_quality q ON q.id = t.physical_quality_id
			 ORDER BY q.display_order, t.name`,
			func(rows *sql.Rows) ([]any, error) {
				var name, quality, unit, direction, desc, instr, equip, video string
				err := rows.Scan(&name, &quality, &unit, &direction, &desc, &instr, &equip, &video)
				return []any{name, quality, unit, directionLabels[direction], desc, instr, equip, video}, err
			})
	}
}

// ExportGrids returns GET /api/grids/export.{csv,xlsx}: every scoring rule.
func ExportGrids(db *sql.DB, ext string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		serveQuery(w, db, ext, "baremes",
			[]any{"Test", "Sexe", "Tranche d'âge", "Niveau", "Seuil", "Recommandations"},
			`SELECT t.name, g.sex, g.age_band_code, l.label, g.threshold, COALESCE(g.recommendations, '')
			 FROM scoring_grid g
			 JOIN physical_test t ON t.id = g.test_id
			 JOIN level l ON l.id = g.level_id
			 JOIN age_band a ON a.code = g.age_band_code
			 ORDER BY t.name, a.age_min, g.sex DESC, l.level_order`,
			func(rows *sql.Rows) ([]any, error) {
				var test, sex, band, level, rec string
				var threshold float64
				err := rows.Scan(&test, &sex, &band, &level, &threshold, &rec)
				return []any{test, sex, band, level, threshold, rec}, err
			})
	}
}

// ImportTests handles POST /api/tests/import: a test is identified by its
// name; an existing one is left alone or updated (its grids follow a new
// direction). The quality is given by name. League admin only.
func ImportTests(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dataio.RunImport(w, r, db, func(tx *sql.Tx, row dataio.Row, update bool) (dataio.Line, error) {
			fail := func(msg string) (dataio.Line, error) { return dataio.Line{Status: "error", Message: msg}, nil }
			t := newTest{
				Name: row["name"], Unit: strings.ToLower(strings.TrimSpace(row["unit"])), Direction: directionFor(row["direction"]),
				Description: row["description"], Instructions: row["instructions"], Equipment: row["equipment"], VideoURL: row["video_url"],
			}
			err := tx.QueryRow(`SELECT id FROM physical_quality WHERE name = ? AND is_active LIMIT 1`, strings.TrimSpace(row["quality"])).Scan(&t.QualityID)
			if err == sql.ErrNoRows {
				return fail("Qualité physique inconnue : " + row["quality"])
			}
			if err != nil {
				return dataio.Line{}, err
			}
			if msg := t.validate(); msg != "" {
				return fail(msg)
			}

			var id string
			err = tx.QueryRow(`SELECT id FROM physical_test WHERE name = ? LIMIT 1`, t.Name).Scan(&id)
			if err != nil && err != sql.ErrNoRows {
				return dataio.Line{}, err
			}
			if id != "" {
				if !update {
					return dataio.Line{Status: "duplicate", Message: "Test déjà existant"}, nil
				}
				_, err = tx.Exec(`
					UPDATE physical_test SET description = NULLIF(?, ''), instructions = NULLIF(?, ''), equipment = NULLIF(?, ''),
					       unit = ?, direction = ?, video_url = NULLIF(?, ''), physical_quality_id = ? WHERE id = ?
				`, t.Description, t.Instructions, t.Equipment, t.Unit, t.Direction, t.VideoURL, t.QualityID, id)
				if err == nil {
					_, err = tx.Exec(`UPDATE scoring_grid SET comparator = ? WHERE test_id = ?`, comparatorFor(t.Direction), id)
				}
				return dataio.Line{Status: "updated"}, err
			}
			_, err = tx.Exec(`
				INSERT INTO physical_test (id, name, description, instructions, equipment, unit, direction, video_url, physical_quality_id)
				VALUES (UUID(), ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), ?, ?, NULLIF(?, ''), ?)
			`, t.Name, t.Description, t.Instructions, t.Equipment, t.Unit, t.Direction, t.VideoURL, t.QualityID)
			return dataio.Line{Status: "new"}, err
		})
	}
}

func sexFor(s string) string {
	switch fold(s) {
	case "f", "feminin", "femme", "fille":
		return "F"
	case "m", "masculin", "homme", "garcon":
		return "M"
	}
	return ""
}

// ImportGrids handles POST /api/grids/import: a scoring rule is identified by
// test (name), sex, age band and level (label or order number). Its
// comparator follows the test direction. League admin only.
func ImportGrids(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		dataio.RunImport(w, r, db, func(tx *sql.Tx, row dataio.Row, update bool) (dataio.Line, error) {
			fail := func(msg string) (dataio.Line, error) { return dataio.Line{Status: "error", Message: msg}, nil }
			g := newGrid{Sex: sexFor(row["sex"]), AgeBand: strings.TrimSpace(row["age_band"]), Recommendations: row["recommendations"]}
			threshold, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(row["threshold"]), ",", "."), 64)
			if err != nil {
				return fail("Seuil : nombre attendu")
			}
			g.Threshold = threshold

			var testID, direction string
			err = tx.QueryRow(`SELECT id, direction FROM physical_test WHERE name = ? LIMIT 1`, strings.TrimSpace(row["test"])).Scan(&testID, &direction)
			if err == sql.ErrNoRows {
				return fail("Test inconnu : " + row["test"])
			}
			if err != nil {
				return dataio.Line{}, err
			}
			label := strings.TrimSpace(row["level"])
			err = tx.QueryRow(`SELECT id FROM level WHERE is_active AND (label = ? OR level_order = ?) LIMIT 1`, label, orderOrZero(label)).Scan(&g.LevelID)
			if err == sql.ErrNoRows {
				return fail("Niveau inconnu : " + label)
			}
			if err != nil {
				return dataio.Line{}, err
			}
			if msg := g.validate(); msg != "" {
				return fail(msg)
			}
			var bandOK bool
			if err := tx.QueryRow(`SELECT EXISTS (SELECT 1 FROM age_band WHERE code = ?)`, g.AgeBand).Scan(&bandOK); err != nil {
				return dataio.Line{}, err
			}
			if !bandOK {
				return fail("Tranche d'âge inconnue : " + g.AgeBand)
			}

			var id string
			err = tx.QueryRow(`SELECT id FROM scoring_grid WHERE test_id = ? AND sex = ? AND age_band_code = ? AND level_id = ?`,
				testID, g.Sex, g.AgeBand, g.LevelID).Scan(&id)
			if err != nil && err != sql.ErrNoRows {
				return dataio.Line{}, err
			}
			if id != "" {
				if !update {
					return dataio.Line{Status: "duplicate", Message: "Règle déjà existante"}, nil
				}
				_, err = tx.Exec(`UPDATE scoring_grid SET threshold = ?, comparator = ?, recommendations = NULLIF(?, '') WHERE id = ?`,
					g.Threshold, comparatorFor(direction), g.Recommendations, id)
				return dataio.Line{Status: "updated"}, err
			}
			_, err = tx.Exec(`
				INSERT INTO scoring_grid (id, sex, threshold, comparator, recommendations, test_id, level_id, age_band_code)
				VALUES (UUID(), ?, ?, ?, NULLIF(?, ''), ?, ?, ?)
			`, g.Sex, g.Threshold, comparatorFor(direction), g.Recommendations, testID, g.LevelID, g.AgeBand)
			return dataio.Line{Status: "new"}, err
		})
	}
}

// orderOrZero reads "3" as the level order 3, anything else as 0 (no match).
func orderOrZero(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}
