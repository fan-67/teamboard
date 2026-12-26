package httpapi

import (
	"context"
	"net/http"
	"time"

	"teamboard/internal/ops"
)

func (s *Server) opsUpdater() *ops.Updater {
	if s.Updater != nil {
		return s.Updater
	}
	return ops.NewUpdater(s.Cfg.UpdateRepo, Version, s.Cfg.UpdateCheckEnabled)
}

func (s *Server) opsLogBuffer() *ops.LogBuffer {
	if s.LogBuf != nil {
		return s.LogBuf
	}
	return ops.NewLogBuffer(200)
}

func (s *Server) handleAdminSystem(w http.ResponseWriter, r *http.Request) {
	sseClients := 0
	if s.SSE != nil {
		sseClients = s.SSE.ClientCount()
	}
	diag := ops.CollectDiagnostics(r.Context(), ops.DiagnosticsInput{
		Version:    Version,
		Cfg:        s.Cfg,
		Store:      s.Store,
		SSEClients: sseClients,
		StartedAt:  s.StartedAt,
	})

	updCtx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	upd := s.opsUpdater().CheckLatest(updCtx, false)

	logs := s.opsLogBuffer().Entries(100)
	if logs == nil {
		logs = []ops.LogEntry{}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"diagnostics": diag,
		"update":      upd,
		"logs":        logs,
	})
}

func (s *Server) handleAdminCheckUpdate(w http.ResponseWriter, r *http.Request) {
	updCtx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	upd := s.opsUpdater().CheckLatest(updCtx, true)
	writeJSON(w, http.StatusOK, upd)
}
