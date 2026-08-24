package interlock

import (
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/journal"
)

type Decision struct {
	ID        uuid.UUID `json:"id"`
	Subject   string    `json:"subject"`
	Allowed   bool      `json:"allowed"`
	Failures  []Fact    `json:"failures"`
	Revision  uint64    `json:"revision"`
	DecidedAt time.Time `json:"decided_at"`
}

type Arbiter struct {
	mu        sync.RWMutex
	rules     *RuleSet
	store     *journal.Store
	decisions map[string]Decision
}

func NewArbiter(rules *RuleSet, store *journal.Store) (*Arbiter, error) {
	if rules == nil {
		return nil, errors.New("interlock rules are required")
	}
	return &Arbiter{rules: rules, store: store, decisions: make(map[string]Decision)}, nil
}

func (a *Arbiter) Decide(subject string, facts []Fact) (Decision, error) {
	if subject == "" {
		return Decision{}, errors.New("interlock subject is required")
	}
	allowed, failures := a.rules.Evaluate(facts)
	a.mu.Lock()
	previous := a.decisions[subject]
	decision := Decision{ID: uuid.New(), Subject: subject, Allowed: allowed, Failures: failures, Revision: previous.Revision + 1, DecidedAt: time.Now().UTC()}
	a.decisions[subject] = decision
	a.mu.Unlock()
	if a.store != nil {
		_, _ = a.store.Record("interlock", "interlock.decided", subject, decision)
	}
	return decision, nil
}

func (a *Arbiter) Snapshot(subject string) (Decision, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	decision, ok := a.decisions[subject]
	return decision, ok
}
