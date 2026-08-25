package berth

import (
	"errors"
	"sync"

	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/transfer"
)

type DisconnectPermit struct {
	TransferID uuid.UUID `json:"transfer_id"`
	Allowed    bool      `json:"allowed"`
	Reason     string    `json:"reason"`
}

type DisconnectService struct {
	mu      sync.RWMutex
	tracker *transfer.ShutdownTracker
	permits map[uuid.UUID]DisconnectPermit
}

func NewDisconnectService(tracker *transfer.ShutdownTracker) (*DisconnectService, error) {
	if tracker == nil {
		return nil, errors.New("disconnect shutdown tracker is required")
	}
	return &DisconnectService{tracker: tracker, permits: make(map[uuid.UUID]DisconnectPermit)}, nil
}

func (s *DisconnectService) Evaluate(transferID uuid.UUID) DisconnectPermit {
	status, ok := s.tracker.Status(transferID)
	permit := DisconnectPermit{TransferID: transferID}
	if !ok {
		permit.Reason = "shutdown evidence is unavailable"
	} else if !status.CommandsAccepted {
		permit.Reason = "shutdown commands are not accepted"
	} else {
		permit.Allowed = true
		permit.Reason = "liquid isolation barrier is stable"
	}
	s.mu.Lock()
	s.permits[transferID] = permit
	s.mu.Unlock()
	return permit
}

func (s *DisconnectService) Permit(transferID uuid.UUID) (DisconnectPermit, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	permit, ok := s.permits[transferID]
	return permit, ok
}
