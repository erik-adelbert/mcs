package chaingame_test

import (
	"math/rand"
	"testing"

	"github.com/erik-adelbert/mcs/games/clickomania"
	"github.com/erik-adelbert/mcs/games/samegame"
	"github.com/erik-adelbert/mcs/pkg/chaingame"
)

func TestGame_Remove(t *testing.T) {
	game := chaingame.NewGame(2, 3, samegame.Rules{})
	game.Load([]string{"GRG", "GGB"}) // one Green block stays
	before := game.Clone()

	after := game.Remove(game.TileAt(0, 0))

	want := chaingame.Histogram{chaingame.Green: 1, chaingame.Red: 1, chaingame.Blue: 1}
	if after.Histogram != want {
		t.Errorf("histogram: wanted %v, got %v", want, after.Histogram)
	}
	if got := before.Histogram[chaingame.Green]; got != 4 {
		t.Errorf("the clone has been modified: %d green blocks", got)
	}
}

// Loading a board again forgets the previous one.
func TestGame_Load(t *testing.T) {
	game := chaingame.NewGame(1, 2, samegame.Rules{})
	game.Load([]string{"RR"})
	game.Load([]string{"BB"})

	if want := (chaingame.Histogram{chaingame.Blue: 2}); game.Histogram != want {
		t.Errorf("wanted %v, got %v", want, game.Histogram)
	}
}

// The score of a playout must be the one obtained by replaying its moves,
// whatever the rules.
func TestGame_Sample(t *testing.T) {
	for _, rules := range []chaingame.Rules{samegame.Rules{}, clickomania.Rules{}} {
		var tiler chaingame.Tiler

		for n := range 100 {
			game := chaingame.NewGame(15, 15, rules)
			game.Randomize(chaingame.Red, chaingame.Green, chaingame.Blue)

			replay := game.Clone()
			score, moves := game.Sample(&tiler, nil, chaingame.TabooColor)

			want := 0.0
			for _, move := range moves {
				want += rules.Move(len(move))
				replay = replay.Remove(move)
			}
			want += rules.End(sum(replay.Board.Histogram()), 15*15)

			if score != want {
				t.Fatalf("%T, playout #%d: wanted %g, got %g", rules, n, want, score)
			}
			if left := len(replay.Tiles()); left != 0 {
				t.Fatalf("%T, playout #%d: %d moves left", rules, n, left)
			}
		}
	}
}

func sum(h chaingame.Histogram) (total int) {
	for _, count := range h {
		total += count
	}
	return
}

func BenchmarkGame_Sample(b *testing.B) {
	rng := rand.New(rand.NewSource(1))
	colors := []chaingame.Color{chaingame.Red, chaingame.Green, chaingame.Blue, chaingame.Yellow, chaingame.Violet}

	game := chaingame.NewGame(15, 15, samegame.Rules{})
	for _, row := range game.Board {
		for j := range row {
			row[j] = colors[rng.Intn(len(colors))]
			game.Histogram[row[j]]++
		}
	}

	var tiler chaingame.Tiler
	b.ReportAllocs()
	for b.Loop() {
		game.Clone().Sample(&tiler, nil, chaingame.TabooColor)
	}
}
