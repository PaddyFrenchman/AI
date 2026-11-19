package stage08

import "testing"

func TestFusion(t *testing.T) {
	got, err := RRF([][]string{{"a", "b"}, {"b", "c"}}, 60)
	if err != nil || got[0].ID != "b" {
		t.Fatal(got, err)
	}
	v := Recall([]string{"x", "b"}, map[string]bool{"a": true, "b": true}, 2)
	if v == nil || *v != .5 {
		t.Fatal(v)
	}
	if Recall(nil, nil, 3) != nil {
		t.Fatal("unanswerable denominator invented")
	}
}
