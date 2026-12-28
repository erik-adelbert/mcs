// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mcs

import (
	"math/rand"
	"sync"
	"time"

	"mcs/games/samegame"
	"mcs/pkg/chaingame"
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
func (n NRPA) Polish(initial GameState, game Decision, duration time.Duration) (Decision, int64) {
	done := make(chan struct{})
	time.AfterFunc(duration, func() { close(done) })

	board := samegame.SameBoard(initial).Board

	var (
		mutex    sync.Mutex
		wg       sync.WaitGroup
		best     = game.Clone() // its moves are replaced, never modified
		playouts int64
	)

	if best.Moves().Len() == 0 {
		return best, 0
	}

	for range n.Workers {
		wg.Go(func() {
			w := newWorker(nil, board, n.Level)
			storage := board.Clone()

			var blank policy
			for first := true; first || !over(done); first = false {
				mutex.Lock()
				moves := best.moves
				mutex.Unlock()

				cut := rand.Intn(len(moves))

				rest := n
				rest.PairsAfter -= cut // counts from the start of the game
				if n.Taboo == chaingame.NoColor {
					rest.Taboo = largestColor(board.CopyTo(storage), moves)
				}

				start, score := board.CopyTo(storage), 0.0
				for _, move := range moves[:cut] {
					start = start.Remove(chaingame.Tile(move))
					score += samegame.Move(move).Score()
				}

				w.searcher = newSearcher(rest, start, done)

				r := w.search(n.Level, &blank)
				score += r.score

				mutex.Lock()
				if score >= best.score {
					best = Decision{moves: append(moves[:cut:cut], r.moves()...), score: score}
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
func largestColor(board chaingame.Board, moves MoveSequence) (color chaingame.Color) {
	largest := 0
	for _, move := range moves {
		tile := chaingame.Tile(move)

		if len(tile) > largest {
			largest, color = len(tile), samegame.SameBoard{Board: board}.TileColor(tile)
		}

		board = board.Remove(tile)
	}
	return color
}
