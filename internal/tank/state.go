package tank

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/lngberth/internal/journal"
	"github.com/wyw14/lngberth/internal/model"
)

type State struct {
	mu       sync.RWMutex
	tanks    map[string]model.TankSnapshot
	pressure map[string]*PressureWindow
	store    *journal.Store
}

func NewState(ids []string, store *journal.Store) (*State, error) {
	if len(ids) == 0 {
		return nil, errors.New("tank state requires tank identities")
	}
	state := &State{tanks: make(map[string]model.TankSnapshot), pressure: make(map[string]*PressureWindow), store: store}
	for _, id := range ids {
		if id == "" {
			return nil, errors.New("tank identity is required")
		}
		state.tanks[id] = model.TankSnapshot{ID: id, LevelPercent: 35, ValveStable: true, UpdatedAt: time.Now().UTC()}
		state.pressure[id] = NewPressureWindow(8)
	}
	return state, nil
}

func (s *State) ApplyPressure(sample model.PressureSample) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tank, ok := s.tanks[sample.TankID]
	if !ok {
		return errors.New("tank is unknown")
	}
	if err := s.pressure[sample.TankID].Apply(sample); err != nil {
		return err
	}
	tank.Pressure = sample
	tank.UpdatedAt = time.Now().UTC()
	s.tanks[sample.TankID] = tank
	if s.store != nil {
		_, _ = s.store.Record("tank:"+sample.TankID, "tank.pressure", sample.TankID, sample)
	}
	return nil
}

func (s *State) SetInlet(id string, rate float64, capacityRevision uint64) (model.TankSnapshot, error) {
	if rate < 0 {
		return model.TankSnapshot{}, errors.New("tank inlet rate cannot be negative")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	tank, ok := s.tanks[id]
	if !ok {
		return model.TankSnapshot{}, errors.New("tank is unknown")
	}
	tank.InletRate = rate
	tank.CapacityRevision = capacityRevision
	tank.UpdatedAt = time.Now().UTC()
	s.tanks[id] = tank
	if s.store != nil {
		_, _ = s.store.Record("tank:"+id, "tank.inlet", id, tank)
	}
	return tank, nil
}

func (s *State) SetValveStable(id string, stable bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	tank, ok := s.tanks[id]
	if !ok {
		return errors.New("tank is unknown")
	}
	tank.ValveStable = stable
	tank.UpdatedAt = time.Now().UTC()
	s.tanks[id] = tank
	return nil
}

func (s *State) Snapshot(id string) (model.TankSnapshot, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tank, ok := s.tanks[id]
	return tank, ok
}

func (s *State) All() []model.TankSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]model.TankSnapshot, 0, len(s.tanks))
	for _, tank := range s.tanks {
		result = append(result, tank)
	}
	return result
}

func (s *State) PressureStats(id string) (float64, []model.PressureSample, bool) {
	s.mu.RLock()
	window, ok := s.pressure[id]
	s.mu.RUnlock()
	if !ok {
		return 0, nil, false
	}
	average, available := window.Average()
	return average, window.Samples(), available
}
