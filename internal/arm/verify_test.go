package arm_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/arm"
	"github.com/wyw14/lngberth/internal/journal"
	"github.com/wyw14/lngberth/internal/manifold"
)

func TestDrainRetryDoesNotRepeatAcceptedPulse(t *testing.T) {
	commands := journal.NewCommandLog(nil)
	nitrogen, err := manifold.NewNitrogenService(100, commands)
	if err != nil {
		t.Fatal(err)
	}
	drain, err := arm.NewDrainCoordinator(nitrogen, commands)
	if err != nil {
		t.Fatal(err)
	}
	id := uuid.New()
	steps := []arm.DrainStep{{Key: "pulse-1", PressureDelta: 30}}
	if _, err := drain.Run(id, steps, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := drain.Run(id, steps, 0); err != nil {
		t.Fatal(err)
	}
	if pressure := nitrogen.Pressure(); pressure != 30 {
		t.Fatalf("accepted pulse ran again, pressure %.0f", pressure)
	}
}
