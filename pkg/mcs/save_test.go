package mcs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A stored solution is only replaced by a better one.
func TestSaveBest(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "solutions")

	for _, step := range []struct {
		score   float64
		written bool
		want    string
	}{
		{100, true, "score: 100"},
		{90, false, "score: 100"},
		{100, false, "score: 100"},
		{110, true, "score: 110"},
	} {
		written, err := SaveBest(dir, "somewhere/problem01.txt", Decision{score: step.score})
		if err != nil || written != step.written {
			t.Fatalf("%g: wanted written %v, got %v (%v)", step.score, step.written, written, err)
		}

		got, err := os.ReadFile(filepath.Join(dir, "problem01.txt"))
		if err != nil || !strings.HasPrefix(string(got), step.want+"\n") {
			t.Fatalf("%g: wanted %q, got %q (%v)", step.score, step.want, got, err)
		}
	}

	if files, _ := os.ReadDir(dir); len(files) != 1 {
		t.Errorf("temporary files are left: %v", files)
	}

	path := filepath.Join(dir, "problem02.txt")
	if err := os.WriteFile(path, []byte("15 15\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if written, err := SaveBest(dir, path, Decision{score: 1}); written || err == nil {
		t.Errorf("another kind of file mustn't be overwritten")
	}
}
