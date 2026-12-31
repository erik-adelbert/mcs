package samegame

import "testing"

func TestRules_Move(t *testing.T) {
	for n, want := range map[int]float64{0: 0, 2: 0, 3: 1, 5: 9, 10: 64} {
		if got := (Rules{}).Move(n); got != want {
			t.Errorf("%d blocks: wanted %g, got %g", n, want, got)
		}
	}
}

// The js-games.de rule: the penalty applies once to all the remaining blocks.
func TestRules_End(t *testing.T) {
	for left, want := range map[int]float64{0: 1000, 1: -1, 2: 0, 7: -25, 12: -100} {
		if got := (Rules{}).End(left, 225); got != want {
			t.Errorf("%d blocks left: wanted %g, got %g", left, want, got)
		}
	}
}
