package stage03

import (
	"errors"
	"strings"
)

type Requirement struct{ ID, Component, Check string }

func Validate(items []Requirement) error {
	seen := map[string]bool{}
	for _, r := range items {
		if strings.TrimSpace(r.ID) == "" || strings.TrimSpace(r.Component) == "" || strings.TrimSpace(r.Check) == "" || seen[r.ID] {
			return errors.New("missing ownership/check or duplicate ID")
		}
		seen[r.ID] = true
	}
	if len(items) == 0 {
		return errors.New("empty specification")
	}
	return nil
}
