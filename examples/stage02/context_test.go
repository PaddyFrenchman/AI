package stage02

import (
	"strings"
	"testing"
)

func TestAssemble(t *testing.T) {
	items := []Item{{"policy", "Use evidence only", 9, true}, {"new", "current source revision", 8, false}, {"old", "older irrelevant details", 1, false}}
	count := func(s string) int { return len(strings.Fields(s)) }
	got, used, err := Assemble(items, 6, count)
	if err != nil || used != 6 || len(got) != 2 || got[1].ID != "new" {
		t.Fatal(got, used, err)
	}
	if _, _, err := Assemble(items, 2, count); err == nil {
		t.Fatal("required context dropped")
	}
	if _, _, err := Assemble(append(items, items[0]), 10, count); err == nil {
		t.Fatal("duplicate IDs accepted")
	}
}
