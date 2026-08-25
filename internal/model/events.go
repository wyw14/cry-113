package model

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID          uuid.UUID       `json:"id"`
	Stream      string          `json:"stream"`
	Sequence    uint64          `json:"sequence"`
	Kind        string          `json:"kind"`
	AggregateID string          `json:"aggregate_id"`
	OccurredAt  time.Time       `json:"occurred_at"`
	Payload     json.RawMessage `json:"payload"`
}

func NewEvent(stream, kind, aggregateID string, payload any, now time.Time) (Event, error) {
	stream = strings.TrimSpace(stream)
	kind = strings.TrimSpace(kind)
	aggregateID = strings.TrimSpace(aggregateID)
	if stream == "" || kind == "" || aggregateID == "" {
		return Event{}, errors.New("event stream, kind and aggregate are required")
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return Event{}, err
	}
	return Event{ID: uuid.New(), Stream: stream, Kind: kind, AggregateID: aggregateID, OccurredAt: now.UTC(), Payload: encoded}, nil
}

func (e Event) Decode(target any) error {
	if len(e.Payload) == 0 {
		return errors.New("event payload is empty")
	}
	return json.Unmarshal(e.Payload, target)
}

type Cursor struct {
	Stream   string `json:"stream"`
	Sequence uint64 `json:"sequence"`
}

func (c Cursor) Next(event Event) (Cursor, error) {
	if event.Stream != c.Stream {
		return c, errors.New("event belongs to another stream")
	}
	if event.Sequence != c.Sequence+1 {
		return c, errors.New("event sequence is not contiguous")
	}
	c.Sequence = event.Sequence
	return c, nil
}
