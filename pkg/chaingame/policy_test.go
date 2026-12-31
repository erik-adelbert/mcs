package chaingame

import "testing"

// The most frequent color is the taboo one, any of them when several are.
func TestTabooColor(t *testing.T) {
	count := func(h Histogram) (seen Histogram) {
		for range 3000 {
			color, _ := TabooColor(Game{Histogram: h})
			seen[color]++
		}
		return
	}

	if seen := count(Histogram{Red: 2, Green: 5, Blue: 4}); seen[Green] != 3000 {
		t.Errorf("wanted green only, got %v", seen)
	}
	if seen := count(Histogram{Red: 5, Green: 2, Yellow: 5, Violet: 5}); min(seen[Red], seen[Yellow], seen[Violet]) < 850 {
		t.Errorf("wanted red, yellow and violet evenly, got %v", seen)
	}
	if seen := count(Histogram{}); seen != (Histogram{NoColor: 3000}) {
		t.Errorf("an empty board has no taboo color, got %v", seen)
	}
}
