// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mcs

import (
	"context"
	"errors"
	"log"
	"time"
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

// MetaSearch splits the time left by the context, which must have a deadline,
// into time slots. A new search is launched for each of them and the best result
// is returned. The tree is left as the last search made it.
func MetaSearch(ctx context.Context, tree *Tree) (Decision, error) {
	deadline, ok := ctx.Deadline()
	if !ok {
		return Decision{}, errors.New("mcs: MetaSearch needs a deadline")
	}

	// Some of the time is already gone, which mustn't add a very short search.
	duration := time.Until(deadline).Round(10 * time.Millisecond)
	cycle := metaCycle(duration)

	if tree.Restarts > 0 {
		cycle = duration / time.Duration(tree.Restarts)
		duration = cycle * time.Duration(tree.Restarts) // no short extra run
	}

	if cycle <= 0 {
		return tree.root.Best(), nil // no time at all
	}

	if first := duration % cycle; first != 0 {
		best, err := tree.restart(ctx, first)
		if err != nil {
			return best, err
		}
		log.Printf("[meta] first (%v) : %g\n", first, best.Score)
	}

	n := duration / cycle
	for i := range n {
		if ctx.Err() != nil {
			break
		}

		best, err := tree.restart(ctx, cycle)
		if err != nil {
			return best, err
		}
		log.Printf("[meta] cycle #%d (%v) : %g\n", n-i, cycle, best.Score)
	}

	return tree.root.Best(), nil
}

// restart searches again from the initial position, in a new tree which only
// remembers the best game.
func (t *Tree) restart(ctx context.Context, duration time.Duration) (Decision, error) {
	fresh, err := NewTree(t.root.State(), t.Params)
	if err != nil {
		return Decision{}, err
	}
	fresh.root.best = t.root.Best()
	t.root = fresh.root // the previous nodes can be freed

	ctx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()

	best, err := ConcurrentSearch(ctx, fresh)
	t.nodes.Add(fresh.nodes.Load())

	return best, err
}
