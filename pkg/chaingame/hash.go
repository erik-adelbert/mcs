// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package chaingame

// Hash identifies a tile by its cells and their color, whatever the rest of the
// board and the order of its blocks. It's a Zobrist hash whose random numbers
// are computed instead of being stored.
func (b Board) Hash(t Tile) (hash uint64) {
	for _, x := range t {
		hash ^= cellHash(x, b[x.r][x.c])
	}
	return
}

func cellHash(x block, color Color) uint64 {
	return scramble(uint64(x.r)<<16 | uint64(x.c)<<8 | uint64(color))
}

// scramble is the finalizer of SplitMix64.
func scramble(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ x>>30) * 0xbf58476d1ce4e5b9
	x = (x ^ x>>27) * 0x94d049bb133111eb
	return x ^ x>>31
}
