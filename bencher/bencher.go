// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package bencher times searches.
package bencher

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/erik-adelbert/mcs/pkg/chaingame"
	"github.com/erik-adelbert/mcs/pkg/mcs"
)

// A Problem is a game to solve.
type Problem struct {
	Name string
	Game chaingame.Game
}

// Run searches a problem for a while and writes the result, with the time it
// took and the number of nodes. The name of the benchmark starts the line.
func Run(out io.Writer, name string, problem Problem, search mcs.Search, params mcs.Params, duration time.Duration) error {
	tree, err := mcs.NewTree(problem.Game, params)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()

	start := time.Now()
	result, err := search(ctx, tree)
	elapsed := time.Since(start)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintln(out, name+"_"+problem.Name+" ", search, problem.Name, elapsed, tree.Nodes(), result)
	return err
}
