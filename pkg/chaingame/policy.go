// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package chaingame

// Mode indicates how the policy is to be used.
type Mode int

const (
	// PerSampling indicates that the policy has to be called once
	// at the start of the simulation.
	PerSampling Mode = iota

	// PerMove indicates that the policy has to be called for each
	// move during the simulation.
	PerMove
)

// A Policy chooses the taboo color of a playout: the one which isn't played
// unless there's nothing else.
type Policy func(Game) (Color, Mode)

// NoTaboo lets every color be played.
func NoTaboo(Game) (Color, Mode) {
	return NoColor, PerSampling
}

// TabooColor returns the most frequent color.
func TabooColor(g Game) (Color, Mode) {
	taboo, most := NoColor, 0.0
	for c, n := range g.Histogram {
		if n > most {
			taboo, most = c, n
		}
	}

	return taboo, PerSampling
}
