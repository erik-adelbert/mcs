package mcs

import (
	"context"
	"errors"
	"io"
	"log"
	"os"
	"testing"
	"time"

	"github.com/erik-adelbert/mcs/games/clickomania"
	"github.com/erik-adelbert/mcs/games/samegame"
	"github.com/erik-adelbert/mcs/pkg/chaingame"
)

func timeout(t *testing.T, duration time.Duration) context.Context {
	ctx, cancel := context.WithTimeout(t.Context(), duration)
	t.Cleanup(cancel)
	return ctx
}

var searches = map[string]Search{"CMCT": ConcurrentSearch, "UCT": ConfidentSearch, "Meta": MetaSearch}

// endless rules cost a point to finish a game: one cut short is always better.
type endless struct{}

func (endless) Move(int) float64     { return 0 }
func (endless) End(int, int) float64 { return -1 }

// The games cut short when the time runs out aren't worth their score, and
// mustn't be recorded. Every search ends at a different point of a game.
func TestSearch_WholeGames(t *testing.T) {
	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)

	game := chaingame.NewGame(15, 15, endless{})
	game.Randomize(chaingame.Red, chaingame.Green, chaingame.Blue, chaingame.Yellow, chaingame.Violet)

	for name, search := range searches {
		for i := range 30 {
			tree := newTestTree(t, game, Params{Epsilon: 0.03, C: 40})
			best, err := search(timeout(t, 10*time.Millisecond+time.Duration(i)*7*time.Microsecond), tree)
			if err != nil {
				t.Fatal(err)
			}
			if len(best.Moves) == 0 || best.Score != -1 {
				t.Fatalf("%s, search #%d: a game cut short was recorded, %d moves worth %g", name, i, len(best.Moves), best.Score)
			}
		}
	}
}

// A search can be stopped before its time, and keeps what it has found.
func TestSearch_Cancel(t *testing.T) {
	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)

	game := chaingame.NewGame(15, 15, samegame.Rules{})
	game.Randomize(chaingame.Red, chaingame.Green, chaingame.Blue)

	for name, search := range searches {
		ctx, cancel := context.WithCancel(timeout(t, time.Minute))
		time.AfterFunc(50*time.Millisecond, cancel)

		start := time.Now()
		best, err := search(ctx, newTestTree(t, game, Params{Epsilon: 0.03, C: 40, Restarts: 2}))
		if err != nil || len(best.Moves) == 0 || time.Since(start) > 10*time.Second {
			t.Errorf("%s: stopped after %v with %d moves (%v)", name, time.Since(start), len(best.Moves), err)
		}
	}
}

// Two searches with their own parameters can run side by side.
func TestSearch_SideBySide(t *testing.T) {
	game := chaingame.NewGame(15, 15, samegame.Rules{})
	game.Randomize(chaingame.Red, chaingame.Green, chaingame.Blue)

	errs := make(chan error)
	for _, ucb := range []UCB{UCB1, UCBV, UCBTunedSinglePlayer} {
		tree := newTestTree(t, game, Params{Epsilon: 0.03, C: 40, UCB: ucb})
		go func() {
			best, err := ConfidentSearch(timeout(t, 50*time.Millisecond), tree)
			if err == nil && len(best.Moves) == 0 {
				err = errors.New("no game found")
			}
			errs <- err
		}()
	}
	for range 3 {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
}

func TestNCMCT(t *testing.T) {

}

// A node must be marked as simulated before its outcome is handed over: an
// updater sets it back to idle, and a late write would leave it stuck.
func TestSampler_StatusBeforeSend(t *testing.T) {
	board := chaingame.NewGame(2, 3, samegame.Rules{})
	board.Load([]string{"RRG", "BGG"})

	node := newTestTree(t, board, Params{}).Root()
	node.SetStatus(walked)

	done := make(chan struct{})
	position := make(chan job, 1)
	outcome := make(chan job) // unbuffered: the sampler blocks on send

	position <- job{node: node}
	close(position)
	go sampler(done, chaingame.NoTaboo, position, outcome)

	deadline := time.After(time.Second)
	for node.Status() != simulated {
		select {
		case <-deadline:
			close(done)
			t.Fatalf("status before the outcome is received: wanted %v, got %v", simulated, node.Status())
		default:
			time.Sleep(time.Millisecond)
		}
	}
	<-outcome
}

// With a single move, walkers outnumber the nodes and oversample them. Run with
// -race to check the accesses this triggers.
func TestConcurrentSearch_Oversampling(t *testing.T) {
	log.SetOutput(io.Discard) // every oversampling is logged
	defer log.SetOutput(os.Stderr)

	board := chaingame.NewGame(2, 4, samegame.Rules{})
	board.Load([]string{"RRGB", "BGBG"})

	tree := newTestTree(t, board, Params{Epsilon: 0.03, C: 40, Policy: chaingame.TabooColor})
	if _, err := ConcurrentSearch(timeout(t, 100*time.Millisecond), tree); err != nil {
		t.Fatal(err)
	}
	if tree.Epsilon != 0.03 {
		t.Errorf("oversampling must not change ε, got %g", tree.Epsilon)
	}
}

// Only one walker can take a node, and walkers which find nothing to take still
// stop with the search.
func TestWalker_Claim(t *testing.T) {
	board := chaingame.NewGame(1, 2, samegame.Rules{})
	board.Load([]string{"RR"})
	root := newTestTree(t, board, Params{Epsilon: 0.03, C: 40}).Root()

	if !root.claim() || root.claim() {
		t.Fatalf("an idle node should be claimed once")
	}

	done, stopped := make(chan struct{}), make(chan struct{})
	positions := make(chan job)

	go func() {
		walker(done, root, positions)
		close(stopped)
	}()
	time.Sleep(10 * time.Millisecond) // let it fail to claim the root
	close(done)

	select {
	case <-stopped:
	case <-positions:
		t.Errorf("a busy node was sent to simulation")
	case <-time.After(5 * time.Second):
		t.Errorf("the walker didn't stop")
	}
}

// The searches follow the rules of the game: with the ones of clickomania,
// clearing the board is worth 1 and the moves nothing.
func TestSearch_Clickomania(t *testing.T) {
	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)

	for name, search := range map[string]Search{"CMCT": ConcurrentSearch, "UCT": ConfidentSearch} {
		game := chaingame.NewGame(1, 9, clickomania.Rules{})
		game.Load([]string{"RGGRRBBGG"}) // removing the red pair too early leaves blocks

		best, err := search(timeout(t, 100*time.Millisecond), newTestTree(t, game, Params{Epsilon: 0.03, C: 1}))
		if err != nil {
			t.Fatal(err)
		}

		for _, move := range best.Moves {
			game = game.Remove(move)
		}
		if best.Score != 1 || game.Histogram != (chaingame.Histogram{}) {
			t.Errorf("%s: wanted a cleared board worth 1, got %g with %v left", name, best.Score, game.Histogram)
		}
	}
}
