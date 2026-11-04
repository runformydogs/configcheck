package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/runformydogs/configcheck/internal/audit"
	"github.com/runformydogs/configcheck/internal/finding"
	"github.com/runformydogs/configcheck/internal/parser"
)

type httpServer struct {
	srv  *http.Server
	deps Deps
}

func NewHTTP(deps Deps, addr string) Server {
	mux := http.NewServeMux()
	h := &httpHandler{deps: deps}
	mux.HandleFunc("POST /check", h.handleCheck)

	return &httpServer{
		deps: deps,
		srv: &http.Server{
			Addr:    addr,
			Handler: mux,
		},
	}
}

func (s *httpServer) Name() string { return "HTTP" }

func (s *httpServer) Start() error {
	s.deps.Logger.Info("starting server", "name", s.Name(), "addr", s.srv.Addr)
	if err := s.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func (s *httpServer) Stop(ctx context.Context) error {
	s.deps.Logger.Info("stopping server", "name", s.Name())
	return s.srv.Shutdown(ctx)
}

type httpHandler struct {
	deps Deps
}

type checkResponse struct {
	Findings []finding.Finding `json:"findings"`
	Count    int               `json:"count"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func (h *httpHandler) handleCheck(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.deps.Logger.Error("failed to read request body", "err", err)
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: "failed to read body"})
		return
	}
	defer r.Body.Close()

	findings, err := audit.Check(body, h.deps.Rules)
	if err != nil {
		if errors.Is(err, parser.ErrInvalidInput) {
			h.deps.Logger.Warn("invalid config format received", "err", err)
			writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
			return
		}
		h.deps.Logger.Error("audit check failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: "internal server error"})
		return
	}

	h.deps.Logger.Info("config checked successfully", "findings_count", len(findings))
	writeJSON(w, http.StatusOK, checkResponse{Findings: findings, Count: len(findings)})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		slog.Error("failed to encode response", "err", err)
	}
}
