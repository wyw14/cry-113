package manifold

import (
	"errors"
	"sync"
	"time"

	"github.com/wyw14/lngberth/internal/journal"
)

type ValvePosition string

const (
	ValveClosed  ValvePosition = "closed"
	ValveOpening ValvePosition = "opening"
	ValveOpen    ValvePosition = "open"
	ValveClosing ValvePosition = "closing"
)

type Valve struct {
	ID        string        `json:"id"`
	Position  ValvePosition `json:"position"`
	Stable    bool          `json:"stable"`
	UpdatedAt time.Time     `json:"updated_at"`
}

type Controller struct {
	mu     sync.RWMutex
	valves map[string]Valve
	store  *journal.Store
}

func NewController(ids []string, store *journal.Store) (*Controller, error) {
	if len(ids) == 0 {
		return nil, errors.New("at least one manifold valve is required")
	}
	controller := &Controller{valves: make(map[string]Valve), store: store}
	for _, id := range ids {
		if id == "" {
			return nil, errors.New("valve identity is required")
		}
		controller.valves[id] = Valve{ID: id, Position: ValveClosed, Stable: true, UpdatedAt: time.Now().UTC()}
	}
	return controller, nil
}

func (c *Controller) SetPosition(id string, position ValvePosition, stable bool) (Valve, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	valve, ok := c.valves[id]
	if !ok {
		return Valve{}, errors.New("valve is unknown")
	}
	valve.Position = position
	valve.Stable = stable
	valve.UpdatedAt = time.Now().UTC()
	c.valves[id] = valve
	if c.store != nil {
		_, _ = c.store.Record("manifold", "valve.position", id, valve)
	}
	return valve, nil
}

func (c *Controller) Snapshot() []Valve {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]Valve, 0, len(c.valves))
	for _, valve := range c.valves {
		result = append(result, valve)
	}
	return result
}
