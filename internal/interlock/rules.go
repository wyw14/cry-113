package interlock

import (
	"errors"
	"sort"
	"sync"
)

type Fact struct {
	Name      string `json:"name"`
	Satisfied bool   `json:"satisfied"`
	Detail    string `json:"detail"`
}

type RuleSet struct {
	mu       sync.RWMutex
	required map[string]bool
}

func NewRuleSet(names []string) (*RuleSet, error) {
	if len(names) == 0 {
		return nil, errors.New("interlock rules require fact names")
	}
	rules := &RuleSet{required: make(map[string]bool)}
	for _, name := range names {
		if name == "" {
			return nil, errors.New("interlock fact name is required")
		}
		rules.required[name] = true
	}
	return rules, nil
}

func (r *RuleSet) Evaluate(facts []Fact) (bool, []Fact) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	byName := make(map[string]Fact, len(facts))
	for _, fact := range facts {
		byName[fact.Name] = fact
	}
	failures := make([]Fact, 0)
	for name := range r.required {
		fact, ok := byName[name]
		if !ok {
			failures = append(failures, Fact{Name: name, Detail: "fact is unavailable"})
			continue
		}
		if !fact.Satisfied {
			failures = append(failures, fact)
		}
	}
	sort.Slice(failures, func(i, j int) bool { return failures[i].Name < failures[j].Name })
	return len(failures) == 0, failures
}

func (r *RuleSet) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	result := make([]string, 0, len(r.required))
	for name := range r.required {
		result = append(result, name)
	}
	sort.Strings(result)
	return result
}
