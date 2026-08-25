package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func (s *Server) telemetryRoutes(router chi.Router) {
	router.Post("/pressure", s.receivePressure)
	router.Get("/errors", s.telemetryErrors)
}

func (s *Server) receivePressure(writer http.ResponseWriter, request *http.Request) {
	var raw json.RawMessage
	if err := decodeJSON(request, &raw); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if err := s.app.Telemetry.ReceivePressure(raw); err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, map[string]bool{"accepted": true})
}

func (s *Server) telemetryErrors(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.app.Telemetry.Errors())
}
