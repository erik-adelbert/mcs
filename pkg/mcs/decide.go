// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file defines the Decision type and associated methods.

package mcs

import (
	"fmt"
	"slices"
	"strings"

	"mcs/pkg/chaingame"
)

// Decision is made of a sequence of moves from the starting position that yields
// the recorded score. Decisions are formed during selection/expansion and finalized
// during games simulations.
type Decision struct {
	moves []chaingame.Tile
	score float64
}

// Clone returns an independent copy of a decision.
func (d Decision) Clone() Decision {
	d.moves = slices.Clone(d.moves)
	return d
}

// Join merges two decisions.
func (d Decision) Join(other Decision) Decision {
	d.moves = append(d.moves, other.moves...)
	d.score += other.score
	return d
}

// Moves is a getter.
func (d Decision) Moves() []chaingame.Tile {
	return d.moves
}

// Score is a getter.
func (d Decision) Score() float64 {
	return d.score
}

func (d Decision) String() string {
	var sb strings.Builder

	if _, err := fmt.Fprintf(&sb, "score: %g\n", d.score); err != nil {
		panic(err)
	}

	for i := 0; i < len(d.moves); i++ {
		if _, err := fmt.Fprintf(&sb, "%2d: %s\t", i, d.moves[i].String()); err != nil {
			panic(err)
		}

		if (i+1)%6 == 0 {
			sb.WriteByte('\n')
		}
	}
	sb.WriteByte('\n')

	return sb.String()
}
