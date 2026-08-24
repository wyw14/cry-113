package api

import (
	"errors"
	"net/http"
	"path/filepath"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	app     *Application
	webRoot string
	router  chi.Router
}

func NewServer(app *Application, webRoot string) (*Server, error) {
	if app == nil || webRoot == "" {
		return nil, errors.New("api application and web root are required")
	}
	server := &Server{app: app, webRoot: filepath.Clean(webRoot)}
	server.router = server.routes()
	return server, nil
}

func (s *Server) routes() chi.Router {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.RealIP)
	router.Use(middleware.Recoverer)
	router.Use(middleware.Timeout(10 * time.Second))
	router.Get("/healthz", s.health)
	router.Get("/api/monitor", s.monitorSnapshot)
	router.Route("/api/transfers", s.transferRoutes)
	router.Route("/api/tanks", s.tankRoutes)
	router.Route("/api/esd", s.esdRoutes)
	router.Route("/api/berths", s.berthRoutes)
	router.Route("/api/telemetry", s.telemetryRoutes)
	router.Route("/api/vapor", s.vaporRoutes)
	router.Get("/", s.page("berth.html"))
	router.Get("/berth", s.page("berth.html"))
	router.Get("/transfer", s.page("transfer.html"))
	router.Get("/tanks", s.page("tanks.html"))
	router.Get("/safety", s.page("safety.html"))
	return router
}

func (s *Server) Handler() http.Handler {
	return s.router
}

func (s *Server) page(name string) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		http.ServeFile(writer, request, filepath.Join(s.webRoot, name))
	}
}

func (s *Server) health(writer http.ResponseWriter, request *http.Request) {
	if err := s.app.Validate(); err != nil {
		writeError(writer, http.StatusServiceUnavailable, err)
		return
	}
	latest, hasEvent := s.app.Replay.Latest("esd")
	writeJSON(writer, http.StatusOK, map[string]any{"status": "ok", "time": time.Now().UTC(), "journal_event_available": hasEvent, "journal_sequence": latest.Sequence, "interlock_facts": s.app.InterlockRules.Names()})
}

func (s *Server) monitorSnapshot(writer http.ResponseWriter, request *http.Request) {
	snapshot := s.app.Monitor.Snapshot()
	writeJSON(writer, http.StatusOK, map[string]any{"snapshot": snapshot, "active_transfers": snapshot.ActiveTransfers(), "unsafe_tanks": snapshot.UnsafeTanks(180)})
}
