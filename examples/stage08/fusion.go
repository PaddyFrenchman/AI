package stage08

import (
	"errors"
	"sort"
)

type Score struct {
	ID    string
	Value float64
}

func RRF(rankings [][]string, c float64) ([]Score, error) {
	if c <= 0 {
		return nil, errors.New("positive smoothing constant required")
	}
	scores := map[string]float64{}
	for _, list := range rankings {
		seen := map[string]bool{}
		for i, id := range list {
			if seen[id] {
				continue
			}
			seen[id] = true
			scores[id] += 1 / (c + float64(i+1))
		}
	}
	out := []Score{}
	for id, value := range scores {
		out = append(out, Score{id, value})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Value == out[j].Value {
			return out[i].ID < out[j].ID
		}
		return out[i].Value > out[j].Value
	})
	return out, nil
}
func Recall(ranking []string, relevant map[string]bool, k int) *float64 {
	total := 0
	for _, yes := range relevant {
		if yes {
			total++
		}
	}
	if total == 0 {
		return nil
	}
	found := map[string]bool{}
	for i, id := range ranking {
		if i >= k {
			break
		}
		if relevant[id] {
			found[id] = true
		}
	}
	v := float64(len(found)) / float64(total)
	return &v
}
