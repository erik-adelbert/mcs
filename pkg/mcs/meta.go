// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mcs

import (
	"log"
	"time"

	"mcs/pkg/chaingame"
)

const slot = 10 * time.Minute

// metaCycle returns the length of a time slot for the allowed thinking time.
func metaCycle(duration time.Duration) time.Duration {
	switch {
	case duration > 5*slot: // over 50mn: evenly divide runtime among 4 runs
		return duration / 4
	case duration > 3*slot: // over 30mn, up to 50mn: 2 runs
		return duration / 2
	default: // up to 10mn: 1 run, over 10mn up to 30mn: 10mn runs
		return slot
	}
}

// Restarts is the number of searches MetaSearch splits the thinking time into.
// When zero, the length of a search depends on the thinking time.
var Restarts = 0

// MetaSearch splits allowed thinking time into time slots. A new search is launched
// for each time slot (cycle) and the best result is returned.
func MetaSearch(root *Node, policies []chaingame.Policy, duration time.Duration) Decision {
	var best Decision

	cycle := metaCycle(duration)

	if Restarts > 0 {
		cycle = duration / time.Duration(Restarts)
		duration = cycle * time.Duration(Restarts) // no short extra run
	}

	if first := duration % cycle; first != 0 {
		best = ConcurrentSearch(root, policies, first)
		log.Printf("[meta] first (%v) : %g\n", first, best.Score())
	}

	clone := CloneRoot(root)
	n := duration / cycle

	for i := range n {
		best = ConcurrentSearch(clone, policies, cycle)
		clone = CloneRoot(clone)
		log.Printf("[meta] cycle #%d (%v) : %g\n", n-i, cycle, best.Score())
	}

	return best
}
