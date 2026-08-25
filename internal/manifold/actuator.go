package manifold

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/lngberth/internal/model"
)

type Actuator struct {
	mu        sync.RWMutex
	equipment model.Equipment
	failNext  string
}

func NewActuator(id, kind string) (*Actuator, error) {
	equipment, err := model.NewEquipment(id, kind, time.Now())
	if err != nil {
		return nil, err
	}
	return &Actuator{equipment: equipment}, nil
}

func (a *Actuator) FailNext(reason string) {
	a.mu.Lock()
	a.failNext = reason
	a.mu.Unlock()
}

func (a *Actuator) Isolate(reason string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.failNext != "" {
		failure := a.failNext
		a.failNext = ""
		a.equipment = a.equipment.Apply(model.EquipmentFaulted, failure, time.Now())
		return errors.New(failure)
	}
	a.equipment = a.equipment.Apply(model.EquipmentIsolated, reason, time.Now())
	return nil
}

func (a *Actuator) Snapshot() model.Equipment {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.equipment
}
