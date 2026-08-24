package compressor

import (
	"errors"
	"sync"

	"github.com/wyw14/lngberth/internal/vapor"
)

type Handover struct {
	mu         sync.Mutex
	fleet      *Fleet
	controller *vapor.Controller
	primary    string
}

func NewHandover(fleet *Fleet, controller *vapor.Controller, primary string) (*Handover, error) {
	if fleet == nil || controller == nil || primary == "" {
		return nil, errors.New("compressor handover dependencies and primary are required")
	}
	return &Handover{fleet: fleet, controller: controller, primary: primary}, nil
}

func (h *Handover) Degrade(id string) (vapor.CapacitySnapshot, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, err := h.fleet.SetState(id, UnitDegraded); err != nil {
		return vapor.CapacitySnapshot{}, err
	}
	return h.controller.SetAvailableCapacity(h.fleet.AvailableCapacity())
}

func (h *Handover) Promote(id string) (vapor.CapacitySnapshot, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, err := h.fleet.SetState(h.primary, UnitStandby); err != nil {
		return vapor.CapacitySnapshot{}, err
	}
	if _, err := h.fleet.SetState(id, UnitRunning); err != nil {
		return vapor.CapacitySnapshot{}, err
	}
	h.primary = id
	return h.controller.SetAvailableCapacity(h.fleet.AvailableCapacity())
}

func (h *Handover) Primary() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.primary
}
