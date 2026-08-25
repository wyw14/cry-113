package vapor_test

import (
	"testing"
	"time"

	"github.com/wyw14/lngberth/internal/tank"
	"github.com/wyw14/lngberth/internal/vapor"
)

func TestCapacityNotificationDoesNotDeadlockTankRead(t *testing.T) {
	state, err := vapor.NewState(5000)
	if err != nil {
		t.Fatal(err)
	}
	listener := tank.NewCapacityListener(state)
	listener.RegisterPlan("T-02")
	state.Subscribe(listener)
	done := make(chan error, 1)
	go func() { _, updateErr := state.Update(2400); done <- updateErr }()
	select {
	case updateErr := <-done:
		if updateErr != nil {
			t.Fatal(updateErr)
		}
	case <-time.After(250 * time.Millisecond):
		t.Fatal("capacity notification deadlocked with tank snapshot")
	}
}
