package bankingcancel

import (
	"context"
	"errors"
	"sync"
	"testing"
)

func bank() *Memory {
	return NewMemory([]Transfer{
		{ID: "t1", Owner: "alice", Decision: "Validated", Status: InProcess, Version: 1},
		{ID: "t2", Owner: "alice", Decision: "Pending", Status: Received, Version: 1},
	}, []string{"alice", "bob"})
}
func command() Command { return Command{"alice", "key1", "t1", "customer_request"} }

func TestCancellationOutcomes(t *testing.T) {
	cases := []struct {
		status            Status
		decision, outcome string
	}{
		{Received, "Pending", "cancelled"},
		{InProcess, "Validated", "cancelled"},
		{InProcess, "Rejection pending", "rejection_pending"},
		{Completed, "Validated", "too_late"},
		{Rejected, "Rejection pending", "already_rejected"},
		{Cancelled, "Validated", "already_cancelled"},
	}
	for _, tc := range cases {
		t.Run(tc.outcome+string(tc.status), func(t *testing.T) {
			m := NewMemory([]Transfer{{ID: "t1", Owner: "alice", Decision: tc.decision, Status: tc.status, Version: 1}}, []string{"alice"})
			r, err := m.Cancel(context.Background(), command())
			if err != nil || r.Outcome != tc.outcome {
				t.Fatal(r, err)
			}
			wantEvents := 0
			if tc.outcome == "cancelled" {
				wantEvents = 1
			}
			if len(m.Snapshot().Events) != wantEvents {
				t.Fatal("unexpected state-change event")
			}
		})
	}
}

func TestReplayConflictAndAuthorization(t *testing.T) {
	ctx := context.Background()
	m := bank()
	first, err := m.Cancel(ctx, command())
	if err != nil {
		t.Fatal(err)
	}
	// Simulate a committed operation whose HTTP response was lost.
	replay, err := m.Cancel(ctx, command())
	if err != nil || replay != first {
		t.Fatal(replay, err)
	}
	for _, mutate := range []func(*Command){
		func(c *Command) { c.TransferID = "t2" },
		func(c *Command) { c.Reason = "operator_request" },
	} {
		c := command()
		mutate(&c)
		if _, err := m.Cancel(ctx, c); !errors.Is(err, ErrConflict) {
			t.Fatal(err)
		}
	}
	c := command()
	c.Actor = "bob"
	if _, err := m.Cancel(ctx, c); !errors.Is(err, ErrForbidden) {
		t.Fatal(err)
	}
	if err := m.Revoke(ctx, "alice"); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Cancel(ctx, command()); !errors.Is(err, ErrForbidden) {
		t.Fatal("revoked replay allowed", err)
	}
	if len(m.Snapshot().Events) != 1 {
		t.Fatal("replay generated duplicate event")
	}
}

func TestCancelAndPostOrdering(t *testing.T) {
	ctx := context.Background()
	t.Run("cancel first", func(t *testing.T) {
		m := bank()
		if _, err := m.Cancel(ctx, command()); err != nil {
			t.Fatal(err)
		}
		if err := m.Post(ctx, "t1"); !errors.Is(err, ErrNotPostable) {
			t.Fatal(err)
		}
		if m.Snapshot().Transfers["t1"].Postings != 0 {
			t.Fatal("posted after cancellation")
		}
	})
	t.Run("post first", func(t *testing.T) {
		m := bank()
		if err := m.Post(ctx, "t1"); err != nil {
			t.Fatal(err)
		}
		r, err := m.Cancel(ctx, command())
		if err != nil || r.Outcome != "too_late" {
			t.Fatal(r, err)
		}
		if err := m.Post(ctx, "t1"); err != nil {
			t.Fatal(err)
		}
		if m.Snapshot().Transfers["t1"].Postings != 1 {
			t.Fatal("duplicate posting")
		}
	})
}

func TestConcurrentCancelAndPost(t *testing.T) {
	for range 100 {
		m := bank()
		start := make(chan struct{})
		var wg sync.WaitGroup
		var r Receipt
		var cancelErr, postErr error
		wg.Add(2)
		go func() { defer wg.Done(); <-start; r, cancelErr = m.Cancel(context.Background(), command()) }()
		go func() { defer wg.Done(); <-start; postErr = m.Post(context.Background(), "t1") }()
		close(start)
		wg.Wait()
		if cancelErr != nil {
			t.Fatal(cancelErr)
		}
		tx := m.Snapshot().Transfers["t1"]
		switch tx.Status {
		case Cancelled:
			if tx.Postings != 0 || r.Outcome != "cancelled" || !errors.Is(postErr, ErrNotPostable) {
				t.Fatal(tx, r, postErr)
			}
		case Completed:
			if tx.Postings != 1 || r.Outcome != "too_late" || postErr != nil {
				t.Fatal(tx, r, postErr)
			}
		default:
			t.Fatal(tx)
		}
	}
}

func TestConcurrentDuplicateAndSecondKey(t *testing.T) {
	m := bank()
	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := m.Cancel(context.Background(), command()); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	c := command()
	c.Key = "key2"
	r, err := m.Cancel(context.Background(), c)
	if err != nil || r.Outcome != "already_cancelled" {
		t.Fatal(r, err)
	}
	s := m.Snapshot()
	if len(s.Events) != 1 || len(s.History) != 1 || len(s.operations) != 2 {
		t.Fatal(s)
	}
}

func TestRollbackAndCancelledContext(t *testing.T) {
	m := bank()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.Cancel(ctx, command()); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	sentinel := errors.New("outbox insertion failed")
	err := m.transact(context.Background(), func(s *State) error {
		tx := s.Transfers["t1"]
		tx.Status = Cancelled
		s.Transfers["t1"] = tx
		s.Events = append(s.Events, "would-be event")
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatal(err)
	}
	s := m.Snapshot()
	if s.Transfers["t1"].Status != InProcess || len(s.Events) != 0 || len(s.operations) != 0 {
		t.Fatal("partial commit", s)
	}
}

func TestInvalidStateAndReason(t *testing.T) {
	m := NewMemory([]Transfer{{ID: "t1", Owner: "alice", Status: InProcess, Decision: "corrupt"}}, []string{"alice"})
	if _, err := m.Cancel(context.Background(), command()); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
	c := command()
	c.Reason = "free text"
	if _, err := bank().Cancel(context.Background(), c); !errors.Is(err, ErrInvalid) {
		t.Fatal(err)
	}
}
