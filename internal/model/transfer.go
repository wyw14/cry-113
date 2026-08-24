package model

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type TransferPhase string

const (
	TransferPlanned      TransferPhase = "planned"
	TransferConnected    TransferPhase = "connected"
	TransferPrecooling   TransferPhase = "precooling"
	TransferTransferring TransferPhase = "transferring"
	TransferDraining     TransferPhase = "draining"
	TransferDisconnected TransferPhase = "disconnected"
	TransferCompleted    TransferPhase = "completed"
	TransferStopped      TransferPhase = "stopped"
)

var phaseOrder = map[TransferPhase]int{
	TransferPlanned:      0,
	TransferConnected:    1,
	TransferPrecooling:   2,
	TransferTransferring: 3,
	TransferDraining:     4,
	TransferDisconnected: 5,
	TransferCompleted:    6,
	TransferStopped:      7,
}

type Transfer struct {
	ID             uuid.UUID     `json:"id"`
	BerthID        string        `json:"berth_id"`
	TankID         string        `json:"tank_id"`
	Phase          TransferPhase `json:"phase"`
	RequestedRate  float64       `json:"requested_rate"`
	ReservedVapor  float64       `json:"reserved_vapor"`
	CommandEpoch   uint64        `json:"command_epoch"`
	StartedAt      time.Time     `json:"started_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
	TerminalReason string        `json:"terminal_reason,omitempty"`
}

func NewTransfer(berthID, tankID string, rate float64, now time.Time) (Transfer, error) {
	berthID = strings.TrimSpace(berthID)
	tankID = strings.TrimSpace(tankID)
	if berthID == "" || tankID == "" {
		return Transfer{}, errors.New("berth and tank are required")
	}
	if rate <= 0 {
		return Transfer{}, errors.New("requested rate must be positive")
	}
	now = now.UTC()
	return Transfer{ID: uuid.New(), BerthID: berthID, TankID: tankID, Phase: TransferPlanned, RequestedRate: rate, CommandEpoch: 1, StartedAt: now, UpdatedAt: now}, nil
}

func (t Transfer) CanAdvance(next TransferPhase) bool {
	currentOrder, currentOK := phaseOrder[t.Phase]
	nextOrder, nextOK := phaseOrder[next]
	if !currentOK || !nextOK || t.Phase == TransferStopped {
		return false
	}
	return nextOrder == currentOrder+1
}

func (t Transfer) Advance(next TransferPhase, now time.Time) (Transfer, error) {
	if !t.CanAdvance(next) {
		return t, fmt.Errorf("invalid transfer phase transition %s to %s", t.Phase, next)
	}
	t.Phase = next
	t.UpdatedAt = now.UTC()
	t.CommandEpoch++
	return t, nil
}

func (t Transfer) Stop(reason string, now time.Time) Transfer {
	t.Phase = TransferStopped
	t.TerminalReason = strings.TrimSpace(reason)
	t.UpdatedAt = now.UTC()
	t.CommandEpoch++
	return t
}

func (t Transfer) Active() bool {
	return t.Phase != TransferCompleted && t.Phase != TransferStopped
}
