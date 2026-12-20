package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"teamboard/internal/auth"
	"teamboard/internal/config"
	"teamboard/internal/store"
	"teamboard/internal/web"
)

const Version = "0.1.0"

// Server holds shared dependencies for HTTP handlers.
type Server struct {
	Cfg     config.Config
	Store   store.Store
	Auth    *auth.Manager
	Limiter *auth.RateLimiter
}

// NewRouter builds the chi router with security headers, API routes, and embedded SPA fallback.
func NewRouter(s *Server) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))
	r.Use(securityHeaders(s.Cfg.IsProduction()))

	// Health & readiness probes
	r.Get("/api/health", s.handleHealth)
	r.Get("/api/healthz", s.handleHealth)
	r.Get("/api/readyz", s.handleReady)

	// Public auth routes
	r.Post("/api/auth/login", s.handleLogin)
	r.Post("/api/auth/logout", s.handleLogout)

	// Authenticated routes (must_change_password allowed only here)
	r.Group(func(pr chi.Router) {
		pr.Use(s.Auth.RequireAuth)
		pr.Get("/api/users/me", s.handleMe)
		pr.Post("/api/users/change-password", s.handleChangePassword)

		// Active business routes (must have completed initial password change)
		pr.Group(func(ar chi.Router) {
			ar.Use(auth.RequireActive)

			// Users
			ar.Get("/api/users", s.handleListUsers)
			ar.With(auth.RequirePermission("team:manage")).Post("/api/users", s.handleCreateUser)

			// Tasks
			ar.Get("/api/tasks", s.handleListTasks)
			ar.Post("/api/tasks", s.handleCreateTask)
			ar.Put("/api/tasks/{id}", s.handleUpdateTask)
			ar.Delete("/api/tasks/{id}", s.handleDeleteTask)

			// Flows
			ar.Get("/api/flows/templates", s.handleListFlowTemplates)
			ar.Get("/api/flows/instances", s.handleListFlowInstances)
			ar.Post("/api/flows/instances", s.handleCreateFlowInstance)
			ar.Get("/api/flows/instances/{id}", s.handleGetFlowInstance)
			ar.Post("/api/flows/instances/{id}/approve", s.handleFlowAction("approve"))
			ar.Post("/api/flows/instances/{id}/reject", s.handleFlowAction("reject"))
			ar.Post("/api/flows/instances/{id}/cancel", s.handleFlowAction("cancel"))
			ar.Post("/api/flows/instances/{id}/progress", s.handleFlowProgress)

			// Stats & Audit
			ar.Get("/api/stats/dashboard", s.handleDashboardStats)
			ar.With(auth.RequirePermission("team:manage")).Get("/api/audit", s.handleListAuditLogs)
		})
	})

	// Serve embedded Vue 3 SPA
	distFS, err := web.Dist()
	if err == nil {
		fileServer := http.FileServer(http.FS(distFS))
		r.NotFound(func(w http.ResponseWriter, req *http.Request) {
			if strings.HasPrefix(req.URL.Path, "/api/") {
				writeError(w, http.StatusNotFound, "接口不存在")
				return
			}
			clean := strings.TrimPrefix(req.URL.Path, "/")
			if clean != "" {
				if info, statErr := fs.Stat(distFS, clean); statErr == nil && !info.IsDir() {
					fileServer.ServeHTTP(w, req)
					return
				}
			}
			indexBytes, readErr := fs.ReadFile(distFS, "index.html")
			if readErr != nil {
				writeJSON(w, http.StatusOK, map[string]string{
					"system":  "TeamBoard",
					"version": Version,
					"message": "Frontend not built yet. Run: npm --prefix frontend run build",
				})
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(indexBytes)
		})
	}
	return r
}

func securityHeaders(isProd bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			if isProd {
				h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "success",
		"system":  "TeamBoard",
		"version": Version,
		"driver":  s.Store.Driver(),
		"message": "服务运行正常",
	})
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	if err := s.Store.Ping(r.Context()); err != nil {
		writeError(w, http.StatusServiceUnavailable, "数据库未就绪")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready", "driver": s.Store.Driver()})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"detail": msg})
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
	return nil
}

func clientIP(r *http.Request) string {
	host := r.RemoteAddr
	if i := strings.LastIndex(host, ":"); i > 0 {
		return host[:i]
	}
	return host
}

func (s *Server) audit(r *http.Request, action, targetType, targetID, detail string) {
	u := auth.CurrentUser(r.Context())
	var actorID *int64
	actorName := ""
	if u != nil {
		id := u.ID
		actorID = &id
		actorName = u.Name
	}
	_ = s.Store.AddAuditLog(r.Context(), store.AuditLog{
		ActorID:    actorID,
		ActorName:  actorName,
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Detail:     detail,
		IP:         clientIP(r),
	})
}

func makeInitials(name string) string {
	runes := []rune(strings.TrimSpace(name))
	if len(runes) == 0 {
		return "成员"
	}
	if len(runes) <= 2 {
		return string(runes)
	}
	return string(runes[len(runes)-2:])
}
