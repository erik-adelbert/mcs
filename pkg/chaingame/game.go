// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package chaingame plays board games like samegame or clickomania: groups of
// blocks of the same color are removed, the others fall in their place. These
// games only differ by their Rules, which say what moves and results are worth.
package chaingame

import (
	"maps"
	"slices"
	"strings"
)

// Rules score a game.
type Rules interface {
	// Move returns the score of removing a tile of n blocks.
	Move(n int) float64

	// End returns what is added to the score of a finished game, with left
	// blocks remaining on a board made for size blocks.
	End(left, size int) float64
}

// A Game is a position: a board with the histogram of its colors, and the rules
// it's played by. Keeping the histogram up to date is much faster than counting
// the blocks when they are needed.
type Game struct {
	Board
	Histogram
	Rules Rules
}

// NewGame returns a game on an empty board of h rows and w columns.
func NewGame(h, w int, rules Rules) Game {
	return Game{NewBoard(h, w), make(Histogram, int(AllColors)), rules}
}

// Clone returns an independent copy of a game.
func (g Game) Clone() Game {
	histo := make(Histogram, int(AllColors))
	maps.Copy(histo, g.Histogram)

	return Game{g.Board.Clone(), histo, g.Rules}
}

// Load the board from strings and initializes its histogram.
func (g Game) Load(buf []string) {
	g.Board.Load(buf)
	g.count()
}

// Randomize the board, see Board.Randomize.
func (g Game) Randomize(list ...Color) {
	g.Board.Randomize(list...)
	g.count()
}

func (g Game) count() {
	clear(g.Histogram)
	maps.Copy(g.Histogram, g.Board.Histogram())
}

// Moves returns the tiles which can be removed.
func (g Game) Moves() ColorTiles {
	return g.ColorTiles()
}

// Remove plays a tile and returns the position which follows. The game is
// modified: play on a clone to keep it.
func (g Game) Remove(t Tile) Game {
	color := g.TileColor(t)

	if n := g.Histogram[color] - float64(len(t)); n == 0 {
		delete(g.Histogram, color)
	} else {
		g.Histogram[color] = n
	}

	g.Board = g.Board.Remove(t)

	return g
}

// Score returns what the position adds to the score if the game ends there.
func (g Game) Score() float64 {
	left := 0.0
	for _, count := range g.Histogram {
		left += count
	}
	return g.Rules.End(int(left), g.Cap())
}

// Sample plays a game to its end with random moves chosen by a policy, and
// returns its score and its moves. The game is modified. A goroutine which
// samples repeatedly saves most allocations by reusing the same tiler.
func (g Game) Sample(tiler *Tiler, done <-chan struct{}, policy Policy) (float64, []Tile) {
	taboo := NoColor
	if c, mode := policy(g); mode == PerSampling {
		taboo = c
	}

	var moves []Tile
	var score float64

	for {
		select {
		case <-done:
			return score, moves
		default:
		}

		if c, mode := policy(g); mode == PerMove {
			taboo = c
		}

		tile := tiler.RandomTile(g.Board, taboo)
		if tile == nil {
			return score + g.Score(), moves
		}

		moves = append(moves, slices.Clone(tile)) // the tile belongs to the tiler
		score += g.Rules.Move(len(tile))
		g = g.Remove(tile)
	}
}

// String pretty prints an ansi-colorized board, its memory address and its
// histogram.
func (g Game) String() string {
	var s strings.Builder

	s.WriteString(g.Board.String())
	s.WriteByte('\n')
	s.WriteString(g.Histogram.String())

	return s.String()
}
