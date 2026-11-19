package stage12

import (
	"context"
	"testing"
)

func TestAggregateAndParallel(t *testing.T) {
	a, u, err := Aggregate([]Finding{{"reader", "A test exists", "supported", []string{"file-1"}}, {"reviewer", "No execution result", "uncertain", nil}}, map[string]bool{"file-1": true})
	if err != nil || len(a) != 1 || len(u) != 1 {
		t.Fatal(a, u, err)
	}
	if _, _, err = Aggregate(a, nil); err == nil {
		t.Fatal("scope ignored")
	}
	jobs := []Specialist{func(context.Context) (Finding, error) { return Finding{Agent: "one"}, nil }, func(context.Context) (Finding, error) { return Finding{Agent: "two"}, nil }}
	got, err := Parallel(context.Background(), jobs)
	if err != nil || got[0].Agent != "one" || got[1].Agent != "two" {
		t.Fatal(got, err)
	}
}
