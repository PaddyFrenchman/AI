package stage06

import (
	"context"
	"errors"
	"github.com/PaddyFrenchman/AI/examples/internal/httpjson"
	"math"
	"net/http"
	"sort"
)

type Record struct {
	ID     string
	Vector []float64
}
type Hit struct {
	ID    string
	Score float64
}

func Unit(v []float64) ([]float64, error) {
	sum := 0.0
	for _, x := range v {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, errors.New("nonfinite vector")
		}
		sum += x * x
	}
	if sum == 0 || math.IsInf(sum, 0) {
		return nil, errors.New("zero or overflowing norm")
	}
	out := make([]float64, len(v))
	for i, x := range v {
		out[i] = x / math.Sqrt(sum)
	}
	return out, nil
}
func Search(query []float64, records []Record, k int) ([]Hit, error) {
	if k < 1 {
		return nil, errors.New("positive k required")
	}
	q, err := Unit(query)
	if err != nil {
		return nil, err
	}
	hits := []Hit{}
	seen := map[string]bool{}
	for _, r := range records {
		if r.ID == "" || seen[r.ID] || len(r.Vector) != len(q) {
			return nil, errors.New("ID or dimension mismatch")
		}
		seen[r.ID] = true
		v, err := Unit(r.Vector)
		if err != nil {
			return nil, err
		}
		score := 0.0
		for i := range q {
			score += q[i] * v[i]
		}
		hits = append(hits, Hit{r.ID, score})
	}
	sort.Slice(hits, func(i, j int) bool {
		if hits[i].Score == hits[j].Score {
			return hits[i].ID < hits[j].ID
		}
		return hits[i].Score > hits[j].Score
	})
	if len(hits) > k {
		hits = hits[:k]
	}
	return hits, nil
}

// Embed uses a documented embeddings endpoint; a supplied URL is trusted config.
func Embed(ctx context.Context, client *http.Client, url, key, model string, input []string) ([][]float64, error) {
	if len(input) == 0 || model == "" || key == "" {
		return nil, errors.New("model, key and input required")
	}
	var response struct {
		Data []struct {
			Index     int       `json:"index"`
			Embedding []float64 `json:"embedding"`
		} `json:"data"`
	}
	err := httpjson.Do(ctx, client, "POST", url, map[string]string{"Authorization": "Bearer " + key}, map[string]any{"model": model, "input": input, "encoding_format": "float"}, &response)
	if err != nil {
		return nil, err
	}
	if len(response.Data) != len(input) {
		return nil, errors.New("embedding count mismatch")
	}
	out := make([][]float64, len(input))
	dimension := 0
	for _, row := range response.Data {
		if row.Index < 0 || row.Index >= len(out) || out[row.Index] != nil {
			return nil, errors.New("invalid embedding index")
		}
		if dimension == 0 {
			dimension = len(row.Embedding)
		}
		if len(row.Embedding) != dimension {
			return nil, errors.New("dimension mismatch")
		}
		v, err := Unit(row.Embedding)
		if err != nil {
			return nil, err
		}
		out[row.Index] = v
	}
	return out, nil
}
