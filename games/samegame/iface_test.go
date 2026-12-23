package samegame

import (
	"testing"

	"mcs/pkg/chaingame"
)

func TestMove_Score(t *testing.T) {
	// A move of n blocks is worth (n-2)².
	for n, want := range map[int]float64{0: 0, 2: 0, 3: 1, 5: 9, 10: 64} {
		if got := make(Move, n).Score(); got != want {
			t.Errorf("%d blocks: wanted %g, got %g", n, want, got)
		}
	}
}

// The js-games.de rule: the penalty applies once to all the remaining blocks.
func TestState_Score(t *testing.T) {
	tests := []struct {
		histogram chaingame.Histogram
		want      float64
	}{
		{chaingame.Histogram{}, 1000},
		{chaingame.Histogram{chaingame.Red: 1}, -1},
		{chaingame.Histogram{chaingame.Red: 2}, 0},
		{chaingame.Histogram{chaingame.Red: 3, chaingame.Blue: 4}, -25},
		{chaingame.Histogram{chaingame.Red: 4, chaingame.Green: 4, chaingame.Blue: 4}, -100},
	}

	for _, test := range tests {
		if got := (State{Histogram: test.histogram}).Score(); got != test.want {
			t.Errorf("%v: wanted %g, got %g", test.histogram, test.want, got)
		}
	}
}

// The score of a playout must be the one obtained by replaying its moves.
func TestState_Sample(t *testing.T) {
	board := NewSameBoard(15, 15)

	for n := range 100 {
		board := board.Clone()
		board.Randomize(chaingame.Red, chaingame.Green, chaingame.Blue)

		replay := State(board).Clone()
		score, moves := State(board).Sample(nil, TabooColor)

		want := 0.0
		for _, move := range moves {
			want += move.Score()
			replay = replay.Play(move)
		}
		want += replay.Score()

		if score != want {
			t.Fatalf("playout #%d: wanted %g, got %g", n, want, score)
		}
		if left := replay.Moves().Len(); left != 0 {
			t.Fatalf("playout #%d: %d moves left", n, left)
		}
	}
}
