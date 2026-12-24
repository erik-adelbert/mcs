package mcs

import (
	"math"
	"testing"
)

func TestUCBTunedSinglePlayer(t *testing.T) {
	up := &Node{spinlock: newSpinlock(), visits: 100}
	n := &Node{
		spinlock: newSpinlock(), up: up,
		visits: 4, mean: 10, variance: 1000, c: 40, w: 0.5,
		best: Decision{score: 30},
	}

	χ := math.Sqrt(2 * math.Log(100) / 4)
	want := 10 + 40*math.Sqrt(χ/4) + 0.5*30

	if got := UCBTunedSinglePlayer(n); math.Abs(got-want) > 1e-9 {
		t.Errorf("wanted %g, got %g", want, got)
	}
}
