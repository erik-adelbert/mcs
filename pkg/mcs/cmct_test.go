package mcs

import (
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
