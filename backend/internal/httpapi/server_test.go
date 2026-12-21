package httpapi

import (
	"bufio"
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"teamboard/internal/auth"
	"teamboard/internal/automation"
	"teamboard/internal/backup"
	"teamboard/internal/config"
	"teamboard/internal/events"
	"teamboard/internal/notify"
	"teamboard/internal/store"
)

func newTestServer(t *testing.T) (*Server, http.Handler, store.Store) {
	return newTestServerWithOptions(t, false)
}

func newTestServerWithOptions(t *testing.T, allowPrivateWebhooks bool) (*Server, http.Handler, store.Store) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	st, err := store.Open(context.Background(), store.Config{
		Driver:          "sqlite",
		SQLitePath:      dbPath,
		SQLiteReadConns: 8,
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	hash, err := auth.HashPassword("admin123456")
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	_, err = st.CreateUser(context.Background(), &store.User{
		Username:     "admin",
		Name:         "系统管理员",
		Role:         "管理员",
		TeamRole:     "系统管理员",
		Initials:     "管理",
		IsAdmin:      true,
		Permissions:  []string{"team:manage"},
		PasswordHash: hash,
		IsActive:     true,
	})
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	bus := events.NewBus(logger)
	t.Cleanup(bus.Wait)
	sseBroker := events.NewSSEBroker()
	dispatcher := notify.NewDispatcher(logger)
	webhookNotifier := notify.NewWebhookNotifier(st, allowPrivateWebhooks, nil)
	dispatcher.Register(notify.NewInAppNotifier(st))
	dispatcher.Register(webhookNotifier)
	autoEngine := automation.NewEngine(st, bus, webhookNotifier, logger)
	bus.Subscribe("sse", sseBroker.HandleEvent)
	bus.Subscribe("notify", dispatcher.HandleEvent)
	bus.Subscribe("automation", autoEngine.HandleEvent)

	backupDir := filepath.Join(t.TempDir(), "backups")
	cfg := config.Config{
		AppEnv:               "development",
		DBDriver:             "sqlite",
		AllowPrivateWebhooks: allowPrivateWebhooks,
		BackupEnabled:        true,
		BackupDir:            backupDir,
		BackupIntervalHours:  24,
		BackupRetainDays:     14,
	}
	backupMgr := &backup.Manager{
		Store:         st,
		Dir:           backupDir,
		Enabled:       cfg.BackupEnabled,
		IntervalHours: cfg.BackupIntervalHours,
		RetainDays:    cfg.BackupRetainDays,
		Logger:        logger,
	}

	srv := &Server{
		Cfg:   cfg,
		Store: st,
		Auth: &auth.Manager{
			Store:      st,
			SessionTTL: 24 * time.Hour,
		},
		Limiter:    auth.NewRateLimiter(5, 5*time.Minute),
		Bus:        bus,
		SSE:        sseBroker,
		Notify:     dispatcher,
		Webhook:    webhookNotifier,
		Automation: autoEngine,
		Backup:     backupMgr,
	}
	return srv, NewRouter(srv), st
}

func doJSON(handler http.Handler, method, path string, body any, cookie *http.Cookie) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "127.0.0.1:12345"
	if cookie != nil {
		req.AddCookie(cookie)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestDriversRegisteredAndSecurityFlow(t *testing.T) {
	drivers := store.RegisteredDrivers()
	hasSQLite, hasPG := false, false
	for _, d := range drivers {
		if d == "sqlite" {
			hasSQLite = true
		}
		if d == "postgres" {
			hasPG = true
		}
	}
	if !hasSQLite || !hasPG {
		t.Fatalf("expected sqlite and postgres registered, got %v", drivers)
	}

	srv, h, st := newTestServer(t)

	// 1. Unauthenticated access -> 401
	for _, ep := range []struct{ m, p string }{
		{"GET", "/api/users/me"},
		{"GET", "/api/users"},
		{"GET", "/api/tasks"},
		{"GET", "/api/flows/templates"},
		{"GET", "/api/stats/dashboard"},
		{"GET", "/api/audit"},
	} {
		rec := doJSON(h, ep.m, ep.p, nil, nil)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s expected 401, got %d", ep.m, ep.p, rec.Code)
		}
	}

	// 2. Login rate limiting -> 429
	for i := 0; i < 5; i++ {
		if rec := doJSON(h, "POST", "/api/auth/login", map[string]string{"username": "admin", "password": "bad"}, nil); rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", rec.Code)
		}
	}
	if rec := doJSON(h, "POST", "/api/auth/login", map[string]string{"username": "admin", "password": "bad"}, nil); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 rate limit, got %d", rec.Code)
	}
	srv.Limiter.Reset("ip:127.0.0.1", "user:admin")

	// 3. Admin login -> HttpOnly cookie
	rec := doJSON(h, "POST", "/api/auth/login", map[string]string{"username": "admin", "password": "admin123456"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin login failed: %d %s", rec.Code, rec.Body.String())
	}
	var adminCookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			adminCookie = c
		}
	}
	if adminCookie == nil || !adminCookie.HttpOnly {
		t.Fatalf("expected HttpOnly session cookie")
	}

	// 4. Create member
	rec = doJSON(h, "POST", "/api/users", map[string]string{
		"username": "u1", "name": "成员甲", "role": "成员", "student_id": "20260001", "college": "计算机学院",
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create user failed: %d %s", rec.Code, rec.Body.String())
	}
	var uResp struct{ User store.User }
	_ = json.Unmarshal(rec.Body.Bytes(), &uResp)

	// 5. Create manual task & flow instance
	rec = doJSON(h, "POST", "/api/tasks", map[string]any{
		"title": "看板任务", "priority": "high", "status": "todo", "due_date": "2027-02-01",
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create task failed: %d %s", rec.Code, rec.Body.String())
	}
	var tResp store.Task
	_ = json.Unmarshal(rec.Body.Bytes(), &tResp)

	rec = doJSON(h, "POST", "/api/flows/instances", map[string]any{
		"template_id": 1,
		"form_data": map[string]any{
			"task_name": "审批任务", "assignee": fmt.Sprintf("%d", uResp.User.ID),
			"priority": "medium", "due_date": "2027-02-10",
		},
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create flow failed: %d %s", rec.Code, rec.Body.String())
	}
	var fResp struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &fResp)

	// 6. Member login (must_change_password=true) -> blocked from tasks until changed
	rec = doJSON(h, "POST", "/api/auth/login", map[string]string{"username": "u1", "password": "tb@20260001"}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("member login failed: %d %s", rec.Code, rec.Body.String())
	}
	var memberCookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			memberCookie = c
		}
	}
	if rec := doJSON(h, "GET", "/api/tasks", nil, memberCookie); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 before password change, got %d", rec.Code)
	}
	rec = doJSON(h, "POST", "/api/users/change-password", map[string]string{
		"old_password": "tb@20260001", "new_password": "StrongPassword!1",
	}, memberCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("change password failed: %d %s", rec.Code, rec.Body.String())
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			memberCookie = c
		}
	}

	// 7. RBAC, PII redaction, ownership, double-approve guard
	if rec := doJSON(h, "GET", "/api/users", nil, memberCookie); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on full user list, got %d", rec.Code)
	}
	if rec := doJSON(h, "DELETE", fmt.Sprintf("/api/tasks/%d", tResp.ID), nil, memberCookie); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on deleting admin task, got %d", rec.Code)
	}
	rec = doJSON(h, "GET", "/api/users?purpose=assignee", nil, memberCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("assignee list failed: %d", rec.Code)
	}
	if bytes.Contains(rec.Body.Bytes(), []byte("student_id")) {
		t.Fatalf("purpose=assignee leaked student_id: %s", rec.Body.String())
	}
	if rec := doJSON(h, "POST", fmt.Sprintf("/api/flows/instances/%d/approve", fResp.ID), map[string]string{"comment": "ok"}, memberCookie); rec.Code != http.StatusOK {
		t.Fatalf("approve failed: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doJSON(h, "POST", fmt.Sprintf("/api/flows/instances/%d/approve", fResp.ID), map[string]string{"comment": "dup"}, memberCookie); rec.Code != http.StatusBadRequest {
		t.Fatalf("double approve expected 400, got %d", rec.Code)
	}

	// 8. Logout revokes session
	_ = doJSON(h, "POST", "/api/auth/logout", nil, memberCookie)
	if rec := doJSON(h, "GET", "/api/users/me", nil, memberCookie); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d", rec.Code)
	}

	// 9. Online backup works
	backupPath := filepath.Join(t.TempDir(), "backup.db")
	if err := st.Backup(context.Background(), backupPath); err != nil {
		t.Fatalf("sqlite backup failed: %v", err)
	}
}

func TestConcurrentMixedLoad(t *testing.T) {
	_, h, _ := newTestServer(t)
	rec := doJSON(h, "POST", "/api/auth/login", map[string]string{"username": "admin", "password": "admin123456"}, nil)
	var cookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			cookie = c
		}
	}

	const total = 200
	const workers = 16
	latencies := make([]time.Duration, total)
	errs := make([]string, 0)
	var mu sync.Mutex
	var wg sync.WaitGroup
	jobs := make(chan int, total)
	for i := 0; i < total; i++ {
		jobs <- i
	}
	close(jobs)

	start := time.Now()
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				t0 := time.Now()
				var r *httptest.ResponseRecorder
				want := http.StatusOK
				switch {
				case i%10 == 0:
					r = doJSON(h, "POST", "/api/tasks", map[string]any{
						"title": fmt.Sprintf("压测-%d", i), "priority": "medium", "status": "todo", "due_date": "2027-02-01",
					}, cookie)
					want = http.StatusCreated
				case i%3 == 0:
					r = doJSON(h, "GET", "/api/tasks", nil, cookie)
				case i%3 == 1:
					r = doJSON(h, "GET", "/api/flows/instances?type=todo", nil, cookie)
				default:
					r = doJSON(h, "GET", "/api/health", nil, nil)
				}
				latencies[i] = time.Since(t0)
				if r.Code != want {
					mu.Lock()
					errs = append(errs, fmt.Sprintf("i=%d code=%d want=%d", i, r.Code, want))
					mu.Unlock()
				}
			}
		}()
	}
	wg.Wait()
	elapsed := time.Since(start)
	if len(errs) > 0 {
		t.Fatalf("failures (%d): %v", len(errs), errs[:min(5, len(errs))])
	}
	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	p50 := latencies[total/2]
	p95 := latencies[int(float64(total)*0.95)]
	p99 := latencies[int(float64(total)*0.99)]
	qps := float64(total) / elapsed.Seconds()
	t.Logf("GO_STRESS: total=%d workers=%d failures=0 qps=%.1f p50=%s p95=%s p99=%s", total, workers, qps, p50, p95, p99)
}

func loginCookie(t *testing.T, h http.Handler, username, password string) *http.Cookie {
	t.Helper()
	rec := doJSON(h, "POST", "/api/auth/login", map[string]string{"username": username, "password": password}, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("login %s failed: %d %s", username, rec.Code, rec.Body.String())
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			return c
		}
	}
	t.Fatalf("missing session cookie for %s", username)
	return nil
}

func TestMilestone2AProjectsTasksUsersNotifyWebhookSSE(t *testing.T) {
	srv, h, st := newTestServerWithOptions(t, true)
	adminCookie := loginCookie(t, h, "admin", "admin123456")

	// 1. Projects CRUD & filtering
	rec := doJSON(h, "GET", "/api/projects", nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("list projects failed: %d %s", rec.Code, rec.Body.String())
	}
	var projList struct {
		Items []store.Project `json:"items"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &projList)
	if len(projList.Items) < 1 || projList.Items[0].ID != 1 || projList.Items[0].KeyCode != "DEFAULT" {
		t.Fatalf("expected seeded default project id=1, got %+v", projList.Items)
	}

	rec = doJSON(h, "POST", "/api/projects", map[string]any{
		"name": "AI 实验室", "key_code": "lab", "description": "研发空间", "color": "teal",
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create project failed: %d %s", rec.Code, rec.Body.String())
	}
	var labProj store.Project
	_ = json.Unmarshal(rec.Body.Bytes(), &labProj)
	if labProj.KeyCode != "LAB" {
		t.Fatalf("expected uppercased key_code LAB, got %s", labProj.KeyCode)
	}

	rec = doJSON(h, "PUT", fmt.Sprintf("/api/projects/%d", labProj.ID), map[string]any{
		"name": "AI 创新实验室", "color": "amber",
	}, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("update project failed: %d %s", rec.Code, rec.Body.String())
	}

	if rec := doJSON(h, "DELETE", "/api/projects/1", nil, adminCookie); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 deleting default project, got %d", rec.Code)
	}

	// Create member user & change initial password
	rec = doJSON(h, "POST", "/api/users", map[string]string{
		"username": "alice", "name": "爱丽丝", "role": "成员", "student_id": "20261001", "college": "软件学院",
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create alice failed: %d %s", rec.Code, rec.Body.String())
	}
	var aliceResp struct{ User store.User }
	_ = json.Unmarshal(rec.Body.Bytes(), &aliceResp)
	aliceID := aliceResp.User.ID

	aliceCookie := loginCookie(t, h, "alice", "tb@20261001")
	rec = doJSON(h, "POST", "/api/users/change-password", map[string]string{
		"old_password": "tb@20261001", "new_password": "AliceNewPassword1",
	}, aliceCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("alice change password failed: %d %s", rec.Code, rec.Body.String())
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			aliceCookie = c
		}
	}

	// 2. Tasks with project_id, tags, comments, subtasks
	rec = doJSON(h, "POST", "/api/tasks", map[string]any{
		"project_id":  labProj.ID,
		"title":       "实现实时推送",
		"assignee_id": aliceID,
		"priority":    "high",
		"status":      "doing",
		"due_date":    "2027-03-01",
		"tags":        []string{"后端", "SSE", "后端"},
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create task failed: %d %s", rec.Code, rec.Body.String())
	}
	var labTask store.Task
	_ = json.Unmarshal(rec.Body.Bytes(), &labTask)
	if labTask.ProjectID != labProj.ID || len(labTask.Tags) != 2 {
		t.Fatalf("unexpected task project/tags: %+v", labTask)
	}

	// Filter tasks by project_id
	rec = doJSON(h, "POST", "/api/tasks", map[string]any{
		"project_id": 1, "title": "默认空间任务", "due_date": "2027-03-02",
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create default task failed: %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(h, "GET", fmt.Sprintf("/api/tasks?project_id=%d", labProj.ID), nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("filter tasks failed: %d", rec.Code)
	}
	var filteredTasks struct {
		Items []store.Task `json:"items"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &filteredTasks)
	if len(filteredTasks.Items) != 1 || filteredTasks.Items[0].ID != labTask.ID {
		t.Fatalf("expected 1 task in lab project, got %+v", filteredTasks.Items)
	}

	// Comments & Subtasks
	rec = doJSON(h, "POST", fmt.Sprintf("/api/tasks/%d/comments", labTask.ID), map[string]string{
		"content": "我已接手处理 SSE 模块",
	}, aliceCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create comment failed: %d %s", rec.Code, rec.Body.String())
	}
	var comment store.TaskComment
	_ = json.Unmarshal(rec.Body.Bytes(), &comment)

	rec = doJSON(h, "POST", fmt.Sprintf("/api/tasks/%d/subtasks", labTask.ID), map[string]any{
		"title": "编写 EventBus", "sort_order": 1,
	}, aliceCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create subtask failed: %d %s", rec.Code, rec.Body.String())
	}
	var subtask store.TaskSubtask
	_ = json.Unmarshal(rec.Body.Bytes(), &subtask)

	rec = doJSON(h, "PUT", fmt.Sprintf("/api/tasks/%d/subtasks/%d", labTask.ID, subtask.ID), map[string]any{
		"is_done": true,
	}, aliceCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("toggle subtask failed: %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(h, "GET", fmt.Sprintf("/api/tasks/%d", labTask.ID), nil, aliceCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("get task detail failed: %d %s", rec.Code, rec.Body.String())
	}
	var detail struct {
		store.Task
		Comments []store.TaskComment `json:"comments"`
		Subtasks []store.TaskSubtask `json:"subtasks"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &detail)
	if detail.CommentCount != 1 || detail.SubtaskTotal != 1 || detail.SubtaskDone != 1 || len(detail.Comments) != 1 || len(detail.Subtasks) != 1 {
		t.Fatalf("unexpected task detail counts: %+v", detail)
	}

	// Delete lab project -> tasks reassigned to project 1
	if rec := doJSON(h, "DELETE", fmt.Sprintf("/api/projects/%d", labProj.ID), nil, adminCookie); rec.Code != http.StatusOK {
		t.Fatalf("delete lab project failed: %d %s", rec.Code, rec.Body.String())
	}
	reassigned, err := st.GetTask(context.Background(), labTask.ID)
	if err != nil || reassigned.ProjectID != 1 {
		t.Fatalf("expected task reassigned to project 1, got %+v (err=%v)", reassigned, err)
	}

	// Delete comment & subtask
	if rec := doJSON(h, "DELETE", fmt.Sprintf("/api/tasks/%d/comments/%d", labTask.ID, comment.ID), nil, aliceCookie); rec.Code != http.StatusOK {
		t.Fatalf("delete comment failed: %d", rec.Code)
	}
	if rec := doJSON(h, "DELETE", fmt.Sprintf("/api/tasks/%d/subtasks/%d", labTask.ID, subtask.ID), nil, aliceCookie); rec.Code != http.StatusOK {
		t.Fatalf("delete subtask failed: %d", rec.Code)
	}

	// 3. Notifications (alice got task.created; admin got task.commented)
	srv.Bus.Wait()
	rec = doJSON(h, "GET", "/api/notifications", nil, aliceCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("list notifications failed: %d", rec.Code)
	}
	var notifResp struct {
		Items       []store.Notification `json:"items"`
		UnreadCount int                  `json:"unread_count"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &notifResp)
	if notifResp.UnreadCount < 1 || len(notifResp.Items) < 1 {
		t.Fatalf("expected at least 1 unread notification for alice, got %+v", notifResp)
	}
	rec = doJSON(h, "POST", "/api/notifications/read", map[string]any{}, aliceCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("mark notifications read failed: %d", rec.Code)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &notifResp)
	if notifResp.UnreadCount != 0 {
		t.Fatalf("expected 0 unread after mark all read, got %d", notifResp.UnreadCount)
	}

	// 4. User profile update, admin edit/disable, password reset
	rec = doJSON(h, "PUT", "/api/users/me", map[string]string{
		"name": "爱丽丝·张", "team_role": "后端开发", "college": "人工智能学院", "initials": "丽张",
	}, aliceCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("update me failed: %d %s", rec.Code, rec.Body.String())
	}

	// Admin cannot disable self
	adminUser, _ := st.GetUserByUsername(context.Background(), "admin")
	if rec := doJSON(h, "PUT", fmt.Sprintf("/api/users/%d", adminUser.ID), map[string]any{"is_active": false}, adminCookie); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when admin disables self, got %d", rec.Code)
	}

	// Admin disables alice -> existing session rejected + login returns 403
	if rec := doJSON(h, "PUT", fmt.Sprintf("/api/users/%d", aliceID), map[string]any{"is_active": false}, adminCookie); rec.Code != http.StatusOK {
		t.Fatalf("disable alice failed: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doJSON(h, "GET", "/api/users/me", nil, aliceCookie); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for disabled user's old session, got %d", rec.Code)
	}
	if rec := doJSON(h, "POST", "/api/auth/login", map[string]string{"username": "alice", "password": "AliceNewPassword1"}, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for disabled user login, got %d", rec.Code)
	}

	// Re-enable alice & reset password
	if rec := doJSON(h, "PUT", fmt.Sprintf("/api/users/%d", aliceID), map[string]any{"is_active": true}, adminCookie); rec.Code != http.StatusOK {
		t.Fatalf("re-enable alice failed: %d", rec.Code)
	}
	if rec := doJSON(h, "POST", fmt.Sprintf("/api/users/%d/reset-password", aliceID), map[string]string{"password": "ResetPass123"}, adminCookie); rec.Code != http.StatusOK {
		t.Fatalf("reset password failed: %d %s", rec.Code, rec.Body.String())
	}
	aliceCookie = loginCookie(t, h, "alice", "ResetPass123")
	if rec := doJSON(h, "GET", "/api/tasks", nil, aliceCookie); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 after password reset until changed, got %d", rec.Code)
	}

	// 5. Webhook CRUD + HMAC signature verification + SSRF block
	var (
		hookMu   sync.Mutex
		hookSig  string
		hookEv   string
		hookBody []byte
	)
	hookRecv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		hookMu.Lock()
		hookSig = r.Header.Get("X-TeamBoard-Signature")
		hookEv = r.Header.Get("X-TeamBoard-Event")
		hookBody = b
		hookMu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	defer hookRecv.Close()

	const webhookSecret = "super-secret-signing-key"
	rec = doJSON(h, "POST", "/api/webhooks", map[string]any{
		"name": "测试 Hook", "url": hookRecv.URL, "secret": webhookSecret, "events": []string{"*"}, "is_active": true,
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create webhook failed: %d %s", rec.Code, rec.Body.String())
	}
	var wh store.Webhook
	_ = json.Unmarshal(rec.Body.Bytes(), &wh)
	if !wh.HasSecret {
		t.Fatalf("expected has_secret=true")
	}

	rec = doJSON(h, "POST", fmt.Sprintf("/api/webhooks/%d/test", wh.ID), nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("test webhook failed: %d %s", rec.Code, rec.Body.String())
	}
	hookMu.Lock()
	sig := hookSig
	evHeader := hookEv
	bodyBytes := hookBody
	hookMu.Unlock()

	if evHeader != "webhook.test" {
		t.Fatalf("expected X-TeamBoard-Event=webhook.test, got %q", evHeader)
	}
	mac := hmac.New(sha256.New, []byte(webhookSecret))
	_, _ = mac.Write(bodyBytes)
	wantSig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if sig != wantSig {
		t.Fatalf("HMAC mismatch: got %q want %q", sig, wantSig)
	}

	// SSRF block check when AllowPrivate=false
	_, strictHandler, strictStore := newTestServerWithOptions(t, false)
	strictAdminCookie := loginCookie(t, strictHandler, "admin", "admin123456")
	if rec := doJSON(strictHandler, "POST", "/api/webhooks", map[string]any{
		"name": "SSRF Hook", "url": "http://127.0.0.1:9999/hook",
	}, strictAdminCookie); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 SSRF block on 127.0.0.1 when AllowPrivate=false, got %d", rec.Code)
	}
	strictNotifier := notify.NewWebhookNotifier(strictStore, false, nil)
	status, _, sendErr := strictNotifier.SendWebhook(context.Background(), store.Webhook{
		Name: "SSRF", URL: "http://127.0.0.1:9999/hook", IsActive: true,
	}, events.Event{Type: "webhook.test"})
	if sendErr == nil || status != "blocked" {
		t.Fatalf("expected SendWebhook SSRF block, got status=%q err=%v", status, sendErr)
	}

	// 6. SSE endpoint receives published event
	ts := httptest.NewServer(h)
	defer ts.Close()

	sseCtx, sseCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer sseCancel()
	sseReq, _ := http.NewRequestWithContext(sseCtx, http.MethodGet, ts.URL+"/api/events", nil)
	sseReq.AddCookie(adminCookie)
	sseResp, err := http.DefaultClient.Do(sseReq)
	if err != nil {
		t.Fatalf("connect SSE failed: %v", err)
	}
	defer sseResp.Body.Close()
	if sseResp.StatusCode != http.StatusOK || !strings.Contains(sseResp.Header.Get("Content-Type"), "text/event-stream") {
		t.Fatalf("unexpected SSE response: status=%d ct=%s", sseResp.StatusCode, sseResp.Header.Get("Content-Type"))
	}

	eventLineCh := make(chan string, 1)
	go func() {
		scanner := bufio.NewScanner(sseResp.Body)
		for scanner.Scan() {
			line := scanner.Text()
			if strings.HasPrefix(line, "data: ") {
				eventLineCh <- strings.TrimPrefix(line, "data: ")
				return
			}
		}
	}()

	// Wait briefly until SSE client is registered, then publish an event via API
	deadline := time.Now().Add(2 * time.Second)
	for srv.SSE.ClientCount() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if rec := doJSON(h, "POST", "/api/tasks", map[string]any{
		"title": "SSE 广播任务", "due_date": "2027-03-03",
	}, adminCookie); rec.Code != http.StatusCreated {
		t.Fatalf("create SSE task failed: %d", rec.Code)
	}

	select {
	case dataLine := <-eventLineCh:
		var ev events.Event
		if err := json.Unmarshal([]byte(dataLine), &ev); err != nil {
			t.Fatalf("invalid SSE JSON: %v (%s)", err, dataLine)
		}
		if ev.Type != "task.created" || ev.TargetType != "task" {
			t.Fatalf("unexpected SSE event: %+v", ev)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("timed out waiting for SSE event")
	}
}

func createAndActivateUser(t *testing.T, h http.Handler, adminCookie *http.Cookie, username, name, studentID string) (int64, *http.Cookie) {
	t.Helper()
	rec := doJSON(h, "POST", "/api/users", map[string]string{
		"username": username, "name": name, "role": "成员", "student_id": studentID, "college": "计算机学院",
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create user %s failed: %d %s", username, rec.Code, rec.Body.String())
	}
	var resp struct{ User store.User }
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	initPass := "tb@" + studentID
	c := loginCookie(t, h, username, initPass)
	rec = doJSON(h, "POST", "/api/users/change-password", map[string]string{
		"old_password": initPass, "new_password": "UserPass!12345",
	}, c)
	if rec.Code != http.StatusOK {
		t.Fatalf("change password %s failed: %d %s", username, rec.Code, rec.Body.String())
	}
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == auth.SessionCookieName {
			c = ck
		}
	}
	return resp.User.ID, c
}

func TestMilestone2BMultiStepFlowsAndAutomation(t *testing.T) {
	srv, h, st := newTestServerWithOptions(t, true)
	adminCookie := loginCookie(t, h, "admin", "admin123456")

	appID, appCookie := createAndActivateUser(t, h, adminCookie, "applicant", "申请人", "20262001")
	ap1ID, ap1Cookie := createAndActivateUser(t, h, adminCookie, "approver1", "一级审批", "20262002")
	ap2ID, ap2Cookie := createAndActivateUser(t, h, adminCookie, "approver2", "二级审批", "20262003")
	ccID, ccCookie := createAndActivateUser(t, h, adminCookie, "ccuser", "抄送人", "20262004")

	// 1. RBAC & validation on /api/automations
	if rec := doJSON(h, "GET", "/api/automations", nil, appCookie); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin on automations, got %d", rec.Code)
	}
	if rec := doJSON(h, "POST", "/api/automations", map[string]any{
		"name": "", "trigger_event": "task.created", "actions": []any{},
	}, adminCookie); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for invalid automation rule, got %d", rec.Code)
	}

	// 2. Create Automation Rules before triggering events
	// Rule 1: flow.approved + template_name eq 活动审批 -> create_task (high priority to verify loop guard!)
	rec := doJSON(h, "POST", "/api/automations", map[string]any{
		"name":          "活动审批通过自动建任务",
		"description":   "审批通过后自动生成高优执行任务",
		"trigger_event": "flow.approved",
		"conditions": []map[string]string{
			{"field": "template_name", "op": "eq", "value": "活动审批"},
		},
		"actions": []map[string]any{
			{
				"type": "create_task",
				"params": map[string]string{
					"title":       "筹备：{{title}}",
					"description": "由自动化引擎生成",
					"priority":    "high",
					"assignee_id": "applicant",
				},
			},
		},
		"is_active": true,
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create rule 1 failed: %d %s", rec.Code, rec.Body.String())
	}
	var rule1 store.AutomationRule
	_ = json.Unmarshal(rec.Body.Bytes(), &rule1)

	// Rule 2: task.created + priority eq high -> add_tag("紧急") + notify_user(ccID)
	rec = doJSON(h, "POST", "/api/automations", map[string]any{
		"name":          "高优任务自动打标通知",
		"trigger_event": "task.created",
		"conditions": []map[string]string{
			{"field": "priority", "op": "eq", "value": "high"},
		},
		"actions": []map[string]any{
			{"type": "add_tag", "params": map[string]string{"tag": "紧急"}},
			{"type": "notify_user", "params": map[string]string{
				"target":  "user_id",
				"user_id": fmt.Sprintf("%d", ccID),
				"title":   "高优告警：{{title}}",
				"body":    "触发事件：{{event}}",
			}},
		},
		"is_active": true,
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create rule 2 failed: %d %s", rec.Code, rec.Body.String())
	}
	var rule2 store.AutomationRule
	_ = json.Unmarshal(rec.Body.Bytes(), &rule2)

	// Configure templates 2 and 3 as custom mode so Milestone 2B can verify arbitrary client-supplied multi-step approvers.
	for _, tid := range []int64{2, 3} {
		if rec := doJSON(h, "PUT", fmt.Sprintf("/api/flows/templates/%d", tid), map[string]any{
			"approval_mode": "custom",
		}, adminCookie); rec.Code != http.StatusOK {
			t.Fatalf("configure template %d custom failed: %d %s", tid, rec.Code, rec.Body.String())
		}
	}

	// 3. Multi-step 2-approver flow + CC user ("活动审批", template_id=2)
	rec = doJSON(h, "POST", "/api/flows/instances", map[string]any{
		"template_id":  2,
		"approver_ids": []int64{ap1ID, ap2ID},
		"cc_user_ids":  []int64{ccID},
		"form_data": map[string]any{
			"title":       "校园黑客松",
			"due_date":    "2027-05-01",
			"description": "年度黑客松活动方案",
		},
	}, appCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create multistep flow failed: %d %s", rec.Code, rec.Body.String())
	}
	var flowCreated flowDetailResp
	_ = json.Unmarshal(rec.Body.Bytes(), &flowCreated)
	if flowCreated.CurrentStep != 1 || flowCreated.TotalSteps != 2 || len(flowCreated.Steps) != 2 || len(flowCreated.CCUsers) != 1 {
		t.Fatalf("unexpected multistep flow detail: step=%d/%d steps=%d cc=%d",
			flowCreated.CurrentStep, flowCreated.TotalSteps, len(flowCreated.Steps), len(flowCreated.CCUsers))
	}
	if flowCreated.AssigneeID == nil || *flowCreated.AssigneeID != ap1ID {
		t.Fatalf("expected step 1 assignee=%d, got %v", ap1ID, flowCreated.AssigneeID)
	}

	// Verify CC scope lists flow & CC user can GET detail
	rec = doJSON(h, "GET", "/api/flows/instances?type=cc", nil, ccCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("list cc flows failed: %d", rec.Code)
	}
	var ccList struct {
		Items []store.FlowInstance `json:"items"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &ccList)
	if len(ccList.Items) != 1 || ccList.Items[0].ID != flowCreated.ID {
		t.Fatalf("expected flow in cc list, got %+v", ccList.Items)
	}
	if rec := doJSON(h, "GET", fmt.Sprintf("/api/flows/instances/%d", flowCreated.ID), nil, ccCookie); rec.Code != http.StatusOK {
		t.Fatalf("cc user expected 200 on flow detail, got %d", rec.Code)
	}

	// Approver 2 cannot approve step 1 yet
	if rec := doJSON(h, "POST", fmt.Sprintf("/api/flows/instances/%d/approve", flowCreated.ID), map[string]string{"comment": "early"}, ap2Cookie); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for out-of-turn approver2, got %d", rec.Code)
	}

	// Step 1 approve -> remains pending, advances current_step=2, assignee=ap2ID
	rec = doJSON(h, "POST", fmt.Sprintf("/api/flows/instances/%d/approve", flowCreated.ID), map[string]string{"comment": "一级同意"}, ap1Cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("step 1 approve failed: %d %s", rec.Code, rec.Body.String())
	}
	var afterStep1 flowDetailResp
	_ = json.Unmarshal(rec.Body.Bytes(), &afterStep1)
	if afterStep1.Status != "pending" || afterStep1.CurrentStep != 2 || afterStep1.AssigneeID == nil || *afterStep1.AssigneeID != ap2ID {
		t.Fatalf("expected pending step 2 assigned to ap2=%d, got status=%s step=%d assignee=%v",
			ap2ID, afterStep1.Status, afterStep1.CurrentStep, afterStep1.AssigneeID)
	}
	if afterStep1.Steps[0].Status != "approved" || afterStep1.Steps[1].Status != "pending" {
		t.Fatalf("unexpected step statuses: %+v", afterStep1.Steps)
	}

	// Verify approver 1 sees flow in handled scope & approver 2 sees it in todo scope
	rec = doJSON(h, "GET", "/api/flows/instances?type=handled", nil, ap1Cookie)
	var handledList struct {
		Items []store.FlowInstance `json:"items"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &handledList)
	if len(handledList.Items) != 1 || handledList.Items[0].ID != flowCreated.ID {
		t.Fatalf("expected flow in ap1 handled list, got %+v", handledList.Items)
	}

	// Step 2 approve -> status=approved, notifies applicant + CC, triggers Rule 1 (create_task) without triggering Rule 2 (loop guard!)
	rec = doJSON(h, "POST", fmt.Sprintf("/api/flows/instances/%d/approve", flowCreated.ID), map[string]string{"comment": "终审通过"}, ap2Cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("step 2 approve failed: %d %s", rec.Code, rec.Body.String())
	}
	var afterStep2 flowDetailResp
	_ = json.Unmarshal(rec.Body.Bytes(), &afterStep2)
	if afterStep2.Status != "approved" || afterStep2.Steps[1].Status != "approved" {
		t.Fatalf("expected approved flow and step 2 approved, got status=%s steps=%+v", afterStep2.Status, afterStep2.Steps)
	}

	srv.Bus.Wait()

	// Applicant & CC user should have flow.approved notifications
	appNotifs, _ := st.ListNotifications(context.Background(), appID, 20)
	ccNotifs, _ := st.ListNotifications(context.Background(), ccID, 20)
	hasApprovedApp, hasApprovedCC := false, false
	for _, n := range appNotifs {
		if n.EventType == "flow.approved" {
			hasApprovedApp = true
		}
	}
	for _, n := range ccNotifs {
		if n.EventType == "flow.approved" {
			hasApprovedCC = true
		}
	}
	if !hasApprovedApp || !hasApprovedCC {
		t.Fatalf("expected flow.approved notifications for applicant (%v) and CC (%v)", hasApprovedApp, hasApprovedCC)
	}

	// Rule 1 created a follow-up high-priority task assigned to applicant, and Rule 2 did NOT fire on it (loop guard!)
	tasks, err := st.ListTasks(context.Background(), 0)
	if err != nil || len(tasks) != 1 {
		t.Fatalf("expected 1 auto-created task, got %d (err=%v)", len(tasks), err)
	}
	autoTask := tasks[0]
	if autoTask.Source != "automation" || autoTask.Priority != "high" || autoTask.AssigneeID == nil || *autoTask.AssigneeID != appID || !strings.Contains(autoTask.Title, "校园黑客松") {
		t.Fatalf("unexpected auto-created task: %+v", autoTask)
	}
	if len(autoTask.Tags) != 0 {
		t.Fatalf("loop guard failed: rule 2 tagged automated task: %+v", autoTask.Tags)
	}

	// 4. Manual high-priority task triggers Rule 2 (add_tag "紧急" + notify_user ccID)
	rec = doJSON(h, "POST", "/api/tasks", map[string]any{
		"title": "服务器扩容", "priority": "high", "status": "todo", "due_date": "2027-05-10",
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create manual high task failed: %d %s", rec.Code, rec.Body.String())
	}
	var manualTask store.Task
	_ = json.Unmarshal(rec.Body.Bytes(), &manualTask)

	srv.Bus.Wait()

	updatedManual, err := st.GetTask(context.Background(), manualTask.ID)
	if err != nil {
		t.Fatalf("get manual task: %v", err)
	}
	hasUrgentTag := false
	for _, tag := range updatedManual.Tags {
		if tag == "紧急" {
			hasUrgentTag = true
		}
	}
	if !hasUrgentTag {
		t.Fatalf("expected Rule 2 to add tag '紧急', got %+v", updatedManual.Tags)
	}
	ccNotifs, _ = st.ListNotifications(context.Background(), ccID, 20)
	hasAutoNotif := false
	for _, n := range ccNotifs {
		if n.EventType == "automation.task.created" && strings.Contains(n.Title, "服务器扩容") {
			hasAutoNotif = true
		}
	}
	if !hasAutoNotif {
		t.Fatalf("expected Rule 2 notification for ccuser, got %+v", ccNotifs)
	}

	// 5. Reject on a multi-step flow skips remaining steps
	rec = doJSON(h, "POST", "/api/flows/instances", map[string]any{
		"template_id":  3,
		"approver_ids": []int64{ap1ID, ap2ID},
		"cc_user_ids":  []int64{ccID},
		"form_data":    map[string]any{"title": "预算驳回测试", "amount": "9999", "description": "test"},
	}, appCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create reject flow failed: %d %s", rec.Code, rec.Body.String())
	}
	var rejFlow flowDetailResp
	_ = json.Unmarshal(rec.Body.Bytes(), &rejFlow)
	rec = doJSON(h, "POST", fmt.Sprintf("/api/flows/instances/%d/reject", rejFlow.ID), map[string]string{"comment": "预算超标"}, ap1Cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("reject flow failed: %d %s", rec.Code, rec.Body.String())
	}
	var rejected flowDetailResp
	_ = json.Unmarshal(rec.Body.Bytes(), &rejected)
	if rejected.Status != "rejected" || rejected.Steps[0].Status != "rejected" || rejected.Steps[1].Status != "skipped" {
		t.Fatalf("expected rejected + skipped steps, got %+v", rejected.Steps)
	}

	// 6. Automation runs list, rule update, rule test, rule delete
	rec = doJSON(h, "GET", "/api/automations/runs?limit=50", nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("list runs failed: %d", rec.Code)
	}
	var runsResp struct {
		Items []store.AutomationRun `json:"items"`
		Total int                   `json:"total"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &runsResp)
	if runsResp.Total != 2 {
		t.Fatalf("expected 2 automation runs, got %d (%+v)", runsResp.Total, runsResp.Items)
	}

	rec = doJSON(h, "POST", fmt.Sprintf("/api/automations/%d/test", rule2.ID), map[string]any{
		"title": "手动测试高优任务",
	}, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("test automation failed: %d %s", rec.Code, rec.Body.String())
	}
	var testResp struct {
		Status string              `json:"status"`
		Run    store.AutomationRun `json:"run"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &testResp)
	if testResp.Status != "success" || testResp.Run.RuleID != rule2.ID || testResp.Run.Status != "success" {
		t.Fatalf("unexpected test automation response: %+v", testResp)
	}

	rec = doJSON(h, "PUT", fmt.Sprintf("/api/automations/%d", rule1.ID), map[string]any{
		"is_active": false,
	}, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("update automation failed: %d %s", rec.Code, rec.Body.String())
	}
	var updatedRule store.AutomationRule
	_ = json.Unmarshal(rec.Body.Bytes(), &updatedRule)
	if updatedRule.IsActive || updatedRule.RunCount != 1 {
		t.Fatalf("unexpected updated rule: %+v", updatedRule)
	}

	if rec := doJSON(h, "DELETE", fmt.Sprintf("/api/automations/%d", rule1.ID), nil, adminCookie); rec.Code != http.StatusOK {
		t.Fatalf("delete automation failed: %d %s", rec.Code, rec.Body.String())
	}
}

func TestMilestone2CTemplateRoutingAndExport(t *testing.T) {
	_, h, st := newTestServerWithOptions(t, true)
	adminCookie := loginCookie(t, h, "admin", "admin123456")
	adminUser, err := st.GetUserByUsername(context.Background(), "admin")
	if err != nil {
		t.Fatalf("get admin: %v", err)
	}

	appID, appCookie := createAndActivateUser(t, h, adminCookie, "m2c_app", "申请同学", "20263001")
	ap1ID, _ := createAndActivateUser(t, h, adminCookie, "m2c_ap1", "审批老师", "20263002")
	ccID, _ := createAndActivateUser(t, h, adminCookie, "m2c_cc", "抄送秘书", "20263003")

	// 1. Fixed-mode template ("预算申请", id=3) configured with [ap1ID, adminUser.ID] and default CC [ccID]
	rec := doJSON(h, "PUT", "/api/flows/templates/3", map[string]any{
		"approval_mode":        "fixed",
		"default_approver_ids": []int64{ap1ID, adminUser.ID},
		"default_cc_ids":       []int64{ccID},
	}, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("update template 3 failed: %d %s", rec.Code, rec.Body.String())
	}
	var updatedTpl flowTemplateResp
	_ = json.Unmarshal(rec.Body.Bytes(), &updatedTpl)
	if updatedTpl.ApprovalMode != "fixed" || len(updatedTpl.DefaultApprovers) != 2 || len(updatedTpl.DefaultCCUsers) != 1 {
		t.Fatalf("unexpected enriched template 3: %+v", updatedTpl)
	}

	// Verify fallback admin preview on fixed template with empty default_approver_ids ("请假申请", id=4)
	rec = doJSON(h, "GET", "/api/flows/templates", nil, appCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("list templates failed: %d %s", rec.Code, rec.Body.String())
	}
	var tplList struct {
		Items []flowTemplateResp `json:"items"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &tplList)
	var leaveTpl *flowTemplateResp
	for i := range tplList.Items {
		if tplList.Items[i].ID == 4 {
			leaveTpl = &tplList.Items[i]
			break
		}
	}
	if leaveTpl == nil || leaveTpl.ApprovalMode != "fixed" || len(leaveTpl.DefaultApprovers) != 1 || leaveTpl.DefaultApprovers[0].ID != adminUser.ID {
		t.Fatalf("expected template 4 fallback admin preview (%d), got %+v", adminUser.ID, leaveTpl)
	}

	// Applicant submits tampered approver_ids=[appID] and empty cc_user_ids=[] on fixed template 3
	rec = doJSON(h, "POST", "/api/flows/instances", map[string]any{
		"template_id":  3,
		"approver_ids": []int64{appID},
		"cc_user_ids":  []int64{},
		"form_data": map[string]any{
			"title":       "实验耗材预算",
			"assignee":    fmt.Sprintf("%d", appID),
			"amount":      "1200",
			"description": "采购传感器",
		},
	}, appCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create fixed flow failed: %d %s", rec.Code, rec.Body.String())
	}
	var fixedFlow flowDetailResp
	_ = json.Unmarshal(rec.Body.Bytes(), &fixedFlow)
	if fixedFlow.TotalSteps != 2 || len(fixedFlow.Steps) != 2 ||
		fixedFlow.Steps[0].ApproverID != ap1ID || fixedFlow.Steps[1].ApproverID != adminUser.ID {
		t.Fatalf("fixed routing failed to enforce [ap1ID, adminID]: %+v", fixedFlow.Steps)
	}
	if fixedFlow.AssigneeID == nil || *fixedFlow.AssigneeID != ap1ID {
		t.Fatalf("expected current assignee=%d, got %v", ap1ID, fixedFlow.AssigneeID)
	}
	if len(fixedFlow.CCUsers) != 1 || fixedFlow.CCUsers[0].ID != ccID {
		t.Fatalf("expected mandatory default CC user %d, got %+v", ccID, fixedFlow.CCUsers)
	}

	// 2. Custom-mode template ("任务安排", id=1) anti-self-approval guard
	rec = doJSON(h, "POST", "/api/flows/instances", map[string]any{
		"template_id":  1,
		"approver_ids": []int64{appID},
		"form_data":    map[string]any{"task_name": "自审测试", "due_date": "2027-06-01"},
	}, appCookie)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for self-approval via approver_ids, got %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(h, "POST", "/api/flows/instances", map[string]any{
		"template_id": 1,
		"form_data": map[string]any{
			"task_name": "自审测试2",
			"assignee":  fmt.Sprintf("%d", appID),
			"due_date":  "2027-06-01",
		},
	}, appCookie)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for self-approval via form_data.assignee, got %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(h, "POST", "/api/flows/instances", map[string]any{
		"template_id":  1,
		"approver_ids": []int64{ap1ID},
		"form_data":    map[string]any{"task_name": "正常协同任务", "due_date": "2027-06-01"},
	}, appCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 for valid custom approver, got %d %s", rec.Code, rec.Body.String())
	}

	// 3. Admin Flow Template CRUD
	if rec := doJSON(h, "POST", "/api/flows/templates", map[string]any{"name": "越权模板"}, appCookie); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin create template, got %d", rec.Code)
	}
	rec = doJSON(h, "POST", "/api/flows/templates", map[string]any{
		"name":                 "设备采购",
		"description":          "实验室硬件采购审批",
		"approval_mode":        "fixed",
		"default_approver_ids": []int64{ap1ID},
		"default_cc_ids":       []int64{ccID},
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create template failed: %d %s", rec.Code, rec.Body.String())
	}
	var customTpl flowTemplateResp
	_ = json.Unmarshal(rec.Body.Bytes(), &customTpl)
	if customTpl.Name != "设备采购" || customTpl.ApprovalMode != "fixed" || len(customTpl.DefaultApprovers) != 1 {
		t.Fatalf("unexpected created template: %+v", customTpl)
	}
	fields, _ := customTpl.FormSchema["fields"].([]any)
	if len(fields) != 3 {
		t.Fatalf("expected default 3-field schema, got %+v", customTpl.FormSchema)
	}

	rec = doJSON(h, "PUT", fmt.Sprintf("/api/flows/templates/%d", customTpl.ID), map[string]any{
		"description":         "更新后的采购流程",
		"allow_self_approval": true,
	}, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("update custom template failed: %d %s", rec.Code, rec.Body.String())
	}
	var patchedTpl flowTemplateResp
	_ = json.Unmarshal(rec.Body.Bytes(), &patchedTpl)
	if patchedTpl.Description != "更新后的采购流程" || !patchedTpl.AllowSelfApproval {
		t.Fatalf("unexpected patched template: %+v", patchedTpl)
	}

	if rec := doJSON(h, "DELETE", fmt.Sprintf("/api/flows/templates/%d", customTpl.ID), nil, adminCookie); rec.Code != http.StatusOK {
		t.Fatalf("deactivate template failed: %d %s", rec.Code, rec.Body.String())
	}
	// Deactivated template rejected on instance creation
	if rec := doJSON(h, "POST", "/api/flows/instances", map[string]any{
		"template_id": customTpl.ID,
		"form_data":   map[string]any{"title": "已停用测试"},
	}, appCookie); rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on deactivated template, got %d %s", rec.Code, rec.Body.String())
	}
	// Admin ?all=1 sees inactive template, normal list hides it
	rec = doJSON(h, "GET", "/api/flows/templates?all=1", nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("list all templates failed: %d", rec.Code)
	}
	var allTplList struct {
		Items []flowTemplateResp `json:"items"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &allTplList)
	foundInactive := false
	for _, it := range allTplList.Items {
		if it.ID == customTpl.ID && !it.IsActive {
			foundInactive = true
		}
	}
	if !foundInactive {
		t.Fatalf("expected ?all=1 to include deactivated template %d", customTpl.ID)
	}

	// 4. Markdown & CSV Export
	if rec := doJSON(h, "POST", "/api/tasks", map[string]any{
		"title": "已完成导出测试任务", "status": "done", "priority": "high", "tags": []string{"里程碑"},
	}, adminCookie); rec.Code != http.StatusCreated {
		t.Fatalf("create done task failed: %d %s", rec.Code, rec.Body.String())
	}
	if rec := doJSON(h, "POST", "/api/tasks", map[string]any{
		"title": "进行中导出测试任务", "status": "doing", "priority": "medium", "progress": 60, "due_date": "2027-07-01",
	}, adminCookie); rec.Code != http.StatusCreated {
		t.Fatalf("create doing task failed: %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(h, "GET", "/api/export/markdown?preview=1&days=7", nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("export markdown preview failed: %d %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/markdown") {
		t.Fatalf("expected text/markdown, got %q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); cd != "" {
		t.Fatalf("preview=1 should not set Content-Disposition, got %q", cd)
	}
	mdBody := rec.Body.String()
	for _, expected := range []string{
		"# TeamBoard 团队协作周报",
		"## 概览指标",
		"## 本期已完成任务",
		"## 进行中任务",
		"## 待处理任务",
		"## 审批动态",
		"已完成导出测试任务",
		"进行中导出测试任务",
	} {
		if !strings.Contains(mdBody, expected) {
			t.Fatalf("markdown export missing %q:\n%s", expected, mdBody)
		}
	}

	rec = doJSON(h, "GET", "/api/export/markdown", nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("export markdown download failed: %d", rec.Code)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "attachment; filename=\"teamboard-report-") {
		t.Fatalf("expected attachment Content-Disposition, got %q", cd)
	}

	rec = doJSON(h, "GET", "/api/export/csv", nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("export csv failed: %d %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "text/csv") {
		t.Fatalf("expected text/csv, got %q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, "attachment; filename=\"teamboard-tasks-") {
		t.Fatalf("expected csv attachment Content-Disposition, got %q", cd)
	}
	csvBytes := rec.Body.Bytes()
	if !bytes.HasPrefix(csvBytes, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatalf("expected UTF-8 BOM prefix on CSV export")
	}
	csvBody := string(csvBytes[3:])
	for _, expected := range []string{
		"ID,空间ID,标题,状态,优先级,负责人,进度,截止日期,标签,子任务进度,评论数,来源,创建时间,完成时间",
		"已完成导出测试任务",
		"进行中导出测试任务",
	} {
		if !strings.Contains(csvBody, expected) {
			t.Fatalf("csv export missing %q:\n%s", expected, csvBody)
		}
	}
}

func newEmptyTestServer(t *testing.T) (*Server, http.Handler, store.Store) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "empty.db")
	st, err := store.Open(context.Background(), store.Config{
		Driver:          "sqlite",
		SQLitePath:      dbPath,
		SQLiteReadConns: 4,
	})
	if err != nil {
		t.Fatalf("open empty sqlite: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	bus := events.NewBus(logger)
	t.Cleanup(bus.Wait)
	sseBroker := events.NewSSEBroker()
	dispatcher := notify.NewDispatcher(logger)
	webhookNotifier := notify.NewWebhookNotifier(st, false, nil)
	dispatcher.Register(notify.NewInAppNotifier(st))
	dispatcher.Register(webhookNotifier)
	autoEngine := automation.NewEngine(st, bus, webhookNotifier, logger)
	bus.Subscribe("sse", sseBroker.HandleEvent)
	bus.Subscribe("notify", dispatcher.HandleEvent)
	bus.Subscribe("automation", autoEngine.HandleEvent)

	backupDir := filepath.Join(t.TempDir(), "backups")
	cfg := config.Config{
		AppEnv:              "development",
		DBDriver:            "sqlite",
		BackupEnabled:       true,
		BackupDir:           backupDir,
		BackupIntervalHours: 24,
		BackupRetainDays:    14,
	}
	backupMgr := &backup.Manager{
		Store:         st,
		Dir:           backupDir,
		Enabled:       cfg.BackupEnabled,
		IntervalHours: cfg.BackupIntervalHours,
		RetainDays:    cfg.BackupRetainDays,
		Logger:        logger,
	}

	srv := &Server{
		Cfg:   cfg,
		Store: st,
		Auth: &auth.Manager{
			Store:      st,
			SessionTTL: 24 * time.Hour,
		},
		Limiter:    auth.NewRateLimiter(5, 5*time.Minute),
		Bus:        bus,
		SSE:        sseBroker,
		Notify:     dispatcher,
		Webhook:    webhookNotifier,
		Automation: autoEngine,
		Backup:     backupMgr,
	}
	return srv, NewRouter(srv), st
}

func TestFirstRunSetupAndAdminRBAC(t *testing.T) {
	_, h, _ := newEmptyTestServer(t)

	// 1. Fresh empty DB -> initialized: false
	rec := doJSON(h, "GET", "/api/setup/status", nil, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("setup status failed: %d %s", rec.Code, rec.Body.String())
	}
	var statusResp struct {
		Initialized bool   `json:"initialized"`
		System      string `json:"system"`
		Version     string `json:"version"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &statusResp)
	if statusResp.Initialized || statusResp.System != "TeamBoard" || statusResp.Version != Version {
		t.Fatalf("unexpected initial setup status: %+v", statusResp)
	}

	// 2. Weak password -> 422
	rec = doJSON(h, "POST", "/api/setup/init", map[string]any{
		"username": "leader_admin",
		"name":     "张指导",
		"role":     "指导老师",
		"password": "123",
	}, nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for weak password, got %d %s", rec.Code, rec.Body.String())
	}

	// 3. Valid setup init -> 201 + HttpOnly cookie + immediate /api/users/me + workspace name updated
	rec = doJSON(h, "POST", "/api/setup/init", map[string]any{
		"username":       "leader_admin",
		"name":           "张指导",
		"role":           "指导老师",
		"password":       "SuperSecure99!",
		"workspace_name": "创新实验室",
	}, nil)
	if rec.Code != http.StatusCreated {
		t.Fatalf("setup init failed: %d %s", rec.Code, rec.Body.String())
	}
	var setupCookie *http.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			setupCookie = c
		}
	}
	if setupCookie == nil || !setupCookie.HttpOnly {
		t.Fatalf("expected HttpOnly session cookie after setup init")
	}

	rec = doJSON(h, "GET", "/api/users/me", nil, setupCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/users/me after setup failed: %d %s", rec.Code, rec.Body.String())
	}
	var meResp struct {
		User store.User `json:"user"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &meResp)
	if meResp.User.Username != "leader_admin" || !meResp.User.IsAdmin || meResp.User.MustChangePassword || meResp.User.Role != "指导老师" {
		t.Fatalf("unexpected setup admin user: %+v", meResp.User)
	}

	rec = doJSON(h, "GET", "/api/projects", nil, setupCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/projects failed: %d", rec.Code)
	}
	var projList struct {
		Items []store.Project `json:"items"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &projList)
	if len(projList.Items) == 0 || projList.Items[0].ID != 1 || projList.Items[0].Name != "创新实验室" {
		t.Fatalf("expected project 1 renamed to 创新实验室, got %+v", projList.Items)
	}

	// 4. Setup status now initialized: true, and second POST /api/setup/init -> 403
	rec = doJSON(h, "GET", "/api/setup/status", nil, nil)
	_ = json.Unmarshal(rec.Body.Bytes(), &statusResp)
	if !statusResp.Initialized {
		t.Fatalf("expected initialized=true after setup")
	}
	rec = doJSON(h, "POST", "/api/setup/init", map[string]any{
		"username": "second_admin",
		"name":     "恶意用户",
		"password": "SuperSecure99!",
	}, nil)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on repeat setup init, got %d %s", rec.Code, rec.Body.String())
	}

	// Admin stats accessible to admin
	rec = doJSON(h, "GET", "/api/admin/stats", nil, setupCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/stats failed for admin: %d %s", rec.Code, rec.Body.String())
	}
	var adminStats map[string]int
	_ = json.Unmarshal(rec.Body.Bytes(), &adminStats)
	if adminStats["total_users"] != 1 || adminStats["active_users"] != 1 || adminStats["total_projects"] < 1 {
		t.Fatalf("unexpected admin stats: %+v", adminStats)
	}

	// 5. Regular 负责人 (is_admin: false, even if granted team:manage permission) gets 403 on all admin routes
	rec = doJSON(h, "POST", "/api/users", map[string]string{
		"username": "team_lead", "name": "组长", "role": "负责人", "student_id": "20269001",
	}, setupCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create 负责人 failed: %d %s", rec.Code, rec.Body.String())
	}
	var leadResp struct{ User store.User }
	_ = json.Unmarshal(rec.Body.Bytes(), &leadResp)
	if leadResp.User.IsAdmin {
		t.Fatalf("expected 负责人 is_admin=false")
	}
	// Grant legacy team:manage permission without is_admin to verify strict IsAdmin check
	if rec := doJSON(h, "PUT", fmt.Sprintf("/api/users/%d", leadResp.User.ID), map[string]any{
		"permissions": []string{"team:manage"},
	}, setupCookie); rec.Code != http.StatusOK {
		t.Fatalf("grant legacy permission failed: %d %s", rec.Code, rec.Body.String())
	}

	leadCookie := loginCookie(t, h, "team_lead", "tb@20269001")
	rec = doJSON(h, "POST", "/api/users/change-password", map[string]string{
		"old_password": "tb@20269001", "new_password": "LeadStrongPass!1",
	}, leadCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("lead change password failed: %d %s", rec.Code, rec.Body.String())
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			leadCookie = c
		}
	}

	adminOnlyEndpoints := []struct {
		method string
		path   string
		body   any
	}{
		{"POST", "/api/flows/templates", map[string]any{"name": "越权模板"}},
		{"GET", "/api/automations", nil},
		{"GET", "/api/webhooks", nil},
		{"GET", "/api/audit", nil},
		{"POST", "/api/projects", map[string]any{"name": "越权空间", "key_code": "NOPE"}},
		{"GET", "/api/admin/stats", nil},
		{"GET", "/api/users", nil},
	}
	for _, ep := range adminOnlyEndpoints {
		if rec := doJSON(h, ep.method, ep.path, ep.body, leadCookie); rec.Code != http.StatusForbidden {
			t.Fatalf("%s %s expected 403 for 负责人 (is_admin=false), got %d %s", ep.method, ep.path, rec.Code, rec.Body.String())
		}
	}

	// Normal workspace endpoints remain accessible to 负责人
	for _, path := range []string{"/api/users?purpose=assignee", "/api/projects", "/api/flows/templates"} {
		if rec := doJSON(h, "GET", path, nil, leadCookie); rec.Code != http.StatusOK {
			t.Fatalf("GET %s expected 200 for 负责人, got %d %s", path, rec.Code, rec.Body.String())
		}
	}
}

func TestAdminBackupFlow(t *testing.T) {
	_, h, _ := newTestServer(t)
	adminCookie := loginCookie(t, h, "admin", "admin123456")

	// Create a non-admin member
	rec := doJSON(h, "POST", "/api/users", map[string]string{
		"username": "member_bk", "name": "普通成员", "role": "成员", "student_id": "20268801",
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create member failed: %d %s", rec.Code, rec.Body.String())
	}
	memberCookie := loginCookie(t, h, "member_bk", "tb@20268801")
	rec = doJSON(h, "POST", "/api/users/change-password", map[string]string{
		"old_password": "tb@20268801", "new_password": "MemberPass!123",
	}, memberCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("member change password failed: %d %s", rec.Code, rec.Body.String())
	}
	for _, c := range rec.Result().Cookies() {
		if c.Name == auth.SessionCookieName {
			memberCookie = c
		}
	}

	// Non-admin user gets 403 on /api/admin/backups
	for _, ep := range []struct {
		method string
		path   string
	}{
		{"GET", "/api/admin/backups"},
		{"POST", "/api/admin/backups"},
		{"GET", "/api/admin/backups/teamboard-test.db/download"},
		{"DELETE", "/api/admin/backups/teamboard-test.db"},
	} {
		if rec := doJSON(h, ep.method, ep.path, nil, memberCookie); rec.Code != http.StatusForbidden {
			t.Fatalf("%s %s expected 403 for non-admin, got %d %s", ep.method, ep.path, rec.Code, rec.Body.String())
		}
	}

	// 1. Admin GET /api/admin/backups -> 200, supported: true
	rec = doJSON(h, "GET", "/api/admin/backups", nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/backups failed: %d %s", rec.Code, rec.Body.String())
	}
	var listResp struct {
		Supported     bool              `json:"supported"`
		Driver        string            `json:"driver"`
		Enabled       bool              `json:"enabled"`
		IntervalHours int               `json:"interval_hours"`
		RetainDays    int               `json:"retain_days"`
		Dir           string            `json:"dir"`
		Items         []backup.FileInfo `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("unmarshal listResp: %v", err)
	}
	if !listResp.Supported || listResp.Driver != "sqlite" || !listResp.Enabled || listResp.IntervalHours != 24 || listResp.RetainDays != 14 {
		t.Fatalf("unexpected backup status: %+v", listResp)
	}
	if len(listResp.Items) != 0 {
		t.Fatalf("expected 0 initial backups, got %d", len(listResp.Items))
	}

	// 2. Admin POST /api/admin/backups -> 201
	rec = doJSON(h, "POST", "/api/admin/backups", nil, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/admin/backups failed: %d %s", rec.Code, rec.Body.String())
	}
	var created backup.FileInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("unmarshal created backup: %v", err)
	}
	if !strings.HasPrefix(created.Name, "teamboard-") || !strings.HasSuffix(created.Name, ".db") || created.Size <= 0 || created.CreatedAt == "" {
		t.Fatalf("unexpected created backup info: %+v", created)
	}

	// List now includes created backup
	rec = doJSON(h, "GET", "/api/admin/backups", nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/backups after create failed: %d", rec.Code)
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &listResp)
	if len(listResp.Items) != 1 || listResp.Items[0].Name != created.Name {
		t.Fatalf("expected created backup in list, got %+v", listResp.Items)
	}

	// 3. Admin GET /api/admin/backups/{name}/download -> 200, SQLite header
	rec = doJSON(h, "GET", "/api/admin/backups/"+created.Name+"/download", nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("download backup failed: %d %s", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/octet-stream" {
		t.Fatalf("expected Content-Type application/octet-stream, got %q", ct)
	}
	if cd := rec.Header().Get("Content-Disposition"); !strings.Contains(cd, created.Name) {
		t.Fatalf("expected Content-Disposition with %q, got %q", created.Name, cd)
	}
	bodyBytes := rec.Body.Bytes()
	if len(bodyBytes) < 16 || !strings.HasPrefix(string(bodyBytes), "SQLite format 3") {
		t.Fatalf("expected valid SQLite file header, got len=%d prefix=%q", len(bodyBytes), string(bodyBytes[:min(16, len(bodyBytes))]))
	}

	// 4. Path traversal attempts -> 400 or 404
	for _, ep := range []struct {
		method string
		path   string
	}{
		{"GET", "/api/admin/backups/../etc/passwd/download"},
		{"GET", "/api/admin/backups/..%2Fetc%2Fpasswd/download"},
		{"GET", "/api/admin/backups/not-a-backup.txt/download"},
		{"DELETE", "/api/admin/backups/../etc/passwd"},
		{"DELETE", "/api/admin/backups/..%2Fetc%2Fpasswd"},
	} {
		rec = doJSON(h, ep.method, ep.path, nil, adminCookie)
		if rec.Code != http.StatusBadRequest && rec.Code != http.StatusNotFound {
			t.Fatalf("%s %s expected 400/404 for path traversal, got %d %s", ep.method, ep.path, rec.Code, rec.Body.String())
		}
	}

	// 5. Admin DELETE /api/admin/backups/{name} -> 200
	rec = doJSON(h, "DELETE", "/api/admin/backups/"+created.Name, nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE /api/admin/backups/%s failed: %d %s", created.Name, rec.Code, rec.Body.String())
	}
	var delResp map[string]string
	_ = json.Unmarshal(rec.Body.Bytes(), &delResp)
	if delResp["status"] != "success" || delResp["name"] != created.Name {
		t.Fatalf("unexpected delete response: %+v", delResp)
	}

	// Downloading deleted backup -> 404
	rec = doJSON(h, "GET", "/api/admin/backups/"+created.Name+"/download", nil, adminCookie)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d", rec.Code)
	}
}

func TestEdgeCasesCSVFormulaAndDisabledApprover(t *testing.T) {
	_, h, _ := newTestServer(t)
	adminCookie := loginCookie(t, h, "admin", "admin123456")

	// 1. CSV Formula Injection neutralization
	rec := doJSON(h, "POST", "/api/tasks", map[string]any{
		"title": "=CMD|' /C calc'!A0",
		"tags":  []string{"+SUM(1,2)", "-1+1", "@evil"},
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create formula task failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(h, "GET", "/api/export/csv", nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("export csv failed: %d", rec.Code)
	}
	csvBody := rec.Body.String()
	if strings.Contains(csvBody, ",=CMD|") || strings.Contains(csvBody, `,"=CMD|`) {
		t.Fatalf("CSV formula injection not neutralized in title: %s", csvBody)
	}
	if !strings.Contains(csvBody, "'=CMD|") {
		t.Fatalf("expected leading quote escape for formula title, got: %s", csvBody)
	}

	// 2. Create two members: applicant & approver
	createActiveUser := func(username, name, sid string) (int64, *http.Cookie) {
		r := doJSON(h, "POST", "/api/users", map[string]string{
			"username": username, "name": name, "role": "成员", "student_id": sid,
		}, adminCookie)
		if r.Code != http.StatusCreated {
			t.Fatalf("create user %s failed: %d %s", username, r.Code, r.Body.String())
		}
		var uResp struct {
			User struct {
				ID int64 `json:"id"`
			} `json:"user"`
		}
		_ = json.Unmarshal(r.Body.Bytes(), &uResp)
		c := loginCookie(t, h, username, "tb@"+sid)
		r = doJSON(h, "POST", "/api/users/change-password", map[string]string{
			"old_password": "tb@" + sid, "new_password": "StrongUser!123",
		}, c)
		if r.Code != http.StatusOK {
			t.Fatalf("change pwd failed: %d", r.Code)
		}
		for _, ck := range r.Result().Cookies() {
			if ck.Name == auth.SessionCookieName {
				c = ck
			}
		}
		return uResp.User.ID, c
	}

	_, applicantCookie := createActiveUser("edge_app", "发起人", "20269901")
	approverID, approverCookie := createActiveUser("edge_appr", "审批人", "20269902")

	// Find a custom template
	rec = doJSON(h, "GET", "/api/flows/templates", nil, applicantCookie)
	var tplResp struct {
		Items []struct {
			ID           int64  `json:"id"`
			ApprovalMode string `json:"approval_mode"`
		} `json:"items"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &tplResp)
	var customTplID int64
	for _, tpl := range tplResp.Items {
		if tpl.ApprovalMode != "fixed" {
			customTplID = tpl.ID
			break
		}
	}
	if customTplID == 0 {
		t.Fatal("no custom template found")
	}

	// Create flow assigned to active approver
	rec = doJSON(h, "POST", "/api/flows/instances", map[string]any{
		"template_id":  customTplID,
		"approver_ids": []int64{approverID},
		"form_data":    map[string]any{"title": "Mid-flight disable test"},
	}, applicantCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create flow failed: %d %s", rec.Code, rec.Body.String())
	}
	var flowResp struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &flowResp)

	// While approver is still active, admin cannot override
	if rec := doJSON(h, "POST", fmt.Sprintf("/api/flows/instances/%d/approve", flowResp.ID), map[string]string{"comment": "early"}, adminCookie); rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when approver is still active, got %d %s", rec.Code, rec.Body.String())
	}

	// Disable approver mid-flight
	if rec := doJSON(h, "PUT", fmt.Sprintf("/api/users/%d", approverID), map[string]any{"is_active": false}, adminCookie); rec.Code != http.StatusOK {
		t.Fatalf("disable approver failed: %d %s", rec.Code, rec.Body.String())
	}

	// Disabled approver's session is immediately invalid
	if rec := doJSON(h, "GET", "/api/tasks", nil, approverCookie); rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for disabled user, got %d", rec.Code)
	}

	// New flow assigned to disabled approver is rejected
	if rec := doJSON(h, "POST", "/api/flows/instances", map[string]any{
		"template_id":  customTplID,
		"approver_ids": []int64{approverID},
		"form_data":    map[string]any{"title": "Should fail"},
	}, applicantCookie); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 when assigning disabled approver, got %d %s", rec.Code, rec.Body.String())
	}

	// Admin can now step in and approve the stuck flow
	rec = doJSON(h, "POST", fmt.Sprintf("/api/flows/instances/%d/approve", flowResp.ID), map[string]string{"comment": "接管审批"}, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin fallback on disabled approver, got %d %s", rec.Code, rec.Body.String())
	}
	var approvedDetail struct {
		Status string `json:"status"`
		Remark string `json:"remark"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &approvedDetail)
	if approvedDetail.Status != "approved" || !strings.Contains(approvedDetail.Remark, "[管理员代处理]") {
		t.Fatalf("unexpected fallback result: %+v", approvedDetail)
	}
}
