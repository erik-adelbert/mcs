package mcs

import (
	"io"
	"log"
	"os"
	"testing"
	"time"

	"github.com/erik-adelbert/mcs/games/samegame"
	"github.com/erik-adelbert/mcs/pkg/chaingame"
)

func TestMetaCycle(t *testing.T) {
	tests := []struct{ duration, want time.Duration }{
		{time.Minute, slot},
		{30 * time.Minute, slot},
		{31 * time.Minute, 31 * time.Minute / 2},
		{50 * time.Minute, 25 * time.Minute},
		{51 * time.Minute, 51 * time.Minute / 4},
		{80 * time.Minute, 20 * time.Minute},
	}

	for _, test := range tests {
		if got := metaCycle(test.duration); got != test.want {
			t.Errorf("%v: wanted %v, got %v", test.duration, test.want, got)
		}
	}
}

func TestMetaSearch(t *testing.T) {
	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)

	game := chaingame.NewGame(2, 4, samegame.Rules{})
	game.Load([]string{"RRGG", "BBYY"})

	tree := newTestTree(t, game, Params{Restarts: 3})
	if _, err := MetaSearch(t.Context(), tree); err == nil {
		t.Error("wanted an error without a deadline")
	}

	// Each search makes a node for the root and for the first moves, at least.
	best, err := MetaSearch(timeout(t, 90*time.Millisecond), tree)
	if err != nil || best.Score != 1000 || tree.Nodes() < 1+3*5 {
		t.Errorf("wanted a cleared board after 3 searches, got %g with %d nodes (%v)", best.Score, tree.Nodes(), err)
	}
}
