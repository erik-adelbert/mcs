package mcs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/erik-adelbert/mcs/games/samegame"
	"github.com/erik-adelbert/mcs/pkg/chaingame"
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
		written, err := SaveBest(dir, "somewhere/problem01.txt", Decision{Score: step.score})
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
	if written, err := SaveBest(dir, path, Decision{Score: 1}); written || err == nil {
		t.Errorf("another kind of file mustn't be overwritten")
	}
}

// A stored solution is read back as it was, and only if it can be played.
func TestLoadBest(t *testing.T) {
	board := chaingame.NewGame(4, 4, samegame.Rules{})
	board.Load([]string{"RRGB", "BGBG", "GGRR", "BRBB"})
	initial := board

	game := sample(initial.Clone(), new(chaingame.Tiler), nil, chaingame.TabooColor)

	dir := t.TempDir()
	if _, err := SaveBest(dir, "problem01.txt", game); err != nil {
		t.Fatal(err)
	}

	got, err := LoadBest(dir, "problem01.txt", initial)
	if err != nil || got.String() != game.String() {
		t.Errorf("wanted %v, got %v (%v)", game, got, err)
	}

	for name, text := range map[string]string{
		"score": strings.Replace(game.String(), "score: ", "score: 1", 1),
		"move":  "score: 1000\n 0: (0,0){3}\n",
		"block": "score: 1000\n 0: (9,9){2}\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadBest(dir, name, initial); err == nil {
			t.Errorf("wrong %s: wanted an error", name)
		}
	}
}
