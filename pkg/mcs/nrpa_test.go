package mcs

import (
	"math"
	"testing"
	"time"

	"mcs/games/samegame"
)

func TestPolicy_adapt(t *testing.T) {
	pol := policy{}
	pol.adapt(rollout{codes: [][]uint64{{1, 2, 3, 4}}, chosen: []int{2}}, 1)

	for code, want := range map[uint64]float64{1: -0.25, 2: -0.25, 3: 0.75, 4: -0.25} {
		if math.Abs(pol[code]-want) > 1e-9 {
			t.Errorf("code %d: wanted %g, got %g", code, want, pol[code])
		}
	}
}

// The returned game must be playable to its end and worth the announced score,
// even when there's no time to search.
func TestNRPA_Search(t *testing.T) {
	board := samegame.NewSameBoard(4, 4)
	board.Load([]string{"RRGB", "BGBG", "GGRR", "BRBB"})

	search := NRPA{Level: 2, Iterations: 10, Alpha: 1, PairsAfter: 10, Workers: 3}

	for _, duration := range []time.Duration{0, 50 * time.Millisecond} {
		initial := GameState(board).Clone()
		game := search.Search(initial, duration)

		state, score := initial.Clone(), 0.0
		for _, move := range game.Moves() {
			score += Move(move).Score()
			state = state.Play(Move(move))
		}

		if left := state.Moves().Len(); left != 0 {
			t.Errorf("%v: the game isn't over, %d moves left", duration, left)
		}
		if score += state.Score(); score != game.Score() {
			t.Errorf("%v: announced %g, replayed %g", duration, game.Score(), score)
		}
	}
}
