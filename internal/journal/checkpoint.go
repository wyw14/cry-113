package journal

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

type DrainCheckpoint struct {
	TransferID    string          `json:"transfer_id"`
	Phase         string          `json:"phase"`
	NextStep      int             `json:"next_step"`
	AcceptedSteps map[string]bool `json:"accepted_steps"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

func (c DrainCheckpoint) Validate() error {
	if strings.TrimSpace(c.TransferID) == "" || strings.TrimSpace(c.Phase) == "" {
		return errors.New("checkpoint transfer and phase are required")
	}
	if c.NextStep < 0 {
		return errors.New("checkpoint next step cannot be negative")
	}
	return nil
}

func (c DrainCheckpoint) AcceptedList() []string {
	result := make([]string, 0, len(c.AcceptedSteps))
	for step, accepted := range c.AcceptedSteps {
		if accepted {
			result = append(result, step)
		}
	}
	sort.Strings(result)
	return result
}

type CheckpointStore struct {
	mu   sync.Mutex
	root string
}

func NewCheckpointStore(root string) (*CheckpointStore, error) {
	root = filepath.Clean(strings.TrimSpace(root))
	if root == "." || root == "" {
		return nil, errors.New("checkpoint root is required")
	}
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &CheckpointStore{root: root}, nil
}

func (s *CheckpointStore) Save(checkpoint DrainCheckpoint) error {
	if err := checkpoint.Validate(); err != nil {
		return err
	}
	checkpoint.UpdatedAt = time.Now().UTC()
	encoded, err := json.MarshalIndent(checkpoint, "", "  ")
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	temporary := filepath.Join(s.root, checkpoint.TransferID+".tmp")
	final := filepath.Join(s.root, checkpoint.TransferID+".json")
	if err := os.WriteFile(temporary, append(encoded, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(temporary, final)
}

func (s *CheckpointStore) Load(transferID string) (DrainCheckpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	encoded, err := os.ReadFile(filepath.Join(s.root, transferID+".json"))
	if err != nil {
		return DrainCheckpoint{}, err
	}
	var checkpoint DrainCheckpoint
	if err := json.Unmarshal(encoded, &checkpoint); err != nil {
		return DrainCheckpoint{}, err
	}
	if checkpoint.AcceptedSteps == nil {
		checkpoint.AcceptedSteps = make(map[string]bool)
	}
	return checkpoint, checkpoint.Validate()
}
