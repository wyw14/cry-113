package vapor

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
)

// TestReserveConcurrentNoOversubscribe reproduces the shared-capacity
// oversubscription scenario: two berths request 2200 m3/h each against a
// 3000 m3/h shared BOG header. The capacity check and the commit must be
// atomic, so exactly one request is accepted and the committed total never
// exceeds the header capacity.
func TestReserveConcurrentNoOversubscribe(t *testing.T) {
	const total = 3000.0
	const rate = 2200.0
	capacity, err := NewCapacity(total)
	if err != nil {
		t.Fatalf("NewCapacity: %v", err)
	}
	reservations := NewReservations(capacity)

	var accepted int64
	var rejected int64
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := reservations.Reserve(uuid.New(), rate)
			if err != nil {
				atomic.AddInt64(&rejected, 1)
				return
			}
			atomic.AddInt64(&accepted, 1)
		}()
	}
	wg.Wait()

	if accepted != 1 {
		t.Fatalf("expected exactly 1 accepted reservation, got %d (rejected=%d)", accepted, rejected)
	}
	if rejected != 1 {
		t.Fatalf("expected exactly 1 rejected request, got %d (accepted=%d)", rejected, accepted)
	}
	snapshot := reservations.Snapshot()
	if snapshot.Reserved > total {
		t.Fatalf("committed capacity oversubscribed: %.0f > %.0f", snapshot.Reserved, total)
	}
	if snapshot.Reserved != rate {
		t.Fatalf("expected reserved=%.0f, got %.0f", rate, snapshot.Reserved)
	}
	if snapshot.Available != total-rate {
		t.Fatalf("expected available=%.0f, got %.0f", total-rate, snapshot.Available)
	}
}

// TestReserveConcurrentFlood stresses the atomic guard with many concurrent
// reservations sized so that only a bounded subset can fit. The committed
// total must never exceed the shared capacity.
func TestReserveConcurrentFlood(t *testing.T) {
	const total = 3000.0
	const rate = 1000.0
	const workers = 32
	capacity, err := NewCapacity(total)
	if err != nil {
		t.Fatalf("NewCapacity: %v", err)
	}
	reservations := NewReservations(capacity)

	var accepted int64
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := reservations.Reserve(uuid.New(), rate); err == nil {
				atomic.AddInt64(&accepted, 1)
			}
		}()
	}
	wg.Wait()

	if accepted > int64(total/rate) {
		t.Fatalf("accepted %d reservations, capacity only allows %d", accepted, int64(total/rate))
	}
	snapshot := reservations.Snapshot()
	if snapshot.Reserved > total {
		t.Fatalf("committed capacity oversubscribed: %.0f > %.0f", snapshot.Reserved, total)
	}
}

// TestReserveIdempotentPerTransfer ensures a repeated reservation for the
// same transfer returns the existing active reservation instead of a second
// allocation (different transfers still admit in parallel).
func TestReserveIdempotentPerTransfer(t *testing.T) {
	capacity, err := NewCapacity(3000)
	if err != nil {
		t.Fatalf("NewCapacity: %v", err)
	}
	reservations := NewReservations(capacity)

	transferID := uuid.New()
	first, err := reservations.Reserve(transferID, 1000)
	if err != nil {
		t.Fatalf("first Reserve: %v", err)
	}
	second, err := reservations.Reserve(transferID, 1000)
	if err != nil {
		t.Fatalf("second Reserve: %v", err)
	}
	if first.ID != second.ID {
		t.Fatalf("expected idempotent reservation %s, got %s", first.ID, second.ID)
	}
	if snapshot := reservations.Snapshot(); snapshot.Reserved != 1000 {
		t.Fatalf("expected 1000 reserved, got %.0f", snapshot.Reserved)
	}
}

// TestReserveParallelDifferentTransfers verifies that distinct transfers still
// admit concurrently when their combined rate fits the shared capacity.
func TestReserveParallelDifferentTransfers(t *testing.T) {
	capacity, err := NewCapacity(5000)
	if err != nil {
		t.Fatalf("NewCapacity: %v", err)
	}
	reservations := NewReservations(capacity)

	var wg sync.WaitGroup
	var ok int64
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := reservations.Reserve(uuid.New(), 1000); err == nil {
				atomic.AddInt64(&ok, 1)
			}
		}()
	}
	wg.Wait()
	if ok != 4 {
		t.Fatalf("expected 4 parallel admissions, got %d", ok)
	}
}
