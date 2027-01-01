// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file defines the Decision type and associated methods.

package mcs

import (
	"fmt"
	"slices"
	"strings"

	"github.com/erik-adelbert/mcs/pkg/chaingame"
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

	fmt.Fprintf(&sb, "score: %g\n", d.Score)

	for i := 0; i < len(d.Moves); i++ {
		fmt.Fprintf(&sb, "%2d: %s\t", i, d.Moves[i].String())

		if (i+1)%6 == 0 {
			sb.WriteByte('\n')
		}
	}
	sb.WriteByte('\n')

	return sb.String()
}
