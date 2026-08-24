package esd

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

type Status struct {
	ID           uuid.UUID      `json:"id"`
	Active       bool           `json:"active"`
	Reason       string         `json:"reason"`
	Targets      []TargetResult `json:"targets"`
	Failures     int            `json:"failures"`
	ActivatedAt  time.Time      `json:"activated_at"`
	StabilizedAt time.Time      `json:"stabilized_at,omitempty"`
}

type StatusBook struct {
	mu      sync.RWMutex
	current Status
}

func NewStatusBook() *StatusBook {
	return &StatusBook{}
}

func (b *StatusBook) Activate(reason string, result FanoutResult) Status {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.current = Status{ID: uuid.New(), Active: true, Reason: reason, Targets: append([]TargetResult(nil), result.Results...), Failures: result.Failures(), ActivatedAt: time.Now().UTC()}
	return b.current
}

func (b *StatusBook) Stabilize() Status {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.current.Active = false
	b.current.StabilizedAt = time.Now().UTC()
	return b.current
}

func (b *StatusBook) Snapshot() Status {
	b.mu.RLock()
	defer b.mu.RUnlock()
	result := b.current
	result.Targets = append([]TargetResult(nil), b.current.Targets...)
	return result
}
