package transfer

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Lease struct {
	BerthID    string    `json:"berth_id"`
	TransferID uuid.UUID `json:"transfer_id"`
	Owner      uuid.UUID `json:"owner"`
	Fencing    uint64    `json:"fencing"`
	ExpiresAt  time.Time `json:"expires_at"`
}

type LeaseBook struct {
	mu     sync.RWMutex
	leases map[string]Lease
}

func NewLeaseBook() *LeaseBook {
	return &LeaseBook{leases: make(map[string]Lease)}
}

func (b *LeaseBook) Acquire(berthID string, transferID, owner uuid.UUID, duration time.Duration) (Lease, error) {
	if berthID == "" || transferID == uuid.Nil || owner == uuid.Nil || duration <= 0 {
		return Lease{}, errors.New("complete lease identity and duration are required")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	previous := b.leases[berthID]
	lease := Lease{BerthID: berthID, TransferID: transferID, Owner: owner, Fencing: previous.Fencing + 1, ExpiresAt: time.Now().UTC().Add(duration)}
	b.leases[berthID] = lease
	return lease, nil
}

func (b *LeaseBook) Renew(berthID string, session uuid.UUID, fencing uint64, duration time.Duration) (Lease, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	lease, ok := b.leases[berthID]
	if !ok {
		return Lease{}, errors.New("lease is unknown")
	}
	if lease.Owner != session || lease.Fencing != fencing {
		return lease, errors.New("heartbeat is not current lease holder")
	}
	lease.ExpiresAt = time.Now().UTC().Add(duration)
	b.leases[berthID] = lease
	return lease, nil
}

func (b *LeaseBook) Validate(berthID string, owner uuid.UUID, fencing uint64) bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	lease, ok := b.leases[berthID]
	return ok && lease.Owner == owner && lease.Fencing == fencing && time.Now().Before(lease.ExpiresAt)
}

func (b *LeaseBook) Snapshot(berthID string) (Lease, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	lease, ok := b.leases[berthID]
	return lease, ok
}
