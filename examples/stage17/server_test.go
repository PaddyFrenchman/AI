package stage17

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPContract(t *testing.T) {
	h, err := New("test-token", func(context.Context, string) (Reply, error) {
		return Reply{"Synthetic source: approval required", []string{"policy"}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		body, token string
		want        int
	}{{`{"question":"q"}`, "", 401}, {`{"question":"q"}`, "test-token", 200}, {`{"question":""}`, "test-token", 422}, {`{"question":"q","approved":true}`, "test-token", 400}, {`{"question":"q"} {}`, "test-token", 400}} {
		r := httptest.NewRequest("POST", "/summaries", strings.NewReader(tc.body))
		if tc.token != "" {
			r.Header.Set("Authorization", "Bearer "+tc.token)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.want {
			t.Fatal(w.Code, tc.want, w.Body.String())
		}
	}
	if _, err = New("", nil); err == nil {
		t.Fatal("unconfigured server accepted")
	}
}
