package arm

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/journal"
	"github.com/wyw14/lngberth/internal/manifold"
	"github.com/wyw14/lngberth/internal/model"
)

type ConnectionReceipt struct {
	ArmID      string    `json:"arm_id"`
	TransferID uuid.UUID `json:"transfer_id"`
	Accepted   bool      `json:"accepted"`
	Reason     string    `json:"reason,omitempty"`
	At         time.Time `json:"at"`
}

type Controller struct {
	mu        sync.RWMutex
	equipment map[string]model.Equipment
	reject    map[string]string
	alignment *manifold.AlignmentService
	store     *journal.Store
}

func NewController(ids []string, alignment *manifold.AlignmentService, store *journal.Store) (*Controller, error) {
	if len(ids) == 0 || alignment == nil {
		return nil, errors.New("arm identities and alignment service are required")
	}
	controller := &Controller{equipment: make(map[string]model.Equipment), reject: make(map[string]string), alignment: alignment, store: store}
	for _, id := range ids {
		equipment, err := model.NewEquipment(id, "unloading-arm", time.Now())
		if err != nil {
			return nil, err
		}
		controller.equipment[id] = equipment
	}
	return controller, nil
}

func (c *Controller) RejectNext(armID, reason string) {
	c.mu.Lock()
	c.reject[armID] = reason
	c.mu.Unlock()
}

func (c *Controller) Connect(transferID uuid.UUID, armID, tankID string) (ConnectionReceipt, error) {
	c.mu.Lock()
	equipment, ok := c.equipment[armID]
	if !ok {
		c.mu.Unlock()
		return ConnectionReceipt{}, errors.New("unloading arm is unknown")
	}
	if reason := c.reject[armID]; reason != "" {
		delete(c.reject, armID)
		c.mu.Unlock()
		receipt := ConnectionReceipt{ArmID: armID, TransferID: transferID, Reason: reason, At: time.Now().UTC()}
		if c.store != nil {
			_, _ = c.store.Record("arms", "arm.rejected", transferID.String(), receipt)
		}
		return receipt, fmt.Errorf("arm %s rejected connection: %s", armID, reason)
	}
	c.mu.Unlock()
	alignment, err := c.alignment.Align(transferID.String(), armID, tankID)
	if err != nil || !alignment.Ready {
		return ConnectionReceipt{}, errors.New("manifold alignment is not ready")
	}
	c.mu.Lock()
	equipment = equipment.Apply(model.EquipmentRunning, transferID.String(), time.Now())
	c.equipment[armID] = equipment
	c.mu.Unlock()
	receipt := ConnectionReceipt{ArmID: armID, TransferID: transferID, Accepted: true, At: time.Now().UTC()}
	if c.store != nil {
		_, _ = c.store.Record("arms", "arm.connected", transferID.String(), receipt)
	}
	return receipt, nil
}

func (c *Controller) Snapshot() []model.Equipment {
	c.mu.RLock()
	defer c.mu.RUnlock()
	result := make([]model.Equipment, 0, len(c.equipment))
	for _, equipment := range c.equipment {
		result = append(result, equipment)
	}
	return result
}
