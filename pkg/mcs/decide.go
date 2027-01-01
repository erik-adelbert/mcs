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
	Moves []chaingame.Tile
	Score float64
}

// Clone returns an independent copy of a decision.
func (d Decision) Clone() Decision {
	d.Moves = slices.Clone(d.Moves)
	return d
}

// Join merges two decisions.
func (d Decision) Join(other Decision) Decision {
	d.Moves = append(d.Moves, other.Moves...)
	d.Score += other.Score
	return d
}

func (d Decision) String() string {
	var sb strings.Builder

	if _, err := fmt.Fprintf(&sb, "score: %g\n", d.Score); err != nil {
		panic(err)
	}

	for i := 0; i < len(d.Moves); i++ {
		if _, err := fmt.Fprintf(&sb, "%2d: %s\t", i, d.Moves[i].String()); err != nil {
			panic(err)
		}

		if (i+1)%6 == 0 {
			sb.WriteByte('\n')
		}
	}
	sb.WriteByte('\n')

	return sb.String()
}
