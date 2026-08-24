package transfer

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/journal"
	"github.com/wyw14/lngberth/internal/model"
)

type Coordinator struct {
	mu      sync.RWMutex
	items   map[uuid.UUID]model.Transfer
	starter *Starter
	store   *journal.Store
}

func NewCoordinator(starter *Starter, store *journal.Store) (*Coordinator, error) {
	if starter == nil {
		return nil, errors.New("transfer starter is required")
	}
	return &Coordinator{items: make(map[uuid.UUID]model.Transfer), starter: starter, store: store}, nil
}

func (c *Coordinator) Plan(berthID, tankID string, rate float64) (model.Transfer, error) {
	transfer, err := model.NewTransfer(berthID, tankID, rate, time.Now())
	if err != nil {
		return model.Transfer{}, err
	}
	c.mu.Lock()
	c.items[transfer.ID] = transfer
	c.mu.Unlock()
	if c.store != nil {
		_, _ = c.store.Record("transfers", "transfer.planned", transfer.ID.String(), transfer)
	}
	return transfer, nil
}

func (c *Coordinator) Start(id uuid.UUID, armID string) (model.Transfer, error) {
	c.mu.RLock()
	transfer, ok := c.items[id]
	c.mu.RUnlock()
	if !ok {
		return model.Transfer{}, errors.New("transfer is unknown")
	}
	started, err := c.starter.Start(transfer, armID)
	c.mu.Lock()
	c.items[id] = started
	c.mu.Unlock()
	return started, err
}

func (c *Coordinator) Advance(id uuid.UUID, phase model.TransferPhase) (model.Transfer, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	transfer, ok := c.items[id]
	if !ok {
		return model.Transfer{}, errors.New("transfer is unknown")
	}
	next, err := transfer.Advance(phase, time.Now())
	if err != nil {
		return transfer, err
	}
	c.items[id] = next
	if c.store != nil {
		_, _ = c.store.Record("transfers", "transfer.advanced", id.String(), next)
	}
	return next, nil
}

func (c *Coordinator) Snapshot() []model.Transfer {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]model.Transfer, 0, len(c.items))
	for _, transfer := range c.items {
		result = append(result, transfer)
	}
	return result
}
