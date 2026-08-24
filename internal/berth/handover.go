package berth

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/transfer"
)

type HandoverService struct {
	mu       sync.Mutex
	states   *StateService
	sessions *Sessions
}

func NewHandoverService(states *StateService, sessions *Sessions) (*HandoverService, error) {
	if states == nil || sessions == nil {
		return nil, errors.New("berth handover state and sessions are required")
	}
	return &HandoverService{states: states, sessions: sessions}, nil
}

func (s *HandoverService) AcceptVessel(berthID, vessel string, transferID uuid.UUID) (State, Session, transfer.Lease, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.states.Handover(berthID, vessel)
	if err != nil {
		return State{}, Session{}, transfer.Lease{}, err
	}
	session, lease, err := s.sessions.Open(berthID, vessel, transferID, 30*time.Second)
	if err != nil {
		return State{}, Session{}, transfer.Lease{}, err
	}
	state, err = s.states.BindTransfer(berthID, transferID.String())
	if err != nil {
		return State{}, Session{}, transfer.Lease{}, err
	}
	return state, session, lease, nil
}
