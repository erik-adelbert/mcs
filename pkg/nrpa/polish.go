// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package nrpa

import (
	"math/rand"
	"sync"
	"time"

	"mcs/pkg/chaingame"
	"mcs/pkg/mcs"
)

// Polish improves a game played from the initial state: it keeps the first
// moves, up to a random one, searches how to play the rest and starts again from
// the best game, until the duration has elapsed. It returns this game with the
// number of games played.
//
// The taboo color is the one of the largest tile of the game, unless Taboo names
// another one.
//
// Each worker runs its own searches. A game as good as the best one replaces it,
// to get away from it little by little.
func (p Params) Polish(initial chaingame.Game, game mcs.Decision, duration time.Duration) (mcs.Decision, int64) {
	done := make(chan struct{})
	time.AfterFunc(duration, func() { close(done) })

	board := initial.Board

	var (
		mutex    sync.Mutex
		wg       sync.WaitGroup
		best     = game.Clone() // its moves are replaced, never modified
		playouts int64
	)

	if len(best.Moves) == 0 {
		return best, 0
	}

	for range p.Workers {
		wg.Go(func() {
			w := newWorker(nil, board, p.Level)
			storage := board.Clone()

			var blank policy
			for first := true; first || !over(done); first = false {
				mutex.Lock()
				moves := best.Moves
				mutex.Unlock()

				cut := rand.Intn(len(moves))

				rest := p
				rest.PairsAfter -= cut // counts from the start of the game
				if p.Taboo == chaingame.NoColor {
					rest.Taboo = largestColor(board.CopyTo(storage), moves)
				}

				start, score := board.CopyTo(storage), 0.0
				for _, move := range moves[:cut] {
					start = start.Remove(move)
					score += initial.Rules.Move(len(move))
				}

				w.searcher = newSearcher(rest, start, initial.Rules, done)

				r := w.search(p.Level, &blank)
				score += r.score

				mutex.Lock()
				if score >= best.Score {
					best = mcs.Decision{Moves: append(moves[:cut:cut], r.moves()...), Score: score}
				}
				mutex.Unlock()
			}

			mutex.Lock()
			playouts += w.playouts
			mutex.Unlock()
		})
	}
	wg.Wait()

	return best, playouts
}

// largestColor plays a game on the board and returns the color of its largest
// tile.
func largestColor(board chaingame.Board, moves []chaingame.Tile) (color chaingame.Color) {
	largest := 0
	for _, tile := range moves {
		if len(tile) > largest {
			largest, color = len(tile), board.TileColor(tile)
		}

		board = board.Remove(tile)
	}
	return color
}
