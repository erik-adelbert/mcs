package samegame

import (
	"reflect"
	"testing"

	"mcs/pkg/chaingame"
)

func TestSameBoard_Remove(t *testing.T) {
	board := NewSameBoard(2, 3)
	board.Load([]string{"GRG", "GGB"}) // one Green block stays

	for _, tile := range board.Tiles() {
		if board.TileColor(tile) == chaingame.Green {
			board = board.Remove(tile)
			break
		}
	}

	want := chaingame.Histogram{chaingame.Green: 1, chaingame.Red: 1, chaingame.Blue: 1}
	if !reflect.DeepEqual(board.Histogram, want) {
		t.Errorf("histogram: wanted %v, got %v", want, board.Histogram)
	}
}
