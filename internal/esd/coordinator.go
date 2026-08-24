package esd

import (
	"errors"
	"sync"

	"github.com/wyw14/lngberth/internal/journal"
)

type Coordinator struct {
	mu      sync.Mutex
	fanout  *Fanout
	status  *StatusBook
	store   *journal.Store
	targets []string
}

func NewCoordinator(fanout *Fanout, status *StatusBook, store *journal.Store, targets []string) (*Coordinator, error) {
	if fanout == nil || status == nil || len(targets) == 0 {
		return nil, errors.New("esd fanout, status and targets are required")
	}
	return &Coordinator{fanout: fanout, status: status, store: store, targets: append([]string(nil), targets...)}, nil
}

func (c *Coordinator) Trigger(reason string) (Status, error) {
	if reason == "" {
		return Status{}, errors.New("esd reason is required")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	result, fanoutErr := c.fanout.Isolate(c.targets, reason)
	status := c.status.Activate(reason, result)
	if c.store != nil {
		_, _ = c.store.Record("esd", "esd.activated", status.ID.String(), status)
	}
	return status, fanoutErr
}

func (c *Coordinator) Stabilize() Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	status := c.status.Stabilize()
	if c.store != nil {
		_, _ = c.store.Record("esd", "esd.stabilized", status.ID.String(), status)
	}
	return status
}

func (c *Coordinator) Snapshot() Status {
	return c.status.Snapshot()
}
