package vapor

import (
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

// TestReserveConcurrentWithCapacityChange exercises Reserve and
// SetAvailableCapacity concurrently to detect any lock-order inversion
// (deadlock) regression in the atomic capacity check-and-commit path. Before
// the fix, Reserve dropped r.mu between the capacity check and the commit,
// so concurrent reservations could oversubscribe the shared BOG header; an
// earlier atomic variant nested the Capacity mutex and deadlocked against
// SetAvailableCapacity. This test guards both regressions.
func TestReserveConcurrentWithCapacityChange(t *testing.T) {
	capacity, err := NewCapacity(3000)
	if err != nil {
		t.Fatal(err)
	}
	reservations := NewReservations(capacity)
	state, err := NewState(3000)
	if err != nil {
		t.Fatal(err)
	}
	controller, err := NewController(capacity, reservations, state, nil)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	// mutator: changes total capacity while reservations are in flight.
	for i := 0; i < 2; i++ {
		wg.Add(1)
		total := 3000 + float64(i)*1000
		go func(total float64) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				_, _ = controller.SetAvailableCapacity(total)
			}
		}(total)
	}
	// reservers: concurrent atomic check-and-commit against the shared header.
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				_, _ = reservations.Reserve(uuid.New(), 100)
			}
		}()
	}
	// snapshot readers: concurrent observers of the shared capacity state.
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				_ = reservations.Snapshot()
				_ = reservations.Active()
			}
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		buf := make([]byte, 1<<20)
		n := runtime.Stack(buf, true)
		t.Fatalf("deadlock detected: test did not complete in time\n%s", buf[:n])
	}
}
