package journal

import (
	"errors"
	"sort"

	"github.com/wyw14/lngberth/internal/model"
)

type Replay struct {
	store *Store
}

func NewReplay(store *Store) *Replay {
	return &Replay{store: store}
}

func (r *Replay) Stream(stream string, from model.Cursor, apply func(model.Event) error) (model.Cursor, error) {
	if r.store == nil || apply == nil {
		return from, errors.New("replay store and apply function are required")
	}
	events := r.store.Events(stream, from.Sequence)
	sort.Slice(events, func(i, j int) bool { return events[i].Sequence < events[j].Sequence })
	cursor := from
	for _, event := range events {
		next, err := cursor.Next(event)
		if err != nil {
			return cursor, err
		}
		if err := apply(event); err != nil {
			return cursor, err
		}
		cursor = next
	}
	return cursor, nil
}

func (r *Replay) Latest(stream string) (model.Event, bool) {
	if r.store == nil {
		return model.Event{}, false
	}
	events := r.store.Events(stream, 0)
	if len(events) == 0 {
		return model.Event{}, false
	}
	return events[len(events)-1], true
}
