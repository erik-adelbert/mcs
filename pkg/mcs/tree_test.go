package mcs

import (
	"math"
	"testing"

	"github.com/erik-adelbert/mcs/games/samegame"
	"github.com/erik-adelbert/mcs/pkg/chaingame"
)

// newTestTree returns the tree of a game which has at least a move.
func newTestTree(t *testing.T, game chaingame.Game, params Params) *Tree {
	t.Helper()

	tree, err := NewTree(game, params)
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func TestNewTree(t *testing.T) {
	over := chaingame.NewGame(1, 3, samegame.Rules{})
	over.Load([]string{"RGB"})
	if _, err := NewTree(over, Params{}); err != ErrNoMove {
		t.Errorf("a finished game: wanted %v, got %v", ErrNoMove, err)
	}

	game := chaingame.NewGame(1, 3, samegame.Rules{})
	game.Load([]string{"RRG"})
	tree := newTestTree(t, game, Params{})
	if tree.UCB == nil || tree.Policy == nil || tree.MaxNodes != DefaultMaxNodes || tree.Nodes() != 1 {
		t.Errorf("wrong defaults: %+v", tree.Params)
	}
}

// Each tree has its own parameters and its own count of nodes.
func TestTree_Independent(t *testing.T) {
	game := chaingame.NewGame(2, 4, samegame.Rules{})
	game.Load([]string{"RRGG", "BBYY"})

	constant := func(x float64) UCB { return func(*Node) float64 { return x } }
	a, b := newTestTree(t, game, Params{UCB: constant(1)}), newTestTree(t, game, Params{UCB: constant(2)})
	a.expandRoot()

	if a.Nodes() != 5 || b.Nodes() != 1 {
		t.Errorf("wanted 5 nodes and 1, got %d and %d", a.Nodes(), b.Nodes())
	}
	if x, y := a.Root().UCB(), b.Root().UCB(); x != 1 || y != 2 {
		t.Errorf("wanted the formula of each tree, got %g and %g", x, y)
	}
}

func TestMCNode_Best(t *testing.T) {

}

func TestMCNode_BestSoFar(t *testing.T) {

}

func TestMCNode_DownSelect(t *testing.T) {

}

func TestMCNode_Expand(t *testing.T) {

}

func TestMCNode_GetLock(t *testing.T) {

}

func TestMCNode_Hand(t *testing.T) {

}

func TestMCNode_IsExpanded(t *testing.T) {

}

func TestMCNode_IsLeaf(t *testing.T) {

}

func TestMCNode_Lock(t *testing.T) {

}

func TestMCNode_Mean(t *testing.T) {

}

func TestMCNode_Move(t *testing.T) {

}

func TestMCNode_Plays(t *testing.T) {

}

func TestMCNode_RandomPlay(t *testing.T) {

}

func TestMCNode_SetValue(t *testing.T) {

}

func TestMCNode_State(t *testing.T) {

}

func TestMCNode_StDev(t *testing.T) {

}

func TestMCNode_UCB(t *testing.T) {

}

func TestMCNode_Unlock(t *testing.T) {

}

// The best decision is recorded even when every score is negative.
func TestMCNode_UpdateTree(t *testing.T) {
	board := chaingame.NewGame(2, 4, samegame.Rules{})
	board.Load([]string{"RRGB", "BGBG"})

	root := newTestTree(t, board, Params{}).Root()
	moves := root.Hand().Tiles(chaingame.AllColors)[:1]

	for _, step := range []struct{ score, best float64 }{
		{-16, -16}, // first decision
		{-25, -16}, // worse
		{-4, -4},   // better
	} {
		root.UpdateTree(Decision{Moves: moves, Score: step.score})

		if best := root.Best(); best.Score != step.best || len(best.Moves) != 1 {
			t.Fatalf("after %g: wanted 1 move scoring %g, got %d scoring %g",
				step.score, step.best, len(best.Moves), best.Score)
		}
	}
}

// A finished game has no move left to expand, however often it is visited.
func TestMCNode_Grow(t *testing.T) {
	board := chaingame.NewGame(2, 4, samegame.Rules{})
	board.Load([]string{"RRGB", "BGBG"})

	tree := newTestTree(t, board, Params{})
	tree.expandRoot()
	root := tree.Root()
	finished := root.Down()[0]
	finished.visits = VisitThreshold + 1

	if child := finished.grow(); child != nil || len(finished.Down()) != 0 {
		t.Errorf("a finished game was expanded")
	}
}

// A full tree stops growing, and selection goes on through the nodes which
// still have untried moves.
func TestMCNode_Full(t *testing.T) {
	board := chaingame.NewGame(2, 4, samegame.Rules{})
	board.Load([]string{"RRGG", "BBYY"})
	root := newTestTree(t, board, Params{MaxNodes: 3}).Root()
	root.visits = VisitThreshold + 1

	if root.grow() == nil || root.canDescend() {
		t.Fatalf("a tree with room should grow before descending")
	}

	if root.grow() == nil {
		t.Fatalf("a tree with room should grow")
	}

	if child := root.grow(); child != nil || len(root.Down()) != 2 {
		t.Errorf("a full tree grew to %d children", len(root.Down()))
	}

	if !root.canDescend() {
		t.Errorf("selection should go on below a node of a full tree")
	}
}

// Selection takes the idle child of highest value, or any idle child when it
// isn't greedy.
func TestMCNode_pickIdle(t *testing.T) {
	child := func(value float64, status NodeStatus) *Node {
		return &Node{value: value, status: status}
	}
	low, high, busy := child(math.Inf(-1), idle), child(10, idle), child(20, walked)
	tie := child(10, idle)
	n := &Node{down: []*Node{low, high, busy, tie}}

	count := func(greedy bool) map[*Node]int {
		got := make(map[*Node]int)
		for range 3000 {
			got[n.pickIdle(greedy)]++
		}
		return got
	}

	if got := count(true); len(got) != 2 || got[high] < 1300 || got[tie] < 1300 {
		t.Errorf("greedy: wanted the two best idle children evenly, got %v", got)
	}
	if got := count(false); len(got) != 3 || got[low] < 850 || got[high] < 850 || got[tie] < 850 {
		t.Errorf("random: wanted the three idle children evenly, got %v", got)
	}

	n.down = []*Node{low}
	if got := n.pickIdle(true); got != low {
		t.Errorf("a lone idle child should be picked whatever its value, got %p", got)
	}
	n.down = []*Node{busy}
	if got := n.pickIdle(true); got != nil {
		t.Errorf("every child is busy, got %p", got)
	}
}

// BenchmarkDownselect selects among the children of a node of average width.
func BenchmarkDownselect(b *testing.B) {
	n := &Node{visits: 1, tree: &Tree{Params: Params{Epsilon: 0.03}}}
	for i := range 44 {
		n.down = append(n.down, &Node{value: float64(i * 37 % 44)})
	}

	for b.Loop() {
		n.Downselect()
	}
}

func TestMCNode_Value(t *testing.T) {

}

func TestMCNode_Variance(t *testing.T) {

}

func TestMCNode_Visits(t *testing.T) {

}
