package chaingame

import "testing"

func TestHistogram_String(t *testing.T) {
	h := Histogram{Red: 1, Green: 2}
	red, green := Red, Green

	want := "[" + red.AnsiColoredString("R") + ":1 " + green.AnsiColoredString("G") + ":2]"

	if got := h.String(); got != want {
		t.Errorf("wanted %s, got %s", want, got)
	}
}
