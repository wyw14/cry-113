package api

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type handoverRequest struct {
	Vessel     string    `json:"vessel"`
	TransferID uuid.UUID `json:"transfer_id"`
}

type heartbeatRequest struct {
	SessionID uuid.UUID `json:"session_id"`
	Fencing   uint64    `json:"fencing"`
}

func (s *Server) berthRoutes(router chi.Router) {
	router.Get("/", s.listBerths)
	router.Post("/{berthID}/handover", s.handoverBerth)
	router.Post("/{berthID}/heartbeat", s.heartbeatBerth)
}

func (s *Server) listBerths(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, s.app.Berths.All())
}

func (s *Server) handoverBerth(writer http.ResponseWriter, request *http.Request) {
	var input handoverRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	state, session, lease, err := s.app.VesselHandover.AcceptVessel(chi.URLParam(request, "berthID"), input.Vessel, input.TransferID)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]any{"berth": state, "session": session, "lease": lease})
}

func (s *Server) heartbeatBerth(writer http.ResponseWriter, request *http.Request) {
	var input heartbeatRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	current, ok := s.app.Sessions.Current(chi.URLParam(request, "berthID"))
	if !ok || current.ID != input.SessionID {
		writeError(writer, http.StatusConflict, errNotFound("current berth session"))
		return
	}
	lease, err := s.app.Sessions.Heartbeat(chi.URLParam(request, "berthID"), input.SessionID, input.Fencing, 30*time.Second)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, lease)
}
