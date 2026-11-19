package stage09

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"strings"
)

type Proposal struct {
	Kind, Name, CallID, Text string
	Args                     json.RawMessage
}
type Observation struct {
	CallID string
	Result json.RawMessage
}
type Model func(context.Context, []Observation) (Proposal, error)
type Tool func(context.Context, json.RawMessage) (json.RawMessage, error)

func Run(ctx context.Context, model Model, tools map[string]Tool, maxTurns, maxCalls int) (string, []Observation, error) {
	history := []Observation{}
	seen := map[string]bool{}
	calls := 0
	for turn := 0; turn < maxTurns; turn++ {
		if err := ctx.Err(); err != nil {
			return "", history, err
		}
		p, err := model(ctx, history)
		if err != nil {
			return "", history, err
		}
		if p.Kind == "final" && strings.TrimSpace(p.Text) != "" {
			return p.Text, history, nil
		}
		tool, ok := tools[p.Name]
		if p.Kind != "tool" || !ok || p.CallID == "" || seen[p.CallID] {
			return "", history, errors.New("invalid proposal or call ID")
		}
		if calls >= maxCalls {
			return "", history, errors.New("tool budget exhausted")
		}
		seen[p.CallID] = true
		calls++
		value, err := tool(ctx, p.Args)
		if err != nil {
			return "", history, err
		}
		if len(value) > 4000 || !json.Valid(value) {
			return "", history, errors.New("invalid or oversized observation")
		}
		history = append(history, Observation{p.CallID, value})
	}
	return "", history, errors.New("turn budget exhausted")
}
func ReadFixture(ctx context.Context, directory, path string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	for _, part := range strings.Split(path, "/") {
		if strings.HasPrefix(part, ".") {
			return nil, errors.New("hidden or traversal path denied")
		}
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	file, err := root.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 65537))
	if err != nil {
		return nil, err
	}
	if len(data) > 65536 {
		return nil, errors.New("file too large")
	}
	return data, nil
}
