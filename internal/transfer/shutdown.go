package transfer

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type ShutdownStatus struct {
	TransferID       uuid.UUID `json:"transfer_id"`
	CommandsAccepted bool      `json:"commands_accepted"`
	LiquidIsolated   bool      `json:"liquid_isolated"`
	PumpsStopped     bool      `json:"pumps_stopped"`
	DrainStable      bool      `json:"drain_stable"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (s ShutdownStatus) Complete() bool {
	return s.CommandsAccepted && s.LiquidIsolated && s.PumpsStopped && s.DrainStable
}

type ShutdownTracker struct {
	mu    sync.RWMutex
	items map[uuid.UUID]ShutdownStatus
}

func NewShutdownTracker() *ShutdownTracker {
	return &ShutdownTracker{items: make(map[uuid.UUID]ShutdownStatus)}
}

func (t *ShutdownTracker) Begin(transferID uuid.UUID) (ShutdownStatus, error) {
	if transferID == uuid.Nil {
		return ShutdownStatus{}, errors.New("shutdown transfer identity is required")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	status := ShutdownStatus{TransferID: transferID, CommandsAccepted: true, UpdatedAt: time.Now().UTC()}
	t.items[transferID] = status
	return status, nil
}

func (t *ShutdownTracker) Confirm(transferID uuid.UUID, liquid, pumps, drain bool) (ShutdownStatus, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	status, ok := t.items[transferID]
	if !ok {
		return ShutdownStatus{}, errors.New("shutdown is unknown")
	}
	status.LiquidIsolated = liquid
	status.PumpsStopped = pumps
	status.DrainStable = drain
	status.UpdatedAt = time.Now().UTC()
	t.items[transferID] = status
	return status, nil
}

func (t *ShutdownTracker) Status(transferID uuid.UUID) (ShutdownStatus, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	status, ok := t.items[transferID]
	return status, ok
}
