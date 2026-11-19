package stage10

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type Action struct{ Tenant, Employee, Application, Access string }
type State struct{ ID, Digest, Status, Receipt string }

func Digest(action Action) string {
	data, _ := json.Marshal(action)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Save is a POSIX local-file checkpoint, not multi-replica concurrency control.
func Save(path string, s State) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".workflow-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	if err = os.Rename(name, path); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
func Load(path string) (State, error) {
	var s State
	data, err := os.ReadFile(path)
	if err != nil {
		return s, err
	}
	err = json.Unmarshal(data, &s)
	return s, err
}

// The application must authenticate/authorize the decision before invoking this.
func Decide(s State, current Action, approve bool) (State, error) {
	if s.Status != "pending_approval" || s.Digest != Digest(current) {
		return s, errors.New("state or approved-action digest mismatch")
	}
	if approve {
		s.Status = "approved"
	} else {
		s.Status = "rejected"
	}
	return s, nil
}
func Execute(path string, current Action, perform func(string) (string, error)) (State, error) {
	s, err := Load(path)
	if err != nil {
		return s, err
	}
	if s.Status != "approved" || s.Digest != Digest(current) {
		return s, errors.New("execution not authorized by state")
	}
	s.Status = "executing"
	if err = Save(path, s); err != nil {
		return s, err
	}
	receipt, actionErr := perform(s.ID)
	if actionErr != nil {
		s.Status = "unknown_outcome"
	} else {
		s.Status = "completed"
		s.Receipt = receipt
	}
	if err = Save(path, s); err != nil {
		return s, err
	}
	return s, actionErr
}
