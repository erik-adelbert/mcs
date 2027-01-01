// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements a classical UCT

package mcs

import (
	"context"

	"github.com/erik-adelbert/mcs/pkg/chaingame"
)

// ConfidentSearch implements a classical UCT as specified in [2006 Kocsis, Szepesvári]
// see http://ggp.stanford.edu/readings/uct.pdf
func ConfidentSearch(ctx context.Context, tree *Tree) (Decision, error) {
	tree.expandRoot()

	var tiler chaingame.Tiler // scratch buffers reused by every playout

	for {
		node, path := tree.root.descend()
		sampled := path.Join(sample(node.State().Clone(), &tiler, ctx.Done(), tree.Policy))

		// A game played when the time ran out may have been cut short: it's lost.
		if ctx.Err() != nil {
			return tree.root.Best(), nil
		}

		node.UpdateTree(sampled)
	}
}
