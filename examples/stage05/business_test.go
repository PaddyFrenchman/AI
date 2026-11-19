package stage05

import (
	"context"
	"database/sql"
	"errors"
	"testing"
)

func TestScope(t *testing.T) {
	rows := []Row{{"alpha", Employee{"e1", "engineering", true}}, {"beta", Employee{"e1", "finance", true}}}
	e, err := Lookup(context.Background(), rows, "alpha", "e1")
	if err != nil || e.Team != "engineering" {
		t.Fatal(e, err)
	}
	if _, err = Lookup(context.Background(), rows, "alpha", "e1' OR 1=1 --"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = Lookup(ctx, rows, "alpha", "e1"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
