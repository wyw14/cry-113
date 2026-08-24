package vapor_test

import (
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/vapor"
)

func TestConcurrentTransfersCannotOverbookVaporHeader(t *testing.T) {
	capacity, err := vapor.NewCapacity(100)
	if err != nil {
		t.Fatal(err)
	}
	reservations := vapor.NewReservations(capacity)
	start := make(chan struct{})
	results := make(chan error, 2)
	var wait sync.WaitGroup
	for index := 0; index < 2; index++ {
		wait.Add(1)
		go func() {
			defer wait.Done()
			<-start
			_, reserveErr := reservations.Reserve(uuid.New(), 70)
			results <- reserveErr
		}()
	}
	close(start)
	wait.Wait()
	close(results)
	accepted := 0
	for reserveErr := range results {
		if reserveErr == nil {
			accepted++
		}
	}
	if accepted != 1 {
		t.Fatalf("expected one admission, got %d", accepted)
	}
	if snapshot := reservations.Snapshot(); snapshot.Reserved > snapshot.Total {
		t.Fatalf("header overbooked: %+v", snapshot)
	}
}
