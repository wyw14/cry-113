package arm

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/journal"
	"github.com/wyw14/lngberth/internal/manifold"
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

// drainCommandNamespace namespaces identity-derived command IDs so that drain
// pulses cannot collide with command IDs issued for other subsystems.
var drainCommandNamespace = uuid.MustParse("c0a5e0c0-0000-4000-8000-0000000001a1")

// stableCommandID derives the nitrogen command identity for a drain step from
// the transfer and step key. The identity is deterministic, so retrying the
// same step after a late confirmation produces the same command ID: the
// nitrogen service recognizes the step as already pulsed and returns the
// recorded receipt instead of firing a second field pulse. A genuinely failed
// step (no recorded acceptance) still gets a fresh-looking but stable
// identity and remains retryable.
func stableCommandID(transferID uuid.UUID, step string) uuid.UUID {
	return uuid.NewSHA1(drainCommandNamespace, []byte(transferID.String()+":"+step))
}

// confirmPulse returns the receipt for an already-accepted step without
// issuing another field action. It consults the nitrogen receipt book first
// (covers a retry within the same process) and falls back to the command log
// (covers a retry after a restart, when the in-memory receipt book is empty).
// The boolean reports whether the step was confirmed as already complete.
func (d *DrainCoordinator) confirmPulse(commandID uuid.UUID, stepKey string) (manifold.PulseReceipt, bool) {
	if receipt, ok := d.nitrogen.Receipt(commandID); ok && receipt.Accepted {
		return receipt, true
	}
	if record, ok := d.commands.AcceptedStep(stepKey); ok {
		return manifold.PulseReceipt{CommandID: commandID, StepKey: stepKey, Accepted: true, At: record.AcceptedAt}, true
	}
	return manifold.PulseReceipt{}, false
}

func (d *DrainCoordinator) Run(transferID uuid.UUID, steps []DrainStep, confirmationDelay time.Duration) (DrainResult, error) {
	if transferID == uuid.Nil || len(steps) == 0 {
		return DrainResult{}, errors.New("drain transfer and steps are required")
	}
	result := DrainResult{TransferID: transferID}
	for _, step := range steps {
		stepKey := transferID.String() + ":" + step.Key
		commandID := stableCommandID(transferID, step.Key)
		// Confirm already-completed steps by identity: a late confirmation
		// must not trigger the field pulse a second time. Only steps with no
		// recorded acceptance fall through to a real pulse, so a truly failed
		// step is still retried.
		if receipt, confirmed := d.confirmPulse(commandID, stepKey); confirmed {
			result.Receipts = append(result.Receipts, receipt)
			continue
		}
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
