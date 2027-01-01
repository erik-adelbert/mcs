// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// gomer-nrpa solves a samegame problem with Nested Rollout Policy Adaptation.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"time"

	"github.com/erik-adelbert/mcs/games/samegame"
	"github.com/erik-adelbert/mcs/internal/command"
	"github.com/erik-adelbert/mcs/pkg/chaingame"
	"github.com/erik-adelbert/mcs/pkg/mcs"
	"github.com/erik-adelbert/mcs/pkg/nrpa"
)

var (
	input     = flag.String("f", "", "problem file")
	solutions = flag.String("save", "solutions", "directory of the best solutions, empty to disable")
	duration  = flag.Duration("t", time.Minute, "timeout")
	level     = flag.Int("level", 4, "nesting level")
	iters     = flag.Int("n", 100, "iterations per level")
	playouts  = flag.Int("playouts", 1, "games played before each learning step")
	alpha     = flag.Float64("alpha", 1, "learning rate")
	pairs     = flag.Int("pairs", 10, "moves after which pairs of the taboo color are allowed")
	taboo     = flag.String("taboo", "", "taboo color, one of RGYBVIO, instead of the most frequent one")
	penalty   = flag.Float64("penalty", 4, "weight taken from the moves the taboo rule forbids: inf removes them, 0 allows them")
	hints     = flag.Float64("hints", 3, "strength of the hints learned from solved boards: 0 ignores them")
	shape     = flag.Bool("shape", false, "add hints about what surrounds the groups: better moves, but fewer games")
	workers   = flag.Int("workers", runtime.NumCPU(), "searches run side by side")
	polish    = flag.Bool("polish", false, "improve the best solution instead of searching from scratch, with one search per worker")
	share     = flag.Bool("share", true, "make the workers serve a single search, or one each with -share=false")
)

func main() {
	flag.Parse()

	if *input == "" {
		log.Fatal("no input file")
	}

	problem, err := command.Load(*input, samegame.Rules{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(problem)

	params := nrpa.Params{
		Level:      *level,
		Iterations: *iters,
		Playouts:   *playouts,
		Alpha:      *alpha,
		PairsAfter: *pairs,
		Taboo:      tabooColor(),
		Penalty:    *penalty,
		Hints:      *hints,
		Shape:      *shape,
		Workers:    *workers,
		Shared:     *share,
	}

	start := time.Now()
	result, played := run(params, problem)
	elapsed := time.Since(start)

	command.Save(*solutions, *input, result)

	out := bufio.NewWriter(os.Stdout)
	command.Replay(out, problem, result)
	fmt.Fprintf(out, "NRPA took %v value: %v (%d playouts)\n", elapsed, result.Score, played)
	if err := out.Flush(); err != nil {
		log.Fatal(err)
	}
}

// run searches from scratch, or from the best solution with -polish.
func run(params nrpa.Params, problem chaingame.Game) (mcs.Decision, int64) {
	ctx, cancel := command.Context(*duration)
	defer cancel()

	if !*polish {
		return params.Search(ctx, problem)
	}

	best, err := mcs.LoadBest(*solutions, *input, problem)
	if err != nil {
		log.Fatalf("nothing to polish: %v", err)
	}
	return params.Polish(ctx, problem, best)
}

// tabooColor reads the -taboo flag.
func tabooColor() chaingame.Color {
	if *taboo == "" {
		return chaingame.NoColor
	}

	color := chaingame.NoColor
	if len(*taboo) == 1 {
		color = chaingame.NewColor(rune((*taboo)[0]))
	}
	if color == chaingame.NoColor {
		log.Fatalf("unknown taboo color %q", *taboo)
	}
	return color
}
