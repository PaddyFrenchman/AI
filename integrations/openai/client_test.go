package coursesdk

import (
	"context"
	"encoding/json"
	"github.com/PaddyFrenchman/AI/examples/stage01"
	openai "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSDKContract(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input map[string]any
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Error(err)
		}
		if input["text"] == nil || input["model"] != "fixture-model" {
			t.Error("schema/model lost")
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "resp_fixture", "object": "response", "status": "completed", "output": []any{map[string]any{"type": "message", "role": "assistant", "content": []any{map[string]any{"type": "output_text", "text": `{"summary":"A test exists","confidence_note":"No execution evidence","source_ids":["s1"]}`}}}}})
	}))
	defer server.Close()
	client := openai.NewClient(option.WithAPIKey("fixture-key"), option.WithBaseURL(server.URL), option.WithHTTPClient(server.Client()), option.WithMaxRetries(0))
	result, err := Call(context.Background(), client, "fixture-model", "q", []stage01.Source{{ID: "s1", Text: "A test exists"}})
	if err != nil || result.SourceIDs[0] != "s1" {
		t.Fatal(result, err)
	}
}
