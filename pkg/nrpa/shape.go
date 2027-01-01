// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package nrpa

import (
	"math/bits"

	"github.com/erik-adelbert/mcs/pkg/chaingame"
)

// Shape hints look at what surrounds a tile, and at which blocks touch when the
// others fall in its place. This only takes looking at the columns of the tile.

// Boards larger than this are left to the simpler hints: a column must fit in a
// word, with 4 bits per block.
const (
	maxRows    = 16
	maxColumns = 32
)

// margin is the number of empty columns kept on each side of the board.
const margin = 2

// One bit per block: the lowest or the highest of its four.
const (
	lows  = 0x1111111111111111
	highs = lows << 3
)

// A column holds the colors of its blocks, the bottom one in the lowest bits.
// Colors are less than 8, which leaves the highest bit of each block to compare
// all of them at once.
type column uint64

// blocks marks the blocks of a column, on their highest bit.
func (c column) blocks() uint64 {
	return (uint64(c) + 7*lows) & highs
}

// same marks the blocks which have the same color in both columns.
func (c column) same(d column) uint64 {
	return (highs - uint64(c^d)) & c.blocks()
}

// drop removes the marked blocks: the ones above them fall.
func (c column) drop(marks uint64) column {
	for marks != 0 {
		// The highest marks next to each other, from bit lo to bit hi.
		hi := bits.Len64(marks)
		lo := bits.Len64(^marks & highs & (1<<(hi-1) - 1))
		below := column(1)<<lo - 1
		c = c&below | c>>(hi-lo)&^below
		marks &= uint64(below)
	}
	return c
}

// shapes is a board stored by columns.
type shapes struct {
	columns [maxColumns + 2*margin]column

	gone  [maxColumns + 2*margin]uint64 // blocks being removed, left empty
	falls [maxColumns + 2*margin]uint64 // by how much each block falls
	next  [maxColumns + 2*margin]column // columns after the fall

	memory []memory // biases already computed
}

// The games of a search are much alike: the same tiles come back with the same
// blocks around them. Their biases are remembered until others take their place.
type memory struct {
	key  uint64
	bias float64
}

const memoryBits = 15

// remembered returns the place of the bias of a tile in memory, and the key found
// there if it's the right one. The features only depend on the tile and on the columns up to
// two steps away from it.
func (s *shapes) remembered(h int, tile chaingame.Tile, code, rest uint64) (*memory, uint64) {
	if s.memory == nil {
		s.memory = make([]memory, 1<<memoryBits)
	}
	left, right := len(s.columns), 0
	for _, b := range tile {
		left, right = min(left, b.Column()), max(right, b.Column())
	}
	key := code ^ (rest<<8|uint64(h))*0x9e3779b97f4a7c15
	for _, c := range s.columns[left : right+2*margin+1] { // from left-margin to right+margin
		key = (key ^ uint64(c)) * 0xd6e8feb86659fd93
		key ^= key >> 32
	}
	key = max(key, 1) // 0 is an empty entry
	return &s.memory[key>>(64-memoryBits)], key
}

// load stores a board.
func (s *shapes) load(board chaingame.Board) {
	clear(s.columns[:])
	for r, row := range board {
		shift := 4 * (len(board) - 1 - r)
		for c, color := range row {
			s.columns[c+margin] |= column(color) << shift
		}
	}
}

// What the shape hints look at. Two blocks touch when they are next to each other
// and of the same color.
const (
	savedMeet  = iota // blocks of the taboo color which start to touch
	savedPart         // and the ones which don't touch anymore
	othersMeet        // the same for the other colors
	othersPart        //
	near              // blocks of the color of the tile close to it, at most 4
	width             // columns of the tile
	height            // rows of the tile
	above             // blocks which fall
	closed            // columns emptied
	floor             // 1 if the tile lies on the floor
	allFeatures
)

type features [allFeatures]int

// features describes the removal of a tile from the board, of h rows. Closing the
// emptied columns isn't taken into account.
func (s *shapes) features(h int, tile chaingame.Tile, color, taboo chaingame.Color) (f features) {
	left, right, low, high := len(s.gone), 0, maxRows, 0
	for _, b := range tile {
		x, y := b.Column()+margin, h-1-b.Row()
		s.gone[x] |= 8 << (4 * y)
		left, right, low, high = min(left, x), max(right, x), min(low, y), max(high, y)
	}

	f[width], f[height] = right-left+1, high-low+1
	if low == 0 {
		f[floor] = 1
	}

	// Blocks of the same color two steps away from the tile.
	own := column(color) * lows
	for x := left - margin; x <= right+margin; x++ {
		around := s.gone[x]<<8 | s.gone[x]>>8
		if x > 0 {
			around |= s.gone[x-1]<<4 | s.gone[x-1]>>4
		}
		if x > 1 {
			around |= s.gone[x-2]
		}
		if x+1 < len(s.gone) {
			around |= s.gone[x+1]<<4 | s.gone[x+1]>>4
		}
		if x+2 < len(s.gone) {
			around |= s.gone[x+2]
		}
		if around != 0 {
			f[near] += bits.OnesCount64(around & s.columns[x].same(own) &^ s.gone[x])
		}
	}
	f[near] = min(f[near], 4)

	for x := left; x <= right; x++ {
		rest := s.columns[x].blocks() &^ s.gone[x]
		if rest == 0 {
			f[closed]++
		}
		f[above] += bits.OnesCount64(rest & -(s.gone[x] & -s.gone[x]))
	}

	if f[above] > 0 { // otherwise nothing moves
		s.fall(left, right, taboo, &f)
	}

	clear(s.gone[left : right+1])
	return f
}

// fall counts the blocks which meet and part when the ones above the tile fall.
func (s *shapes) fall(left, right int, taboo chaingame.Color, f *features) {
	saved := column(taboo) * lows

	// count adds the changes from some pairs of blocks to others, given the ones
	// they have in common. Each pair is marked on a block of the column.
	count := func(before, after uint64, old, fallen column, kept uint64) {
		if before|after == 0 {
			return
		}
		all, both := bits.OnesCount64(after), bits.OnesCount64(kept)
		tabooAll, tabooKept := bits.OnesCount64(after&fallen.same(saved)), bits.OnesCount64(kept&old.same(saved))
		f[savedMeet] += tabooAll - tabooKept
		f[othersMeet] += all - tabooAll - (both - tabooKept)

		lost := before &^ kept
		tabooLost := bits.OnesCount64(lost & old.same(saved))
		f[savedPart] += tabooLost
		f[othersPart] += bits.OnesCount64(lost) - tabooLost
	}

	s.next[left-1], s.falls[left-1] = s.columns[left-1], 0
	s.next[right+1], s.falls[right+1] = s.columns[right+1], 0
	for x := left; x <= right; x++ {
		gone, old := s.gone[x], s.columns[x]
		s.next[x] = old.drop(gone)
		s.falls[x] = gone >> 3 * lows // adds up the blocks removed below each one

		// Blocks on top of each other never part.
		before := old.same(old>>4) &^ (gone | gone>>4)
		count(before, s.next[x].same(s.next[x]>>4), old, s.next[x], before)
	}

	for x := left - 1; x <= right; x++ {
		before := s.columns[x].same(s.columns[x+1]) &^ (s.gone[x] | s.gone[x+1])
		differ := s.falls[x] ^ s.falls[x+1]
		differ |= differ<<1 | differ<<2 | differ<<3 // on the highest bit, true if any of the four is

		count(before, s.next[x].same(s.next[x+1]), s.columns[x], s.next[x], before&^differ)
	}
}

// shapeWeights are the weights of the shape hints at the start, in the middle and
// at the end of a game: pairs of the taboo color, tiles which move no block, last
// tile of a color, then the features. They were fitted together, to the same
// games as the weights of hint.
var shapeWeights = [3]struct {
	pair, still, last float64
	features          [allFeatures]float64
}{
	{-1.04, -0.87, 0, [allFeatures]float64{0.08, -0.09, 0.15, -0.11, -0.15, 0.17, -0.15, 0, 0.33, -0.30}},
	{-1.13, -1.03, 0, [allFeatures]float64{0.16, -0.19, 0.20, -0.18, -0.13, 0.03, -0.16, 0.01, 0.59, -0.12}},
	{-0.30, -0.08, 0.96, [allFeatures]float64{0.38, -0.61, 0.37, -0.43, -0.11, -0.13, -0.28, 0.05, 0.33, 0.14}},
}

// shapeHint does the same as hint, and looks at the shape of the tile. Its code
// is the hash of the tile.
func (w *worker) shapeHint(tile chaingame.Tile, code uint64, color chaingame.Color, taboos int) (bias float64) {
	stage := 2
	switch left := w.left[chaingame.AllColors]; {
	case left > 150:
		stage = 0
	case left > 75:
		stage = 1
	}
	weights := &shapeWeights[stage]

	entry, key := w.shapes.remembered(len(w.position), tile, code, uint64(w.taboo)<<8|uint64(stage))
	if entry.key == key {
		bias = entry.bias
	} else {
		f := w.shapes.features(len(w.position), tile, color, w.taboo)
		for i, x := range f {
			bias += weights.features[i] * float64(x)
		}

		if f[above] == 0 {
			bias += weights.still
		}
		entry.key, entry.bias = key, bias
	}

	switch {
	case color == w.taboo && taboos > 1:
		bias += weights.pair
	case color != w.taboo && len(tile) == w.left[color]:
		bias += weights.last
	}

	return bias
}
