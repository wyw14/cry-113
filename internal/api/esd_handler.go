package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type esdRequest struct {
	Reason string `json:"reason"`
}

type targetFaultRequest struct {
	Reason string `json:"reason"`
}

func (s *Server) esdRoutes(router chi.Router) {
	router.Get("/", s.getESD)
	router.Post("/", s.triggerESD)
	router.Post("/stabilize", s.stabilizeESD)
	router.Post("/targets/{targetID}/fault", s.setTargetFault)
}

func (s *Server) getESD(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.app.ESD.Snapshot())
}

func (s *Server) triggerESD(writer http.ResponseWriter, request *http.Request) {
	var input esdRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	status, err := s.app.ESD.Trigger(input.Reason)
	if err != nil {
		writeJSON(writer, http.StatusConflict, map[string]any{"status": status, "error": err.Error()})
		return
	}
	writeJSON(writer, http.StatusAccepted, status)
}

func (s *Server) stabilizeESD(writer http.ResponseWriter, request *http.Request) {
	s.app.Nitrogen.Reset()
	writeJSON(writer, http.StatusOK, s.app.ESD.Stabilize())
}

func (s *Server) setTargetFault(writer http.ResponseWriter, request *http.Request) {
	var input targetFaultRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	targetID := chi.URLParam(request, "targetID")
	target, ok := s.app.Actuators[targetID]
	if !ok {
		writeError(writer, http.StatusNotFound, errNotFound("isolation target"))
		return
	}
	target.FailNext(input.Reason)
	writeJSON(writer, http.StatusAccepted, target.Snapshot())
}
