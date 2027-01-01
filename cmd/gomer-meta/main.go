// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"strconv"
	"strings"
	"time"

	"mcs/games/samegame"
	"mcs/pkg/chaingame"
	"mcs/pkg/mcs"
)

const (
	KB = 1024

	defaultTimeout = 1 * time.Minute // This program has in +/- 10ms accuracy due to its structure.

	ε = 0.03 // ε-greedy

	C = 40  // UCB-SP
	W = 0.0 // UCB Best score
)

var (
	input       = flag.String("f", "", "problem file")
	solutions   = flag.String("save", "solutions", "directory of the best solutions, empty to disable")
	duration    = flag.String("t", "", "timeout")
	nodes       = flag.Int("nodes", mcs.DefaultMaxNodes, "maximum size of the search tree")
	restarts    = flag.Int("restarts", 0, "number of searches, 0 to choose from the timeout")
	interactive = flag.Bool("i", false, "launch an inspection console at the end of the search")
	profiling   = flag.Bool("pprof", false, "launch a live profiling web service on port 6060")
)

func main() {
	flag.Parse()

	if *profiling {
		go func() {
			log.Println(http.ListenAndServe("localhost:6060", nil))
		}()
	}

	if len(*input) == 0 {
		if err := fmt.Errorf("no input file"); err != nil {
			panic(err)
		}
		return
	}

	writer := bufio.NewWriterSize(os.Stdout, 1*KB)

	var timeout = defaultTimeout
	if len(*duration) > 0 {
		duration, err := time.ParseDuration(*duration)
		if err == nil {
			timeout = duration
		}
	}

	h, w, board := load(input)
	b := chaingame.NewGame(h, w, samegame.Rules{})
	b.Load(board)

	writeln(writer, b.String())
	flush(writer)

	{ // Everything has been taken care of, this is the core code:
		tree, err := mcs.NewTree(b, mcs.Params{Epsilon: ε, C: C, W: W, Policy: chaingame.TabooColor, MaxNodes: *nodes, Restarts: *restarts})
		if err != nil {
			log.Fatal(err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()

		start := time.Now()
		result, err := mcs.MetaSearch(ctx, tree)
		elapsed := time.Since(start)
		if err != nil {
			log.Fatal(err)
		}

		save(result)

		replay(writer, b.Clone(), result)

		writeln(writer, fmt.Sprintf("Meta took %v value: %v (%d nodes)", elapsed, result.Score, tree.Nodes()))
		flush(writer)

		if *interactive {
			mcs.Cli(tree.Root())
		}
	}

	//panic("Show stack")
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
