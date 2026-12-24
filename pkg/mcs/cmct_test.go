package mcs

import (
	"io"
	"log"
	"os"
	"testing"
	"time"

	"mcs/games/samegame"
)

func TestCMCT(t *testing.T) {

}

func TestNCMCT(t *testing.T) {

}

// A node must be marked as simulated before its outcome is handed over: an
// updater sets it back to idle, and a late write would leave it stuck.
func TestSampler_StatusBeforeSend(t *testing.T) {
	board := samegame.NewSameBoard(2, 3)
	board.Load([]string{"RRG", "BGG"})

	node := NewRoot(GameState(board), 0, 0, 0)
	node.SetStatus(walked)

	done := make(chan struct{})
	position := make(chan job, 1)
	outcome := make(chan job) // unbuffered: the sampler blocks on send

	position <- job{node: node}
	close(position)
	go sampler(done, []GamePolicy{GamePolicy(samegame.NoTaboo)}, position, outcome)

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

	board := samegame.NewSameBoard(2, 4)
	board.Load([]string{"RRGB", "BGBG"})

	root := NewRoot(GameState(board), 0.03, 40, 0)
	policies := []GamePolicy{GamePolicy(samegame.TabooColor)}
	ConcurrentSearch(root, policies, 100*time.Millisecond)

	root.Lock()
	defer root.Unlock()
	if root.ε != 0.03 {
		t.Errorf("oversampling must not change ε, got %g", root.ε)
	}
}

// Only one walker can take a node, and walkers which find nothing to take still
// stop with the search.
func TestWalker_Claim(t *testing.T) {
	board := samegame.NewSameBoard(1, 2)
	board.Load([]string{"RR"})
	root := NewRoot(GameState(board), 0.03, 40, 0)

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
