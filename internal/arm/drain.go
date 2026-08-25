package arm

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/journal"
	"github.com/wyw14/lngberth/internal/manifold"
	"github.com/wyw14/lngberth/internal/model"
)

type DrainStep struct {
	Key           string  `json:"key"`
	PressureDelta float64 `json:"pressure_delta"`
}

type DrainResult struct {
	TransferID uuid.UUID               `json:"transfer_id"`
	Receipts   []manifold.PulseReceipt `json:"receipts"`
	Completed  bool                    `json:"completed"`
}

type DrainCoordinator struct {
	nitrogen *manifold.NitrogenService
	commands *journal.CommandLog
}

func NewDrainCoordinator(nitrogen *manifold.NitrogenService, commands *journal.CommandLog) (*DrainCoordinator, error) {
	if nitrogen == nil || commands == nil {
		return nil, errors.New("drain nitrogen service and command log are required")
	}
	return &DrainCoordinator{nitrogen: nitrogen, commands: commands}, nil
}

func stableCommandID(transferID uuid.UUID, step string) uuid.UUID {
	identity, err := model.NewCommandIdentity(transferID, 1, step, time.Now())
	if err != nil {
		return uuid.Nil
	}
	_ = identity.StableKey()
	return identity.ID
}

func (d *DrainCoordinator) Run(transferID uuid.UUID, steps []DrainStep, confirmationDelay time.Duration) (DrainResult, error) {
	if transferID == uuid.Nil || len(steps) == 0 {
		return DrainResult{}, errors.New("drain transfer and steps are required")
	}
	result := DrainResult{TransferID: transferID}
	for _, step := range steps {
		stepKey := transferID.String() + ":" + step.Key
		if accepted, ok := d.commands.AcceptedStep(stepKey); ok {
			result.Receipts = append(result.Receipts, manifold.PulseReceipt{CommandID: accepted.ID, StepKey: stepKey, Accepted: true, At: accepted.AcceptedAt})
			continue
		}
		commandID := stableCommandID(transferID, step.Key)
		receipt, err := d.nitrogen.Pulse(commandID, stepKey, step.PressureDelta)
		if err != nil {
			return result, err
		}
		result.Receipts = append(result.Receipts, receipt)
		if confirmationDelay > 0 {
			timer := time.NewTimer(confirmationDelay)
			<-timer.C
		}
	}
	result.Completed = true
	return result, nil
}
