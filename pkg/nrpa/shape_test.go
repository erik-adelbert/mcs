package nrpa

import (
	"math/rand"
	"testing"

	"github.com/erik-adelbert/mcs/games/samegame"
	"github.com/erik-adelbert/mcs/pkg/chaingame"
)

// Shapes are checked against blocks which fall one by one.
func TestShapes_features(t *testing.T) {
	const rows, cols = 9, 11

	board := chaingame.NewGame(rows, cols, samegame.Rules{})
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

// The biases which are remembered must be the ones computed again.
func TestWorker_shapeHint(t *testing.T) {
	board := chaingame.NewGame(9, 11, samegame.Rules{})
	board.Randomize(chaingame.Red, chaingame.Green, chaingame.Blue, chaingame.Yellow)

	search := newSearcher(Params{Taboo: chaingame.Red}, board.Board, samegame.Rules{}, make(chan struct{}))
	w := newWorker(search, board.Board, 1)

	known := 0
	for range 200 {
		w.position = board.Board.Clone()
		w.count(w.position)
		for {
			tiles := w.tiler.Tiles(w.position)
			if len(tiles) == 0 {
				break
			}

			w.shapes.load(w.position)
			colors := w.tiler.Colors()
			stage := uint64(2)
			if w.left[chaingame.AllColors] > 75 {
				stage = 1
			}
			for i, tile := range tiles {
				code := w.tiler.Hashes()[i]
				entry, key := w.shapes.remembered(len(w.position), tile, code, uint64(w.taboo)<<8|stage)
				if entry.key == key {
					known++
				}
				got := w.shapeHint(tile, code, colors[i], 2)

				*entry = memory{}
				want := w.shapeHint(tile, code, colors[i], 2)

				if got != want {
					t.Fatalf("tile %v: wanted %v, got %v on\n%v", tile, want, got, w.position)
				}
			}

			i := rand.Intn(len(tiles))
			w.left[colors[i]] -= len(tiles[i])
			w.left[chaingame.AllColors] -= len(tiles[i])
			w.position = w.position.Remove(tiles[i])
		}
	}
	if known == 0 {
		t.Error("nothing was remembered")
	}
}

func BenchmarkShapes_features(b *testing.B) {
	board := chaingame.NewGame(15, 15, samegame.Rules{})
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
