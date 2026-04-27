package httpapi

import (
	"encoding/json"
	"net/http"

	"github.com/aegisops/aegis/internal/app/config"
	"github.com/aegisops/aegis/internal/ingest/alertmanager"
	"github.com/aegisops/aegis/internal/workflow"
)

type Server struct {
	cfg          config.Config
	orchestrator *workflow.Orchestrator
	mux          *http.ServeMux
}

func NewServer(cfg config.Config, orchestrator *workflow.Orchestrator) *Server {
	s := &Server{
		cfg:          cfg,
		orchestrator: orchestrator,
		mux:          http.NewServeMux(),
	}

	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) routes() {
	s.mux.HandleFunc("/healthz", s.handleHealthz)
	s.mux.HandleFunc("/api/v1/alerts/alertmanager", s.handleAlertmanager)
}

func (s *Server) handleHealthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"app":    s.cfg.App.Name,
		"env":    s.cfg.App.Environment,
	})
}

func (s *Server) handleAlertmanager(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload alertmanager.Webhook
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}

	result, err := s.orchestrator.HandleAlert(r.Context(), payload.ToIncident())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusAccepted, result)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
