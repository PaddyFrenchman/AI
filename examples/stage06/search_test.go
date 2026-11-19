package stage06

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSearch(t *testing.T) {
	got, err := Search([]float64{1, 0}, []Record{{"policy", []float64{2, 0}}, {"other", []float64{0, 1}}}, 1)
	if err != nil || got[0].ID != "policy" {
		t.Fatal(got, err)
	}
	if _, err = Search([]float64{1, 0}, []Record{{"bad", []float64{1}}}, 1); err == nil {
		t.Fatal("dimension mismatch")
	}
	if _, err = Unit([]float64{0, 0}); err == nil {
		t.Fatal("zero vector accepted")
	}
}
func TestEmbeddingProtocol(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"index":1,"embedding":[0,2]},{"index":0,"embedding":[2,0]}]}`))
	}))
	defer s.Close()
	v, err := Embed(context.Background(), s.Client(), s.URL, "fixture-key", "fixture-model", []string{"a", "b"})
	if err != nil || v[0][0] != 1 || v[1][1] != 1 {
		t.Fatal(v, err)
	}
}
