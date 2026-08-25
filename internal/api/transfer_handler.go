package api

import (
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/wyw14/lngberth/internal/arm"
)

type planTransferRequest struct {
	BerthID string  `json:"berth_id"`
	TankID  string  `json:"tank_id"`
	Rate    float64 `json:"rate"`
}

type startTransferRequest struct {
	ArmID string `json:"arm_id"`
}

type drainTransferRequest struct {
	Steps []arm.DrainStep `json:"steps"`
}

type armConditionRequest struct {
	Ready  bool   `json:"ready"`
	Reason string `json:"reason"`
}

type shutdownConfirmRequest struct {
	LiquidIsolated bool `json:"liquid_isolated"`
	PumpsStopped   bool `json:"pumps_stopped"`
	DrainStable    bool `json:"drain_stable"`
}

func (s *Server) transferRoutes(router chi.Router) {
	router.Get("/", s.listTransfers)
	router.Post("/", s.planTransfer)
	router.Post("/{transferID}/start", s.startTransfer)
	router.Post("/{transferID}/drain", s.drainTransfer)
	router.Post("/{transferID}/drain/resume", s.resumeDrain)
	router.Post("/{transferID}/shutdown", s.beginShutdown)
	router.Post("/{transferID}/shutdown/confirm", s.confirmShutdown)
	router.Get("/{transferID}/disconnect", s.getDisconnectPermit)
	router.Post("/arms/{armID}/condition", s.setArmCondition)
}

func (s *Server) listTransfers(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.app.Transfers.Snapshot())
}

func (s *Server) planTransfer(writer http.ResponseWriter, request *http.Request) {
	var input planTransferRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	item, err := s.app.Transfers.Plan(input.BerthID, input.TankID, input.Rate)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(writer, http.StatusCreated, item)
}

func transferID(request *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(request, "transferID"))
	if err != nil {
		return uuid.Nil, errors.New("transfer identity is invalid")
	}
	return id, nil
}

func (s *Server) startTransfer(writer http.ResponseWriter, request *http.Request) {
	id, err := transferID(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input startTransferRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	item, startErr := s.app.Transfers.Start(id, input.ArmID)
	if startErr != nil {
		writeJSON(writer, http.StatusConflict, map[string]any{"transfer": item, "error": startErr.Error()})
		return
	}
	receipt, _ := s.app.ArmReceipts.Connection(id)
	writeJSON(writer, http.StatusOK, map[string]any{"transfer": item, "arm_receipt": receipt})
}

func (s *Server) resumeDrain(writer http.ResponseWriter, request *http.Request) {
	id, err := transferID(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input drainTransferRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	result, resumeErr := s.app.Recovery.Resume(id, input.Steps)
	if resumeErr != nil {
		writeError(writer, http.StatusConflict, resumeErr)
		return
	}
	s.app.ArmReceipts.RecordDrain(result)
	writeJSON(writer, http.StatusOK, result)
}

func (s *Server) drainTransfer(writer http.ResponseWriter, request *http.Request) {
	id, err := transferID(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input drainTransferRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	result, drainErr := s.app.Drain.Run(id, input.Steps, 0)
	if drainErr != nil {
		writeError(writer, http.StatusConflict, drainErr)
		return
	}
	s.app.ArmReceipts.RecordDrain(result)
	_ = s.app.Recovery.SaveProgress(id, input.Steps, len(input.Steps))
	writeJSON(writer, http.StatusOK, result)
}

func (s *Server) beginShutdown(writer http.ResponseWriter, request *http.Request) {
	id, err := transferID(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	status, err := s.app.Shutdown.Begin(id)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	_, _ = s.app.Journal.Record("transfers", "transfer.shutdown_started", id.String(), map[string]any{"status": status, "at": time.Now().UTC()})
	s.app.Alignment.Clear(id.String())
	s.app.Reservations.ReleaseTransfer(id)
	writeJSON(writer, http.StatusAccepted, status)
}

func (s *Server) confirmShutdown(writer http.ResponseWriter, request *http.Request) {
	id, err := transferID(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	var input shutdownConfirmRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	status, err := s.app.Shutdown.Confirm(id, input.LiquidIsolated, input.PumpsStopped, input.DrainStable)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"shutdown": status, "disconnect": s.app.Disconnect.Evaluate(id)})
}

func (s *Server) getDisconnectPermit(writer http.ResponseWriter, request *http.Request) {
	id, err := transferID(request)
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	permit, ok := s.app.Disconnect.Permit(id)
	if !ok {
		permit = s.app.Disconnect.Evaluate(id)
	}
	writeJSON(writer, http.StatusOK, permit)
}

func (s *Server) setArmCondition(writer http.ResponseWriter, request *http.Request) {
	var input armConditionRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if !input.Ready {
		s.app.Arms.RejectNext(chi.URLParam(request, "armID"), input.Reason)
	}
	writeJSON(writer, http.StatusAccepted, map[string]any{"arm_id": chi.URLParam(request, "armID"), "ready": input.Ready})
}
