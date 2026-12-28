package mcs

import (
	"math/rand"
	"testing"

	"mcs/games/samegame"
	"mcs/pkg/chaingame"
)

// Shapes are checked against blocks which fall one by one.
func TestShapes_features(t *testing.T) {
	const rows, cols = 9, 11

	board := samegame.NewSameBoard(rows, cols)
	board.Randomize(chaingame.Red, chaingame.Green, chaingame.Blue, chaingame.Yellow)

	var tiler chaingame.Tiler
	var s shapes

	position, checked := board.Board.Clone(), 0
	for {
		tiles := tiler.Tiles(position)
		if len(tiles) == 0 {
			break
		}

		s.load(position)
		for i, tile := range tiles {
			color := tiler.Colors()[i]
			if got, want := s.features(len(position), tile, color, chaingame.Red), slowFeatures(position, tile, color, chaingame.Red); got != want {
				t.Fatalf("tile %v: wanted %v, got %v on\n%v", tile, want, got, position)
			}
			checked++
		}
		position = position.Remove(tiles[rand.Intn(len(tiles))])
	}
	if checked < 20 {
		t.Errorf("only %d tiles checked", checked)
	}
}

func slowFeatures(board chaingame.Board, tile chaingame.Tile, color, taboo chaingame.Color) (f features) {
	type cell struct{ r, c int }
	gone := make(map[cell]bool)
	for _, b := range tile {
		gone[cell{b.Row(), b.Column()}] = true
	}
	h, w := board.Dims()

	// Where each remaining block lands.
	lands := make(map[cell]cell)
	columns, emptied := 0, 0
	for c := range w {
		holes, blocks := 0, 0
		for r := h - 1; r >= 0; r-- {
			switch {
			case gone[cell{r, c}]:
				holes++
			case board[r][c] != chaingame.NoColor:
				lands[cell{r, c}] = cell{r + holes, c}
				blocks++
				if holes > 0 {
					f[above]++
				}
			}
		}
		if holes > 0 {
			columns++
			if blocks == 0 {
				emptied++
			}
		}
	}
	f[width], f[closed] = columns, emptied

	touch := func(a, b cell) bool {
		dr, dc := a.r-b.r, a.c-b.c
		return dr*dr+dc*dc == 1
	}
	for a, la := range lands {
		for b, lb := range lands {
			if (a.r < b.r || a.r == b.r && a.c < b.c) && board[a.r][a.c] == board[b.r][b.c] {
				k := othersMeet
				if board[a.r][a.c] == taboo {
					k = savedMeet
				}
				switch before, after := touch(a, b), touch(la, lb); {
				case after && !before:
					f[k]++
				case before && !after:
					f[k+1]++
				}
			}
		}
	}

	top, bottom := h, 0
	for a := range gone {
		top, bottom = min(top, a.r), max(bottom, a.r)
	}
	f[height] = bottom - top + 1
	if bottom == h-1 {
		f[floor] = 1
	}

	for b := range lands {
		if board[b.r][b.c] != color {
			continue
		}
		for a := range gone {
			if dr, dc := a.r-b.r, a.c-b.c; dr*dr+dc*dc == 2 || dr*dr+dc*dc == 4 {
				f[near]++
				break
			}
		}
	}
	f[near] = min(f[near], 4)
	return f
}

func BenchmarkShapes_features(b *testing.B) {
	board := samegame.NewSameBoard(15, 15)
	board.Randomize(chaingame.Red, chaingame.Green, chaingame.Blue, chaingame.Yellow, chaingame.Violet)

	var tiler chaingame.Tiler
	var s shapes
	tiles := tiler.Tiles(board.Board)

	for b.Loop() {
		s.load(board.Board)
		for i, tile := range tiles {
			s.features(15, tile, tiler.Colors()[i], chaingame.Red)
		}
	}
}
