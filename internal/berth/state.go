package berth

import (
	"errors"
	"sync"
	"time"
)

type State struct {
	ID             string    `json:"id"`
	Vessel         string    `json:"vessel"`
	Connected      bool      `json:"connected"`
	ActiveTransfer string    `json:"active_transfer,omitempty"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type StateService struct {
	mu     sync.RWMutex
	berths map[string]State
}

func NewStateService(ids []string) (*StateService, error) {
	if len(ids) == 0 {
		return nil, errors.New("berth identities are required")
	}
	service := &StateService{berths: make(map[string]State)}
	for _, id := range ids {
		if id == "" {
			return nil, errors.New("berth identity is required")
		}
		service.berths[id] = State{ID: id, UpdatedAt: time.Now().UTC()}
	}
	return service, nil
}

func (s *StateService) Handover(id, vessel string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.berths[id]
	if !ok {
		return State{}, errors.New("berth is unknown")
	}
	state.Vessel = vessel
	state.Connected = vessel != ""
	state.ActiveTransfer = ""
	state.UpdatedAt = time.Now().UTC()
	s.berths[id] = state
	return state, nil
}

func (s *StateService) BindTransfer(id, transfer string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.berths[id]
	if !ok || !state.Connected {
		return State{}, errors.New("berth is not connected")
	}
	state.ActiveTransfer = transfer
	state.UpdatedAt = time.Now().UTC()
	s.berths[id] = state
	return state, nil
}

func (s *StateService) All() []State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]State, 0, len(s.berths))
	for _, state := range s.berths {
		result = append(result, state)
	}
	return result
}
