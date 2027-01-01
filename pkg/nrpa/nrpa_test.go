package nrpa

import (
	"context"
	"math"
	"math/rand"
	"slices"
	"testing"
	"time"

	"github.com/erik-adelbert/mcs/games/samegame"
	"github.com/erik-adelbert/mcs/pkg/chaingame"
	"github.com/erik-adelbert/mcs/pkg/mcs"
)

func TestPolicy(t *testing.T) {
	var pol, clone policy

	if pol.weight(42) != 0 {
		t.Fatalf("an unknown code should weigh 0")
	}

	rng := rand.New(rand.NewSource(1))
	want := make(map[uint64]float64)
	for range 20000 { // enough to grow several times
		code, delta := rng.Uint64()|1, rng.Float64()
		if rng.Intn(4) == 0 {
			code = uint64(rng.Intn(100)) + 1 // codes met again, and clustered
		}
		pol.add(code, delta)
		want[code] += delta
	}

	clone.copyFrom(&pol)
	pol.add(7, 1000)
	pol.clear()

	if pol.used != 0 || pol.weight(7) != 0 {
		t.Errorf("a cleared policy should be blank")
	}

	if clone.used != len(want) {
		t.Errorf("wanted %d codes, got %d", len(want), clone.used)
	}
	for code, weight := range want {
		if got := clone.weight(code); got != weight {
			t.Fatalf("code %d: wanted %g, got %g", code, weight, got)
		}
	}
}

func TestPolicy_adapt(t *testing.T) {
	var pol policy

	// One ply of four moves, then one of two sharing a code with the first.
	game := rollout{codes: []uint64{1, 2, 3, 4, 3, 5}, starts: []int{0, 4, 6}, chosen: []int{2, 1}, biases: make([]float64, 6)}
	pol.adapt(&game, 1, nil)

	for code, want := range map[uint64]float64{1: -0.25, 2: -0.25, 3: 0.75 - 0.5, 4: -0.25, 5: 0.5} {
		if got := pol.weight(code); math.Abs(got-want) > 1e-9 {
			t.Errorf("code %d: wanted %g, got %g", code, want, got)
		}
	}
}

// A bias changes the probability of a move, hence what's learned.
func TestPolicy_adaptBiased(t *testing.T) {
	var pol policy

	// The second move is three times less likely than the first one.
	game := rollout{codes: []uint64{1, 2}, starts: []int{0, 2}, chosen: []int{0}, biases: []float64{0, -math.Log(3)}}
	pol.adapt(&game, 1, nil)

	for code, want := range map[uint64]float64{1: 0.25, 2: -0.25} {
		if got := pol.weight(code); math.Abs(got-want) > 1e-9 {
			t.Errorf("code %d: wanted %g, got %g", code, want, got)
		}
	}
}

// The taboo rule removes tiles, or lowers their weights.
func TestWorker_selectLegal(t *testing.T) {
	board := chaingame.NewGame(2, 6, samegame.Rules{})
	board.Load([]string{"RRGRRB", "GGGRBB"}) // tiles: RR, GGGG, RRR, BBB

	var tiler chaingame.Tiler
	tiles := tiler.Tiles(board.Board)

	for _, c := range []struct {
		penalty float64
		ply     int
		legal   []int
		biases  []float64
	}{
		{math.Inf(1), 0, []int{1, 3}, []float64{0, 0}},
		{math.Inf(1), 11, []int{0, 1, 3}, []float64{0, 0, 0}}, // the pair is allowed
		{2, 0, []int{0, 1, 2, 3}, []float64{-2, 0, -2, 0}},
		{2, 11, []int{0, 1, 2, 3}, []float64{0, 0, -2, 0}},
		{0, 0, []int{0, 1, 2, 3}, []float64{0, 0, 0, 0}},
	} {
		w := worker{searcher: &searcher{Params: Params{PairsAfter: 10, Penalty: c.penalty}, taboo: chaingame.Red}}
		w.selectLegal(tiles, tiler.Colors(), c.ply)

		if !slices.Equal(w.legal, c.legal) || !slices.Equal(w.biases, c.biases) {
			t.Errorf("penalty %g, ply %d: wanted %v %v, got %v %v", c.penalty, c.ply, c.legal, c.biases, w.legal, w.biases)
		}
	}
}

func TestWorker_hint(t *testing.T) {
	// GG at the top is the only tile to move no block, VV the last one of its
	// color.
	board := chaingame.NewGame(3, 7, samegame.Rules{})
	board.Load([]string{"GRGGYRR", "BBYYGRB", "RRGGVVB"})

	var tiler chaingame.Tiler
	tiles := tiler.Tiles(board.Board)

	for _, c := range []struct {
		hints          float64
		blocks         int // left on the board
		top, pair, end float64
	}{
		{0, 200, 0, 0, 0},
		{1, 200, -1.1, -1.2, 0},
		{1, 100, -1.4, -1.35, 0},
		{1, 50, -0.4, -0.4, 1.05},
		{2, 50, -0.8, -0.8, 2.1},
	} {
		w := worker{searcher: &searcher{Params: Params{PairsAfter: 10, Penalty: 4, Hints: c.hints}, taboo: chaingame.Red}, position: board.Board}
		w.count(board.Board)
		w.left[chaingame.AllColors] = c.blocks
		w.selectLegal(tiles, tiler.Colors(), 11)

		for k, i := range w.legal {
			want := 0.0
			switch row, color := tiles[i][0].Row(), tiler.Colors()[i]; {
			case color == chaingame.Red && len(tiles[i]) == 3:
				want = -4 // held back by the taboo rule, the hints don't matter
			case color == chaingame.Red:
				want = c.pair
			case color == chaingame.Green && row == 0:
				want = c.top
			case color == chaingame.Violet:
				want = c.end
			}
			if got := w.biases[k]; got != want {
				t.Errorf("hints %g, %d blocks, tile %v: wanted %g, got %g", c.hints, c.blocks, tiles[i], want, got)
			}
		}
	}
}

// The returned game must be playable to its end and worth the announced score,
// even when there's no time to search.
func TestParams_Search(t *testing.T) {
	board := chaingame.NewGame(4, 4, samegame.Rules{})
	board.Load([]string{"RRGB", "BGBG", "GGRR", "BRBB"})

	for _, shared := range []bool{false, true} {
		for _, penalty := range []float64{math.Inf(1), 2} {
			search := Params{Level: 2, Iterations: 10, Alpha: 1, PairsAfter: 10, Penalty: penalty, Hints: 3, Workers: 3, Shared: shared}
			testSearch(t, search, board)

			search.Shape = true
			testSearch(t, search, board)
		}
	}
}

func timeout(t *testing.T, duration time.Duration) context.Context {
	ctx, cancel := context.WithTimeout(t.Context(), duration)
	t.Cleanup(cancel)
	return ctx
}

func testSearch(t *testing.T, search Params, board chaingame.Game) {
	for _, duration := range []time.Duration{0, 50 * time.Millisecond} {
		initial := board.Clone()
		game, playouts := search.Search(timeout(t, duration), initial)

		if playouts < int64(search.Workers) {
			t.Errorf("%v shared %v: every worker should play, got %d games", duration, search.Shared, playouts)
		}

		checkGame(t, initial, game)
	}
}

// checkGame plays a game from the initial state.
func checkGame(t *testing.T, initial chaingame.Game, game mcs.Decision) {
	t.Helper()

	state, score := initial.Clone(), 0.0
	for _, move := range game.Moves {
		score += state.Rules.Move(len(move))
		state = state.Remove(move)
	}

	if left := len(state.Tiles()); left != 0 {
		t.Errorf("the game isn't over, %d moves left", left)
	}
	if score += state.Score(); score != game.Score {
		t.Errorf("announced %g, replayed %g", game.Score, score)
	}
}

// A polished game is still a game, at least as good as before.
func TestParams_Polish(t *testing.T) {
	board := newTestWorker().start
	initial := chaingame.Game{Board: board, Histogram: board.Histogram(), Rules: samegame.Rules{}}

	search := Params{Level: 1, Iterations: 20, Alpha: 1, PairsAfter: 10, Penalty: 4, Workers: 3}
	game, _ := search.Search(timeout(t, 0), initial)
	before := game.String()

	better, playouts := search.Polish(timeout(t, 200*time.Millisecond), initial, game)
	checkGame(t, initial, better)

	if better.Score <= game.Score || playouts == 0 {
		t.Errorf("%d games didn't improve %g", playouts, game.Score)
	}
	if game.String() != before {
		t.Error("the initial game has been modified")
	}
}

func TestLargestColor(t *testing.T) {
	board := chaingame.NewGame(2, 6, samegame.Rules{})
	board.Load([]string{"RRGRRB", "GGGRBB"})

	// Without the 4 green blocks, the 5 red ones make a single tile.
	green := board.TileAt(1, 0)
	red := board.Board.Clone().Remove(green).TileAt(1, 0)
	if len(green) != 4 || len(red) != 5 {
		t.Fatalf("wanted tiles of 4 and 5 blocks, got %v and %v", green, red)
	}

	moves := []chaingame.Tile{green, red}
	for n, want := range map[int]chaingame.Color{0: chaingame.NoColor, 1: chaingame.Green, 2: chaingame.Red} {
		if got := largestColor(board.Board.Clone(), moves[:n]); got != want {
			t.Errorf("%d moves: wanted %v, got %v", n, want, got)
		}
	}
}

func newTestWorker() *worker {
	board := chaingame.NewGame(15, 15, samegame.Rules{})

	// Always the same board, to compare benchmarks.
	rng := rand.New(rand.NewSource(1))
	for _, row := range board.Board {
		for j := range row {
			row[j] = chaingame.Color(1 + rng.Intn(5))
		}
	}

	s := &searcher{Params: Params{Level: 1, Iterations: 100, Alpha: 1, PairsAfter: 10, Penalty: math.Inf(1)}, start: board.Board, rules: board.Rules, taboo: 1}
	s.bound.Store(math.Float64bits(math.Inf(-1)))

	return &worker{searcher: s, board: s.start.Clone(), rollouts: make([]rollout, 2), policies: make([]policy, 2)}
}

// Once the buffers have grown, playing doesn't allocate.
func TestWorker_Allocations(t *testing.T) {
	w := newTestWorker()

	var blank policy
	w.search(1, &blank) // grows the buffers

	pol, game := &w.policies[1], &w.rollouts[0]
	if allocs := testing.AllocsPerRun(200, func() { w.playout(pol, game) }); allocs != 0 {
		t.Errorf("a playout allocates %g times", allocs)
	}
}

func BenchmarkSearch(b *testing.B) {
	w := newTestWorker()

	var blank policy
	b.ReportAllocs()
	for b.Loop() {
		w.search(1, &blank) // 100 playouts and as many adaptations
	}
}

// At level 1, several games can be played before each learning step.
func TestWorker_searchPlayouts(t *testing.T) {
	for playouts, want := range map[int]int64{0: 100, 1: 100, 4: 400} {
		w := newTestWorker()
		w.Playouts = playouts

		var blank policy
		w.search(1, &blank)

		if w.playouts != want {
			t.Errorf("%d playouts per step: wanted %d games, got %d", playouts, want, w.playouts)
		}
	}
}
