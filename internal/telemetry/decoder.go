package telemetry

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/wyw14/lngberth/internal/model"
)

type pressureEnvelope struct {
	TankID     string  `json:"tank_id"`
	KPa        float64 `json:"kpa"`
	Revision   uint64  `json:"revision"`
	ObservedAt string  `json:"observed_at"`
}

type Decoder struct{}

func NewDecoder() *Decoder {
	return &Decoder{}
}

func (d *Decoder) Pressure(payload []byte) (model.PressureSample, error) {
	var envelope pressureEnvelope
	if err := json.Unmarshal(payload, &envelope); err != nil {
		return model.PressureSample{Valid: false}, errors.Join(errors.New("decode tank pressure failed"), err)
	}
	observed, err := time.Parse(time.RFC3339Nano, envelope.ObservedAt)
	if err != nil {
		return model.PressureSample{TankID: envelope.TankID, Valid: false}, errors.Join(errors.New("decode tank pressure failed"), err)
	}
	sample, err := model.NewPressureSample(envelope.TankID, envelope.KPa, envelope.Revision, observed)
	if err != nil {
		return model.PressureSample{TankID: envelope.TankID, Valid: false}, errors.Join(errors.New("decode tank pressure failed"), err)
	}
	return sample, nil
}

func EncodePressure(sample model.PressureSample) ([]byte, error) {
	if !sample.Valid {
		return nil, errors.New("cannot encode invalid pressure sample")
	}
	return json.Marshal(pressureEnvelope{TankID: sample.TankID, KPa: sample.KPa, Revision: sample.Revision, ObservedAt: sample.ObservedAt.UTC().Format(time.RFC3339Nano)})
}
