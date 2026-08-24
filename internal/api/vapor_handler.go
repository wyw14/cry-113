package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type capacityRequest struct {
	Total float64 `json:"total"`
}
type admissionRequest struct {
	TransferID uuid.UUID `json:"transfer_id"`
	Rate       float64   `json:"rate"`
}

func (s *Server) vaporRoutes(router chi.Router) {
	router.Get("/", s.getVapor)
	router.Post("/capacity", s.setVaporCapacity)
	router.Post("/admit", s.admitTransfer)
	router.Post("/compressors/{compressorID}/degrade", s.degradeCompressor)
	router.Post("/compressors/{compressorID}/promote", s.promoteCompressor)
	router.Delete("/admit/{transferID}", s.cancelAdmission)
}

func (s *Server) getVapor(writer http.ResponseWriter, request *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]any{"capacity": s.app.Vapor.Snapshot(), "compressors": s.app.Compressors.Snapshot(), "primary": s.app.Handover.Primary(), "reservations": s.app.Reservations.Active()})
}

func (s *Server) promoteCompressor(writer http.ResponseWriter, request *http.Request) {
	snapshot, err := s.app.Handover.Promote(chi.URLParam(request, "compressorID"))
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, snapshot)
}

func (s *Server) cancelAdmission(writer http.ResponseWriter, request *http.Request) {
	id, err := uuid.Parse(chi.URLParam(request, "transferID"))
	if err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	if err := s.app.Admission.Cancel(id); err != nil {
		writeError(writer, http.StatusNotFound, err)
		return
	}
	writeJSON(writer, http.StatusOK, map[string]bool{"released": true})
}

func (s *Server) setVaporCapacity(writer http.ResponseWriter, request *http.Request) {
	var input capacityRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	snapshot, err := s.app.Vapor.SetAvailableCapacity(input.Total)
	if err != nil {
		writeError(writer, http.StatusUnprocessableEntity, err)
		return
	}
	writeJSON(writer, http.StatusOK, snapshot)
}

func (s *Server) admitTransfer(writer http.ResponseWriter, request *http.Request) {
	var input admissionRequest
	if err := decodeJSON(request, &input); err != nil {
		writeError(writer, http.StatusBadRequest, err)
		return
	}
	reservation, err := s.app.Admission.Admit(input.TransferID, input.Rate)
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusAccepted, reservation)
}

func (s *Server) degradeCompressor(writer http.ResponseWriter, request *http.Request) {
	snapshot, err := s.app.Handover.Degrade(chi.URLParam(request, "compressorID"))
	if err != nil {
		writeError(writer, http.StatusConflict, err)
		return
	}
	writeJSON(writer, http.StatusOK, snapshot)
}
