package stage17

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"
)

type Reply struct {
	Summary   string   `json:"summary"`
	SourceIDs []string `json:"source_ids"`
}
type Summarizer func(context.Context, string) (Reply, error)

func New(token string, service Summarizer) (http.Handler, error) {
	if token == "" || service == nil {
		return nil, errors.New("token and service required")
	}
	mux := http.NewServeMux()
	slots := make(chan struct{}, 2)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"process": "alive"})
	})
	mux.HandleFunc("POST /summaries", func(w http.ResponseWriter, r *http.Request) {
		presented := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if r.Header.Get("Authorization") == presented || subtle.ConstantTimeCompare([]byte(presented), []byte(token)) != 1 {
			http.Error(w, "authentication required", 401)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 8192)
		defer r.Body.Close()
		var input struct {
			Question *string `json:"question"`
		}
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&input); err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				http.Error(w, "body limit", 413)
			} else {
				http.Error(w, "invalid JSON", 400)
			}
			return
		}
		var extra any
		if dec.Decode(&extra) != io.EOF {
			http.Error(w, "one JSON object required", 400)
			return
		}
		if input.Question == nil || strings.TrimSpace(*input.Question) == "" || len(*input.Question) > 2000 {
			http.Error(w, "question required within limit", 422)
			return
		}
		admission, cancel := context.WithTimeout(r.Context(), 50*time.Millisecond)
		defer cancel()
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		case <-admission.Done():
			http.Error(w, "capacity exhausted", 503)
			return
		}
		ctx, stop := context.WithTimeout(r.Context(), 2*time.Second)
		defer stop()
		reply, err := service(ctx, *input.Question)
		if err != nil {
			http.Error(w, "dependency unavailable", 502)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(reply)
	})
	return mux, nil
}
