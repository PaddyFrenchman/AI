package bankops

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/PaddyFrenchman/AI/examples/stage01"
	"github.com/PaddyFrenchman/AI/examples/stage15"
)

type analystFunc func(context.Context, []stage01.Source) (Diagnosis, error)

func (f analystFunc) Analyze(c context.Context, s []stage01.Source) (Diagnosis, error) {
	return f(c, s)
}
func runner(a Analyst, mode string, budget int64) Runner {
	return Runner{Analyst: a, Mode: mode, Budget: stage15.New(budget), Timeout: time.Second}
}
func TestReplayLifecycle(t *testing.T) {
	observations, proof, setupErr := CancellationScenario(context.Background())
	if setupErr != nil || !proof.ReplayMatched || !proof.StalePostingRejected || proof.Postings != 0 {
		t.Fatal(proof, setupErr)
	}
	r, err := runner(FixtureAnalyst{}, "fixture", 100000).Replay(context.Background(), Principal{"alice"}, observations)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Attempts) != 2 || !r.Updates[1].Coalesced || r.Updates[3].Status != "ignored_stale_or_duplicate" || r.Updates[4].Status != "resolved_by_fresh_observation" {
		t.Fatal(r)
	}
	if r.Updates[0].Condition != "stalled_transfer" || r.Updates[2].Condition != "notification_delay" {
		t.Fatal(r)
	}
	if r.SpentTokens != 0 || r.HeldTokens != 0 || r.Attempts[0].UsageState != "synthetic_unmetered" || r.Attempts[0].EstimatedMicroUSD != nil {
		t.Fatal("fixture misrepresented as paid usage", r)
	}
}
func TestMonitoringSurvivesProviderFailureAndBudgetExhaustion(t *testing.T) {
	a := analystFunc(func(context.Context, []stage01.Source) (Diagnosis, error) {
		return Diagnosis{}, errors.New("provider unavailable")
	})
	r, err := runner(a, "openai", 20000).Replay(context.Background(), Principal{"alice"}, Scenario())
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Attempts) != 1 || r.HeldTokens != 20000 || r.SpentTokens != 0 {
		t.Fatal(r)
	}
	if r.Updates[2].Error == "" || r.Updates[4].Status != "resolved_by_fresh_observation" {
		t.Fatal("monitoring stopped with AI", r)
	}
}
func TestScopeAndStateRegression(t *testing.T) {
	if _, err := runner(FixtureAnalyst{}, "fixture", 100000).Replay(context.Background(), Principal{"bob"}, Scenario()); err == nil {
		t.Fatal("cross-owner read allowed")
	}
	if _, _, err := Tools(context.Background(), Principal{"bob"}, Scenario()[0]); err == nil {
		t.Fatal("tool scope bypass")
	}
	o := Scenario()[2]
	old := Scenario()[0]
	old.Sequence = 4
	conflict := old
	conflict.Sequence = 5
	conflict.TransferVersion = 3
	r, err := runner(FixtureAnalyst{}, "fixture", 100000).Replay(context.Background(), Principal{"alice"}, []Observation{o, old, conflict})
	if err != nil || r.Updates[1].Status != "ignored_stale_transfer_version" || r.Updates[2].Status != "state_conflict_escalation" {
		t.Fatal(r, err)
	}
}
func TestInvalidCitationStillAccountsProviderUsage(t *testing.T) {
	a := analystFunc(func(context.Context, []stage01.Source) (Diagnosis, error) {
		return Diagnosis{stage01.Summary{Summary: "Looks good", ConfidenceNote: "Invalid citation fixture", SourceIDs: []string{"secret"}}, &stage01.Usage{Input: 100, Output: 20, Total: 120}}, nil
	})
	r, err := runner(a, "openai", 20000).Replay(context.Background(), Principal{"alice"}, Scenario()[:1])
	if err != nil || r.Updates[0].Answer != nil || r.Attempts[0].Error == "" || r.SpentTokens != 120 {
		t.Fatal(r, err)
	}
}
func TestCriticalInvariantWithoutAI(t *testing.T) {
	o := Scenario()[2]
	o.JournalCount = 1
	r, err := runner(FixtureAnalyst{}, "fixture", 1).Replay(context.Background(), Principal{"alice"}, []Observation{o})
	if err != nil || r.Updates[0].Status != "critical_escalation" || len(r.Attempts) != 0 {
		t.Fatal(r, err)
	}
}
func TestDeadlineAndKnownOverage(t *testing.T) {
	t.Run("deadline", func(t *testing.T) {
		a := analystFunc(func(ctx context.Context, _ []stage01.Source) (Diagnosis, error) {
			<-ctx.Done()
			return Diagnosis{}, ctx.Err()
		})
		runner := runner(a, "openai", 20000)
		runner.Timeout = time.Millisecond
		r, err := runner.Replay(context.Background(), Principal{"alice"}, Scenario()[:1])
		if err != nil || r.Attempts[0].Error == "" || r.HeldTokens != 20000 {
			t.Fatal(r, err)
		}
	})
	t.Run("overage", func(t *testing.T) {
		a := analystFunc(func(ctx context.Context, s []stage01.Source) (Diagnosis, error) {
			d, _ := (FixtureAnalyst{}).Analyze(ctx, s)
			d.Usage = &stage01.Usage{Input: 20001}
			return d, nil
		})
		r, err := runner(a, "openai", 20000).Replay(context.Background(), Principal{"alice"}, Scenario()[:1])
		if err != nil || r.HeldTokens != 20000 || r.Updates[0].Answer != nil {
			t.Fatal(r, err)
		}
	})
}
func TestRateArithmetic(t *testing.T) {
	v, err := Estimate(&stage01.Usage{Input: 1000, Output: 200}, &RateCard{"fixture", 1000000, 4000000})
	if err != nil || v == nil || *v != 1800 {
		t.Fatal(v, err)
	}
	if v, err := Estimate(nil, nil); v != nil || err != nil {
		t.Fatal(v, err)
	}
	if _, err := Estimate(&stage01.Usage{Input: -1}, &RateCard{"fixture", 1, 1}); err == nil {
		t.Fatal("negative usage")
	}
	if _, err := Estimate(&stage01.Usage{Input: 1 << 62}, &RateCard{"fixture", 1 << 62, 1}); err == nil {
		t.Fatal("overflow")
	}
}
func TestLiveAdapterProtocolLocally(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer synthetic" {
			t.Error("missing credential")
		}
		var request map[string]any
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		if request["model"] != "fixture-model" || request["store"] != false || !strings.Contains(request["input"].([]any)[0].(map[string]any)["content"].(string), "Simple Banking") {
			t.Error(request)
		}
		json.NewEncoder(w).Encode(map[string]any{"id": "fixture-request", "status": "completed", "usage": map[string]int{"input_tokens": 100, "output_tokens": 20, "total_tokens": 120}, "output": []any{map[string]any{"type": "message", "content": []any{map[string]any{"type": "output_text", "text": "{\"summary\":\"The transfer is awaiting processing.\",\"confidence_note\":\"Synthetic HTTP fixture only.\",\"source_ids\":[\"transfer\"]}"}}}}})
	}))
	defer server.Close()
	a := OpenAIAnalyst{server.Client(), "synthetic", "fixture-model", server.URL}
	r, err := runner(a, "openai", 20000).Replay(context.Background(), Principal{"alice"}, Scenario()[:1])
	if err != nil || r.SpentTokens != 120 || r.Updates[0].Answer == nil {
		t.Fatal(r, err)
	}
}

func BenchmarkReplay(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		observations, proof, err := CancellationScenario(context.Background())
		if err != nil || proof.Postings != 0 {
			b.Fatal(err)
		}
		report, err := runner(FixtureAnalyst{}, "fixture", 100000).Replay(context.Background(), Principal{"alice"}, observations)
		if err != nil || len(report.Attempts) != 2 {
			b.Fatal(err)
		}
	}
}
