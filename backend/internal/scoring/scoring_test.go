package scoring

import "testing"

// Course navette, boys 11-18 (demo grid): higher is better.
var higher = []Rule{
	{"l1", 1, ">=", 0},
	{"l2", 2, ">=", 800},
	{"l3", 3, ">=", 1200},
	{"l4", 4, ">=", 1600},
}

// A time test: lower is better, thresholds decrease with the level.
var lower = []Rule{
	{"l1", 1, "<=", 99},
	{"l2", 2, "<=", 6.5},
	{"l3", 3, "<=", 5.8},
	{"l4", 4, "<=", 5.2},
}

func TestLevelFor(t *testing.T) {
	cases := []struct {
		name  string
		rules []Rule
		perf  float64
		want  string // level id, "" when none
	}{
		{"lowest level", higher, 0, "l1"},
		{"between two thresholds", higher, 1060, "l2"},
		{"exactly on a threshold", higher, 1200, "l3"},
		{"just under a threshold", higher, 1199.99, "l2"},
		{"above the top", higher, 5000, "l4"},
		{"time: slow", lower, 20, "l1"},
		{"time: on a threshold", lower, 5.8, "l3"},
		{"time: just over a threshold", lower, 5.81, "l2"},
		{"time: faster than the top", lower, 4.9, "l4"},
		{"below every threshold", []Rule{{"l2", 2, ">=", 800}}, 100, ""},
		{"no grid", nil, 1000, ""},
		{"unknown comparator ignored", []Rule{{"x", 9, ">", 0}}, 10, ""},
	}
	for _, c := range cases {
		got, ok := LevelFor(c.rules, c.perf)
		if c.want == "" {
			if ok {
				t.Errorf("%s: got level %s, want none", c.name, got.LevelID)
			}
			continue
		}
		if !ok || got.LevelID != c.want {
			t.Errorf("%s: got %q (ok=%v), want %q", c.name, got.LevelID, ok, c.want)
		}
	}
}

func TestLevelForIgnoresRuleOrder(t *testing.T) {
	shuffled := []Rule{higher[3], higher[0], higher[2], higher[1]}
	if got, _ := LevelFor(shuffled, 1300); got.LevelID != "l3" {
		t.Errorf("got %q, want l3", got.LevelID)
	}
}

func TestStars(t *testing.T) {
	cases := []struct {
		name   string
		orders []int
		max    int
		want   int
		ok     bool
	}{
		{"empty", nil, 4, 0, false},
		{"maxLevel 0 does not panic", []int{1}, 0, 0, false},
		{"lowest bounded to 1", []int{1}, 4, 1, true},
		{"top is 5", []int{4, 4}, 4, 5, true},
		{"above max bounded to 5", []int{9}, 4, 5, true},
		{"mean 2.5/4*5=3.125 -> 3", []int{2, 3}, 4, 3, true},
		{"mean 3/4*5=3.75 -> 4", []int{3}, 4, 4, true},
		{"half rounds up (2/4*5=2.5)", []int{2}, 4, 3, true},
	}
	for _, c := range cases {
		got, ok := Stars(c.orders, c.max)
		if got != c.want || ok != c.ok {
			t.Errorf("%s: got (%d,%v), want (%d,%v)", c.name, got, ok, c.want, c.ok)
		}
	}
}
