package telemetry

import (
	"errors"
	"sync"

	"github.com/wyw14/lngberth/internal/journal"
	"github.com/wyw14/lngberth/internal/model"
)

type PressureSink interface {
	ApplyPressure(model.PressureSample) error
}

type Receiver struct {
	mu      sync.Mutex
	decoder *Decoder
	sink    PressureSink
	store   *journal.Store
	errors  []string
}

func NewReceiver(decoder *Decoder, sink PressureSink, store *journal.Store) (*Receiver, error) {
	if decoder == nil || sink == nil {
		return nil, errors.New("telemetry decoder and pressure sink are required")
	}
	return &Receiver{decoder: decoder, sink: sink, store: store}, nil
}

func (r *Receiver) ReceivePressure(payload []byte) error {
	sample, decodeErr := r.decoder.Pressure(payload)
	if decodeErr != nil {
		r.mu.Lock()
		r.errors = append(r.errors, decodeErr.Error())
		r.mu.Unlock()
		if r.store != nil {
			_, _ = r.store.Record("telemetry", "pressure.decode_failed", "unknown", map[string]string{"error": decodeErr.Error()})
		}
	}
	applyErr := r.sink.ApplyPressure(sample)
	if decodeErr != nil {
		return errors.Join(decodeErr, applyErr)
	}
	return applyErr
}

func (r *Receiver) Errors() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.errors...)
}
