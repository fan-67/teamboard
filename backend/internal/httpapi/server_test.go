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
	bus.Subscribe("sse", sseBroker.HandleEvent)
	bus.Subscribe("notify", dispatcher.HandleEvent)

	srv := &Server{
		Cfg:   config.Config{AppEnv: "development", DBDriver: "sqlite", AllowPrivateWebhooks: allowPrivateWebhooks},
		Store: st,
		Auth: &auth.Manager{
			Store:      st,
			SessionTTL: 24 * time.Hour,
		},
		Limiter: auth.NewRateLimiter(5, 5*time.Minute),
		Bus:     bus,
		SSE:     sseBroker,
		Notify:  dispatcher,
		Webhook: webhookNotifier,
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
