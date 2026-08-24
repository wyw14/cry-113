package manifold

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/journal"
)

type PulseReceipt struct {
	CommandID uuid.UUID `json:"command_id"`
	StepKey   string    `json:"step_key"`
	Pressure  float64   `json:"pressure"`
	Accepted  bool      `json:"accepted"`
	At        time.Time `json:"at"`
}

type NitrogenService struct {
	mu       sync.Mutex
	pressure float64
	limit    float64
	receipts map[uuid.UUID]PulseReceipt
	commands *journal.CommandLog
}

func NewNitrogenService(limit float64, commands *journal.CommandLog) (*NitrogenService, error) {
	if limit <= 0 || commands == nil {
		return nil, errors.New("nitrogen limit and command log are required")
	}
	return &NitrogenService{limit: limit, receipts: make(map[uuid.UUID]PulseReceipt), commands: commands}, nil
}

func (s *NitrogenService) Pulse(commandID uuid.UUID, stepKey string, pressureDelta float64) (PulseReceipt, error) {
	if commandID == uuid.Nil || stepKey == "" || pressureDelta <= 0 {
		return PulseReceipt{}, errors.New("valid pulse identity, step and delta are required")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if existing, ok := s.receipts[commandID]; ok && existing.Accepted {
		return existing, nil
	}
	if s.pressure+pressureDelta > s.limit {
		return PulseReceipt{}, errors.New("nitrogen pulse would exceed pressure limit")
	}
	record := journal.CommandRecord{ID: commandID, StepKey: stepKey, Target: "nitrogen", IssuedAt: time.Now().UTC()}
	if err := s.commands.Issue(record); err != nil {
		return PulseReceipt{}, err
	}
	s.pressure += pressureDelta
	receipt := PulseReceipt{CommandID: commandID, StepKey: stepKey, Pressure: s.pressure, Accepted: true, At: time.Now().UTC()}
	s.receipts[commandID] = receipt
	_, _ = s.commands.Accept(commandID, "pulse accepted")
	return receipt, nil
}

// Receipt returns the recorded pulse receipt for commandID, if any. It lets
// callers confirm an already-accepted pulse by identity without re-issuing
// the field action, which is what makes drain retries idempotent.
func (s *NitrogenService) Receipt(commandID uuid.UUID) (PulseReceipt, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	receipt, ok := s.receipts[commandID]
	return receipt, ok
}

func (s *NitrogenService) Pressure() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pressure
}

func (s *NitrogenService) Reset() {
	s.mu.Lock()
	s.pressure = 0
	s.mu.Unlock()
}
