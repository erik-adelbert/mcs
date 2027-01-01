//go:build benchmark

// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This benchmark is to be launched by 'go test -tags benchmark -timeout 0'

package benchmark

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/erik-adelbert/mcs/bencher"
	"github.com/erik-adelbert/mcs/games/samegame"
	"github.com/erik-adelbert/mcs/internal/command"
	"github.com/erik-adelbert/mcs/pkg/chaingame"
	"github.com/erik-adelbert/mcs/pkg/mcs"
)

const standardSet = "../../assets/www.js-games.de/"

func TestSameGameStandardSet(t *testing.T) {
	go func() {
		log.Println(http.ListenAndServe("localhost:6060", nil))
	}()

	var problems []bencher.Problem
	for i := 1; i <= 20; i++ {
		name := fmt.Sprintf("problem%02d", i)
		game, err := command.Load(standardSet+name+".txt", samegame.Rules{})
		if err != nil {
			t.Fatal(err)
		}
		problems = append(problems, bencher.Problem{Name: name, Game: game})
	}

	// Uncomment to compare.
	searches := []struct {
		name   string
		search mcs.Search
	}{
		{"Concurrent", mcs.ConcurrentSearch},
		// {"Meta", mcs.MetaSearch},
		// {"Confident", mcs.ConfidentSearch},
	}

	params := []mcs.Params{
		// {Epsilon: 0.03, C: 1000},
		{Epsilon: 0.03, C: 40},
		// {Epsilon: 0.03, C: 40, W: 0.2},
	}

	durations := []time.Duration{
		// 20 * time.Minute,
		40 * time.Minute,
		// 60 * time.Minute,
	}

	for _, s := range searches {
		for _, p := range params {
			p.Policy = chaingame.TabooColor

			for _, duration := range durations {
				name := fmt.Sprintf("StandardSet%s%vC%g", s.name, duration, p.C)

				out, err := os.Create(name + ".log")
				if err != nil {
					t.Fatal(err)
				}
				for _, problem := range problems {
					if err := bencher.Run(out, name, problem, s.search, p, duration); err != nil {
						t.Fatal(err)
					}
					runtime.GC() // free the tree before the next problem
				}
				if err := out.Close(); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}
