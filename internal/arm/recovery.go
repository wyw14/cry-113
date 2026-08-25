package arm

import (
	"errors"

	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/journal"
)

type Recovery struct {
	checkpoints *journal.CheckpointStore
	drain       *DrainCoordinator
}

func NewRecovery(checkpoints *journal.CheckpointStore, drain *DrainCoordinator) (*Recovery, error) {
	if checkpoints == nil || drain == nil {
		return nil, errors.New("recovery checkpoint and drain coordinator are required")
	}
	return &Recovery{checkpoints: checkpoints, drain: drain}, nil
}

func (r *Recovery) SaveProgress(transferID uuid.UUID, steps []DrainStep, completed int) error {
	if completed < 0 || completed > len(steps) {
		return errors.New("completed drain step count is invalid")
	}
	accepted := make(map[string]bool, completed)
	for index := 0; index < completed; index++ {
		accepted[steps[index].Key] = true
	}
	return r.checkpoints.Save(journal.DrainCheckpoint{TransferID: transferID.String(), Phase: "draining", NextStep: completed, AcceptedSteps: accepted})
}

func (r *Recovery) Resume(transferID uuid.UUID, steps []DrainStep) (DrainResult, error) {
	checkpoint, err := r.checkpoints.Load(transferID.String())
	if err != nil {
		return DrainResult{}, err
	}
	if len(checkpoint.AcceptedList()) > len(steps) {
		return DrainResult{}, errors.New("checkpoint accepts more steps than the recovery plan")
	}
	remaining := make([]DrainStep, 0, len(steps))
	for _, step := range steps {
		if !checkpoint.AcceptedSteps[step.Key] {
			remaining = append(remaining, step)
		}
	}
	if len(remaining) == 0 {
		return DrainResult{TransferID: transferID, Completed: true}, nil
	}
	return r.drain.Run(transferID, remaining, 0)
}
