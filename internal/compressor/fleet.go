package compressor

import (
	"errors"
	"sync"
	"time"
)

type UnitState string

const (
	UnitStandby  UnitState = "standby"
	UnitRunning  UnitState = "running"
	UnitDegraded UnitState = "degraded"
	UnitStopped  UnitState = "stopped"
)

type Unit struct {
	ID        string    `json:"id"`
	State     UnitState `json:"state"`
	Capacity  float64   `json:"capacity"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Fleet struct {
	mu    sync.RWMutex
	units map[string]Unit
}

func NewFleet(units []Unit) (*Fleet, error) {
	if len(units) == 0 {
		return nil, errors.New("compressor fleet requires units")
	}
	fleet := &Fleet{units: make(map[string]Unit)}
	for _, unit := range units {
		if unit.ID == "" || unit.Capacity <= 0 {
			return nil, errors.New("compressor identity and capacity are required")
		}
		unit.UpdatedAt = time.Now().UTC()
		fleet.units[unit.ID] = unit
	}
	return fleet, nil
}

func (f *Fleet) SetState(id string, state UnitState) (Unit, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	unit, ok := f.units[id]
	if !ok {
		return Unit{}, errors.New("compressor is unknown")
	}
	unit.State = state
	unit.UpdatedAt = time.Now().UTC()
	f.units[id] = unit
	return unit, nil
}

func (f *Fleet) AvailableCapacity() float64 {
	f.mu.RLock()
	defer f.mu.RUnlock()
	total := 0.0
	for _, unit := range f.units {
		if unit.State == UnitRunning {
			total += unit.Capacity
		}
		if unit.State == UnitDegraded {
			total += unit.Capacity * 0.5
		}
	}
	return total
}

func (f *Fleet) Snapshot() []Unit {
	f.mu.RLock()
	defer f.mu.RUnlock()
	result := make([]Unit, 0, len(f.units))
	for _, unit := range f.units {
		result = append(result, unit)
	}
	return result
}
