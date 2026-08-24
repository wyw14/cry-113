package berth

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/transfer"
)

type Session struct {
	ID        uuid.UUID `json:"id"`
	BerthID   string    `json:"berth_id"`
	Vessel    string    `json:"vessel"`
	Fencing   uint64    `json:"fencing"`
	OpenedAt  time.Time `json:"opened_at"`
	Heartbeat time.Time `json:"heartbeat"`
}

type Sessions struct {
	mu      sync.RWMutex
	current map[string]Session
	leases  *transfer.LeaseBook
}

func NewSessions(leases *transfer.LeaseBook) (*Sessions, error) {
	if leases == nil {
		return nil, errors.New("session lease book is required")
	}
	return &Sessions{current: make(map[string]Session), leases: leases}, nil
}

func (s *Sessions) Open(berthID, vessel string, transferID uuid.UUID, duration time.Duration) (Session, transfer.Lease, error) {
	if berthID == "" || vessel == "" {
		return Session{}, transfer.Lease{}, errors.New("berth and vessel are required")
	}
	s.mu.Lock()
	previous := s.current[berthID]
	session := Session{ID: uuid.New(), BerthID: berthID, Vessel: vessel, Fencing: previous.Fencing + 1, OpenedAt: time.Now().UTC(), Heartbeat: time.Now().UTC()}
	s.current[berthID] = session
	s.mu.Unlock()
	lease, err := s.leases.Acquire(berthID, transferID, session.ID, duration)
	if err != nil {
		return Session{}, transfer.Lease{}, err
	}
	session.Fencing = lease.Fencing
	s.mu.Lock()
	s.current[berthID] = session
	s.mu.Unlock()
	return session, lease, nil
}

func (s *Sessions) Heartbeat(berthID string, sessionID uuid.UUID, fencing uint64, duration time.Duration) (transfer.Lease, error) {
	s.mu.Lock()
	current, ok := s.current[berthID]
	if !ok || current.ID != sessionID || current.Fencing != fencing {
		s.mu.Unlock()
		return transfer.Lease{}, errors.New("heartbeat session is stale")
	}
	current.Heartbeat = time.Now().UTC()
	s.current[berthID] = current
	s.mu.Unlock()
	return s.leases.Renew(berthID, sessionID, fencing, duration)
}

func (s *Sessions) Current(berthID string) (Session, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	session, ok := s.current[berthID]
	return session, ok
}
