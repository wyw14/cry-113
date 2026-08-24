package api

import (
	"errors"
	"path/filepath"
	"time"

	"github.com/wyw14/lngberth/internal/arm"
	"github.com/wyw14/lngberth/internal/berth"
	"github.com/wyw14/lngberth/internal/compressor"
	"github.com/wyw14/lngberth/internal/esd"
	"github.com/wyw14/lngberth/internal/interlock"
	"github.com/wyw14/lngberth/internal/journal"
	"github.com/wyw14/lngberth/internal/manifold"
	"github.com/wyw14/lngberth/internal/model"
	"github.com/wyw14/lngberth/internal/monitor"
	"github.com/wyw14/lngberth/internal/permit"
	"github.com/wyw14/lngberth/internal/tank"
	"github.com/wyw14/lngberth/internal/telemetry"
	"github.com/wyw14/lngberth/internal/transfer"
	"github.com/wyw14/lngberth/internal/vapor"
)

type Application struct {
	Journal        *journal.Store
	Replay         *journal.Replay
	Commands       *journal.CommandLog
	Checkpoints    *journal.CheckpointStore
	VaporCapacity  *vapor.Capacity
	Reservations   *vapor.Reservations
	VaporState     *vapor.State
	Vapor          *vapor.Controller
	Alignment      *manifold.AlignmentService
	Manifold       *manifold.Controller
	Nitrogen       *manifold.NitrogenService
	Isolation      *manifold.IsolationService
	Actuators      map[string]*manifold.Actuator
	Arms           *arm.Controller
	ArmReceipts    *arm.ReceiptBook
	Drain          *arm.DrainCoordinator
	Recovery       *arm.Recovery
	Compressors    *compressor.Fleet
	Handover       *compressor.Handover
	Tanks          *tank.State
	TankListener   *tank.CapacityListener
	Plans          map[string]*tank.InletPlan
	Transfers      *transfer.Coordinator
	Admission      *transfer.Admission
	Shutdown       *transfer.ShutdownTracker
	Leases         *transfer.LeaseBook
	Berths         *berth.StateService
	Sessions       *berth.Sessions
	VesselHandover *berth.HandoverService
	Disconnect     *berth.DisconnectService
	Telemetry      *telemetry.Receiver
	Permits        *permit.Evaluator
	Evidence       *permit.EvidenceBook
	Interlock      *interlock.Arbiter
	InterlockRules *interlock.RuleSet
	ESD            *esd.Coordinator
	Monitor        *monitor.Service
	Server         *Server
}

func NewApplication(dataRoot, webRoot string) (*Application, error) {
	store, err := journal.NewStore(filepath.Join(dataRoot, "journal"))
	if err != nil {
		return nil, err
	}
	checkpoints, err := journal.NewCheckpointStore(filepath.Join(dataRoot, "checkpoints"))
	if err != nil {
		return nil, err
	}
	commands := journal.NewCommandLog(store)
	capacity, err := vapor.NewCapacity(5000)
	if err != nil {
		return nil, err
	}
	reservations := vapor.NewReservations(capacity)
	vaporState, err := vapor.NewState(5000)
	if err != nil {
		return nil, err
	}
	vaporController, err := vapor.NewController(capacity, reservations, vaporState, store)
	if err != nil {
		return nil, err
	}
	alignment := manifold.NewAlignmentService()
	manifoldController, err := manifold.NewController([]string{"V-201", "V-202", "V-203"}, store)
	if err != nil {
		return nil, err
	}
	nitrogen, err := manifold.NewNitrogenService(450, commands)
	if err != nil {
		return nil, err
	}
	arms, err := arm.NewController([]string{"A-101", "A-102", "A-201"}, alignment, store)
	if err != nil {
		return nil, err
	}
	receipts := arm.NewReceiptBook()
	drain, err := arm.NewDrainCoordinator(nitrogen, commands)
	if err != nil {
		return nil, err
	}
	recovery, err := arm.NewRecovery(checkpoints, drain)
	if err != nil {
		return nil, err
	}
	fleet, err := compressor.NewFleet([]compressor.Unit{{ID: "C1", State: compressor.UnitRunning, Capacity: 2500}, {ID: "C2", State: compressor.UnitRunning, Capacity: 2500}})
	if err != nil {
		return nil, err
	}
	handover, err := compressor.NewHandover(fleet, vaporController, "C1")
	if err != nil {
		return nil, err
	}
	tanks, err := tank.NewState([]string{"T-02", "T-04", "T-06"}, store)
	if err != nil {
		return nil, err
	}
	tankListener := tank.NewCapacityListener(vaporState)
	tankListener.RegisterPlan("T-02")
	tankListener.RegisterPlan("T-04")
	vaporState.Subscribe(tankListener)
	starter, err := transfer.NewStarter(reservations, arms, receipts)
	if err != nil {
		return nil, err
	}
	transfers, err := transfer.NewCoordinator(starter, store)
	if err != nil {
		return nil, err
	}
	admission, err := transfer.NewAdmission(reservations)
	if err != nil {
		return nil, err
	}
	shutdown := transfer.NewShutdownTracker()
	leases := transfer.NewLeaseBook()
	berths, err := berth.NewStateService([]string{"B-01", "B-02", "B-03"})
	if err != nil {
		return nil, err
	}
	sessions, err := berth.NewSessions(leases)
	if err != nil {
		return nil, err
	}
	vesselHandover, err := berth.NewHandoverService(berths, sessions)
	if err != nil {
		return nil, err
	}
	disconnect, err := berth.NewDisconnectService(shutdown)
	if err != nil {
		return nil, err
	}
	rules, err := interlock.NewRuleSet([]string{"pressure-safe", "level-safe", "valve-stable", "vapor-available"})
	if err != nil {
		return nil, err
	}
	arbiter, err := interlock.NewArbiter(rules, store)
	if err != nil {
		return nil, err
	}
	evidence := permit.NewEvidenceBook()
	permitEvaluator, err := permit.NewEvaluator(tanks, vaporController, arbiter, evidence)
	if err != nil {
		return nil, err
	}
	decoder := telemetry.NewDecoder()
	receiver, err := telemetry.NewReceiver(decoder, tanks, store)
	if err != nil {
		return nil, err
	}
	for index, tankID := range []string{"T-02", "T-04", "T-06"} {
		sample, sampleErr := model.NewPressureSample(tankID, 118+float64(index*4), uint64(index+1), time.Now())
		if sampleErr != nil {
			return nil, sampleErr
		}
		payload, encodeErr := telemetry.EncodePressure(sample)
		if encodeErr != nil {
			return nil, encodeErr
		}
		if receiveErr := receiver.ReceivePressure(payload); receiveErr != nil {
			return nil, receiveErr
		}
	}
	plans := make(map[string]*tank.InletPlan)
	for _, tankID := range []string{"T-02", "T-04", "T-06"} {
		plan, planErr := tank.NewInletPlan(tankID, vaporController, []float64{1200, 2400, 3800})
		if planErr != nil {
			return nil, planErr
		}
		plans[tankID] = plan
	}
	isolation := manifold.NewIsolationService()
	actuators := make(map[string]*manifold.Actuator)
	for _, target := range []string{"V-201", "V-202", "V-203", "P-201"} {
		actuator, actuatorErr := manifold.NewActuator(target, "esd-target")
		if actuatorErr != nil {
			return nil, actuatorErr
		}
		if registerErr := isolation.Register(target, actuator); registerErr != nil {
			return nil, registerErr
		}
		actuators[target] = actuator
	}
	for _, valveID := range []string{"V-201", "V-202", "V-203"} {
		if _, positionErr := manifoldController.SetPosition(valveID, manifold.ValveOpen, true); positionErr != nil {
			return nil, positionErr
		}
	}
	fanout, err := esd.NewFanout(isolation)
	if err != nil {
		return nil, err
	}
	esdCoordinator, err := esd.NewCoordinator(fanout, esd.NewStatusBook(), store, []string{"V-201", "V-202", "V-203", "P-201"})
	if err != nil {
		return nil, err
	}
	monitorService, err := monitor.NewService(berths, transfers, tanks, vaporController, esdCoordinator)
	if err != nil {
		return nil, err
	}
	app := &Application{Journal: store, Replay: journal.NewReplay(store), Commands: commands, Checkpoints: checkpoints, VaporCapacity: capacity, Reservations: reservations, VaporState: vaporState, Vapor: vaporController, Alignment: alignment, Manifold: manifoldController, Nitrogen: nitrogen, Isolation: isolation, Actuators: actuators, Arms: arms, ArmReceipts: receipts, Drain: drain, Recovery: recovery, Compressors: fleet, Handover: handover, Tanks: tanks, TankListener: tankListener, Plans: plans, Transfers: transfers, Admission: admission, Shutdown: shutdown, Leases: leases, Berths: berths, Sessions: sessions, VesselHandover: vesselHandover, Disconnect: disconnect, Telemetry: receiver, Permits: permitEvaluator, Evidence: evidence, Interlock: arbiter, InterlockRules: rules, ESD: esdCoordinator, Monitor: monitorService}
	server, err := NewServer(app, webRoot)
	if err != nil {
		return nil, err
	}
	app.Server = server
	return app, nil
}

func (a *Application) Validate() error {
	if a.Server == nil || a.Monitor == nil || a.Transfers == nil || a.Tanks == nil || a.ESD == nil {
		return errors.New("application is not fully wired")
	}
	return nil
}
