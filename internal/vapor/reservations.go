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
	mu       sync.Mutex
	capacity *Capacity
	items    map[uuid.UUID]Reservation
}

func NewReservations(capacity *Capacity) *Reservations {
	return &Reservations{capacity: capacity, items: make(map[uuid.UUID]Reservation)}
}

func (r *Reservations) committedLocked() float64 {
	total := 0.0
	for _, reservation := range r.items {
		// Only active reservations continue to hold capacity. Rejected and
		// released reservations are terminal and must no longer count toward
		// the committed total, otherwise a failed start leaves a residual
		// reservation that exhausts vapor capacity until a restart.
		if reservation.State == "active" {
			total += reservation.Amount
		}
	}
	return total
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
	total := r.capacity.Snapshot().Total
	if r.committedLocked()+amount > total {
		return Reservation{}, fmt.Errorf("vapor capacity exhausted: %.0f requested with %.0f available", amount, total-r.committedLocked())
	}
	reservation := Reservation{ID: uuid.New(), TransferID: transferID, Amount: amount, CreatedAt: time.Now().UTC(), State: "active"}
	r.items[reservation.ID] = reservation
	return reservation, nil
}

func (r *Reservations) ReleaseRejected(id uuid.UUID, transferID uuid.UUID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	reservation, ok := r.items[id]
	if !ok {
		return errors.New("reservation is unknown")
	}
	if reservation.TransferID != transferID {
		return errors.New("reservation ownership mismatch")
	}
	reservation.State = "rejected"
	r.items[id] = reservation
	return nil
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
	snapshot := r.capacity.Snapshot()
	snapshot.Reserved = r.committedLocked()
	snapshot.Available = snapshot.Total - snapshot.Reserved
	return snapshot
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
