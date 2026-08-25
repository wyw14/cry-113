package model

import (
	"errors"
	"math"
	"strings"
	"time"
)

type PressureSample struct {
	TankID     string    `json:"tank_id"`
	KPa        float64   `json:"kpa"`
	Revision   uint64    `json:"revision"`
	ObservedAt time.Time `json:"observed_at"`
	Valid      bool      `json:"valid"`
}

func NewPressureSample(tankID string, kpa float64, revision uint64, observed time.Time) (PressureSample, error) {
	tankID = strings.TrimSpace(tankID)
	if tankID == "" {
		return PressureSample{}, errors.New("tank identity is required")
	}
	if math.IsNaN(kpa) || math.IsInf(kpa, 0) || kpa < 0 {
		return PressureSample{}, errors.New("pressure is outside the sensor domain")
	}
	if revision == 0 || observed.IsZero() {
		return PressureSample{}, errors.New("pressure revision and timestamp are required")
	}
	return PressureSample{TankID: tankID, KPa: kpa, Revision: revision, ObservedAt: observed.UTC(), Valid: true}, nil
}

type TankSnapshot struct {
	ID               string         `json:"id"`
	LevelPercent     float64        `json:"level_percent"`
	Pressure         PressureSample `json:"pressure"`
	InletRate        float64        `json:"inlet_rate"`
	CapacityRevision uint64         `json:"capacity_revision"`
	ValveStable      bool           `json:"valve_stable"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

func (t TankSnapshot) SafePressure(limit float64) bool {
	return t.Pressure.Valid && t.Pressure.KPa < limit
}

func (t TankSnapshot) HasRoom(maxLevel float64) bool {
	return t.LevelPercent >= 0 && t.LevelPercent < maxLevel
}
