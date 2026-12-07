// Package scoring turns a performance into a level using the scoring grid
// of a test (one rule per level, for an age band and a sex). It does no I/O
// so that it can be tested exhaustively.
package scoring

import (
	"database/sql"
	"math"
)

// Rule is one line of a scoring grid: the performance reaches the level
// when it is >= (higher is better) or <= (lower is better) the threshold.
type Rule struct {
	LevelID    string
	LevelOrder int // 1 = lowest level
	Comparator string
	Threshold  float64
}

// reached tells whether performance satisfies the rule.
func (r Rule) reached(performance float64) bool {
	switch r.Comparator {
	case ">=":
		return performance >= r.Threshold
	case "<=":
		return performance <= r.Threshold
	}
	return false
}

// LevelFor returns the highest level whose rule the performance satisfies.
// ok is false when no rule applies (no grid for this age band and sex, or a
// performance below every threshold).
func LevelFor(rules []Rule, performance float64) (best Rule, ok bool) {
	for _, r := range rules {
		if r.reached(performance) && (!ok || r.LevelOrder > best.LevelOrder) {
			best, ok = r, true
		}
	}
	return best, ok
}

// Stars gives the overall 1..5 star score of a participant from the level
// order of each of their results (1 = lowest level).
// shortcut: formule provisoire non validée par la Ligue, remplacer quand actée.
// Formula: mean(levelOrders) / maxLevel * 5, rounded to nearest, bounded 1..5.
// ok is false when there is no result with a level (or maxLevel <= 0).
func Stars(levelOrders []int, maxLevel int) (stars int, ok bool) {
	if len(levelOrders) == 0 || maxLevel <= 0 {
		return 0, false
	}
	sum := 0
	for _, o := range levelOrders {
		sum += o
	}
	mean := float64(sum) / float64(len(levelOrders))
	stars = int(math.Round(mean / float64(maxLevel) * 5))
	return min(max(stars, 1), 5), true
}

// ParticipantStars reads the non rejected results of a participant in one
// session that have a level, and the highest active level, then applies Stars.
func ParticipantStars(db *sql.DB, participantID, sessionID string) (stars int, ok bool, err error) {
	var maxLevel int
	if err = db.QueryRow(`SELECT COALESCE(MAX(level_order), 0) FROM level WHERE is_active`).Scan(&maxLevel); err != nil {
		return 0, false, err
	}
	rows, err := db.Query(`SELECT l.level_order FROM result r JOIN level l ON l.id = r.level_id
		WHERE r.participant_id = ? AND r.session_id = ? AND r.status <> 'rejected'`, participantID, sessionID)
	if err != nil {
		return 0, false, err
	}
	defer rows.Close()
	var orders []int
	for rows.Next() {
		var o int
		if err = rows.Scan(&o); err != nil {
			return 0, false, err
		}
		orders = append(orders, o)
	}
	if err = rows.Err(); err != nil {
		return 0, false, err
	}
	stars, ok = Stars(orders, maxLevel)
	return stars, ok, nil
}
