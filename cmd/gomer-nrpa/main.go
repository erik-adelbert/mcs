// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// gomer-nrpa solves a samegame problem with Nested Rollout Policy Adaptation.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"mcs/games/samegame"
	"mcs/pkg/chaingame"
	"mcs/pkg/mcs"
	"mcs/pkg/nrpa"
)

const KB = 1024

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

	if len(*input) == 0 {
		fmt.Fprintln(os.Stderr, "no input file")
		os.Exit(2)
	}

	writer := bufio.NewWriterSize(os.Stdout, 1*KB)

	h, w, board := load(input)
	b := chaingame.NewGame(h, w, samegame.Rules{})
	b.Load(board)

	writeln(writer, b.String())
	flush(writer)

	params := nrpa.Params{Level: *level, Iterations: *iters, Playouts: *playouts, Alpha: *alpha, PairsAfter: *pairs, Taboo: tabooColor(), Penalty: *penalty, Hints: *hints, Shape: *shape, Workers: *workers, Shared: *share}

	start := time.Now()
	result, played := run(params, b)
	elapsed := time.Since(start)

	save(result)

	replay(writer, b.Clone(), result)

	writeln(writer, fmt.Sprintf("NRPA took %v value: %v (%d playouts)", elapsed, result.Score, played))
	flush(writer)
}

// run searches from scratch, or from the best solution with -polish.
func run(params nrpa.Params, initial chaingame.Game) (mcs.Decision, int64) {
	ctx, cancel := context.WithTimeout(context.Background(), *duration)
	defer cancel()

	if !*polish {
		return params.Search(ctx, initial)
	}

	best, err := mcs.LoadBest(*solutions, *input, initial)
	if err != nil {
		fmt.Fprintf(os.Stderr, "nothing to polish: %v\n", err)
		os.Exit(1)
	}
	return params.Polish(ctx, initial, best)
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
		fmt.Fprintf(os.Stderr, "unknown taboo color %q\n", *taboo)
		os.Exit(2)
	}
	return color
}

// save keeps the solution if it's the best known one.
func save(solution mcs.Decision) {
	if *solutions == "" {
		return
	}

	switch written, err := mcs.SaveBest(*solutions, *input, solution); {
	case err != nil:
		log.Printf("save: %v", err)
	case written:
		log.Printf("save: new best solution of %s: %g", *input, solution.Score)
	}
}

func load(fname *string) (h, w int, board []string) {
	file, err := os.Open(*fname)
	if err != nil {
		panic(err)
	}

	reader := bufio.NewReaderSize(file, 1*KB)

	fields := strings.Split(readln(reader), " ")
	h, w = atoi(fields[0]), atoi(fields[1])

	board = make([]string, 0, h)
	for i := 0; i < h; i++ {
		board = append(board, readln(reader))
	}

	if err := file.Close(); err != nil {
		panic(err)
	}

	return
}

func replay(writer *bufio.Writer, b chaingame.Game, solution mcs.Decision) {
	moves := solution.Moves
	for i, tile := range moves {
		color := b.TileColor(tile)
		b = b.Remove(tile)

		writeln(writer, fmt.Sprintf("\n#%d Removed: %s", i+1, color.AnsiColoredString(tile.String())))
		writeln(writer, b.String())
	}
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func readln(reader *bufio.Reader) string {
	s, _, err := reader.ReadLine()
	if err != nil {
		panic(err)
	}
	return string(s)
}

func writeln(w *bufio.Writer, s string) {
	if _, err := w.WriteString(s); err != nil {
		panic(err)
	}
	if err := w.WriteByte('\n'); err != nil {
		panic(err)
	}
}

func flush(w *bufio.Writer) {
	if err := w.Flush(); err != nil {
		panic(err)
	}
}
