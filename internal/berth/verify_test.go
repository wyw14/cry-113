package berth_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/berth"
	"github.com/wyw14/lngberth/internal/transfer"
)

func TestDisconnectWaitsForLiquidIsolationBarrier(t *testing.T) {
	tracker := transfer.NewShutdownTracker()
	service, err := berth.NewDisconnectService(tracker)
	if err != nil {
		t.Fatal(err)
	}
	id := uuid.New()
	if _, err := tracker.Begin(id); err != nil {
		t.Fatal(err)
	}
	permit := service.Evaluate(id)
	if permit.Allowed {
		t.Fatal("disconnect was permitted before liquid isolation and drain stability")
	}
	if _, err := tracker.Confirm(id, true, true, true); err != nil {
		t.Fatal(err)
	}
	permit = service.Evaluate(id)
	if !permit.Allowed {
		t.Fatal("disconnect remained blocked after all evidence stabilized")
	}
}
