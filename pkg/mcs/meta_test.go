package mcs

import (
	"testing"
	"time"
)

func TestMetaCycle(t *testing.T) {
	tests := []struct{ duration, want time.Duration }{
		{time.Minute, slot},
		{30 * time.Minute, slot},
		{31 * time.Minute, 31 * time.Minute / 2},
		{50 * time.Minute, 25 * time.Minute},
		{51 * time.Minute, 51 * time.Minute / 4},
		{80 * time.Minute, 20 * time.Minute},
	}

	for _, test := range tests {
		if got := metaCycle(test.duration); got != test.want {
			t.Errorf("%v: wanted %v, got %v", test.duration, test.want, got)
		}
	}
}
