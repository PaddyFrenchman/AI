package stage14

import "testing"

func TestAuthorization(t *testing.T) {
	p := &Principal{"alpha", map[string]bool{"read": true}}
	if Authorize(p, "alpha", "read") != nil {
		t.Fatal("allowed read denied")
	}
	for _, tc := range []struct{ tenant, op string }{{"beta", "read"}, {"alpha", "grant"}} {
		if Authorize(p, tc.tenant, tc.op) == nil {
			t.Fatal("unauthorized operation accepted")
		}
	}
	if Authorize(nil, "alpha", "read") == nil {
		t.Fatal("missing identity accepted")
	}
}
