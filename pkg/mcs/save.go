// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mcs

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"

	"mcs/games/samegame"
)

// SaveBest writes a solution of a problem in dir, under the name of the problem
// file, unless the solution already stored there is at least as good. It
// reports whether the file has been written.
func SaveBest(dir, problem string, solution Decision) (bool, error) {
	path := filepath.Join(dir, filepath.Base(problem))

	switch old, err := os.ReadFile(path); {
	case err == nil:
		var score float64
		if _, err := fmt.Sscanf(string(old), "score: %g", &score); err != nil {
			return false, fmt.Errorf("%s: not a solution file: %w", path, err)
		}
		if score >= solution.Score() {
			return false, nil
		}
	case !os.IsNotExist(err):
		return false, err
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return false, err
	}

	// The file is replaced in one step: a solution is never half written.
	tmp, err := os.CreateTemp(dir, ".solution-*")
	if err != nil {
		return false, err
	}
	defer os.Remove(tmp.Name()) // fails once renamed, which is fine

	_, err = tmp.WriteString(solution.String())
	if err == nil {
		err = tmp.Chmod(0o644)
	}
	if closed := tmp.Close(); err == nil {
		err = closed
	}
	if err != nil {
		return false, err
	}

	return true, os.Rename(tmp.Name(), path)
}

// Moves are stored as a block of the tile, (row,column), and its size, {n}.
var storedMove = regexp.MustCompile(`\((\d+),(\d+)\)\{(\d+)\}`)

// LoadBest reads the solution of a problem written by SaveBest in dir, and
// checks it by playing it from the initial state.
func LoadBest(dir, problem string, initial GameState) (Decision, error) {
	path := filepath.Join(dir, filepath.Base(problem))

	text, err := os.ReadFile(path)
	if err != nil {
		return Decision{}, err
	}

	var score float64
	if _, err := fmt.Sscanf(string(text), "score: %g", &score); err != nil {
		return Decision{}, fmt.Errorf("%s: not a solution file: %w", path, err)
	}

	var solution Decision
	board := samegame.SameBoard(initial).Board.Clone()

	for i, fields := range storedMove.FindAllStringSubmatch(string(text), -1) {
		row, _ := strconv.Atoi(fields[1])
		column, _ := strconv.Atoi(fields[2])
		size, _ := strconv.Atoi(fields[3])

		tile := board.TileAt(row, column)
		if len(tile) != size || size < 2 {
			return Decision{}, fmt.Errorf("%s: can't play move %d, %s", path, i, fields[0])
		}

		move := samegame.Move(tile)
		solution.moves = append(solution.moves, move)
		solution.score += move.Score()
		board = board.Remove(tile)
	}

	left := 0.0
	for _, count := range board.Histogram() {
		left += count
	}

	if solution.score += samegame.EndScore(left); solution.score != score {
		return Decision{}, fmt.Errorf("%s: worth %g instead of %g", path, solution.score, score)
	}

	return solution, nil
}
