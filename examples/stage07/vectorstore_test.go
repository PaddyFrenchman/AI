package stage07

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFilteredQuery(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["filter"] == nil || r.Header.Get("api-key") != "fixture-key" {
			t.Error("missing scope/auth")
		}
		_, _ = w.Write([]byte(`{"result":{"points":[{"id":1,"score":1,"payload":{"tenant":"alpha","chunk_id":"policy-1"}}]}}`))
	}))
	defer s.Close()
	points, err := Query(context.Background(), s.Client(), s.URL, "fixture-key", "course", "alpha", []float64{1, 0}, true)
	if err != nil || len(points) != 1 {
		t.Fatal(points, err)
	}
	if _, err = Query(context.Background(), s.Client(), s.URL, "fixture-key", "course", "beta", []float64{1, 0}, false); err == nil {
		t.Fatal("cross-tenant response accepted")
	}
}
