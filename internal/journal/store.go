package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wyw14/lngberth/internal/model"
)

type Store struct {
	mu      sync.Mutex
	root    string
	events  map[string][]model.Event
	cursors map[string]uint64
}

func NewStore(root string) (*Store, error) {
	root = filepath.Clean(strings.TrimSpace(root))
	if root == "." || root == "" {
		return nil, errors.New("journal root is required")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	s := &Store{root: root, events: make(map[string][]model.Event), cursors: make(map[string]uint64)}
	if err := s.load(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) path(stream string) string {
	name := strings.NewReplacer("/", "_", "\\", "_", ":", "_").Replace(stream)
	return filepath.Join(s.root, name+".jsonl")
}

func (s *Store) Append(event model.Event) (model.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	event.Sequence = s.cursors[event.Stream] + 1
	file, err := os.OpenFile(s.path(event.Stream), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return model.Event{}, err
	}
	encoded, err := json.Marshal(event)
	if err == nil {
		_, err = file.Write(append(encoded, '\n'))
	}
	closeErr := file.Close()
	if err != nil {
		return model.Event{}, err
	}
	if closeErr != nil {
		return model.Event{}, closeErr
	}
	s.events[event.Stream] = append(s.events[event.Stream], event)
	s.cursors[event.Stream] = event.Sequence
	return event, nil
}

func (s *Store) Record(stream, kind, aggregate string, payload any) (model.Event, error) {
	event, err := model.NewEvent(stream, kind, aggregate, payload, time.Now())
	if err != nil {
		return model.Event{}, err
	}
	return s.Append(event)
}

func (s *Store) Events(stream string, after uint64) []model.Event {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := s.events[stream]
	result := make([]model.Event, 0, len(items))
	for _, event := range items {
		if event.Sequence > after {
			result = append(result, event)
		}
	}
	return result
}

func (s *Store) load() error {
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".jsonl" {
			continue
		}
		file, err := os.Open(filepath.Join(s.root, entry.Name()))
		if err != nil {
			return err
		}
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			var event model.Event
			if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
				file.Close()
				return err
			}
			s.events[event.Stream] = append(s.events[event.Stream], event)
			if event.Sequence > s.cursors[event.Stream] {
				s.cursors[event.Stream] = event.Sequence
			}
		}
		if err := scanner.Err(); err != nil {
			file.Close()
			return err
		}
		if err := file.Close(); err != nil {
			return err
		}
	}
	return nil
}
