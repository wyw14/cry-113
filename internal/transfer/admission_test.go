package transfer

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/vapor"
)

// TestAdmitConcurrentNoOversubscribe reproduces the berth-1/berth-3 scenario:
// two near-simultaneous admission requests for 2200 m3/h each against a 3000
// m3/h shared BOG header. Admission must atomically check-and-commit the
// shared capacity, so exactly one is accepted and the other is rejected.
func TestAdmitConcurrentNoOversubscribe(t *testing.T) {
	const total = 3000.0
	const rate = 2200.0
	capacity, err := vapor.NewCapacity(total)
	if err != nil {
		t.Fatalf("NewCapacity: %v", err)
	}
	reservations := vapor.NewReservations(capacity)
	admission, err := NewAdmission(reservations)
	if err != nil {
		t.Fatalf("NewAdmission: %v", err)
	}

	var accepted int64
	var rejected int64
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := admission.Admit(uuid.New(), rate)
			if err != nil {
				atomic.AddInt64(&rejected, 1)
				return
			}
			atomic.AddInt64(&accepted, 1)
		}()
	}
	wg.Wait()

	if accepted != 1 {
		t.Fatalf("expected exactly 1 accepted admission, got %d (rejected=%d)", accepted, rejected)
	}
	if rejected != 1 {
		t.Fatalf("expected exactly 1 rejected admission, got %d (accepted=%d)", rejected, accepted)
	}
	snapshot := reservations.Snapshot()
	if snapshot.Reserved > total {
		t.Fatalf("committed capacity oversubscribed: %.0f > %.0f", snapshot.Reserved, total)
	}
	if snapshot.Reserved != rate {
		t.Fatalf("expected reserved=%.0f, got %.0f", rate, snapshot.Reserved)
	}
}

// TestAdmitParallelDifferentTransfers verifies that distinct transfers with
// rates that fit the shared capacity still admit in parallel.
func TestAdmitParallelDifferentTransfers(t *testing.T) {
	capacity, err := vapor.NewCapacity(5000)
	if err != nil {
		t.Fatalf("NewCapacity: %v", err)
	}
	reservations := vapor.NewReservations(capacity)
	admission, err := NewAdmission(reservations)
	if err != nil {
		t.Fatalf("NewAdmission: %v", err)
	}

	var wg sync.WaitGroup
	var ok int64
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := admission.Admit(uuid.New(), 1000); err == nil {
				atomic.AddInt64(&ok, 1)
			}
		}()
	}
	wg.Wait()
	if ok != 4 {
		t.Fatalf("expected 4 parallel admissions, got %d", ok)
	}
}
