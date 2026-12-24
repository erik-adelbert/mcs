// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package chaingame

import (
	"math/bits"
	"math/rand"
)

// A Tiler picks tiles from boards, labeling them in a Hoshen–Kopelman manner
// like Board.ColorTiles does. It only labels the tiles of the color to be
// played and reuses its buffers from one board to the next, which suits the
// inner loop of playouts. The zero value is ready to use. A Tiler must not be
// shared between goroutines.
type Tiler struct {
	labels []int // label of each cell, 0 when not of the labeled color
	parent []int // union-find forest of the labels
	size   []int // number of blocks of each tile
	end    []int // where the next block of each tile goes

	blocks []block // storage of all the tiles
	tiles  Tiles
}

// RandomTile chooses a color among those which can be played, avoiding the
// taboo one if possible, then one of its tiles. Both choices are uniform. It
// returns nil when there is no move left. The tile is only valid until the next
// call.
func (t *Tiler) RandomTile(b Board, taboo Color) Tile {
	colors := playable(b)
	if others := colors &^ (1 << taboo); others != 0 {
		colors = others
	}
	if colors == 0 {
		return nil
	}

	for range rand.Intn(bits.OnesCount(colors)) {
		colors &= colors - 1 // drop the lowest color
	}
	tiles := t.colorTiles(b, Color(bits.TrailingZeros(colors)))

	return tiles[rand.Intn(len(tiles))]
}

// Tiles lists all the tiles of at least two blocks. They are only valid until
// the next call.
func (t *Tiler) Tiles(b Board) Tiles {
	return t.colorTiles(b, AllColors)
}

// playable returns the set of the colors which have a tile of at least two
// blocks, one bit per color.
func playable(b Board) (colors uint) {
	for r, row := range b {
		for c, color := range row {
			if color == NoColor {
				continue
			}
			if (c > 0 && row[c-1] == color) || (r > 0 && b[r-1][c] == color) {
				colors |= 1 << color
			}
		}
	}
	return
}

// colorTiles lists the tiles of a color, or of every color with AllColors.
func (t *Tiler) colorTiles(b Board, color Color) Tiles {
	t.grow(b.Len())
	t.collect(b, t.label(b, color))

	return t.tiles
}

func (t *Tiler) grow(n int) {
	if n <= len(t.labels) {
		return
	}
	t.labels = make([]int, n)
	t.parent = make([]int, n+1)
	t.size = make([]int, n+1)
	t.end = make([]int, n+1)
	t.blocks = make([]block, n)
}

// label flags every block of a color, or of every color with AllColors, with the
// label of its tile and returns the number of labels used.
func (t *Tiler) label(b Board, color Color) (labels int) {
	h, w := b.Dims()

	for r := range h {
		for c := range w {
			i, own := r*w+c, b[r][c]

			if own == NoColor || (color != AllColors && own != color) {
				t.labels[i] = 0
				continue
			}

			north := r > 0 && b[r-1][c] == own
			west := c > 0 && b[r][c-1] == own

			switch {
			case north && west:
				x, y := t.find(t.labels[i-w]), t.find(t.labels[i-1])
				x, y = min(x, y), max(x, y)
				t.parent[y] = x
				t.labels[i] = x
			case north:
				t.labels[i] = t.labels[i-w]
			case west:
				t.labels[i] = t.labels[i-1]
			default:
				labels++
				t.parent[labels] = labels
				t.labels[i] = labels
			}
		}
	}
	return
}

// find implements union-find with path halving.
func (t *Tiler) find(x int) int {
	for t.parent[x] != x {
		t.parent[x] = t.parent[t.parent[x]]
		x = t.parent[x]
	}
	return x
}

// collect stores the blocks of each tile contiguously, then lists the tiles of
// at least two blocks.
func (t *Tiler) collect(b Board, labels int) {
	h, w := b.Dims()
	cells := t.labels[:h*w]

	clear(t.size[:labels+1])
	for i, label := range cells {
		if label != 0 {
			cells[i] = t.find(label)
			t.size[cells[i]]++
		}
	}

	next := 0
	for label := 1; label <= labels; label++ {
		t.end[label] = next
		next += t.size[label]
	}

	for i, label := range cells {
		if label != 0 {
			t.blocks[t.end[label]] = newBlock(i/w, i%w)
			t.end[label]++
		}
	}

	t.tiles = t.tiles[:0]
	for label := 1; label <= labels; label++ {
		if size, end := t.size[label], t.end[label]; size > 1 {
			t.tiles = append(t.tiles, Tile(t.blocks[end-size:end:end]))
		}
	}
}
