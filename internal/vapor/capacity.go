package vapor

import (
	"errors"
	"sync"
	"time"
)

type CapacitySnapshot struct {
	Total     float64   `json:"total"`
	Reserved  float64   `json:"reserved"`
	Available float64   `json:"available"`
	Revision  uint64    `json:"revision"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Capacity struct {
	mu        sync.RWMutex
	total     float64
	revision  uint64
	updatedAt time.Time
}

func NewCapacity(total float64) (*Capacity, error) {
	if total <= 0 {
		return nil, errors.New("vapor capacity must be positive")
	}
	return &Capacity{total: total, revision: 1, updatedAt: time.Now().UTC()}, nil
}

func (c *Capacity) SetTotal(total float64) (CapacitySnapshot, error) {
	if total <= 0 {
		return CapacitySnapshot{}, errors.New("vapor capacity must be positive")
	}
	c.mu.Lock()
	c.total = total
	c.revision++
	c.updatedAt = time.Now().UTC()
	snapshot := CapacitySnapshot{Total: c.total, Available: c.total, Revision: c.revision, UpdatedAt: c.updatedAt}
	c.mu.Unlock()
	return snapshot, nil
}

func (c *Capacity) Snapshot() CapacitySnapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return CapacitySnapshot{Total: c.total, Available: c.total, Revision: c.revision, UpdatedAt: c.updatedAt}
}

func (c *Capacity) Revision() uint64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.revision
}
