package stage04

import "testing"

func TestGate(t *testing.T) {
	for _, tc := range []struct {
		in   Evidence
		want bool
	}{{Evidence{true, 0, .95, .5}, true}, {Evidence{true, 1, 1, .1}, false}, {Evidence{true, 0, .8, .1}, false}} {
		if Pass(tc.in) != tc.want {
			t.Fatal(tc)
		}
	}
}
