// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package chaingame

// A Tiler labels the tiles of boards in a Hoshen–Kopelman manner, like
// Board.ColorTiles does, but it reuses its buffers from one board to the next.
// It suits the inner loop of playouts. The zero value is ready to use. A Tiler
// must not be shared between goroutines.
type Tiler struct {
	labels []int // label of each cell, 0 when empty
	parent []int // union-find forest of the labels
	size   []int // number of blocks of each tile
	end    []int // where the next block of each tile goes

	blocks []block // storage of all the tiles
	colors [AllColors]Tiles
}

// ColorTiles lists the tiles of a board grouped by colors. The tiles are only
// valid until the next call.
func (t *Tiler) ColorTiles(b Board) ColorTiles {
	if b.Len() == 0 {
		return nil
	}
	t.grow(b.Len())
	t.collect(b, t.label(b))

	tiles := make(ColorTiles, int(AllColors))
	for color, group := range t.colors {
		if len(group) > 0 {
			tiles[Color(color)] = group
		}
	}
	return tiles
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

// label flags every block of the board with a label and returns the number of
// labels used.
func (t *Tiler) label(b Board) (labels int) {
	h, w := b.Dims()

	for r := range h {
		for c := range w {
			i, color := r*w+c, b[r][c]

			if color == NoColor {
				t.labels[i] = 0
				continue
			}

			north := r > 0 && b[r-1][c] == color
			west := c > 0 && b[r][c-1] == color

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

// collect stores the blocks of each tile contiguously, then groups by color the
// tiles of at least two blocks.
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

	for color := range t.colors {
		t.colors[color] = t.colors[color][:0]
	}

	for label := 1; label <= labels; label++ {
		if size, end := t.size[label], t.end[label]; size > 1 {
			tile := Tile(t.blocks[end-size : end : end])
			color := b[tile[0].r][tile[0].c]
			t.colors[color] = append(t.colors[color], tile)
		}
	}
}
