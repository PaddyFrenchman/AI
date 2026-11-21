// Package bankops is a bounded, read-only operations replay demonstration.
// All bank and telemetry observations in the bundled scenario are synthetic.
package bankops

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"time"

	"github.com/PaddyFrenchman/AI/examples/bankingcancel"
	"github.com/PaddyFrenchman/AI/examples/stage01"
	"github.com/PaddyFrenchman/AI/examples/stage15"
)

type Observation struct {
	Sequence             int
	TransferID, Owner    string
	TransferVersion      int64
	Status               string
	JournalCount         int
	PendingSeconds       int
	BrokerHealthy, Fresh bool
}
type Principal struct{ Actor string }
type ToolRead struct{ Tool, EvidenceID string }
type Diagnosis struct {
	Summary stage01.Summary
	Usage   *stage01.Usage
}
type Analyst interface {
	Analyze(context.Context, []stage01.Source) (Diagnosis, error)
}
type FixtureAnalyst struct{}

func (FixtureAnalyst) Analyze(ctx context.Context, sources []stage01.Source) (Diagnosis, error) {
	if err := ctx.Err(); err != nil {
		return Diagnosis{}, err
	}
	return Diagnosis{Summary: stage01.Summary{
		Summary:        "Inspect the authoritative transfer and journal before retrying. Broker failure can delay publication without reversing a committed cancellation.",
		ConfidenceNote: "Scripted fixture output; no model inference or paid token usage. A source citation is not proof of semantic support.",
		SourceIDs:      []string{"transfer", "journal", "delivery", "runbook"},
	}}, nil
}

type OpenAIAnalyst struct {
	Client     *http.Client
	Key, Model string
	// Endpoint may be replaced by httptest in tests. CLI uses the official constant.
	Endpoint string
}

func (a OpenAIAnalyst) Analyze(ctx context.Context, s []stage01.Source) (Diagnosis, error) {
	answer, usage, err := stage01.Call(ctx, a.Client, a.Endpoint, a.Key, a.Model,
		"Investigate this Simple Banking operational incident. Distinguish posting, cancellation and notification delivery. State confirmed observations, competing causes, missing evidence and the safest next read. Do not propose a new transfer or claim an action executed.", s)
	return Diagnosis{answer, usage}, err
}

type RateCard struct {
	Version                                           string
	InputMicroUSDPerMillion, OutputMicroUSDPerMillion int64
}

func Estimate(u *stage01.Usage, r *RateCard) (*int64, error) {
	if u == nil || r == nil {
		return nil, nil
	}
	if r.Version == "" || u.Input < 0 || u.Output < 0 || r.InputMicroUSDPerMillion < 0 || r.OutputMicroUSDPerMillion < 0 {
		return nil, errors.New("invalid usage/rate")
	}
	n := new(big.Int).Mul(big.NewInt(u.Input), big.NewInt(r.InputMicroUSDPerMillion))
	n.Add(n, new(big.Int).Mul(big.NewInt(u.Output), big.NewInt(r.OutputMicroUSDPerMillion)))
	// Round each attempt up to a whole micro-dollar.
	n.Add(n, big.NewInt(999999))
	n.Div(n, big.NewInt(1000000))
	if !n.IsInt64() {
		return nil, errors.New("cost overflow")
	}
	v := n.Int64()
	return &v, nil
}

type Attempt struct {
	ID                string
	DurationMS        int64
	Usage             *stage01.Usage
	UsageState        string
	EstimatedMicroUSD *int64
	Error             string
}
type Update struct {
	Sequence                      int
	TransferID, Condition, Status string
	Coalesced                     bool
	Reads                         []ToolRead
	Answer                        *stage01.Summary
	Error                         string
}
type Report struct {
	Scenario, Mode          string
	SyntheticBank           bool
	Model                   string
	Rates                   *RateCard
	Cancellation            *CancellationProof
	Updates                 []Update
	Attempts                []Attempt
	SpentTokens, HeldTokens int64
}
type incident struct {
	fingerprint, condition string
	sequence               int
	version                int64
	status                 string
}
type Runner struct {
	Analyst Analyst
	Mode    string
	Model   string
	Budget  *stage15.Budget
	Rate    *RateCard
	Timeout time.Duration
}

func detect(o Observation) string {
	if !o.Fresh {
		return "stale_evidence"
	}
	if o.Status == "Cancelled" && o.JournalCount > 0 {
		return "accounting_invariant"
	}
	if o.PendingSeconds > 30 {
		if o.Status == "Cancelled" {
			return "notification_delay"
		}
		if o.Status == "Received" || o.Status == "In process" {
			return "stalled_transfer"
		}
	}
	return ""
}

// Tools is a fixed read plan in this reference. Model-directed tool selection is
// the separate Stage 9/11 extension, not a capability this replay claims.
func Tools(ctx context.Context, p Principal, o Observation) ([]stage01.Source, []ToolRead, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if p.Actor == "" || p.Actor != o.Owner {
		return nil, nil, errors.New("scope denied")
	}
	values := []struct {
		name, id string
		value    any
	}{
		{"get_transfer_snapshot", "transfer", struct {
			ID, Status string
			Version    int64
			Fresh      bool
		}{o.TransferID, o.Status, o.TransferVersion, o.Fresh}},
		{"get_journal_receipt", "journal", struct {
			Count int
			Fresh bool
		}{o.JournalCount, o.Fresh}},
		{"get_outbox_status", "delivery", struct {
			PendingSeconds int
			BrokerHealthy  bool
		}{o.PendingSeconds, o.BrokerHealthy}},
		{"search_bank_runbooks", "runbook", "Cancelled must prevent posting. Completed cannot be cancelled retroactively. Published is distinct from Completed. Broker failure may delay notification. Stale evidence cannot prove current state. Never blindly retry an uncertain economic action."},
	}
	var sources []stage01.Source
	var reads []ToolRead
	for _, v := range values {
		b, err := json.Marshal(v.value)
		if err != nil {
			return nil, nil, err
		}
		sources = append(sources, stage01.Source{ID: v.id, Text: string(b)})
		reads = append(reads, ToolRead{v.name, v.id})
	}
	return sources, reads, nil
}
func validate(answer stage01.Summary, sources []stage01.Source) error {
	allowed := map[string]bool{}
	for _, s := range sources {
		allowed[s.ID] = true
	}
	b, err := json.Marshal(answer)
	if err != nil {
		return err
	}
	_, err = stage01.Decode(b, allowed)
	return err
}

// Replay performs proactive rule-triggered investigations with bounded calls.
// No user question is needed. State is per invocation and is not durable.
func (r Runner) Replay(ctx context.Context, p Principal, observations []Observation) (Report, error) {
	report := Report{Scenario: "cancellation-notification-outage", Mode: r.Mode, Model: r.Model, Rates: r.Rate, SyntheticBank: true}
	if r.Analyst == nil || r.Budget == nil || r.Timeout <= 0 || (r.Mode != "fixture" && r.Mode != "openai") {
		return report, errors.New("invalid runner configuration")
	}
	seen := map[string]incident{}
	for _, o := range observations {
		if err := ctx.Err(); err != nil {
			return report, err
		}
		if p.Actor == "" || o.Owner != p.Actor {
			return report, errors.New("scope denied")
		}
		if o.Sequence <= 0 || o.TransferID == "" || o.TransferVersion <= 0 || o.PendingSeconds < 0 || o.JournalCount < 0 {
			return report, errors.New("invalid observation")
		}
		prior := seen[o.TransferID]
		if o.Sequence <= prior.sequence {
			report.Updates = append(report.Updates, Update{Sequence: o.Sequence, TransferID: o.TransferID, Status: "ignored_stale_or_duplicate"})
			continue
		}
		if o.TransferVersion < prior.version {
			report.Updates = append(report.Updates, Update{Sequence: o.Sequence, TransferID: o.TransferID, Status: "ignored_stale_transfer_version"})
			continue
		}
		if (prior.status == "Cancelled" || prior.status == "Completed" || prior.status == "Rejected") && o.Status != prior.status {
			report.Updates = append(report.Updates, Update{Sequence: o.Sequence, TransferID: o.TransferID, Status: "state_conflict_escalation"})
			continue
		}
		condition := detect(o)
		fingerprint := fmt.Sprintf("%s/%s/%d/%d/%t/%t", condition, o.Status, o.TransferVersion, o.JournalCount, o.BrokerHealthy, o.Fresh)
		seen[o.TransferID] = incident{fingerprint, condition, o.Sequence, o.TransferVersion, o.Status}
		u := Update{Sequence: o.Sequence, TransferID: o.TransferID, Condition: condition}
		if condition == "" {
			if prior.condition != "" {
				u.Status = "resolved_by_fresh_observation"
			} else {
				u.Status = "healthy"
			}
			report.Updates = append(report.Updates, u)
			continue
		}
		if prior.fingerprint == fingerprint {
			u.Status = "open"
			u.Coalesced = true
			report.Updates = append(report.Updates, u)
			continue
		}
		// Flag deterministic critical incidents even if all AI work is blocked.
		u.Status = "open"
		if condition == "accounting_invariant" {
			u.Status = "critical_escalation"
		}
		sources, reads, err := Tools(ctx, p, o)
		if err != nil {
			return report, err
		}
		u.Reads = reads
		id := fmt.Sprintf("%s/%d", o.TransferID, o.Sequence)
		const maximumTokens int64 = 20000
		if err = r.Budget.Reserve(id, maximumTokens); err != nil {
			u.Error = "AI budget exhausted; deterministic monitoring continues"
			report.Updates = append(report.Updates, u)
			continue
		}
		callCtx, cancel := context.WithTimeout(ctx, r.Timeout)
		start := time.Now()
		d, callErr := r.Analyst.Analyze(callCtx, sources)
		cancel()
		a := Attempt{ID: id, DurationMS: time.Since(start).Milliseconds(), Usage: d.Usage, UsageState: "unknown"}
		if r.Mode == "fixture" {
			a.UsageState = "synthetic_unmetered"
			err = r.Budget.Settle(id, 0)
		} else if d.Usage != nil {
			if d.Usage.Input < 0 || d.Usage.Output < 0 || d.Usage.Input > maximumTokens-d.Usage.Output {
				err = errors.New("usage exceeds reservation; hold retained")
			} else {
				err = r.Budget.Settle(id, d.Usage.Input+d.Usage.Output)
				a.UsageState = "provider_reported"
			}
		}
		if err != nil {
			a.Error = err.Error()
		}
		cost, costErr := Estimate(d.Usage, r.Rate)
		a.EstimatedMicroUSD = cost
		if costErr != nil {
			a.Error = costErr.Error()
		}
		if callErr == nil {
			callErr = validate(d.Summary, sources)
		}
		if callErr != nil {
			a.Error = callErr.Error()
			u.Error = "AI analysis unavailable or invalid; incident remains open"
		} else if a.Error == "" {
			answer := d.Summary
			u.Answer = &answer
		}
		if a.Error != "" && u.Error == "" {
			u.Error = "usage/accounting check failed; incident remains open"
		}
		report.Attempts = append(report.Attempts, a)
		report.Updates = append(report.Updates, u)
	}
	report.SpentTokens, report.HeldTokens = r.Budget.Totals()
	return report, nil
}
func Scenario() []Observation {
	return []Observation{
		{1, "t1", "alice", 1, "In process", 0, 60, false, true},
		{2, "t1", "alice", 1, "In process", 0, 90, false, true},
		{3, "t1", "alice", 2, "Cancelled", 0, 120, false, true},
		{2, "t1", "alice", 1, "In process", 0, 90, false, true},
		{4, "t1", "alice", 2, "Cancelled", 0, 0, true, true},
	}
}

type CancellationProof struct {
	Receipt              bankingcancel.Receipt
	ReplayMatched        bool
	StalePostingRejected bool
	Postings             int
}

// CancellationScenario runs the cancellation model, including a lost-response
// replay and a stale posting attempt. Broker/telemetry fields remain fixtures.
func CancellationScenario(ctx context.Context) ([]Observation, *CancellationProof, error) {
	bank := bankingcancel.NewMemory([]bankingcancel.Transfer{{ID: "t1", Owner: "alice", Decision: "Validated", Status: bankingcancel.InProcess, Version: 1}}, []string{"alice"})
	c := bankingcancel.Command{Actor: "alice", Key: "cancel1", TransferID: "t1", Reason: "customer_request"}
	receipt, err := bank.Cancel(ctx, c)
	if err != nil {
		return nil, nil, err
	}
	replay, err := bank.Cancel(ctx, c)
	if err != nil {
		return nil, nil, err
	}
	postErr := bank.Post(ctx, "t1")
	if !errors.Is(postErr, bankingcancel.ErrNotPostable) {
		return nil, nil, errors.New("stale posting was not rejected")
	}
	tx := bank.Snapshot().Transfers["t1"]
	observations := Scenario()
	for i := range observations {
		if observations[i].Sequence >= 3 {
			observations[i].Status = string(tx.Status)
			observations[i].TransferVersion = tx.Version
			observations[i].JournalCount = tx.Postings
		}
	}
	return observations, &CancellationProof{receipt, replay == receipt, true, tx.Postings}, nil
}
