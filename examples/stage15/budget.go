package stage15

import (
	"errors"
	"sync"
)

type Budget struct {
	mu                 sync.Mutex
	limit, spent, held int64
	holds, settled     map[string]int64
}

func New(limit int64) *Budget {
	return &Budget{limit: limit, holds: map[string]int64{}, settled: map[string]int64{}}
}
func (b *Budget) Reserve(id string, maximum int64) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if id == "" || maximum <= 0 {
		return errors.New("invalid reservation")
	}
	if _, ok := b.holds[id]; ok {
		return errors.New("duplicate reservation")
	}
	if _, ok := b.settled[id]; ok {
		return errors.New("request already settled")
	}
	if maximum > b.limit-b.spent-b.held {
		return errors.New("budget exhausted")
	}
	b.holds[id] = maximum
	b.held += maximum
	return nil
}
func (b *Budget) Settle(id string, actual int64) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if old, ok := b.settled[id]; ok {
		if old == actual {
			return nil
		}
		return errors.New("conflicting settlement")
	}
	maximum, ok := b.holds[id]
	if !ok || actual < 0 || actual > maximum {
		return errors.New("missing reservation or usage exceeds bounds")
	}
	delete(b.holds, id)
	b.held -= maximum
	b.spent += actual
	b.settled[id] = actual
	return nil
}
func (b *Budget) Totals() (int64, int64) { b.mu.Lock(); defer b.mu.Unlock(); return b.spent, b.held }
