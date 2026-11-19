package stage16

import "testing"

func TestModalities(t *testing.T) {
	for _, mode := range []string{"text", "image", "audio"} {
		r, err := Normalize(Candidate{mode, "e1", "docs", "viewer", "s1", false}, map[string]bool{"docs": true})
		if err != nil || r.Status != "candidate" {
			t.Fatal(r, err)
		}
	}
	r, err := Normalize(Candidate{"audio", "e1", "docs", "viewer", "s2", true}, map[string]bool{"docs": true})
	if err != nil || r.Status != "needs_clarification" {
		t.Fatal(r, err)
	}
}
