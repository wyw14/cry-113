package model

import (
	"errors"
	"strings"
	"time"
)

type EquipmentState string

const (
	EquipmentUnknown   EquipmentState = "unknown"
	EquipmentAvailable EquipmentState = "available"
	EquipmentStarting  EquipmentState = "starting"
	EquipmentRunning   EquipmentState = "running"
	EquipmentStopping  EquipmentState = "stopping"
	EquipmentIsolated  EquipmentState = "isolated"
	EquipmentFaulted   EquipmentState = "faulted"
)

type Equipment struct {
	ID        string         `json:"id"`
	Kind      string         `json:"kind"`
	State     EquipmentState `json:"state"`
	Epoch     uint64         `json:"epoch"`
	UpdatedAt time.Time      `json:"updated_at"`
	Detail    string         `json:"detail,omitempty"`
}

func NewEquipment(id, kind string, now time.Time) (Equipment, error) {
	id = strings.TrimSpace(id)
	kind = strings.TrimSpace(kind)
	if id == "" || kind == "" {
		return Equipment{}, errors.New("equipment identity and kind are required")
	}
	return Equipment{ID: id, Kind: kind, State: EquipmentAvailable, Epoch: 1, UpdatedAt: now.UTC()}, nil
}

func (e Equipment) Apply(state EquipmentState, detail string, now time.Time) Equipment {
	e.State = state
	e.Detail = strings.TrimSpace(detail)
	e.Epoch++
	e.UpdatedAt = now.UTC()
	return e
}

func (e Equipment) Ready() bool {
	return e.State == EquipmentAvailable || e.State == EquipmentRunning
}

type IsolationEvidence struct {
	Target      string    `json:"target"`
	Commanded   bool      `json:"commanded"`
	Stable      bool      `json:"stable"`
	ObservedAt  time.Time `json:"observed_at"`
	Description string    `json:"description"`
}

func (e IsolationEvidence) Complete() bool {
	return strings.TrimSpace(e.Target) != "" && e.Commanded && e.Stable && !e.ObservedAt.IsZero()
}
