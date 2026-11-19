package stage09

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLoop(t *testing.T) {
	model := func(ctx context.Context, h []Observation) (Proposal, error) {
		if len(h) == 0 {
			return Proposal{Kind: "tool", Name: "lookup", CallID: "c1", Args: json.RawMessage(`{}`)}, nil
		}
		return Proposal{Kind: "final", Text: "Located policy"}, nil
	}
	answer, history, err := Run(context.Background(), model, map[string]Tool{"lookup": func(context.Context, json.RawMessage) (json.RawMessage, error) {
		return json.RawMessage(`{"source_id":"policy"}`), nil
	}}, 4, 2)
	if err != nil || answer == "" || history[0].CallID != "c1" {
		t.Fatal(answer, history, err)
	}
	if _, _, err = Run(context.Background(), model, nil, 4, 2); err == nil {
		t.Fatal("unknown tool accepted")
	}
	if _, _, err = Run(context.Background(), model, map[string]Tool{"lookup": func(context.Context, json.RawMessage) (json.RawMessage, error) { return json.RawMessage(`{}`), nil }}, 4, 0); err == nil {
		t.Fatal("budget ignored")
	}
}
func TestRoot(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "readme.txt"), []byte("evidence"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFixture(context.Background(), dir, "readme.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadFixture(context.Background(), dir, "../outside"); err == nil {
		t.Fatal("traversal accepted")
	}
}
