// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package chaingame

import (
	"math/bits"
	"math/rand"
)

// A Tiler picks tiles from boards by flood filling them. It can stick to the
// tiles of the color to be played and reuses its buffers from one board to the
// next, which suits the inner loop of playouts. The zero value is ready to use.
// A Tiler must not be shared between goroutines.
type Tiler struct {
	grid   []Color // copy of the board inside empty margins, emptied by the fills
	blocks []block // storage of all the tiles, and queue of the fills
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

// colorTiles lists the tiles of a color, or of every color with AllColors, in
// the order of their first blocks, row after row.
func (t *Tiler) colorTiles(b Board, color Color) Tiles {
	h, w := b.Dims()

	// Rows are stored 2^shift cells apart, which leaves at least one empty cell
	// between two of them, and between empty rows: a cell is compared with its
	// four neighbors without checking where it stands.
	shift := bits.Len(uint(w))
	stride := 1 << shift

	if n := (h + 2) * stride; n > len(t.grid) {
		t.grid = make([]Color, n)
	}
	if h*w > len(t.blocks) {
		t.blocks = make([]block, h*w)
	}

	grid := t.grid[:(h+2)*stride]
	clear(grid)
	for r, row := range b {
		copy(grid[(r+1)<<shift:], row)
	}

	blocks, n := t.blocks, 0
	t.tiles = t.tiles[:0]

	for r := range h {
		base := (r + 1) << shift

		for c := range w {
			i := base + c

			own := grid[i]
			if own == NoColor || (color != AllColors && own != color) {
				continue
			}

			// The tiles of the cells above and on the left have been emptied
			// already: this one can only go on eastward or southward.
			if grid[i+1] != own && grid[i+stride] != own {
				continue // a lone block
			}

			// The blocks of the tile are queued as they are reached and emptied
			// at once, not to be reached twice.
			start := n
			grid[i] = NoColor
			blocks[n] = newBlock(r, c)
			n++

			for head := start; head < n; head++ {
				x := blocks[head]
				j := (int(x.r)+1)<<shift + int(x.c)

				if grid[j-stride] == own {
					grid[j-stride] = NoColor
					blocks[n] = block{x.r - 1, x.c}
					n++
				}
				if grid[j-1] == own {
					grid[j-1] = NoColor
					blocks[n] = block{x.r, x.c - 1}
					n++
				}
				if grid[j+1] == own {
					grid[j+1] = NoColor
					blocks[n] = block{x.r, x.c + 1}
					n++
				}
				if grid[j+stride] == own {
					grid[j+stride] = NoColor
					blocks[n] = block{x.r + 1, x.c}
					n++
				}
			}

			t.tiles = append(t.tiles, Tile(blocks[start:n:n]))
		}
	}

	return t.tiles
}
