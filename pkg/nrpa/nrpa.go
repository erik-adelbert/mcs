// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package nrpa implements Nested Rollout Policy Adaptation, a search which learns
// how to play while it plays. It follows the rules of the game it's given, but
// its hints and its way to keep a color for the end were tuned for samegame.
// see [2011 Rosin], Nested Rollout Policy Adaptation for Monte Carlo Tree Search
// and [2016 Cazenave], Nested Rollout Policy Adaptation with Selective Policies.
package nrpa

import (
	"math"
	"math/rand"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"mcs/pkg/chaingame"
	"mcs/pkg/mcs"
)

// Params holds the parameters of a search.
type Params struct {
	Level      int     // nesting level, a search plays Playouts * Iterations^Level games
	Iterations int     // iterations per level
	Playouts   int     // games played at level 1 before learning from the best, at least 1
	Alpha      float64 // learning rate

	// Tiles of the taboo color are only played when there's nothing else, except
	// pairs after PairsAfter moves. It's the most frequent color at the start,
	// the first one of them when several are, unless Taboo names another one.
	PairsAfter int
	Taboo      chaingame.Color

	// Penalty is what this rule takes from the weights of the tiles it forbids.
	// With +Inf they are removed, with less the search can learn to play them
	// anyway, and with 0 there's no rule.
	Penalty float64

	// Hints scales what the search knows of good moves before it starts, learned
	// from solved random boards: see hint. With 0 it starts from nothing.
	Hints float64

	// Shape adds hints about what surrounds the tiles. They tell good moves better
	// but slow the search down, and are left out on boards of more than 16 rows.
	Shape bool

	Workers int // searches run side by side

	// When Shared, the workers serve a single search: they run its iterations
	// side by side and adapt the same policy. Otherwise each worker runs its own
	// searches.
	Shared bool
}

// rollout is a game, with what's needed to learn from it. Everything is stored
// in flat buffers which are reused from one game to the next.
type rollout struct {
	played bool
	score  float64

	blocks chaingame.Tile // blocks of the moves, one move after the other
	ends   []int          // end of each move in blocks

	codes  []uint64 // codes of the legal moves, one ply after the other
	starts []int    // start of each ply in codes, and the end of the last one
	chosen []int    // index of the move played at each ply, among its legal ones

	biases []float64 // what the taboo rule adds to the weight of each legal move
}

func (r *rollout) reset() {
	r.played, r.score = false, 0
	r.blocks, r.ends = r.blocks[:0], r.ends[:0]
	r.codes, r.starts, r.chosen = r.codes[:0], append(r.starts[:0], 0), r.chosen[:0]
	r.biases = r.biases[:0]
}

// moves returns an independent copy of the moves of the game.
func (r *rollout) moves() []chaingame.Tile {
	moves := make([]chaingame.Tile, len(r.ends))

	start := 0
	for i, end := range r.ends {
		moves[i] = slices.Clone(r.blocks[start:end])
		start = end
	}
	return moves
}

type searcher struct {
	Params

	start chaingame.Board
	rules chaingame.Rules
	taboo chaingame.Color
	done  <-chan struct{}

	bound    atomic.Uint64 // score of the best game, as float64 bits
	mutex    sync.Mutex
	best     mcs.Decision
	playouts int64

	shared sharedSearch // protected by mutex
}

// sharedSearch is the top level of a search served by all the workers.
type sharedSearch struct {
	policy     policy
	best       rollout
	iterations int // completed so far
	generation int // incremented each time the search starts over
	deltas     []float64
}

// Search plays games from the initial state until the duration has elapsed and
// returns the best one with the number of games played. Searches are run one
// after the other, each starting from a blank policy.
func (p Params) Search(initial chaingame.Game, duration time.Duration) (mcs.Decision, int64) {
	done := make(chan struct{})
	time.AfterFunc(duration, func() { close(done) })

	s := newSearcher(p, initial.Board, initial.Rules, done)

	var wg sync.WaitGroup
	for range p.Workers {
		wg.Go(func() {
			w := newWorker(s, s.start, s.Level)

			// At least one game, however short the duration.
			var blank policy
			for first := true; first || !s.over(); first = false {
				if s.Shared && s.Level > 0 {
					w.serve()
				} else {
					w.search(s.Level, &blank)
				}
			}

			s.mutex.Lock()
			s.playouts += w.playouts
			s.mutex.Unlock()
		})
	}
	wg.Wait()

	return s.best, s.playouts
}

// newSearcher prepares the search of a board.
func newSearcher(p Params, board chaingame.Board, rules chaingame.Rules, done <-chan struct{}) *searcher {
	s := &searcher{Params: p, start: board, rules: rules, taboo: p.Taboo, done: done}
	s.bound.Store(math.Float64bits(math.Inf(-1)))

	if h, w := board.Dims(); h > maxRows || w > maxColumns {
		s.Shape = false
	}

	if s.taboo == chaingame.NoColor {
		most, counts := 0, board.Histogram()
		for color := chaingame.NoColor + 1; color < chaingame.AllColors; color++ {
			if counts[color] > most {
				s.taboo, most = color, counts[color]
			}
		}
	}

	return s
}

func (s *searcher) over() bool {
	return over(s.done)
}

func over(done <-chan struct{}) bool {
	select {
	case <-done:
		return true
	default:
		return false
	}
}

// record keeps the best game found by any worker.
func (s *searcher) record(r *rollout) {
	if r.score <= math.Float64frombits(s.bound.Load()) {
		return // the usual case, without locking
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()

	if r.score > math.Float64frombits(s.bound.Load()) {
		s.best = mcs.Decision{Score: r.score, Moves: r.moves()}
		s.bound.Store(math.Float64bits(r.score))
	}
}

// worker owns the buffers of one goroutine: once they have grown, playing and
// learning don't allocate.
type worker struct {
	*searcher

	board    chaingame.Board // storage of the board being played
	rollouts []rollout       // game played at level 0, best game of the others
	policies []policy        // policy of each level but 0
	playouts int64

	tiler   chaingame.Tiler
	legal   []int     // indexes of the tiles which can be played
	biases  []float64 // what the taboo rule and the hints add to their weights
	weights []float64
	deltas  []float64

	position chaingame.Board              // board being played
	left     [chaingame.AllColors + 1]int // blocks left of each color, and of all of them
	shapes   shapes                       // the same board, for the shape hints
}

// newWorker allocates the buffers to play from boards at most as large as board.
func newWorker(s *searcher, board chaingame.Board, level int) *worker {
	return &worker{
		searcher: s,
		board:    board.Clone(),
		rollouts: make([]rollout, level+1),
		policies: make([]policy, level+1),
	}
}

// search is the recursive part of NRPA: it adapts its own copy of the policy
// toward the best game returned by the searches one level below. The returned
// game is only valid until the next search at this level.
func (w *worker) search(level int, parent *policy) *rollout {
	best := &w.rollouts[level]

	if level == 0 {
		w.playout(parent, best)
		w.record(best)
		return best
	}

	// Playing several games before learning makes for a steadier policy, see
	// Cazenave, Sevestre and Toulemont, Stabilized NRPA.
	tries := 1
	if level == 1 {
		tries = max(w.Playouts, 1)
	}

	pol := &w.policies[level]
	pol.copyFrom(parent)

	best.played = false
	for i := range w.Iterations {
		if i > 0 && w.over() {
			break
		}

		for range tries {
			if r := w.search(level-1, pol); !best.played || r.score >= best.score {
				*best, *r = *r, *best // keep the game, hand the buffers over
			}
		}
		w.deltas = pol.adapt(best, w.Alpha, w.deltas)
	}

	return best
}

// serve runs one iteration of the shared search: a search one level below the
// top, from a copy of the shared policy, which is then adapted toward the best
// game of the shared search. The other workers adapt it in the meantime, so the
// copy lags behind by a few iterations.
func (w *worker) serve() {
	s, top := w.searcher, &w.policies[w.Level]

	s.mutex.Lock()
	generation := s.shared.generation
	top.copyFrom(&s.shared.policy)
	s.mutex.Unlock()

	r := w.search(w.Level-1, top)

	s.mutex.Lock()
	defer s.mutex.Unlock()

	shared := &s.shared
	if generation != shared.generation {
		return // the search has started over since
	}

	if !shared.best.played || r.score >= shared.best.score {
		shared.best, *r = *r, shared.best // keep the game, hand the buffers over
	}
	shared.deltas = shared.policy.adapt(&shared.best, w.Alpha, shared.deltas)

	if shared.iterations++; shared.iterations >= w.Iterations {
		// Start over from a blank policy.
		shared.policy.clear()
		shared.best.played = false
		shared.iterations = 0
		shared.generation++
	}
}

// playout plays a game to its end, drawing each move with a probability
// proportional to the exponential of its weight.
func (w *worker) playout(pol *policy, r *rollout) {
	board := w.start.CopyTo(w.board)
	r.reset()
	w.count(board)

	for {
		w.position = board
		if w.Shape && w.Hints != 0 {
			w.shapes.load(board)
		}
		tiles := w.tiler.Tiles(board)
		w.selectLegal(tiles, w.tiler.Colors(), len(r.chosen))
		if len(w.legal) == 0 {
			break
		}

		w.weights = w.weights[:0]

		sum := 0.0
		hashes := w.tiler.Hashes()
		for n, k := range w.legal {
			code := max(hashes[k], 1) // 0 is reserved by the policy
			r.codes = append(r.codes, code)

			sum += math.Exp(pol.weight(code) + w.biases[n])
			w.weights = append(w.weights, sum)
		}
		r.starts = append(r.starts, len(r.codes))
		r.biases = append(r.biases, w.biases...)

		i, _ := slices.BinarySearch(w.weights, rand.Float64()*sum)
		i = min(i, len(w.legal)-1)

		// The tile belongs to the tiler: its blocks are copied before the next ply.
		tile := tiles[w.legal[i]]
		r.blocks = append(r.blocks, tile...)
		r.ends = append(r.ends, len(r.blocks))
		r.chosen = append(r.chosen, i)
		r.score += w.rules.Move(len(tile))

		w.left[w.tiler.Colors()[w.legal[i]]] -= len(tile)
		w.left[chaingame.AllColors] -= len(tile)
		board = board.Remove(tile)
	}

	left := 0
	for _, row := range board {
		for _, color := range row {
			if color != chaingame.NoColor {
				left++
			}
		}
	}
	r.score += w.rules.End(left, board.Cap())

	r.played = true
	w.playouts++
}

// count counts the blocks of each color on the board.
func (w *worker) count(board chaingame.Board) {
	clear(w.left[:])

	for _, row := range board {
		for _, color := range row {
			if color != chaingame.NoColor {
				w.left[color]++
				w.left[chaingame.AllColors]++
			}
		}
	}
}

// hint is the bias of a tile the taboo rule doesn't hold back. Good games put
// off the tiles which move no other block and, when the taboo color has other
// tiles, its pairs. At the end, they are quick to play the last tile of a color.
//
// The weights were fitted to the moves NRPA played on 1,000 random boards, as in
// Cazenave's "Learning a Prior for Monte Carlo Search by Replaying Solutions to
// Combinatorial Problems". The problems of the assets weren't among them.
func (w *worker) hint(tile chaingame.Tile, color chaingame.Color, taboos int) (bias float64) {
	pair, still, last := -0.4, -0.4, 1.05
	switch left := w.left[chaingame.AllColors]; {
	case left > 150:
		pair, still, last = -1.2, -1.1, 0
	case left > 75:
		pair, still, last = -1.35, -1.4, 0
	}

	switch {
	case color == w.taboo && taboos > 1:
		bias = pair
	case color != w.taboo && len(tile) == w.left[color]:
		bias = last
	}

	for _, block := range tile {
		if block.Row() == 0 {
			continue
		}
		if above := w.position[block.Row()-1][block.Column()]; above != chaingame.NoColor && above != color {
			return bias // this block falls
		}
	}
	return bias + still
}

// selectLegal applies the taboo color rule to the tiles of a position: it lists
// the indexes of the ones which can be played, and what the rule and the hints
// add to their weights.
func (w *worker) selectLegal(tiles chaingame.Tiles, colors []chaingame.Color, ply int) {
	taboos := 0
	for _, color := range colors {
		if color == w.taboo {
			taboos++
		}
	}

	removed := math.IsInf(w.Penalty, 1)

	w.legal, w.biases = w.legal[:0], w.biases[:0]
	for i, tile := range tiles {
		bias := 0.0

		// Once the taboo color is down to a single tile, it's free to go.
		if taboos > 1 && colors[i] == w.taboo && (len(tile) != 2 || ply <= w.PairsAfter) {
			if removed {
				continue
			}
			bias = -w.Penalty
		}

		if w.Hints != 0 && bias == 0 {
			if w.Shape {
				bias = w.Hints * w.shapeHint(tile, w.tiler.Hashes()[i], colors[i], taboos)
			} else {
				bias = w.Hints * w.hint(tile, colors[i], taboos)
			}
		}

		w.legal, w.biases = append(w.legal, i), append(w.biases, bias)
	}

	if len(w.legal) == 0 {
		for i := range tiles {
			w.legal, w.biases = append(w.legal, i), append(w.biases, 0)
		}
	}
}
