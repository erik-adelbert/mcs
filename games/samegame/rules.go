// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package samegame scores games like js-games.de does.
// see http://js-games.de/eng/games/samegame/lx/rules
package samegame

// Rules implements chaingame.Rules.
type Rules struct{}

// Move scores (n-2)² for a tile of n blocks.
func (Rules) Move(n int) float64 {
	if n == 0 {
		return 0
	}
	return square(n - 2)
}

// End scores a bonus of 1000 points for an empty board, otherwise the n
// remaining blocks cost (n-2)², whatever their colors.
func (Rules) End(left, _ int) float64 {
	if left == 0 {
		return 1000
	}
	return -square(left - 2)
}

func square(n int) float64 {
	return float64(n * n)
}
