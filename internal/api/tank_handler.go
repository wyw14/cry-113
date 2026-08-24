package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type inletPermitRequest struct {
	Rate float64 `json:"rate"`
}

type valveEvidenceRequest struct {
	Stable bool `json:"stable"`
}

func (s *Server) tankRoutes(router chi.Router) {
	router.Get("/", s.listTanks)
	router.Get("/{tankID}", s.getTank)
	router.Post("/{tankID}/permit", s.evaluatePermit)
	router.Post("/{tankID}/inlet/next", s.advanceInlet)
	router.Post("/{tankID}/valve-evidence", s.setValveEvidence)
}

func (s *Server) setValveEvidence(writer http.ResponseWriter, request *http.Request) {
	var input valveEvidenceRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if err := s.app.Tanks.SetValveStable(chi.URLParam(request, "tankID"), input.Stable); err != nil {
		writeError(writer, http.StatusNotFound, err)
		return
	}
	snapshot, _ := s.app.Tanks.Snapshot(chi.URLParam(request, "tankID"))
	writeJSON(writer, http.StatusOK, snapshot)
}

func (s *Server) listTanks(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.app.Tanks.All())
}

func (s *Server) getTank(writer http.ResponseWriter, request *http.Request) {
	tankID := chi.URLParam(request, "tankID")
	snapshot, ok := s.app.Tanks.Snapshot(tankID)
	if !ok {
		writeError(writer, http.StatusNotFound, errNotFound("tank"))
		return
	}
	average, samples, _ := s.app.Tanks.PressureStats(tankID)
	writeJSON(writer, http.StatusOK, map[string]any{"tank": snapshot, "pressure_average": average, "pressure_samples": samples})
}

func (s *Server) advanceInlet(writer http.ResponseWriter, request *http.Request) {
	tankID := chi.URLParam(request, "tankID")
	plan, ok := s.app.Plans[tankID]
	if !ok {
		writeError(writer, http.StatusNotFound, errNotFound("inlet plan"))
		return
	}
	step, capacity, err := plan.Next()
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	snapshot, err := s.app.Tanks.SetInlet(tankID, step.Rate, capacity.Revision)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"tank": snapshot, "step": step, "pending": plan.Pending(), "plan_tank": plan.TankID()})
}

func (s *Server) evaluatePermit(writer http.ResponseWriter, request *http.Request) {
	var input inletPermitRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	decision, err := s.app.Permits.EvaluateInlet(chi.URLParam(request, "tankID"), input.Rate)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(writer, http.StatusOK, decision)
}
