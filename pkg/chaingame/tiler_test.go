package chaingame

import (
	"math"
	"math/rand"
	"reflect"
	"testing"
)

// A reused Tiler is compared with a naive flood fill on boards of many sizes.
func TestTiler_colorTiles(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	var tiler Tiler

	for n := range 2000 {
		board := randomBoard(rng)

		var got Tiles
		var colors, want uint
		for color := Red; color < AllColors; color++ {
			for _, tile := range tiler.colorTiles(board, color) {
				for _, x := range tile {
					if board[x.r][x.c] != color {
						t.Fatalf("board #%d: block %v isn't %v", n, x, color)
					}
				}
				got = append(got, append(Tile(nil), tile...))
				colors |= 1 << color
			}
		}

		tiles := floodFill(board)
		for _, tile := range tiles {
			want |= 1 << board[tile[0].r][tile[0].c]
		}

		if !reflect.DeepEqual(canonical(got), canonical(tiles)) {
			t.Fatalf("board #%d %v:\nwanted %v\ngot    %v", n, board, tiles, got)
		}
		if p := playable(board); p != want || p != colors {
			t.Fatalf("board #%d %v: playable colors %b, wanted %b", n, board, p, want)
		}
	}
}

// Colors are drawn uniformly, then tiles of the color, the taboo color only
// when there's no other one.
func TestTiler_RandomTile(t *testing.T) {
	// One red tile, two green ones and a single blue block.
	board := NewBoard(2, 5)
	board.Load([]string{"RRGBG", "GGRRG"})

	var tiler Tiler
	const draws = 30000

	for _, test := range []struct {
		taboo Color
		want  map[Color]float64
	}{
		{NoColor, map[Color]float64{Red: 1. / 2, Green: 1. / 2}},
		{Red, map[Color]float64{Green: 1}},
		{Blue, map[Color]float64{Red: 1. / 2, Green: 1. / 2}},
	} {
		got := make(map[Color]float64)
		for range draws {
			tile := tiler.RandomTile(board, test.taboo)
			got[board[tile[0].r][tile[0].c]] += 1. / draws
		}
		for color := Red; color < AllColors; color++ {
			if math.Abs(got[color]-test.want[color]) > 0.02 {
				t.Errorf("taboo %v: wanted %v, got %v", test.taboo, test.want, got)
				break
			}
		}
	}

	only := NewBoard(1, 2)
	only.Load([]string{"RR"})
	if tile := tiler.RandomTile(only, Red); len(tile) != 2 {
		t.Errorf("the taboo color should be played when it's the only one, got %v", tile)
	}

	for _, rows := range [][]string{{"RG"}, {"  "}} {
		over := NewBoard(1, 2)
		over.Load(rows)
		if tile := tiler.RandomTile(over, NoColor); tile != nil {
			t.Errorf("%q: there's no move, got %v", rows, tile)
		}
	}
}
