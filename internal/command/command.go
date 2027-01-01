// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package command holds what the commands share: reading a problem, stopping a
// search, showing its solution and keeping it.
package command

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"strings"
	"time"

	"github.com/erik-adelbert/mcs/pkg/chaingame"
	"github.com/erik-adelbert/mcs/pkg/mcs"
)

// maxSide is the largest height or width of a board.
const maxSide = 256

// Load reads a problem: the height and the width of the board on the first line,
// then its rows, one letter per block.
func Load(path string, rules chaingame.Rules) (chaingame.Game, error) {
	file, err := os.Open(path)
	if err != nil {
		return chaingame.Game{}, err
	}
	defer file.Close()

	game, err := read(file, rules)
	if err != nil {
		return chaingame.Game{}, fmt.Errorf("%s: %w", path, err)
	}
	return game, nil
}

func read(r io.Reader, rules chaingame.Rules) (chaingame.Game, error) {
	lines := bufio.NewScanner(r)

	var h, w int
	lines.Scan()
	if _, err := fmt.Sscan(lines.Text(), &h, &w); err != nil {
		return chaingame.Game{}, fmt.Errorf("wrong dimensions %q: %w", lines.Text(), err)
	}
	if min(h, w) < 1 || max(h, w) > maxSide {
		return chaingame.Game{}, fmt.Errorf("can't play on %d rows of %d blocks", h, w)
	}

	rows := make([]string, 0, h)
	for len(rows) < h && lines.Scan() {
		row := strings.TrimSpace(lines.Text())
		if len(row) != w {
			return chaingame.Game{}, fmt.Errorf("row %d has %d blocks instead of %d", len(rows)+1, len(row), w)
		}
		rows = append(rows, row)
	}
	if err := lines.Err(); err != nil {
		return chaingame.Game{}, err
	}
	if len(rows) < h {
		return chaingame.Game{}, fmt.Errorf("%d rows instead of %d", len(rows), h)
	}

	game := chaingame.NewGame(h, w, rules)
	game.Load(rows)
	return game, nil
}

// Context is done after the timeout, or as soon as the user interrupts the
// command: the search then returns what it has found. Another interruption stops
// the command at once.
func Context(timeout time.Duration) (context.Context, context.CancelFunc) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	context.AfterFunc(ctx, stop)

	ctx, cancel := context.WithTimeout(ctx, timeout)
	return ctx, func() { cancel(); stop() }
}

// Replay shows the moves of a solution and the boards they lead to. The game
// isn't modified.
func Replay(w io.Writer, game chaingame.Game, solution mcs.Decision) {
	game = game.Clone()
	for i, move := range solution.Moves {
		color := game.TileColor(move)
		game = game.Remove(move)

		fmt.Fprintf(w, "\n#%d Removed: %s\n%v\n", i+1, color.AnsiColoredString(move.String()), game)
	}
}

// Save keeps the solution of a problem in dir if it's the best known one. It
// does nothing without a directory.
func Save(dir, problem string, solution mcs.Decision) {
	if dir == "" {
		return
	}

	switch written, err := mcs.SaveBest(dir, problem, solution); {
	case err != nil:
		log.Printf("save: %v", err)
	case written:
		log.Printf("save: new best solution of %s: %g", problem, solution.Score)
	}
}
