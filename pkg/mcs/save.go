// Copyright 2018 Erik Adelbert. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package mcs

import (
	"fmt"
	"os"
	"path/filepath"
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
