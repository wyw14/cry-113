package transfer_test

import (
	"testing"
	"time"

	"github.com/wyw14/lngberth/internal/arm"
	"github.com/wyw14/lngberth/internal/manifold"
	"github.com/wyw14/lngberth/internal/model"
	"github.com/wyw14/lngberth/internal/transfer"
	"github.com/wyw14/lngberth/internal/vapor"
)

func TestRejectedArmReleasesVaporReservation(t *testing.T) {
	capacity, err := vapor.NewCapacity(2000)
	if err != nil {
		t.Fatal(err)
	}
	reservations := vapor.NewReservations(capacity)
	arms, err := arm.NewController([]string{"A-2"}, manifold.NewAlignmentService(), nil)
	if err != nil {
		t.Fatal(err)
	}
	starter, err := transfer.NewStarter(reservations, arms, arm.NewReceiptBook())
	if err != nil {
		t.Fatal(err)
	}
	failed, err := model.NewTransfer("B-1", "T-2", 1500, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	arms.RejectNext("A-2", "posture unstable")
	if _, err := starter.Start(failed, "A-2"); err == nil {
		t.Fatal("rejected arm unexpectedly started transfer")
	}
	snapshot := reservations.Snapshot()
	if snapshot.Reserved != 0 || snapshot.Available != 2000 {
		t.Fatalf("reservation remained after rejection: %+v", snapshot)
	}
	retry, err := model.NewTransfer("B-1", "T-2", 1500, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := starter.Start(retry, "A-2"); err != nil {
		t.Fatalf("valid retry was blocked: %v", err)
	}
}
