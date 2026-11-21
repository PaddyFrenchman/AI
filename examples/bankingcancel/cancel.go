// Package bankingcancel is a transactional in-memory teaching model.
// It does not implement PostgreSQL durability, HTTP authentication or Kafka.
package bankingcancel

import (
	"context"
	"errors"
	"sync"
)

type Status string

const (
	Received  Status = "Received"
	InProcess Status = "In process"
	Completed Status = "Completed"
	Rejected  Status = "Rejected"
	Cancelled Status = "Cancelled"
)

var (
	ErrForbidden   = errors.New("not found or forbidden")
	ErrConflict    = errors.New("idempotency key reused with changed payload")
	ErrInvalid     = errors.New("invalid input or state")
	ErrNotPostable = errors.New("transfer cannot post")
)

type Transfer struct {
	ID, Owner, Decision string
	Status              Status
	Version             int64
	Postings            int
}

type Command struct {
	Actor, Key, TransferID, Reason string
}

type Receipt struct {
	Actor, Key, TransferID, Outcome string
	TransferStatus                  Status
	Version                         int64
}

type operationKey struct{ Actor, Key string }
type storedOperation struct {
	Command Command
	Receipt Receipt
}

type State struct {
	Transfers   map[string]Transfer
	Permissions map[string]bool
	operations  map[operationKey]storedOperation
	Events      []string
	History     []string
}

func (s State) clone() State {
	n := State{
		Transfers:   make(map[string]Transfer),
		Permissions: make(map[string]bool),
		operations:  make(map[operationKey]storedOperation),
		Events:      append([]string(nil), s.Events...),
		History:     append([]string(nil), s.History...),
	}
	for k, v := range s.Transfers {
		n.Transfers[k] = v
	}
	for k, v := range s.Permissions {
		n.Permissions[k] = v
	}
	for k, v := range s.operations {
		n.operations[k] = v
	}
	return n
}

// Memory serializes complete transactions and commits a private copy.
// Its global mutex models a serialization boundary, not database row locking.
type Memory struct {
	mu    sync.Mutex
	state State
}

func NewMemory(transfers []Transfer, allowedActors []string) *Memory {
	s := State{Transfers: map[string]Transfer{}, Permissions: map[string]bool{}}
	for _, t := range transfers {
		s.Transfers[t.ID] = t
	}
	for _, actor := range allowedActors {
		s.Permissions[actor] = true
	}
	return &Memory{state: s.clone()}
}

func (m *Memory) transact(ctx context.Context, fn func(*State) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	next := m.state.clone()
	if err := fn(&next); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	m.state = next
	return nil
}

func (m *Memory) Snapshot() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.state.clone()
}

func (m *Memory) Revoke(ctx context.Context, actor string) error {
	return m.transact(ctx, func(s *State) error {
		s.Permissions[actor] = false
		return nil
	})
}

// Cancel checks current permissions before even returning a stored receipt.
// Receipt state/version is the outcome at decision time, not a fresh snapshot.
func (m *Memory) Cancel(ctx context.Context, c Command) (Receipt, error) {
	if c.Actor == "" || c.Key == "" || c.TransferID == "" ||
		(c.Reason != "customer_request" && c.Reason != "operator_request") {
		return Receipt{}, ErrInvalid
	}
	var receipt Receipt
	err := m.transact(ctx, func(s *State) error {
		t, ok := s.Transfers[c.TransferID]
		if !ok || !s.Permissions[c.Actor] || t.Owner != c.Actor {
			return ErrForbidden
		}
		key := operationKey{c.Actor, c.Key}
		if prior, ok := s.operations[key]; ok {
			if prior.Command != c {
				return ErrConflict
			}
			receipt = prior.Receipt
			return nil
		}
		outcome := ""
		switch t.Status {
		case Completed:
			outcome = "too_late"
		case Rejected:
			outcome = "already_rejected"
		case Cancelled:
			outcome = "already_cancelled"
		case Received, InProcess:
			switch t.Decision {
			case "Rejection pending":
				outcome = "rejection_pending"
			case "Pending", "Validated":
				t.Status = Cancelled
				t.Version++
				s.Transfers[t.ID] = t
				s.Events = append(s.Events, "cancelled:"+t.ID)
				s.History = append(s.History, "cancelled:"+t.ID)
				outcome = "cancelled"
			default:
				return ErrInvalid
			}
		default:
			return ErrInvalid
		}
		receipt = Receipt{c.Actor, c.Key, t.ID, outcome, t.Status, t.Version}
		s.operations[key] = storedOperation{c, receipt}
		return nil
	})
	if err != nil {
		return Receipt{}, err
	}
	return receipt, nil
}

// Post models the same serialization boundary as Cancel.
// Postings is a synthetic economic-effect counter, not a balanced journal.
func (m *Memory) Post(ctx context.Context, id string) error {
	return m.transact(ctx, func(s *State) error {
		t, ok := s.Transfers[id]
		if !ok {
			return ErrInvalid
		}
		if t.Status == Completed {
			return nil
		}
		if (t.Status != Received && t.Status != InProcess) || t.Decision != "Validated" {
			return ErrNotPostable
		}
		t.Status = Completed
		t.Postings++
		t.Version++
		s.Transfers[id] = t
		return nil
	})
}
