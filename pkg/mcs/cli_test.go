package mcs

import "testing"

func TestExportName(t *testing.T) {
	tests := map[string]string{
		"":         "",
		"?":        "?",
		"..":       "..",
		"help":     "Help",
		"/0/1":     "/0/1",
		"/0/state": "/0/State",
		"../best":  "../Best",
		"0/":       "0/",
	}

	for in, want := range tests {
		if got := exportName(in); got != want {
			t.Errorf("%q: wanted %q, got %q", in, want, got)
		}
	}
}
