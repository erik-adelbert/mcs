// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements Nested Rollout Policy Adaptation (NRPA) for samegame.
// see [2011 Rosin], Nested Rollout Policy Adaptation for Monte Carlo Tree Search
// and [2016 Cazenave], Nested Rollout Policy Adaptation with Selective Policies.

package mcs

import (
	"maps"
	"math"
	"math/rand"
	"slices"
	"sync"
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

	Workers int // independent searches run side by side
}

// policy maps the code of a move to its weight.
type policy map[uint64]float64

// rollout is a game, with what's needed to learn from it.
type rollout struct {
	score  float64
	moves  MoveSequence
	codes  [][]uint64 // codes of the legal moves of each ply
	chosen []int      // index of the move played at each ply
}

type searcher struct {
	NRPA

	start samegame.SameBoard
	taboo chaingame.Color
	done  <-chan struct{}

	mutex sync.Mutex
	best  Decision
}

// Search plays games from the initial state until the duration has elapsed and
// returns the best one. Each worker runs searches one after the other, each
// starting from a blank policy.
func (n NRPA) Search(initial GameState, duration time.Duration) Decision {
	done := make(chan struct{})
	time.AfterFunc(duration, func() { close(done) })

	s := searcher{NRPA: n, start: samegame.SameBoard(initial), done: done}

	max := 0.0
	for color := chaingame.NoColor + 1; color < chaingame.AllColors; color++ {
		if count := s.start.Histogram[color]; count > max {
			s.taboo, max = color, count
		}
	}

	var wg sync.WaitGroup
	for range n.Workers {
		wg.Go(func() {
			w := worker{searcher: &s}
			// At least one game, however short the duration.
			for first := true; first || !s.over(); first = false {
				w.search(s.Level, policy{})
			}
		})
	}
	wg.Wait()

	return s.best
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
func (s *searcher) record(r rollout) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	if s.best.moves == nil || r.score > s.best.score {
		s.best = Decision{score: r.score, moves: r.moves}
	}
}

// worker owns the buffers of one goroutine.
type worker struct {
	*searcher

	tiler   chaingame.Tiler
	legal   chaingame.Tiles
	weights []float64
}

// search is the recursive part of NRPA: it adapts its own copy of the policy
// toward the best game returned by the searches one level below.
func (w *worker) search(level int, pol policy) rollout {
	if level == 0 {
		r := w.playout(pol)
		w.record(r)
		return r
	}

	pol = maps.Clone(pol)

	var best rollout
	for i := range w.Iterations {
		if i > 0 && w.over() {
			break
		}

		if r := w.search(level-1, pol); best.moves == nil || r.score >= best.score {
			best = r
		}
		pol.adapt(best, w.Alpha)
	}

	return best
}

// playout plays a game to its end, drawing each move with a probability
// proportional to the exponential of its weight.
func (w *worker) playout(pol policy) (r rollout) {
	board := w.start.Clone()
	r.moves = make(MoveSequence, 0, 80)

	for {
		w.selectLegal(board, w.tiler.Tiles(board.Board), len(r.moves))
		if len(w.legal) == 0 {
			break
		}

		codes := make([]uint64, len(w.legal))
		w.weights = w.weights[:0]

		sum := 0.0
		for i, tile := range w.legal {
			codes[i] = board.Hash(tile)
			sum += math.Exp(pol[codes[i]])
			w.weights = append(w.weights, sum)
		}

		i, _ := slices.BinarySearch(w.weights, rand.Float64()*sum)
		i = min(i, len(w.legal)-1)

		// The tile belongs to the tiler: the move needs its own copy.
		move := samegame.Move(slices.Clone(w.legal[i]))
		board = board.Remove(chaingame.Tile(move))

		r.moves = append(r.moves, move)
		r.codes = append(r.codes, codes)
		r.chosen = append(r.chosen, i)
		r.score += move.Score()
	}

	r.score += samegame.State(board).Score()

	return
}

// selectLegal applies the taboo color rule to the tiles of a position.
func (w *worker) selectLegal(board samegame.SameBoard, tiles chaingame.Tiles, ply int) {
	taboos := 0
	for _, tile := range tiles {
		if board.TileColor(tile) == w.taboo {
			taboos++
		}
	}

	w.legal = w.legal[:0]
	for _, tile := range tiles {
		// Once the taboo color is down to a single tile, it's free to go.
		if taboos > 1 && board.TileColor(tile) == w.taboo && (len(tile) != 2 || ply <= w.PairsAfter) {
			continue
		}
		w.legal = append(w.legal, tile)
	}

	if len(w.legal) == 0 {
		w.legal = append(w.legal, tiles...)
	}
}

// adapt raises the weights of the moves of a game and lowers the weights of
// their alternatives in proportion to their probabilities.
func (pol policy) adapt(r rollout, alpha float64) {
	gradient := make(map[uint64]float64)

	for ply, codes := range r.codes {
		sum := 0.0
		for _, code := range codes {
			sum += math.Exp(pol[code])
		}

		gradient[codes[r.chosen[ply]]] += alpha
		for _, code := range codes {
			gradient[code] -= alpha * math.Exp(pol[code]) / sum
		}
	}

	for code, delta := range gradient {
		pol[code] += delta
	}
}
