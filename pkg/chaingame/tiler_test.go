package chaingame

import (
	"math/rand"
	"reflect"
	"testing"
)

// A reused Tiler is compared with a naive flood fill on boards of many sizes.
func TestTiler_ColorTiles(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	var tiler Tiler

	for n := range 2000 {
		board := randomBoard(rng)
		tiles := tiler.ColorTiles(board)

		for color, group := range tiles {
			for _, tile := range group {
				for _, x := range tile {
					if board[x.r][x.c] != color {
						t.Fatalf("board #%d: block %v isn't %v", n, x, color)
					}
				}
			}
		}

		got, want := canonical(tiles.Tiles(AllColors)), canonical(floodFill(board))
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("board #%d %v:\nwanted %v\ngot    %v", n, board, want, got)
		}
	}
}
