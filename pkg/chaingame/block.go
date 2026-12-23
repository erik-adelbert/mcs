// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package chaingame

import "fmt"

// A block is a board cell. Blocks are stored by the thousands in the hands of
// tree nodes, hence the small coordinates: boards are at most maxSide wide.
type block struct {
	r, c uint8
}

const maxSide = 256

func newBlock(r, c int) block {
	return block{uint8(r), uint8(c)}
}

// Column is an obvious getter.
func (b block) Column() int {
	return int(b.c)
}

// Row is an obvious getter.
func (b block) Row() int {
	return int(b.r)
}

func (b block) String() string {
	return fmt.Sprintf("(%d,%d)", b.r, b.c)
}
