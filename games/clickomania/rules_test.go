package clickomania

import "testing"

func TestRules(t *testing.T) {
	if got := (Rules{}).Move(10); got != 0 {
		t.Errorf("moves are worth nothing, got %g", got)
	}
	for left, want := range map[int]float64{0: 1, 50: 0.75, 200: 0} {
		if got := (Rules{}).End(left, 200); got != want {
			t.Errorf("%d blocks left: wanted %g, got %g", left, want, got)
		}
	}
}
