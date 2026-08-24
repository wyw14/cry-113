package manifold

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wyw14/lngberth/internal/model"
)

type IsolationTarget interface {
	Isolate(string) error
}

type IsolationService struct {
	mu       sync.RWMutex
	controls map[string]IsolationTarget
	evidence map[string]model.IsolationEvidence
}

func NewIsolationService() *IsolationService {
	return &IsolationService{controls: make(map[string]IsolationTarget), evidence: make(map[string]model.IsolationEvidence)}
}

func (s *IsolationService) Register(id string, target IsolationTarget) error {
	if id == "" || target == nil {
		return errors.New("isolation target identity and controller are required")
	}
	s.mu.Lock()
	s.controls[id] = target
	s.mu.Unlock()
	return nil
}

func (s *IsolationService) Command(id, reason string) error {
	s.mu.RLock()
	target, ok := s.controls[id]
	s.mu.RUnlock()
	if !ok {
		return fmt.Errorf("isolation target %s is unknown", id)
	}
	err := target.Isolate(reason)
	s.mu.Lock()
	s.evidence[id] = model.IsolationEvidence{Target: id, Commanded: true, Stable: err == nil, ObservedAt: time.Now().UTC(), Description: reason}
	s.mu.Unlock()
	return err
}

func (s *IsolationService) Evidence(id string) (model.IsolationEvidence, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	evidence, ok := s.evidence[id]
	return evidence, ok
}

func (s *IsolationService) Snapshot() []model.IsolationEvidence {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.IsolationEvidence, 0, len(s.evidence))
	for _, evidence := range s.evidence {
		result = append(result, evidence)
	}
	return result
}
