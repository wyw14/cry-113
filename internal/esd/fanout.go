package esd

import (
	"errors"
	"fmt"

	"github.com/wyw14/lngberth/internal/manifold"
)

type TargetResult struct {
	Target string `json:"target"`
	Error  string `json:"error,omitempty"`
}

type FanoutResult struct {
	Results []TargetResult `json:"results"`
}

func (r FanoutResult) Failures() int {
	count := 0
	for _, result := range r.Results {
		if result.Error != "" {
			count++
		}
	}
	return count
}

type Fanout struct {
	isolation *manifold.IsolationService
}

func NewFanout(isolation *manifold.IsolationService) (*Fanout, error) {
	if isolation == nil {
		return nil, errors.New("esd isolation service is required")
	}
	return &Fanout{isolation: isolation}, nil
}

func (f *Fanout) Isolate(targets []string, reason string) (FanoutResult, error) {
	if len(targets) == 0 {
		return FanoutResult{}, errors.New("esd targets are required")
	}
	result := FanoutResult{Results: make([]TargetResult, 0, len(targets))}
	failures := make([]error, 0)
	for _, target := range targets {
		err := f.isolation.Command(target, reason)
		item := TargetResult{Target: target}
		if err != nil {
			item.Error = err.Error()
			failures = append(failures, fmt.Errorf("%s: %w", target, err))
		}
		result.Results = append(result.Results, item)
	}
	return result, errors.Join(failures...)
}
