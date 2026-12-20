package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sort"
	"sync"
	"testing"
	"time"

	"teamboard/internal/auth"
	"teamboard/internal/config"
	"teamboard/internal/store"
)

func newTestServer(t *testing.T) (*Server, http.Handler, store.Store) {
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
	})
	if err != nil {
		t.Fatalf("seed admin: %v", err)
	}

	srv := &Server{
		Cfg:   config.Config{AppEnv: "development", DBDriver: "sqlite"},
		Store: st,
		Auth: &auth.Manager{
			Store:      st,
			SessionTTL: 24 * time.Hour,
		},
		Limiter: auth.NewRateLimiter(5, 5*time.Minute),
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
