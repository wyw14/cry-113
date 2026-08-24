package manifold

import (
	"errors"
	"strings"
	"sync"
	"time"
)

type Alignment struct {
	TransferID string    `json:"transfer_id"`
	ArmID      string    `json:"arm_id"`
	TankID     string    `json:"tank_id"`
	Ready      bool      `json:"ready"`
	Revision   uint64    `json:"revision"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type AlignmentService struct {
	mu    sync.RWMutex
	items map[string]Alignment
}

func NewAlignmentService() *AlignmentService {
	return &AlignmentService{items: make(map[string]Alignment)}
}

func (s *AlignmentService) Align(transferID, armID, tankID string) (Alignment, error) {
	transferID = strings.TrimSpace(transferID)
	armID = strings.TrimSpace(armID)
	tankID = strings.TrimSpace(tankID)
	if transferID == "" || armID == "" || tankID == "" {
		return Alignment{}, errors.New("transfer, arm and tank are required for alignment")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	item := s.items[transferID]
	item.TransferID = transferID
	item.ArmID = armID
	item.TankID = tankID
	item.Ready = true
	item.Revision++
	item.UpdatedAt = time.Now().UTC()
	s.items[transferID] = item
	return item, nil
}

func (s *AlignmentService) Snapshot(transferID string) (Alignment, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[transferID]
	return item, ok
}

func (s *AlignmentService) Clear(transferID string) {
	s.mu.Lock()
	delete(s.items, transferID)
	s.mu.Unlock()
}
