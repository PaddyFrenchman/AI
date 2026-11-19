package stage07

import (
	"context"
	"errors"
	"github.com/PaddyFrenchman/AI/examples/internal/httpjson"
	"net/http"
	"net/url"
	"strings"
)

type Hit struct {
	ID      any     `json:"id"`
	Score   float64 `json:"score"`
	Payload struct {
		Tenant  string `json:"tenant"`
		ChunkID string `json:"chunk_id"`
	} `json:"payload"`
}

func Query(ctx context.Context, client *http.Client, base, key, collection, authenticatedTenant string, vector []float64, exact bool) ([]Hit, error) {
	if collection == "" || authenticatedTenant == "" || len(vector) == 0 {
		return nil, errors.New("collection, authenticated scope and vector required")
	}
	body := map[string]any{"query": vector, "limit": 5, "with_payload": true, "params": map[string]any{"exact": exact, "hnsw_ef": 64},
		"filter": map[string]any{"must": []any{map[string]any{"key": "tenant", "match": map[string]string{"value": authenticatedTenant}}}}}
	var out struct {
		Result struct {
			Points []Hit `json:"points"`
		} `json:"result"`
	}
	endpoint := strings.TrimRight(base, "/") + "/collections/" + url.PathEscape(collection) + "/points/query"
	if err := httpjson.Do(ctx, client, "POST", endpoint, map[string]string{"api-key": key}, body, &out); err != nil {
		return nil, err
	}
	for _, p := range out.Result.Points {
		if p.Payload.Tenant != authenticatedTenant {
			return nil, errors.New("store returned out-of-scope payload")
		}
	}
	return out.Result.Points, nil
}
