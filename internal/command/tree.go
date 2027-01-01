// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package command

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"time"

	"github.com/erik-adelbert/mcs/games/clickomania"
	"github.com/erik-adelbert/mcs/games/samegame"
	"github.com/erik-adelbert/mcs/pkg/chaingame"
	"github.com/erik-adelbert/mcs/pkg/mcs"
)

// game is what the tree searches need to know of a kind of game.
type game struct {
	rules chaingame.Rules
	c     float64 // weight of exploration, on the scale of the scores
}

var games = map[string]game{
	"samegame":    {samegame.Rules{}, 40},
	"clickomania": {clickomania.Rules{}, 0.004},
}

const epsilon = 0.03 // ε-greedy

// SearchTree is the main function of the commands which explore a tree. The name
// of the search is for its report. Params may already hold the parameters which
// only matter to this search: they are read once the flags are parsed.
func SearchTree(name string, search mcs.Search, timeout time.Duration, params *mcs.Params) {
	input := flag.String("f", "", "problem file")
	rules := flag.String("rules", "samegame", "rules of the game, samegame or clickomania")
	solutions := flag.String("save", "solutions", "directory of the best solutions, empty to disable, as it is by default for clickomania")
	flag.DurationVar(&timeout, "t", timeout, "timeout")
	flag.IntVar(&params.MaxNodes, "nodes", mcs.DefaultMaxNodes, "maximum size of the search tree")
	interactive := flag.Bool("i", false, "launch an inspection console at the end of the search")
	profiling := flag.Bool("pprof", false, "launch a live profiling web service on port 6060")
	flag.Parse()

	kind, ok := games[*rules]
	if !ok {
		log.Fatalf("unknown rules %q", *rules)
	}
	if *input == "" {
		log.Fatal("no input file")
	}

	// The solutions of a problem only depend on its name: the ones of other games
	// are kept where they are told to, not among the ones of samegame.
	if *rules != "samegame" && !isSet("save") {
		*solutions = ""
	}

	if *profiling {
		go func() {
			log.Println(http.ListenAndServe("localhost:6060", nil))
		}()
	}

	problem, err := Load(*input, kind.rules)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(problem)

	params.Epsilon, params.C, params.Policy = epsilon, kind.c, chaingame.TabooColor
	tree, err := mcs.NewTree(problem, *params)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := Context(timeout)
	start := time.Now()
	result, err := search(ctx, tree)
	elapsed := time.Since(start)
	cancel()
	if err != nil {
		log.Fatal(err)
	}

	Save(*solutions, *input, result)

	out := bufio.NewWriter(os.Stdout)
	Replay(out, problem, result)
	fmt.Fprintf(out, "%s took %v value: %v (%d nodes)\n", name, elapsed, result.Score, tree.Nodes())
	if err := out.Flush(); err != nil {
		log.Fatal(err)
	}

	if *interactive {
		mcs.Cli(tree.Root())
	}
}

// isSet tells whether a flag was given.
func isSet(name string) (set bool) {
	flag.Visit(func(f *flag.Flag) { set = set || f.Name == name })
	return
}
