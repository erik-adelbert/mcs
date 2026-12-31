// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package chaingame

import (
	"fmt"
	"math/rand"
	"slices"
	"strings"
)

// Board is a row ordered 2D matrix of colored blocks.
// It's a directly addressable regular slice of slices.
type Board [][]Color

// NewBoard allocates storage for a h*w board with row first structure.
func NewBoard(h, w int) Board {

	if h*w == 0 {
		return nil
	}

	if h > maxSide || w > maxSide {
		panic("board: too large")
	}

	board := make([][]Color, h)
	cells := make([]Color, h*w)

	for i := range board {
		board[i], cells = cells[:w], cells[w:]
	}

	h, w = Board(board).Caps()

	return board
}

// Caps returns rows and columns capacities
func (b Board) Caps() (h, w int) {
	d, h, w := len(b), cap(b), 0

	if h == 0 {
		return
	}

	if d == 0 {
		b = b[:1]
	}

	w = cap(b[0]) / h

	return
}

// Cap returns the absolute capacity: a 10x15 board has the same cap as
// a 15x10 board which is 150.
func (b Board) Cap() int {
	h, w := b.Caps()
	return h * w
}

// Clone produces an independent copy. It has the dimensions of the board and
// keeps its capacities.
func (b Board) Clone() Board {
	r, c := b.Caps()

	// Allocate at full capacity, then trim down to the current dimensions.
	board := NewBoard(r, c)[:len(b)]

	for i, row := range b {
		board[i] = board[i][:len(row)]
		copy(board[i], row)
	}

	return board
}

// CopyTo copies the board into the storage of dst, which must have at least its
// capacities, and returns the copy.
func (b Board) CopyTo(dst Board) Board {
	dst = dst[:len(b)]

	for i, row := range b {
		dst[i] = dst[i][:len(row)]
		copy(dst[i], row)
	}

	return dst
}

// ColorTiles lists tiles grouped by colors.
func (b Board) ColorTiles() ColorTiles {
	tiles := make(taggedTiles, b.Len())
	return tiles.Colormap(b)
}

// Dims returns board's height and width
func (b Board) Dims() (h, w int) {
	h, w = len(b), 0
	if h > 0 {
		w = len(b[0])
	}
	return
}

// Histogram counts board blocks grouped by color.
func (b Board) Histogram() Histogram {
	if b.Len() == 0 {
		return nil
	}

	m := make(Histogram, int(AllColors))
	for i, row := range b {
		for j := range row {
			m[b[i][j]] = m[b[i][j]] + 1.0
		}
	}
	delete(m, NoColor) // Remove empty cells count

	return m
}

// Len is the board number of blocks.
func (b Board) Len() int {
	h, w := b.Dims()
	return h * w
}

// Load a board from a slice of strings.
func (b Board) Load(buf []string) {

	for i, row := range buf {
		for j, c := range row {
			b[i][j] = NewColor(c)
		}
	}

}

// Randomize a board with n colors :
//   - repeating a color modifies the distribution accordingly.
//   - listing 'AllColors' adds one of every color to the list.
//   - a one color list produces a board filled with a unique tile.
func (b Board) Randomize(list ...Color) {
	colors := make([]Color, 0, AllColors)

	for _, color := range list {
		switch color {
		case NoColor:
			// Do nothing
		case AllColors:
			colors = append(colors, Red, Green, Yellow, Blue, Violet, Indigo, Orange)
		default:
			colors = append(colors, color)
		}
	}

	for i, row := range b {
		for j := range row {
			b[i][j] = colors[rand.Intn(len(colors))]
		}
	}
}

// Tiles returns a list of all game pieces.
func (b Board) Tiles() Tiles {
	tiles := make(taggedTiles, b.Len())
	return tiles.List(b)
}

// TileAt returns the tile of a block, nil if there's none.
func (b Board) TileAt(r, c int) Tile {
	for _, tile := range b.Tiles() {
		for _, block := range tile {
			if int(block.r) == r && int(block.c) == c {
				return tile
			}
		}
	}
	return nil
}

// TileColor returns the color of a tile, the one of its first block.
func (b Board) TileColor(t Tile) Color {
	if len(t) == 0 {
		return NoColor
	}
	return b[t[0].r][t[0].c]
}

// Remove a tile from the board, in place and without allocating: the tile's
// blocks are deleted, the blocks above them fall down, empty columns are closed
// and empty rows dropped. This emulates perfectly the physics of clickomania.
//
// Only the columns of the tile are looked at: the board must be settled, as a
// full board and the boards returned by Remove are.
func (b Board) Remove(t Tile) Board {
	h, w := b.Dims()

	if h*w == 0 {
		return nil
	}

	// A tile is connected: its columns are next to each other.
	left, right := w, -1
	for _, block := range t {
		b[block.r][block.c] = NoColor
		left, right = min(left, int(block.c)), max(right, int(block.c))
	}

	// The remaining blocks of these columns fall down.
	emptied := false
	for j := left; j <= right; j++ {
		to := h - 1
		for i := h - 1; i >= 0; i-- {
			if color := b[i][j]; color != NoColor {
				if to != i {
					b[to][j], b[i][j] = color, NoColor
				}
				to--
			}
		}
		emptied = emptied || to == h-1
	}

	// Empty columns are closed: the ones on their right move to the left.
	width := w
	if emptied {
		width = left
		for j := left; j < w; j++ {
			if b[h-1][j] == NoColor {
				continue
			}
			if width != j {
				for i := range h {
					b[i][width] = b[i][j]
				}
			}
			width++
		}
	}

	// Empty rows are dropped from the top, the storage is kept.
	top := 0
	for top < h && !slices.ContainsFunc(b[top][:width], func(c Color) bool { return c != NoColor }) {
		top++
	}

	if top > 0 || width < w {
		for i := 0; i < h-top; i++ {
			if top > 0 {
				copy(b[i][:width], b[i+top][:width])
			}
			b[i] = b[i][:width]
		}
	}

	return b[:h-top]
}

// String also prints the board's memory address.
func (b Board) String() string {
	var sb strings.Builder

	fmt.Fprintf(&sb, "Board@%p\n", b)

	if b.Len() == 0 {
		sb.WriteString("Empty\n")
	}

	for i, row := range b {
		if _, err := fmt.Fprintf(&sb, "%3d: ", i); err != nil {
			panic("board: can't string")
		}
		for _, block := range row {
			sb.WriteString(block.String())
		}
		sb.WriteByte('\n')
	}

	return strings.TrimSuffix(sb.String(), "\n")
}
