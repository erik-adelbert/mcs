package command

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/erik-adelbert/mcs/games/samegame"
	"github.com/erik-adelbert/mcs/pkg/chaingame"
	"github.com/erik-adelbert/mcs/pkg/mcs"
)

func TestLoad(t *testing.T) {
	files, err := filepath.Glob("../../assets/*/*.txt")
	if err != nil || len(files) == 0 {
		t.Fatalf("no problem found (%v)", err)
	}
	for _, file := range files {
		if _, err := Load(file, samegame.Rules{}); err != nil {
			t.Error(err)
		}
	}

	if _, err := Load("nowhere.txt", samegame.Rules{}); !os.IsNotExist(err) {
		t.Errorf("a missing file: got %v", err)
	}
}

func TestRead(t *testing.T) {
	game, err := read(strings.NewReader("2 3 2\nRRG\r\nGGR\n"), samegame.Rules{})
	if h, w := game.Dims(); err != nil || h != 2 || w != 3 || game.Histogram != (chaingame.Histogram{chaingame.Red: 3, chaingame.Green: 3}) {
		t.Errorf("wanted 3 red and 3 green blocks on 2 rows, got %v (%v)", game, err)
	}

	for name, text := range map[string]string{
		"empty":          "",
		"no dimensions":  "RRG\nGGR\n",
		"no row":         "0 3\n",
		"too large":      "1 257\n",
		"missing row":    "2 3\nRRG\n",
		"short row":      "2 3\nRRG\nGG\n",
		"row too long":   "2 3\nRRG\nGGRR\n",
		"negative width": "2 -3\n",
	} {
		if _, err := read(strings.NewReader(text), samegame.Rules{}); err == nil {
			t.Errorf("%s: wanted an error", name)
		}
	}
}

func TestReplay(t *testing.T) {
	game, err := read(strings.NewReader("1 4\nRGGR\n"), samegame.Rules{})
	if err != nil {
		t.Fatal(err)
	}
	before := game.Clone()

	var out strings.Builder
	first := game.TileAt(0, 1)
	then := game.Clone().Remove(first).TileAt(0, 0)
	Replay(&out, game, mcs.Decision{Moves: []chaingame.Tile{first, then}})

	if got := out.String(); strings.Count(got, "Removed") != 2 || !strings.Contains(got, "Empty") {
		t.Errorf("wanted two moves and an empty board, got %s", got)
	}
	if game.Histogram != before.Histogram || game.TileAt(0, 1).String() != before.TileAt(0, 1).String() {
		t.Error("the game has been modified")
	}
}

// An interruption stops the search, not the program.
func TestContext_Interrupt(t *testing.T) {
	ctx, cancel := Context(time.Minute)
	defer cancel()

	if err := syscall.Kill(os.Getpid(), syscall.SIGINT); err != nil {
		t.Skip(err)
	}
	select {
	case <-ctx.Done():
	case <-time.After(5 * time.Second):
		t.Error("the context isn't done")
	}
}
