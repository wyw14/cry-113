package transfer

import (
	"errors"
	"sync"

	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/vapor"
)

type Admission struct {
	mu           sync.Mutex
	reservations *vapor.Reservations
	accepted     map[uuid.UUID]vapor.Reservation
}

func NewAdmission(reservations *vapor.Reservations) (*Admission, error) {
	if reservations == nil {
		return nil, errors.New("admission reservations are required")
	}
	return &Admission{reservations: reservations, accepted: make(map[uuid.UUID]vapor.Reservation)}, nil
}

func (a *Admission) Admit(transferID uuid.UUID, rate float64) (vapor.Reservation, error) {
	// Reserve performs the capacity check and the commit atomically, so a
	// separate pre-check here would only open a TOCTOU window where two
	// concurrent admissions both observe the same headroom. Defer entirely to
	// Reserve so the shared-vapor capacity cannot be oversubscribed.
	reservation, err := a.reservations.Reserve(transferID, rate)
	if err != nil {
		return vapor.Reservation{}, err
	}
	a.mu.Lock()
	a.accepted[transferID] = reservation
	a.mu.Unlock()
	return reservation, nil
}

func (a *Admission) Cancel(transferID uuid.UUID) error {
	a.mu.Lock()
	reservation, ok := a.accepted[transferID]
	if ok {
		delete(a.accepted, transferID)
	}
	a.mu.Unlock()
	if !ok {
		return errors.New("transfer has no admission")
	}
	return a.reservations.ReleaseFailed(reservation.ID, transferID)
}

func (a *Admission) Accepted() map[uuid.UUID]vapor.Reservation {
	a.mu.Lock()
	defer a.mu.Unlock()
	result := make(map[uuid.UUID]vapor.Reservation, len(a.accepted))
	for id, reservation := range a.accepted {
		result[id] = reservation
	}
	return result
}
