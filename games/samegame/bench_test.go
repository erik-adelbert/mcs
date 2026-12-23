package samegame

import (
	"math/rand"
	"testing"

	"mcs/pkg/chaingame"
)

func BenchmarkSample(b *testing.B) {
	rng := rand.New(rand.NewSource(1))
	colors := []chaingame.Color{chaingame.Red, chaingame.Green, chaingame.Blue, chaingame.Yellow, chaingame.Violet}

	board := NewSameBoard(15, 15)
	for _, row := range board.Board {
		for j := range row {
			row[j] = colors[rng.Intn(len(colors))]
			board.Histogram[row[j]]++
		}
	}

	b.ReportAllocs()
	for b.Loop() {
		State(board).Clone().Sample(nil, TabooColor)
	}
}
