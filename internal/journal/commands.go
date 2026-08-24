package journal

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
)

type CommandStatus string

const (
	CommandIssued    CommandStatus = "issued"
	CommandAccepted  CommandStatus = "accepted"
	CommandConfirmed CommandStatus = "confirmed"
	CommandFailed    CommandStatus = "failed"
)

type CommandRecord struct {
	ID         uuid.UUID     `json:"id"`
	StepKey    string        `json:"step_key"`
	Target     string        `json:"target"`
	Status     CommandStatus `json:"status"`
	IssuedAt   time.Time     `json:"issued_at"`
	AcceptedAt time.Time     `json:"accepted_at,omitempty"`
	Detail     string        `json:"detail,omitempty"`
}

type CommandLog struct {
	mu     sync.RWMutex
	byID   map[uuid.UUID]CommandRecord
	byStep map[string]uuid.UUID
	store  *Store
}

func NewCommandLog(store *Store) *CommandLog {
	return &CommandLog{byID: make(map[uuid.UUID]CommandRecord), byStep: make(map[string]uuid.UUID), store: store}
}

func (l *CommandLog) Issue(record CommandRecord) error {
	if record.ID == uuid.Nil || record.StepKey == "" || record.Target == "" {
		return errors.New("command identity, step and target are required")
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if existing, ok := l.byStep[record.StepKey]; ok && existing != record.ID {
		return errors.New("step already uses another command identity")
	}
	record.Status = CommandIssued
	if record.IssuedAt.IsZero() {
		record.IssuedAt = time.Now().UTC()
	}
	l.byID[record.ID] = record
	l.byStep[record.StepKey] = record.ID
	if l.store != nil {
		_, _ = l.store.Record("commands", "command.issued", record.ID.String(), record)
	}
	return nil
}

func (l *CommandLog) Accept(id uuid.UUID, detail string) (CommandRecord, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	record, ok := l.byID[id]
	if !ok {
		return CommandRecord{}, errors.New("command is unknown")
	}
	record.Status = CommandAccepted
	record.AcceptedAt = time.Now().UTC()
	record.Detail = detail
	l.byID[id] = record
	if l.store != nil {
		_, _ = l.store.Record("commands", "command.accepted", id.String(), record)
	}
	return record, nil
}

func (l *CommandLog) AcceptedStep(step string) (CommandRecord, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	id, ok := l.byStep[step]
	if !ok {
		return CommandRecord{}, false
	}
	record, ok := l.byID[id]
	return record, ok && (record.Status == CommandAccepted || record.Status == CommandConfirmed)
}

func (l *CommandLog) Snapshot() []CommandRecord {
	l.mu.RLock()
	defer l.mu.RUnlock()
	result := make([]CommandRecord, 0, len(l.byID))
	for _, record := range l.byID {
		result = append(result, record)
	}
	return result
}
