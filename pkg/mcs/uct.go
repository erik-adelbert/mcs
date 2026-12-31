// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file implements a classical UCT

package mcs

import (
	"time"

	"mcs/pkg/chaingame"
)

// ConfidentSearch implements a classical UCT as specified in [2006 Kocsis, Szepesvári]
// see http://ggp.stanford.edu/readings/uct.pdf
func ConfidentSearch(root *Node, policies []chaingame.Policy, duration time.Duration) Decision {

	if root == nil {
		// TODO: error handling
		panic("no tree")
	}

	tree := GrowTree(root)

	done := make(chan struct{})
	timeout := make(chan bool)

	go func() {
		time.Sleep(duration)
		close(timeout)
	}()

	var tiler chaingame.Tiler // scratch buffers reused by every playout

	for {
		select {

		case <-timeout:
			close(done)
			return tree.Best()

		default:
			node, path := tree.descend()
			sampled := path.Join(sample(node.State().Clone(), &tiler, done, policies[0]))

			node.UpdateTree(sampled)
		}
	}
}
