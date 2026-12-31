// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package clickomania scores games where the only goal is to clear the board.
package clickomania

// Rules implements chaingame.Rules.
type Rules struct{}

// Move is always worth 0.
func (Rules) Move(int) float64 {
	return 0
}

// End scores the share of the board which has been cleared, from 0 to 1.
func (Rules) End(left, size int) float64 {
	return 1 - float64(left)/float64(size)
}
