// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package bencher

import (
	"bufio"
	"context"
	"io"
	"log"
	"mcs/pkg/chaingame"
	"mcs/pkg/mcs"
	"time"
)

type Benchmark struct {
	time.Duration

	name string
	game *Game
	out  *log.Logger
}

func NewBenchmark(name string, duration time.Duration, logfile io.Writer) *Benchmark {
	const KB = 1024

	writer := bufio.NewWriterSize(logfile, 1*KB)
	out := log.New(writer, name, 0)

	return &Benchmark{Duration: duration, name: name, out: out}
}

func (b *Benchmark) Attach(game *Game) {
	b.game = game
}

func (b *Benchmark) Detach() *Game {
	var game *Game

	game, b.game = b.game, nil
	return game
}

func (b *Benchmark) Run() error {
	problem, searcher := b.game.p, b.game.s

	tree, err := mcs.NewTree(problem.Initial(), searcher.Params())
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), b.Duration)
	defer cancel()

	start := time.Now()
	result, err := searcher.fun(ctx, tree)
	elapsed := time.Since(start)
	if err != nil {
		return err
	}

	b.out.Println(" ", searcher.fun, problem.Name(), elapsed, tree.Nodes(), result)

	return nil
}

type Game struct {
	p *Problem
	s *Searcher
}

func NewGame() *Game {
	return &Game{}
}

func (g *Game) SetP(p *Problem) {
	g.p = p
}

func (g *Game) SetS(s *Searcher) {
	g.s = s
}

type Problem struct {
	name    string
	initial chaingame.Game
}

func NewProblem(name string) *Problem {
	return &Problem{name: name}
}

func (p *Problem) Initial() chaingame.Game {
	return p.initial
}

func (p *Problem) Name() string {
	return p.name
}

func (p *Problem) SetInitial(initial chaingame.Game) {
	p.initial = initial
}

type Searcher struct {
	name string

	fun mcs.Search

	params mcs.Params
}

func NewSearcher(name string) *Searcher {
	return &Searcher{name: name}
}

func (s *Searcher) Name() string {
	return s.name
}

func (s *Searcher) Params() mcs.Params {
	return s.params
}

func (s *Searcher) SetFun(fun mcs.Search) {
	s.fun = fun
}

func (s *Searcher) SetParams(params mcs.Params) {
	s.params = params
}
