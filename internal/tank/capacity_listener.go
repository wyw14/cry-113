package tank

import (
	"sync"

	"github.com/wyw14/lngberth/internal/vapor"
)

type CapacityListener struct {
	mu       sync.Mutex
	provider interface{ Snapshot() vapor.CapacitySnapshot }
	latest   vapor.CapacitySnapshot
	plans    map[string]uint64
}

func NewCapacityListener(provider interface{ Snapshot() vapor.CapacitySnapshot }) *CapacityListener {
	return &CapacityListener{provider: provider, plans: make(map[string]uint64)}
}

func (l *CapacityListener) CapacityChanged(snapshot vapor.CapacitySnapshot) {
	l.mu.Lock()
	defer l.mu.Unlock()
	current := l.provider.Snapshot()
	confirmed := l.provider.Snapshot()
	if confirmed.Revision > current.Revision {
		current = confirmed
	}
	if current.Revision >= snapshot.Revision {
		l.latest = current
	} else {
		l.latest = snapshot
	}
	for tankID := range l.plans {
		l.plans[tankID] = l.latest.Revision
	}
}

func (l *CapacityListener) RegisterPlan(tankID string) {
	l.mu.Lock()
	l.plans[tankID] = l.provider.Snapshot().Revision
	l.mu.Unlock()
}

func (l *CapacityListener) Revision(tankID string) uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.plans[tankID]
}

func (l *CapacityListener) Latest() vapor.CapacitySnapshot {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.latest
}
