package stage15

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestConcurrentReservation(t *testing.T) {
	b := New(100)
	var accepted atomic.Int64
	var wg sync.WaitGroup
	for _, id := range []string{"a", "b"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			if b.Reserve(id, 60) == nil {
				accepted.Add(1)
			}
		}(id)
	}
	wg.Wait()
	if accepted.Load() != 1 {
		t.Fatal(accepted.Load())
	}
	spent, held := b.Totals()
	if spent != 0 || held != 60 {
		t.Fatal(spent, held)
	}
}
func TestSettlement(t *testing.T) {
	b := New(100)
	if err := b.Reserve("a", 80); err != nil {
		t.Fatal(err)
	}
	if b.Reserve("b", 30) == nil {
		t.Fatal("overrun")
	}
	if err := b.Settle("a", 40); err != nil {
		t.Fatal(err)
	}
	if err := b.Settle("a", 40); err != nil {
		t.Fatal("idempotent replay failed")
	}
	if b.Settle("a", 41) == nil {
		t.Fatal("conflicting settlement accepted")
	}
}
