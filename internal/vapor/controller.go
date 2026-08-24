package vapor

import (
	"errors"
	"sync"

	"github.com/wyw14/lngberth/internal/journal"
)

type Controller struct {
	mu           sync.Mutex
	capacity     *Capacity
	reservations *Reservations
	state        *State
	store        *journal.Store
}

func NewController(capacity *Capacity, reservations *Reservations, state *State, store *journal.Store) (*Controller, error) {
	if capacity == nil || reservations == nil || state == nil {
		return nil, errors.New("vapor controller dependencies are required")
	}
	return &Controller{capacity: capacity, reservations: reservations, state: state, store: store}, nil
}

func (c *Controller) SetAvailableCapacity(total float64) (CapacitySnapshot, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	snapshot, err := c.capacity.SetTotal(total)
	if err != nil {
		return CapacitySnapshot{}, err
	}
	// Mirror the new ceiling into the reservations book under the same
	// controller critical section so Reserve's atomic check-and-commit sees a
	// consistent capacity without nesting the reservations mutex.
	c.reservations.SetTotal(snapshot.Total)
	updated, err := c.state.Update(snapshot.Total)
	if err != nil {
		return CapacitySnapshot{}, err
	}
	reservationSnapshot := c.reservations.Snapshot()
	updated = c.state.ApplyReservations(reservationSnapshot.Reserved)
	if c.store != nil {
		_, _ = c.store.Record("vapor", "capacity.changed", "header", updated)
	}
	return updated, nil
}

func (c *Controller) Snapshot() CapacitySnapshot {
	reservationSnapshot := c.reservations.Snapshot()
	return c.state.ApplyReservations(reservationSnapshot.Reserved)
}
