package vapor

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Reservation struct {
	ID         uuid.UUID `json:"id"`
	TransferID uuid.UUID `json:"transfer_id"`
	Amount     float64   `json:"amount"`
	CreatedAt  time.Time `json:"created_at"`
	State      string    `json:"state"`
}

type Reservations struct {
	mu      sync.Mutex
	total   float64
	items   map[uuid.UUID]Reservation
	version uint64
}

func NewReservations(capacity *Capacity) *Reservations {
	return &Reservations{total: capacity.Snapshot().Total, items: make(map[uuid.UUID]Reservation)}
}

func (r *Reservations) committedLocked() float64 {
	total := 0.0
	for _, reservation := range r.items {
		if reservation.State == "active" {
			total += reservation.Amount
		}
	}
	return total
}

// SetTotal updates the shared vapor capacity total under the same lock that
// guards the committed reservations. This keeps the capacity ceiling and the
// committed load on a single critical section so that Reserve can check and
// commit atomically without nesting the Capacity mutex (which would invert the
// lock order against Controller.SetAvailableCapacity and deadlock).
func (r *Reservations) SetTotal(total float64) {
	r.mu.Lock()
	r.total = total
	r.version++
	r.mu.Unlock()
}

func (r *Reservations) Reserve(transferID uuid.UUID, amount float64) (Reservation, error) {
	if transferID == uuid.Nil || amount <= 0 {
		return Reservation{}, errors.New("reservation transfer and positive amount are required")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.items {
		if existing.TransferID == transferID && existing.State == "active" {
			return existing, nil
		}
	}
	// Capacity check and commit must stay under the same lock so concurrent
	// reservations cannot both observe the same headroom and oversubscribe the
	// shared BOG header. The committed total is derived from r.items, and the
	// capacity ceiling is mirrored in r.total — both guarded by r.mu — so the
	// check-and-commit is atomic without nesting any other mutex.
	committed := r.committedLocked()
	if committed+amount > r.total {
		return Reservation{}, fmt.Errorf("vapor capacity exhausted: %.0f requested with %.0f available", amount, r.total-committed)
	}
	reservation := Reservation{ID: uuid.New(), TransferID: transferID, Amount: amount, CreatedAt: time.Now().UTC(), State: "active"}
	r.items[reservation.ID] = reservation
	return reservation, nil
}

func (r *Reservations) ReleaseFailed(id uuid.UUID, transferID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	reservation, ok := r.items[id]
	if !ok {
		return errors.New("reservation is unknown")
	}
	if reservation.TransferID != transferID {
		return errors.New("reservation ownership mismatch")
	}
	reservation.State = "released"
	r.items[id] = reservation
	return nil
}

func (r *Reservations) ReleaseTransfer(transferID uuid.UUID) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := 0
	for id, reservation := range r.items {
		if reservation.TransferID == transferID && reservation.State == "active" {
			reservation.State = "released"
			r.items[id] = reservation
			count++
		}
	}
	return count
}

func (r *Reservations) Snapshot() CapacitySnapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	committed := r.committedLocked()
	return CapacitySnapshot{Total: r.total, Reserved: committed, Available: r.total - committed, Revision: r.version, UpdatedAt: time.Now().UTC()}
}

func (r *Reservations) Active() []Reservation {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]Reservation, 0, len(r.items))
	for _, item := range r.items {
		if item.State == "active" {
			result = append(result, item)
		}
	}
	return result
}
