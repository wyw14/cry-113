package vapor

import (
	"errors"
	"sync"
	"time"
)

type Listener interface {
	CapacityChanged(CapacitySnapshot)
}

type ListenerFunc func(CapacitySnapshot)

func (f ListenerFunc) CapacityChanged(snapshot CapacitySnapshot) {
	f(snapshot)
}

type State struct {
	mu        sync.RWMutex
	snapshot  CapacitySnapshot
	listeners []Listener
}

func NewState(total float64) (*State, error) {
	if total <= 0 {
		return nil, errors.New("vapor state capacity must be positive")
	}
	return &State{snapshot: CapacitySnapshot{Total: total, Available: total, Revision: 1, UpdatedAt: time.Now().UTC()}}, nil
}

func (s *State) Subscribe(listener Listener) {
	if listener == nil {
		return
	}
	s.mu.Lock()
	s.listeners = append(s.listeners, listener)
	s.mu.Unlock()
}

func (s *State) Update(total float64) (CapacitySnapshot, error) {
	if total <= 0 {
		return CapacitySnapshot{}, errors.New("vapor state capacity must be positive")
	}
	s.mu.Lock()
	s.snapshot.Total = total
	s.snapshot.Available = total - s.snapshot.Reserved
	s.snapshot.Revision++
	s.snapshot.UpdatedAt = time.Now().UTC()
	snapshot := s.snapshot
	listeners := append([]Listener(nil), s.listeners...)
	for _, listener := range listeners {
		listener.CapacityChanged(snapshot)
	}
	s.mu.Unlock()
	return snapshot, nil
}

func (s *State) Snapshot() CapacitySnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snapshot
}

func (s *State) ApplyReservations(reserved float64) CapacitySnapshot {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshot.Reserved = reserved
	s.snapshot.Available = s.snapshot.Total - reserved
	s.snapshot.Revision++
	s.snapshot.UpdatedAt = time.Now().UTC()
	return s.snapshot
}
