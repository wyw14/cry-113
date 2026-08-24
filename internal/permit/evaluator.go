package permit

import (
	"errors"
	"time"

	"github.com/wyw14/lngberth/internal/interlock"
	"github.com/wyw14/lngberth/internal/model"
	"github.com/wyw14/lngberth/internal/vapor"
)

type TankSource interface {
	Snapshot(string) (model.TankSnapshot, bool)
}

type VaporSource interface {
	Snapshot() vapor.CapacitySnapshot
}

type Evaluator struct {
	tanks    TankSource
	vapor    VaporSource
	arbiter  *interlock.Arbiter
	evidence *EvidenceBook
}

func NewEvaluator(tanks TankSource, vaporSource VaporSource, arbiter *interlock.Arbiter, evidence *EvidenceBook) (*Evaluator, error) {
	if tanks == nil || vaporSource == nil || arbiter == nil || evidence == nil {
		return nil, errors.New("permit evaluator dependencies are required")
	}
	return &Evaluator{tanks: tanks, vapor: vaporSource, arbiter: arbiter, evidence: evidence}, nil
}

func (e *Evaluator) EvaluateInlet(tankID string, requestedRate float64) (interlock.Decision, error) {
	tankSnapshot, ok := e.tanks.Snapshot(tankID)
	if !ok {
		return interlock.Decision{}, errors.New("tank is unknown")
	}
	capacity := e.vapor.Snapshot()
	evidence := EvidenceSet{
		TankID:           tankID,
		PressureSafe:     tankSnapshot.SafePressure(180),
		LevelSafe:        tankSnapshot.HasRoom(92),
		ValveStable:      tankSnapshot.ValveStable,
		VaporAvailable:   capacity.Available >= requestedRate,
		CapacityRevision: capacity.Revision,
		ObservedAt:       time.Now().UTC(),
	}
	e.evidence.Put(evidence)
	return e.arbiter.Decide("inlet:"+tankID, evidence.Facts())
}
