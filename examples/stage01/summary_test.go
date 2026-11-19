package stage01

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDecode(t *testing.T) {
	good := `{"summary":"A test exists","confidence_note":"No execution evidence","source_ids":["s1"]}`
	if _, err := Decode([]byte(good), map[string]bool{"s1": true}); err != nil {
		t.Fatal(err)
	}
	cases := []string{`{"summary":`, strings.Replace(good, `["s1"]`, `"s1"`, 1), strings.Replace(good, `"s1"`, `"unknown"`, 1), strings.Replace(good, `["s1"]`, `["s1","s1"]`, 1), strings.Replace(good, `"summary":`, `"approved":true,"summary":`, 1), strings.Replace(good, `"A test exists"`, `null`, 1), strings.Replace(good, `"A test exists"`, `""`, 1), strings.Replace(good, `["s1"]`, `null`, 1), good + ` {}`, strings.Replace(good, `"summary":`, `"summary":"duplicate","summary":`, 1)}
	for _, bad := range cases {
		t.Run(bad, func(t *testing.T) {
			if _, err := Decode([]byte(bad), map[string]bool{"s1": true}); err == nil {
				t.Fatal("invalid output accepted")
			}
		})
	}
}
func TestMissingAndSemanticLimit(t *testing.T) {
	data, _ := json.Marshal(Summary{Missing, "No source provided", []string{}})
	if _, err := Decode(data, nil); err != nil {
		t.Fatal(err)
	}
	data, _ = json.Marshal(Summary{"Merged and all tests passed", "Not verified", []string{"s1"}})
	if _, err := Decode(data, map[string]bool{"s1": true}); err != nil {
		t.Fatal("mechanical validation must not masquerade as semantic review", err)
	}
}
func TestCall(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Error("request boundary")
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
		}
		if payload["model"] != "fixture-model" {
			t.Error("model missing")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "completed", "usage": map[string]int{"input_tokens": 10, "output_tokens": 5, "total_tokens": 15}, "output": []any{map[string]any{"type": "reasoning"}, map[string]any{"type": "message", "content": []any{map[string]any{"type": "output_text", "text": `{"summary":"A test exists","confidence_note":"No merge evidence","source_ids":["s1"]}`}}}}})
	}))
	defer server.Close()
	_, usage, err := Call(context.Background(), server.Client(), server.URL, "test-key", "fixture-model", "What exists?", []Source{{"s1", "A test exists"}})
	if err != nil || usage == nil || usage.Total != 15 {
		t.Fatal(usage, err)
	}
}
func TestHTTPErrorAndIncomplete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(401) }))
	defer server.Close()
	if _, _, err := Call(context.Background(), server.Client(), server.URL, "test-key", "fixture", "q", nil); err == nil {
		t.Fatal("HTTP failure accepted")
	}
	if _, err := Extract(Envelope{Status: "incomplete"}); err == nil {
		t.Fatal("incomplete accepted")
	}
	if _, err := Payload("fixture", "q", []Source{{"s", strings.Repeat("x", 13000)}}); err == nil {
		t.Fatal("oversize input accepted")
	}
}
func TestRetry(t *testing.T) {
	calls := 0
	boom := errors.New("transient")
	err := Retry(context.Background(), 3, func(context.Context) (bool, time.Duration, error) { calls++; return true, 0, boom })
	if !errors.Is(err, boom) || calls != 3 {
		t.Fatal(calls, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Retry(ctx, 3, func(context.Context) (bool, time.Duration, error) {
		t.Fatal("called after cancellation")
		return false, 0, nil
	}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	if err := Retry(ctx, 3, func(context.Context) (bool, time.Duration, error) { return true, time.Hour, boom }); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
}
