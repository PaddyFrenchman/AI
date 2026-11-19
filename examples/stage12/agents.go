package stage12

import (
	"context"
	"errors"
)

type Finding struct {
	Agent, Claim, Status string
	SourceIDs            []string
}

func Aggregate(items []Finding, allowed map[string]bool) ([]Finding, []Finding, error) {
	accepted, unresolved := []Finding{}, []Finding{}
	for _, item := range items {
		if item.Status != "supported" && item.Status != "uncertain" && item.Status != "failed" {
			return nil, nil, errors.New("invalid specialist status")
		}
		for _, id := range item.SourceIDs {
			if !allowed[id] {
				return nil, nil, errors.New("specialist exceeded source scope")
			}
		}
		if item.Status == "supported" && len(item.SourceIDs) > 0 {
			accepted = append(accepted, item)
		} else {
			unresolved = append(unresolved, item)
		}
	}
	return accepted, unresolved, nil
}

type Specialist func(context.Context) (Finding, error)

// Buffered delivery avoids stranded senders; specialists must honor cancellation.
func Parallel(ctx context.Context, jobs []Specialist) ([]Finding, error) {
	type result struct {
		index   int
		finding Finding
		err     error
	}
	ch := make(chan result, len(jobs))
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	for i, job := range jobs {
		go func(i int, job Specialist) { f, err := job(ctx); ch <- result{i, f, err} }(i, job)
	}
	out := make([]Finding, len(jobs))
	for range jobs {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case r := <-ch:
			if r.err != nil {
				return nil, r.err
			}
			out[r.index] = r.finding
		}
	}
	return out, nil
}
