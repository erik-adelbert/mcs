package mcs

import (
	"math"
	"testing"

	"mcs/games/samegame"
)

func TestNewMCNode(t *testing.T) {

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
	board := samegame.NewSameBoard(2, 4)
	board.Load([]string{"RRGB", "BGBG"})

	root := NewRoot(GameState(board), 0, 0, 0)
	moves := MoveSequence{}.Enqueue(root.Hand().List()[0])

	for _, step := range []struct{ score, best float64 }{
		{-16, -16}, // first decision
		{-25, -16}, // worse
		{-4, -4},   // better
	} {
		root.UpdateTree(Decision{moves: moves, score: step.score})

		if best := root.Best(); best.Score() != step.best || best.Moves().Len() != 1 {
			t.Fatalf("after %g: wanted 1 move scoring %g, got %d scoring %g",
				step.score, step.best, best.Moves().Len(), best.Score())
		}
	}
}

// A finished game has no move left to expand, however often it is visited.
func TestMCNode_Grow(t *testing.T) {
	board := samegame.NewSameBoard(2, 4)
	board.Load([]string{"RRGB", "BGBG"})

	root := GrowTree(NewRoot(GameState(board), 0, 0, 0))
	finished := root.Down()[0]
	finished.visits = VisitThreshold + 1

	if child := finished.grow(); child != nil || len(finished.Down()) != 0 {
		t.Errorf("a finished game was expanded")
	}
}

// A full tree stops growing, and selection goes on through the nodes which
// still have untried moves.
func TestMCNode_Full(t *testing.T) {
	defer func(max int) { MaxNodes = max }(MaxNodes)
	MaxNodes = 3

	board := samegame.NewSameBoard(2, 4)
	board.Load([]string{"RRGG", "BBYY"})
	root := NewRoot(GameState(board), 0, 0, 0)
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
		return &Node{spinlock: newSpinlock(), value: value, status: status}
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
	n := &Node{spinlock: newSpinlock(), visits: 1, ε: 0.03}
	for i := range 44 {
		n.down = append(n.down, &Node{spinlock: newSpinlock(), value: float64(i * 37 % 44)})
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
