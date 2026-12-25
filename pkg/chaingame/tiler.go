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

	colors []Color  // color of each tile
	hashes []uint64 // hash of each tile, see Board.Hash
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
// the next call, like their colors and their hashes.
func (t *Tiler) Tiles(b Board) Tiles {
	return t.colorTiles(b, AllColors)
}

// Colors returns the color of each tile listed by the last call to Tiles.
func (t *Tiler) Colors() []Color {
	return t.colors
}

// Hashes returns the hash of each tile listed by the last call to Tiles, as
// Board.Hash computes it.
func (t *Tiler) Hashes() []uint64 {
	return t.hashes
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
	// four neighbors without checking where it stands. They are made of whole
	// words of 8 cells.
	shift := max(3, bits.Len(uint(w)))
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

	// Colors and hashes are for Tiles only: its tiles aren't all of the same color.
	described := color == AllColors
	t.colors, t.hashes = t.colors[:0], t.hashes[:0]

	// The wanted color in every byte, to tell its cells from the others.
	only := uint64(color) * (^uint64(0) / 0xff)

	for r := range h {
		base := (r + 1) << shift

		// A tile is found by its first block, which has the next one on its right
		// or below it: the tiles of the cells above and on the left are emptied
		// by then. These blocks are searched 8 cells at a time.
		for at := base; at < base+w; at += 8 {
			word, south, east := load8(grid[at:]), load8(grid[at+stride:]), uint64(grid[at+8])

			starts := filled(word) &^ (filled(word^(word>>8|east<<56)) & filled(word^south))
			if color != AllColors {
				starts &^= filled(word ^ only)
			}

			for ; starts != 0; starts &= starts - 1 {
				c := at - base + bits.TrailingZeros64(starts)>>3
				i := base + c

				own := grid[i]
				if own == NoColor {
					continue // taken by a tile of this row since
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

				if described {
					hash := uint64(0)
					for _, x := range blocks[start:n] {
						hash ^= cellHash(x, own)
					}
					t.colors, t.hashes = append(t.colors, own), append(t.hashes, hash)
				}
			}
		}
	}

	return t.tiles
}

// load8 reads 8 cells as a word, the first one in the low byte.
func load8(cells []Color) uint64 {
	_ = cells[7]
	return uint64(cells[0]) | uint64(cells[1])<<8 | uint64(cells[2])<<16 | uint64(cells[3])<<24 |
		uint64(cells[4])<<32 | uint64(cells[5])<<40 | uint64(cells[6])<<48 | uint64(cells[7])<<56
}

// filled flags, with their high bits, the bytes of a word which aren't zero.
// Bytes must be below 0x80, as colors are.
func filled(word uint64) uint64 {
	const lows = ^uint64(0) / 0xff * 0x7f
	return (word + lows) &^ lows
}
