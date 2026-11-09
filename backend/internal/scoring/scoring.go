// Package scoring turns a performance into a level using the scoring grid
// of a test (one rule per level, for an age band and a sex). It does no I/O
// so that it can be tested exhaustively.
package scoring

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
