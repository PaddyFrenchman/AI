package stage10

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestRecoveryBoundary(t *testing.T) {
	action := Action{"alpha", "e1", "docs", "viewer"}
	s := State{ID: "r1", Digest: Digest(action), Status: "pending_approval"}
	changed := action
	changed.Access = "editor"
	if _, err := Decide(s, changed, true); err == nil {
		t.Fatal("changed action approved")
	}
	rejected, err := Decide(s, action, false)
	if err != nil || rejected.Status != "rejected" {
		t.Fatal(rejected, err)
	}
	approved, err := Decide(s, action, true)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "state.json")
	if err = Save(path, approved); err != nil {
		t.Fatal(err)
	}
	calls := 0
	result, err := Execute(path, action, func(key string) (string, error) { calls++; return "", errors.New("receipt lost") })
	if err == nil || result.Status != "unknown_outcome" {
		t.Fatal(result, err)
	}
	if _, err = Execute(path, action, func(string) (string, error) { calls++; return "receipt", nil }); err == nil || calls != 1 {
		t.Fatal("uncertain action blindly replayed")
	}
	restored, err := Load(path)
	if err != nil || restored.Status != "unknown_outcome" {
		t.Fatal(restored, err)
	}
}
