package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"teamboard/internal/ops"
)

func TestAdminSystemOpsAPI(t *testing.T) {
	srv, h, _ := newTestServer(t)
	adminCookie := loginCookie(t, h, "admin", "admin123456")

	_, memberCookie := createUserWithRole(t, h, adminCookie, "ops_mem", "普通成员", "成员", "20260501")
	_, leadCookie := createUserWithRole(t, h, adminCookie, "ops_lead", "负责人", "负责人", "20260502")

	// Configure hermetic updater & log buffer on test server.
	var ts *httptest.Server
	ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/fan-67/teamboard/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":     "v0.4.0",
				"html_url":     ts.URL + "/releases/v0.4.0",
				"body":         "Ops release",
				"published_at": "2026-12-26T00:00:00Z",
				"assets":       []any{},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	srv.Updater = ops.NewUpdater("fan-67/teamboard", Version, true)
	srv.Updater.APIBaseURL = ts.URL
	srv.Updater.HTTPClient = ts.Client()

	// Seed a backup file so storage stats > 0.
	_ = os.MkdirAll(srv.Cfg.BackupDir, 0o755)
	_ = os.WriteFile(filepath.Join(srv.Cfg.BackupDir, "teamboard-test.db"), []byte("12345"), 0o644)

	// Log a sanitized warning into srv.LogBuf.
	logger := slog.New(ops.NewTeeHandler(slog.NewTextHandler(os.Stdout, nil), srv.LogBuf))
	logger.Warn("ops test warning", "secret_token", "should-be-masked")

	// 1. RBAC: member and non-admin lead receive 403.
	for _, ck := range []*http.Cookie{memberCookie, leadCookie} {
		if rec := doJSON(h, "GET", "/api/admin/system", nil, ck); rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for non-admin GET /api/admin/system, got %d %s", rec.Code, rec.Body.String())
		}
		if rec := doJSON(h, "POST", "/api/admin/system/check-update", nil, ck); rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for non-admin POST /api/admin/system/check-update, got %d %s", rec.Code, rec.Body.String())
		}
	}

	// 2. Admin GET /api/admin/system -> 200 with diagnostics, update, and sanitized logs.
	rec := doJSON(h, "GET", "/api/admin/system", nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/admin/system failed: %d %s", rec.Code, rec.Body.String())
	}
	var sysResp struct {
		Diagnostics ops.SystemDiagnostics `json:"diagnostics"`
		Update      ops.UpdateInfo        `json:"update"`
		Logs        []ops.LogEntry        `json:"logs"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &sysResp); err != nil {
		t.Fatalf("decode /api/admin/system response: %v", err)
	}
	if sysResp.Diagnostics.Version != Version || len(sysResp.Diagnostics.Checks) < 6 || sysResp.Diagnostics.BackupsCount != 1 {
		t.Fatalf("unexpected diagnostics payload: %+v", sysResp.Diagnostics)
	}
	if sysResp.Update.LatestVersion != "v0.4.0" || !sysResp.Update.UpdateAvailable {
		t.Fatalf("unexpected update payload: %+v", sysResp.Update)
	}
	if len(sysResp.Logs) != 1 || sysResp.Logs[0].Attrs["secret_token"] != "***" {
		t.Fatalf("unexpected sanitized logs: %+v", sysResp.Logs)
	}

	// 3. Admin POST /api/admin/system/check-update -> 200 with fresh UpdateInfo.
	rec = doJSON(h, "POST", "/api/admin/system/check-update", nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/admin/system/check-update failed: %d %s", rec.Code, rec.Body.String())
	}
	var updResp ops.UpdateInfo
	if err := json.Unmarshal(rec.Body.Bytes(), &updResp); err != nil {
		t.Fatalf("decode check-update response: %v", err)
	}
	if updResp.LatestVersion != "v0.4.0" || !updResp.UpdateAvailable || updResp.CheckedAt == "" {
		t.Fatalf("unexpected check-update response: %+v", updResp)
	}
}
