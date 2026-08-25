package tank

import (
	"errors"
	"sync"

	"github.com/wyw14/lngberth/internal/vapor"
)

type CapacityProvider interface {
	Snapshot() vapor.CapacitySnapshot
}

type InletStep struct {
	Rate     float64 `json:"rate"`
	Executed bool    `json:"executed"`
}

type InletPlan struct {
	mu       sync.Mutex
	tankID   string
	provider CapacityProvider
	steps    []InletStep
	next     int
}

func NewInletPlan(tankID string, provider CapacityProvider, rates []float64) (*InletPlan, error) {
	if tankID == "" || provider == nil || len(rates) == 0 {
		return nil, errors.New("inlet plan tank, capacity provider and rates are required")
	}
	steps := make([]InletStep, 0, len(rates))
	previous := 0.0
	for _, rate := range rates {
		if rate <= previous {
			return nil, errors.New("inlet plan rates must increase")
		}
		steps = append(steps, InletStep{Rate: rate})
		previous = rate
	}
	return &InletPlan{tankID: tankID, provider: provider, steps: steps}, nil
}

func (p *InletPlan) Next() (InletStep, vapor.CapacitySnapshot, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.next >= len(p.steps) {
		return InletStep{}, vapor.CapacitySnapshot{}, errors.New("inlet plan is complete")
	}
	current := p.provider.Snapshot()
	step := p.steps[p.next]
	if step.Rate > current.Available {
		return InletStep{}, current, errors.New("current vapor capacity cannot accept next inlet step")
	}
	step.Executed = true
	p.steps[p.next] = step
	p.next++
	return step, current, nil
}

func (p *InletPlan) Pending() []InletStep {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]InletStep(nil), p.steps[p.next:]...)
}

func (p *InletPlan) TankID() string {
	return p.tankID
}
