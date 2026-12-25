// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements Nested Rollout Policy Adaptation (NRPA) for samegame.
// see [2011 Rosin], Nested Rollout Policy Adaptation for Monte Carlo Tree Search
// and [2016 Cazenave], Nested Rollout Policy Adaptation with Selective Policies.

package mcs

import (
	"math"
	"math/rand"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"mcs/games/samegame"
	"mcs/pkg/chaingame"
)

// NRPA holds the parameters of a search.
type NRPA struct {
	Level      int     // nesting level, a search plays Iterations^Level games
	Iterations int     // iterations per level
	Alpha      float64 // learning rate

	// Tiles of the taboo color, the most frequent one at the start, are only
	// played when there's nothing else, except pairs after PairsAfter moves.
	PairsAfter int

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
}

func (r *rollout) reset() {
	r.played, r.score = false, 0
	r.blocks, r.ends = r.blocks[:0], r.ends[:0]
	r.codes, r.starts, r.chosen = r.codes[:0], append(r.starts[:0], 0), r.chosen[:0]
}

// moves returns an independent copy of the moves of the game.
func (r *rollout) moves() MoveSequence {
	moves := make(MoveSequence, len(r.ends))

	start := 0
	for i, end := range r.ends {
		moves[i] = samegame.Move(slices.Clone(r.blocks[start:end]))
		start = end
	}
	return moves
}

type searcher struct {
	NRPA

	start chaingame.Board
	taboo chaingame.Color
	done  <-chan struct{}

	bound    atomic.Uint64 // score of the best game, as float64 bits
	mutex    sync.Mutex
	best     Decision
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
func (n NRPA) Search(initial GameState, duration time.Duration) (Decision, int64) {
	done := make(chan struct{})
	time.AfterFunc(duration, func() { close(done) })

	board := samegame.SameBoard(initial)

	s := searcher{NRPA: n, start: board.Board, done: done}
	s.bound.Store(math.Float64bits(math.Inf(-1)))

	max := 0.0
	for color := chaingame.NoColor + 1; color < chaingame.AllColors; color++ {
		if count := board.Histogram[color]; count > max {
			s.taboo, max = color, count
		}
	}

	var wg sync.WaitGroup
	for range n.Workers {
		wg.Go(func() {
			w := worker{
				searcher: &s,
				board:    s.start.Clone(),
				rollouts: make([]rollout, s.Level+1),
				policies: make([]policy, s.Level+1),
			}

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

func (s *searcher) over() bool {
	select {
	case <-s.done:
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
		s.best = Decision{score: r.score, moves: r.moves()}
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
	legal   chaingame.Tiles
	weights []float64
	deltas  []float64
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

	pol := &w.policies[level]
	pol.copyFrom(parent)

	best.played = false
	for i := range w.Iterations {
		if i > 0 && w.over() {
			break
		}

		if r := w.search(level-1, pol); !best.played || r.score >= best.score {
			*best, *r = *r, *best // keep the game, hand the buffers over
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

	for {
		w.selectLegal(board, w.tiler.Tiles(board), len(r.chosen))
		if len(w.legal) == 0 {
			break
		}

		w.weights = w.weights[:0]

		sum := 0.0
		for _, tile := range w.legal {
			code := moveCode(board, tile)
			r.codes = append(r.codes, code)

			sum += math.Exp(pol.weight(code))
			w.weights = append(w.weights, sum)
		}
		r.starts = append(r.starts, len(r.codes))

		i, _ := slices.BinarySearch(w.weights, rand.Float64()*sum)
		i = min(i, len(w.legal)-1)

		// The tile belongs to the tiler: its blocks are copied before the next ply.
		tile := w.legal[i]
		r.blocks = append(r.blocks, tile...)
		r.ends = append(r.ends, len(r.blocks))
		r.chosen = append(r.chosen, i)
		r.score += samegame.Move(tile).Score()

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
	r.score += samegame.EndScore(float64(left))

	r.played = true
	w.playouts++
}

// moveCode identifies a move for the policy. 0 is reserved.
func moveCode(board chaingame.Board, tile chaingame.Tile) uint64 {
	if code := board.Hash(tile); code != 0 {
		return code
	}
	return 1
}

func tileColor(board chaingame.Board, tile chaingame.Tile) chaingame.Color {
	return board[tile[0].Row()][tile[0].Column()]
}

// selectLegal applies the taboo color rule to the tiles of a position.
func (w *worker) selectLegal(board chaingame.Board, tiles chaingame.Tiles, ply int) {
	taboos := 0
	for _, tile := range tiles {
		if tileColor(board, tile) == w.taboo {
			taboos++
		}
	}

	w.legal = w.legal[:0]
	for _, tile := range tiles {
		// Once the taboo color is down to a single tile, it's free to go.
		if taboos > 1 && tileColor(board, tile) == w.taboo && (len(tile) != 2 || ply <= w.PairsAfter) {
			continue
		}
		w.legal = append(w.legal, tile)
	}

	if len(w.legal) == 0 {
		w.legal = append(w.legal, tiles...)
	}
}
