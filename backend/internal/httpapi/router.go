package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"teamboard/internal/auth"
	"teamboard/internal/automation"
	"teamboard/internal/backup"
	"teamboard/internal/config"
	"teamboard/internal/events"
	"teamboard/internal/notify"
	"teamboard/internal/ops"
	"teamboard/internal/service"
	"teamboard/internal/store"
	"teamboard/internal/web"
)

// Version is overridden at build time via -ldflags "-X teamboard/internal/httpapi.Version=..."
var Version = "0.3.2"

// Server holds shared dependencies for HTTP handlers.
type Server struct {
	Cfg        config.Config
	Store      store.Store
	Auth       *auth.Manager
	Limiter    *auth.RateLimiter
	Bus        *events.Bus
	SSE        *events.SSEBroker
	Notify     *notify.Dispatcher
	Webhook    *notify.WebhookNotifier
	Channels   *notify.ChannelNotifier
	Automation *automation.Engine
	Backup     *backup.Manager
	Tasks      *service.TaskService
	Analytics  *service.AnalyticsService
	Updater    *ops.Updater
	LogBuf     *ops.LogBuffer
	StartedAt  time.Time
	setupMu    sync.Mutex
}

func (s *Server) taskService() *service.TaskService {
	if s.Tasks != nil {
		return s.Tasks
	}
	return service.NewTaskService(s.Store)
}

func (s *Server) analyticsService() *service.AnalyticsService {
	if s.Analytics != nil {
		return s.Analytics
	}
	return service.NewAnalyticsService(s.Store)
}

func writeDomainError(w http.ResponseWriter, err error) {
	code, msg := service.HTTPStatus(err)
	writeError(w, code, msg)
}

// NewRouter builds the chi router with security headers, API routes, and embedded SPA fallback.
func NewRouter(s *Server) http.Handler {
	if s.Tasks == nil {
		s.Tasks = service.NewTaskService(s.Store)
	}
	if s.Analytics == nil {
		s.Analytics = service.NewAnalyticsService(s.Store)
	}
	if s.StartedAt.IsZero() {
		s.StartedAt = time.Now()
	}
	if s.LogBuf == nil {
		s.LogBuf = ops.NewLogBuffer(200)
	}
	if s.Updater == nil {
		s.Updater = ops.NewUpdater(s.Cfg.UpdateRepo, Version, s.Cfg.UpdateCheckEnabled)
	}
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(securityHeaders(s.Cfg.IsProduction()))

	// Long-lived SSE stream (mounted WITHOUT 30s request timeout).
	r.Group(func(sr chi.Router) {
		sr.Use(s.Auth.RequireAuth)
		sr.Use(auth.RequireActive)
		sr.Get("/api/events", s.handleSSE)
	})

	// Standard API routes with 30s request timeout and gzip compression (SSE excluded above).
	r.Group(func(tr chi.Router) {
		tr.Use(middleware.Timeout(30 * time.Second))
		tr.Use(middleware.Compress(5))

		// Health & readiness probes
		tr.Get("/api/health", s.handleHealth)
		tr.Get("/api/healthz", s.handleHealth)
		tr.Get("/api/readyz", s.handleReady)

		// Public auth & setup routes
		tr.Get("/api/setup/status", s.handleSetupStatus)
		tr.Post("/api/setup/init", s.handleSetupInit)
		tr.Post("/api/auth/login", s.handleLogin)
		tr.Post("/api/auth/logout", s.handleLogout)
		tr.Get("/api/calendar/feed.ics", s.handleCalendarICSFeed)

		// Authenticated routes (must_change_password allowed only here)
		tr.Group(func(pr chi.Router) {
			pr.Use(s.Auth.RequireAuth)
			pr.Get("/api/users/me", s.handleMe)
			pr.Post("/api/users/change-password", s.handleChangePassword)

			// Active business routes (must have completed initial password change)
			pr.Group(func(ar chi.Router) {
				ar.Use(auth.RequireActive)

				// Users
				ar.Put("/api/users/me", s.handleUpdateMe)
				ar.Get("/api/users", s.handleListUsers)
				ar.With(auth.RequireAdmin).Post("/api/users", s.handleCreateUser)
				ar.With(auth.RequireAdmin).Put("/api/users/{id}", s.handleAdminUpdateUser)
				ar.With(auth.RequireAdmin).Post("/api/users/{id}/reset-password", s.handleResetUserPassword)

				// Projects
				ar.Get("/api/projects", s.handleListProjects)
				ar.With(auth.RequireAdmin).Post("/api/projects", s.handleCreateProject)
				ar.With(auth.RequireAdmin).Put("/api/projects/{id}", s.handleUpdateProject)
				ar.With(auth.RequireAdmin).Delete("/api/projects/{id}", s.handleDeleteProject)

				// Tasks, Comments & Subtasks
				ar.Get("/api/tasks", s.handleListTasks)
				ar.Post("/api/tasks", s.handleCreateTask)
				ar.Get("/api/tasks/{id}", s.handleGetTask)
				ar.Put("/api/tasks/{id}", s.handleUpdateTask)
				ar.Delete("/api/tasks/{id}", s.handleDeleteTask)
				ar.Post("/api/tasks/{id}/submit-review", s.handleSubmitTaskReview)
				ar.Post("/api/tasks/{id}/review", s.handleReviewTask)
				ar.Post("/api/tasks/{id}/comments", s.handleCreateTaskComment)
				ar.Delete("/api/tasks/{id}/comments/{commentId}", s.handleDeleteTaskComment)
				ar.Post("/api/tasks/{id}/subtasks", s.handleCreateTaskSubtask)
				ar.Put("/api/tasks/{id}/subtasks/{subtaskId}", s.handleUpdateTaskSubtask)
				ar.Delete("/api/tasks/{id}/subtasks/{subtaskId}", s.handleDeleteTaskSubtask)

				// Milestones
				ar.Get("/api/milestones", s.handleListMilestones)
				ar.Post("/api/milestones", s.handleCreateMilestone)
				ar.Put("/api/milestones/{id}", s.handleUpdateMilestone)
				ar.Delete("/api/milestones/{id}", s.handleDeleteMilestone)

				// Flows
				ar.Get("/api/flows/templates", s.handleListFlowTemplates)
				ar.With(auth.RequireAdmin).Post("/api/flows/templates", s.handleCreateFlowTemplate)
				ar.With(auth.RequireAdmin).Put("/api/flows/templates/{id}", s.handleUpdateFlowTemplate)
				ar.With(auth.RequireAdmin).Delete("/api/flows/templates/{id}", s.handleDeleteFlowTemplate)
				ar.Get("/api/flows/instances", s.handleListFlowInstances)
				ar.Post("/api/flows/instances", s.handleCreateFlowInstance)
				ar.Get("/api/flows/instances/{id}", s.handleGetFlowInstance)
				ar.Post("/api/flows/instances/{id}/approve", s.handleFlowAction("approve"))
				ar.Post("/api/flows/instances/{id}/reject", s.handleFlowAction("reject"))
				ar.Post("/api/flows/instances/{id}/cancel", s.handleFlowAction("cancel"))
				ar.Post("/api/flows/instances/{id}/progress", s.handleFlowProgress)

				// Export
				ar.Get("/api/export/markdown", s.handleExportMarkdown)
				ar.Get("/api/export/csv", s.handleExportCSV)

				// Calendar & Meeting Polls
				ar.Get("/api/calendar/overview", s.handleCalendarOverview)
				ar.Post("/api/calendar/events", s.handleCreateCalendarEvent)
				ar.Put("/api/calendar/events/{id}", s.handleUpdateCalendarEvent)
				ar.Delete("/api/calendar/events/{id}", s.handleDeleteCalendarEvent)
				ar.Get("/api/calendar/polls", s.handleListMeetingPolls)
				ar.Post("/api/calendar/polls", s.handleCreateMeetingPoll)
				ar.Post("/api/calendar/polls/{id}/vote", s.handleVoteMeetingPoll)
				ar.Post("/api/calendar/polls/{id}/finalize", s.handleFinalizeMeetingPoll)
				ar.Delete("/api/calendar/polls/{id}", s.handleDeleteMeetingPoll)
				ar.Get("/api/calendar/feed-url", s.handleCalendarFeedURL)

				// Attachments
				ar.Get("/api/attachments", s.handleListAttachments)
				ar.Post("/api/attachments", s.handleUploadAttachment)
				ar.Get("/api/attachments/{id}/download", s.handleDownloadAttachment)
				ar.Put("/api/attachments/{id}/content", s.handleEditAttachmentContent)
				ar.Delete("/api/attachments/{id}", s.handleDeleteAttachment)

				// Notifications
				ar.Get("/api/notifications", s.handleListNotifications)
				ar.Post("/api/notifications/read", s.handleMarkNotificationsRead)

				// Webhooks
				ar.With(auth.RequireAdmin).Get("/api/webhooks", s.handleListWebhooks)
				ar.With(auth.RequireAdmin).Post("/api/webhooks", s.handleCreateWebhook)
				ar.With(auth.RequireAdmin).Put("/api/webhooks/{id}", s.handleUpdateWebhook)
				ar.With(auth.RequireAdmin).Delete("/api/webhooks/{id}", s.handleDeleteWebhook)
				ar.With(auth.RequireAdmin).Post("/api/webhooks/{id}/test", s.handleTestWebhook)

				// Notification Channels
				ar.With(auth.RequireAdmin).Get("/api/notification-channels", s.handleListNotificationChannels)
				ar.With(auth.RequireAdmin).Post("/api/notification-channels", s.handleCreateNotificationChannel)
				ar.With(auth.RequireAdmin).Put("/api/notification-channels/{id}", s.handleUpdateNotificationChannel)
				ar.With(auth.RequireAdmin).Delete("/api/notification-channels/{id}", s.handleDeleteNotificationChannel)
				ar.With(auth.RequireAdmin).Post("/api/notification-channels/{id}/test", s.handleTestNotificationChannel)

				// Automations
				ar.With(auth.RequireAdmin).Get("/api/automations", s.handleListAutomations)
				ar.With(auth.RequireAdmin).Post("/api/automations", s.handleCreateAutomation)
				ar.With(auth.RequireAdmin).Put("/api/automations/{id}", s.handleUpdateAutomation)
				ar.With(auth.RequireAdmin).Delete("/api/automations/{id}", s.handleDeleteAutomation)
				ar.With(auth.RequireAdmin).Get("/api/automations/runs", s.handleListAutomationRuns)
				ar.With(auth.RequireAdmin).Post("/api/automations/{id}/test", s.handleTestAutomation)

				// Stats, Admin Overview & Audit
				ar.Get("/api/stats/dashboard", s.handleDashboardStats)
				ar.Get("/api/stats/progress", s.handleProgressStats)
				ar.With(auth.RequireAdmin).Get("/api/admin/stats", s.handleAdminStats)
				ar.With(auth.RequireAdmin).Get("/api/audit", s.handleListAuditLogs)

				// Settings
				ar.Get("/api/settings", s.handleGetSettings)
				ar.With(auth.RequireAdmin).Put("/api/admin/settings", s.handleUpdateAdminSettings)

				// Backups
				ar.With(auth.RequireAdmin).Get("/api/admin/backups", s.handleListBackups)
				ar.With(auth.RequireAdmin).Post("/api/admin/backups", s.handleCreateBackup)
				ar.With(auth.RequireAdmin).Get("/api/admin/backups/{name}/download", s.handleDownloadBackup)
				ar.With(auth.RequireAdmin).Delete("/api/admin/backups/{name}", s.handleDeleteBackup)

				// System Ops (Diagnostics, Updates & Sanitized Logs)
				ar.With(auth.RequireAdmin).Get("/api/admin/system", s.handleAdminSystem)
				ar.With(auth.RequireAdmin).Post("/api/admin/system/check-update", s.handleAdminCheckUpdate)
			})
		})
	})

	// Serve embedded Vue 3 SPA with gzip compression and strong asset caching.
	distFS, err := web.Dist()
	if err == nil {
		fileServer := http.FileServer(http.FS(distFS))
		spaHandler := middleware.Compress(5)(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			if strings.HasPrefix(req.URL.Path, "/api/") {
				writeError(w, http.StatusNotFound, "接口不存在")
				return
			}
			clean := strings.TrimPrefix(req.URL.Path, "/")
			if clean != "" {
				if info, statErr := fs.Stat(distFS, clean); statErr == nil && !info.IsDir() {
					if strings.HasPrefix(clean, "assets/") {
						w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
					}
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
			w.Header().Set("Cache-Control", "no-cache")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(indexBytes)
		}))
		r.NotFound(spaHandler.ServeHTTP)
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

func (s *Server) publishEvent(r *http.Request, ev events.Event) {
	if s.Bus == nil {
		return
	}
	if ev.ActorID == 0 {
		if u := auth.CurrentUser(r.Context()); u != nil {
			ev.ActorID = u.ID
			ev.ActorName = u.Name
		}
	}
	if ev.Timestamp == "" {
		ev.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	s.Bus.Publish(ev)
}

func collectRecipients(ptrs ...*int64) []int64 {
	seen := make(map[int64]bool, len(ptrs))
	out := make([]int64, 0, len(ptrs))
	for _, p := range ptrs {
		if p != nil && *p > 0 && !seen[*p] {
			seen[*p] = true
			out = append(out, *p)
		}
	}
	return out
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
