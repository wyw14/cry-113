package tank

import (
	"errors"
	"sync"

	"github.com/wyw14/lngberth/internal/model"
)

type PressureWindow struct {
	mu       sync.RWMutex
	limit    int
	samples  []model.PressureSample
	revision uint64
}

func NewPressureWindow(limit int) *PressureWindow {
	if limit < 1 {
		limit = 1
	}
	return &PressureWindow{limit: limit}
}

func (w *PressureWindow) Apply(sample model.PressureSample) error {
	if !sample.Valid {
		return errors.New("pressure sample is invalid")
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if sample.Revision <= w.revision {
		return errors.New("pressure revision is not newer")
	}
	w.samples = append(w.samples, sample)
	if len(w.samples) > w.limit {
		w.samples = append([]model.PressureSample(nil), w.samples[len(w.samples)-w.limit:]...)
	}
	w.revision = sample.Revision
	return nil
}

func (w *PressureWindow) Latest() (model.PressureSample, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	if len(w.samples) == 0 {
		return model.PressureSample{}, false
	}
	return w.samples[len(w.samples)-1], true
}

func (w *PressureWindow) Average() (float64, bool) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	if len(w.samples) == 0 {
		return 0, false
	}
	total := 0.0
	for _, sample := range w.samples {
		total += sample.KPa
	}
	return total / float64(len(w.samples)), true
}

func (w *PressureWindow) Samples() []model.PressureSample {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return append([]model.PressureSample(nil), w.samples...)
}
