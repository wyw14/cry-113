package permit

import (
	"sync"
	"time"

	"github.com/wyw14/lngberth/internal/interlock"
)

type EvidenceSet struct {
	TankID           string    `json:"tank_id"`
	PressureSafe     bool      `json:"pressure_safe"`
	LevelSafe        bool      `json:"level_safe"`
	ValveStable      bool      `json:"valve_stable"`
	VaporAvailable   bool      `json:"vapor_available"`
	CapacityRevision uint64    `json:"capacity_revision"`
	ObservedAt       time.Time `json:"observed_at"`
}

func (e EvidenceSet) Facts() []interlock.Fact {
	return []interlock.Fact{
		{Name: "pressure-safe", Satisfied: e.PressureSafe, Detail: "tank pressure must stay below interlock limit"},
		{Name: "level-safe", Satisfied: e.LevelSafe, Detail: "tank level must retain operating margin"},
		{Name: "valve-stable", Satisfied: e.ValveStable, Detail: "inlet valve position must be stable"},
		{Name: "vapor-available", Satisfied: e.VaporAvailable, Detail: "vapor header must have current available capacity"},
	}
}

type EvidenceBook struct {
	mu    sync.RWMutex
	items map[string]EvidenceSet
}

func NewEvidenceBook() *EvidenceBook {
	return &EvidenceBook{items: make(map[string]EvidenceSet)}
}

func (b *EvidenceBook) Put(evidence EvidenceSet) {
	b.mu.Lock()
	b.items[evidence.TankID] = evidence
	b.mu.Unlock()
}

func (b *EvidenceBook) Get(tankID string) (EvidenceSet, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	evidence, ok := b.items[tankID]
	return evidence, ok
}
