package ops

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"teamboard/internal/config"
	"teamboard/internal/store"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		cur  string
		lat  string
		want int
	}{
		{"0.3.2", "v0.4.0", -1},
		{"v0.4.0", "v0.4.0", 0},
		{"0.4.0", "v0.4.0", 0},
		{"v0.4.0-rc1", "v0.4.0", -1},
		{"v0.4.0", "v0.4.0-rc1", 1},
		{"v0.4.0-rc1", "v0.4.0-rc2", -1},
		{"v1.0.0", "v0.9.9", 1},
	}
	for _, tc := range cases {
		if got := CompareVersions(tc.cur, tc.lat); got != tc.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", tc.cur, tc.lat, got, tc.want)
		}
	}
}

func TestUpdaterCheckAndDownloadAndApply(t *testing.T) {
	newBin := []byte("new-teamboard-binary-v0.4.0-payload")
	sum := sha256.Sum256(newBin)
	goodHex := hex.EncodeToString(sum[:])

	assetName := expectedBinaryAssetName("v0.4.0", runtime.GOOS, runtime.GOARCH)
	var sumsPayload atomic.Value
	sumsPayload.Store(fmt.Sprintf("%s  %s\n", goodHex, assetName))

	var releaseHits atomic.Int32
	var ts *httptest.Server
	ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/fan-67/teamboard/releases/latest", "/repos/fan-67/teamboard/releases/tags/v0.4.0":
			releaseHits.Add(1)
			rel := githubRelease{
				TagName:     "v0.4.0",
				HTMLURL:     ts.URL + "/releases/v0.4.0",
				Body:        "Release notes v0.4.0",
				PublishedAt: "2026-12-26T00:00:00Z",
				Assets: []githubReleaseAsset{
					{Name: assetName, BrowserDownloadURL: ts.URL + "/dl/" + assetName},
					{Name: "SHA256SUMS.txt", BrowserDownloadURL: ts.URL + "/dl/SHA256SUMS.txt"},
				},
			}
			_ = json.NewEncoder(w).Encode(rel)
		case "/dl/" + assetName:
			_, _ = w.Write(newBin)
		case "/dl/SHA256SUMS.txt":
			_, _ = w.Write([]byte(sumsPayload.Load().(string)))
		default:
			http.NotFound(w, r)
		}
	}))
	defer ts.Close()

	ctx := context.Background()

	// 1. Disabled updater makes zero HTTP requests.
	disabledUp := NewUpdater("fan-67/teamboard", "0.3.2", false)
	disabledUp.APIBaseURL = ts.URL
	info := disabledUp.CheckLatest(ctx, true)
	if info.Enabled || releaseHits.Load() != 0 {
		t.Fatalf("expected disabled updater with 0 hits, got info=%+v hits=%d", info, releaseHits.Load())
	}

	// 2. Enabled CheckLatest caches and force=true refreshes.
	up := NewUpdater("fan-67/teamboard", "0.3.2", true)
	up.APIBaseURL = ts.URL
	up.HTTPClient = ts.Client()

	info = up.CheckLatest(ctx, false)
	if info.Error != "" || !info.UpdateAvailable || info.LatestVersion != "v0.4.0" || info.AssetName != assetName {
		t.Fatalf("unexpected CheckLatest info: %+v", info)
	}
	_ = up.CheckLatest(ctx, false)
	if releaseHits.Load() != 1 {
		t.Fatalf("expected cached CheckLatest (1 hit), got %d", releaseHits.Load())
	}
	_ = up.CheckLatest(ctx, true)
	if releaseHits.Load() != 2 {
		t.Fatalf("expected forced CheckLatest (2 hits), got %d", releaseHits.Load())
	}

	// 3. DryRun does not modify disk or run PreBackupFn.
	execDir := t.TempDir()
	execPath := filepath.Join(execDir, "teamboard")
	origBin := []byte("old-binary-v0.3.2")
	if err := os.WriteFile(execPath, origBin, 0o755); err != nil {
		t.Fatalf("write orig binary: %v", err)
	}

	preBackupCalled := false
	res, err := up.DownloadAndApply(ctx, UpgradeOptions{
		DryRun:   true,
		ExecPath: execPath,
		PreBackupFn: func(context.Context) error {
			preBackupCalled = true
			return nil
		},
	})
	if err != nil || !res.DryRun || res.SHA256 != goodHex || preBackupCalled {
		t.Fatalf("unexpected dry-run result: res=%+v err=%v preBackupCalled=%v", res, err, preBackupCalled)
	}

	// 4. SHA256 mismatch aborts without modifying binary or leaving temp files.
	sumsPayload.Store(strings.Repeat("0", 64) + "  " + assetName + "\n")
	if _, err := up.DownloadAndApply(ctx, UpgradeOptions{ExecPath: execPath}); err == nil || !strings.Contains(err.Error(), "sha256 mismatch") {
		t.Fatalf("expected sha256 mismatch error, got %v", err)
	}
	gotOrig, _ := os.ReadFile(execPath)
	if !bytes.Equal(gotOrig, origBin) {
		t.Fatalf("expected original binary untouched after checksum mismatch")
	}
	entries, _ := os.ReadDir(execDir)
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".teamboard-upgrade-") {
			t.Fatalf("temp file left behind after checksum mismatch: %s", e.Name())
		}
	}

	// 5. Valid checksum runs PreBackupFn and replaces binary atomically.
	sumsPayload.Store(fmt.Sprintf("%s  %s\n", goodHex, assetName))
	res, err = up.DownloadAndApply(ctx, UpgradeOptions{
		ExecPath: execPath,
		PreBackupFn: func(context.Context) error {
			preBackupCalled = true
			return nil
		},
	})
	if err != nil || !res.Applied || !preBackupCalled || res.SHA256 != goodHex {
		t.Fatalf("expected successful upgrade, got res=%+v err=%v preBackupCalled=%v", res, err, preBackupCalled)
	}
	gotNew, _ := os.ReadFile(execPath)
	if !bytes.Equal(gotNew, newBin) {
		t.Fatalf("binary not replaced cleanly: got %q want %q", gotNew, newBin)
	}

	// 6. Already up-to-date when current >= latest.
	upNow := NewUpdater("fan-67/teamboard", "0.4.0", true)
	upNow.APIBaseURL = ts.URL
	upNow.HTTPClient = ts.Client()
	res, err = upNow.DownloadAndApply(ctx, UpgradeOptions{ExecPath: execPath})
	if err != nil || !res.AlreadyUpToDate || res.Applied {
		t.Fatalf("expected AlreadyUpToDate, got res=%+v err=%v", res, err)
	}
}

func TestLogBufferAndRedaction(t *testing.T) {
	buf := NewLogBuffer(3)
	var primary bytes.Buffer
	primaryHandler := slog.NewJSONHandler(&primary, &slog.HandlerOptions{Level: slog.LevelDebug})
	logger := slog.New(NewTeeHandler(primaryHandler, buf))

	logger.Info("ordinary request", "path", "/api/tasks")
	logger.Info("backup completed", "dest", "backups/b1.db", "secret_token", "super-secret-1")
	logger.Warn("database warning",
		"database_url", "postgres://u:pass@host/db",
		"nested", slog.GroupValue(
			slog.String("api_key", "k-123"),
			slog.String("cookie_val", "c-456"),
			slog.String("safe", "ok"),
		),
	)
	logger.Error("auth failure", "password", "hunter2", "auth_header", "Bearer abc", "dsn", "sqlite://x")
	logger.Info("teamboard server listening", "addr", "127.0.0.1:8000")

	// Primary should receive all 5 records including ordinary request.
	if lines := strings.Count(strings.TrimSpace(primary.String()), "\n") + 1; lines != 5 {
		t.Fatalf("expected 5 records in primary handler, got %d", lines)
	}

	// Buffer capacity 3 should wrap around and keep newest 3 in newest-first order.
	entries := buf.Entries(10)
	if len(entries) != 3 {
		t.Fatalf("expected 3 buffered entries after wrap-around, got %d", len(entries))
	}
	if entries[0].Msg != "teamboard server listening" || entries[1].Msg != "auth failure" || entries[2].Msg != "database warning" {
		t.Fatalf("unexpected newest-first order: %+v", entries)
	}

	// Verify strict redaction across top-level and nested attributes.
	errEntry := entries[1]
	for _, k := range []string{"password", "auth_header", "dsn"} {
		if errEntry.Attrs[k] != "***" {
			t.Fatalf("expected redacted %s='***', got %v", k, errEntry.Attrs[k])
		}
	}
	warnEntry := entries[2]
	if warnEntry.Attrs["database_url"] != "***" {
		t.Fatalf("expected redacted database_url, got %v", warnEntry.Attrs["database_url"])
	}
	nested, ok := warnEntry.Attrs["nested"].(map[string]any)
	if !ok {
		t.Fatalf("expected nested map, got %T", warnEntry.Attrs["nested"])
	}
	if nested["api_key"] != "***" || nested["cookie_val"] != "***" || nested["safe"] != "ok" {
		t.Fatalf("unexpected nested redaction: %+v", nested)
	}
}

func TestRestoreSQLite(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()
	srcDBPath := filepath.Join(tmpDir, "source.db")
	snapPath := filepath.Join(tmpDir, "snapshot.db")
	targetDBPath := filepath.Join(tmpDir, "target.db")

	st, err := store.Open(ctx, store.Config{Driver: "sqlite", SQLitePath: srcDBPath, SQLiteReadConns: 2})
	if err != nil {
		t.Fatalf("open source store: %v", err)
	}
	if _, err := st.CreateUser(ctx, &store.User{
		Username:     "restored_admin",
		Name:         "Restored Admin",
		Role:         "管理员",
		PasswordHash: "hash",
		IsAdmin:      true,
		IsActive:     true,
	}); err != nil {
		t.Fatalf("seed source user: %v", err)
	}
	if err := st.Backup(ctx, snapPath); err != nil {
		t.Fatalf("backup snapshot: %v", err)
	}
	_ = st.Close()

	// Create existing target DB with stale content.
	oldBytes := []byte("old-target-db-bytes")
	if err := os.WriteFile(targetDBPath, oldBytes, 0o644); err != nil {
		t.Fatalf("write old target db: %v", err)
	}

	// Reject corrupted snapshot without overwriting target.
	badSnap := filepath.Join(tmpDir, "corrupt.db")
	if err := os.WriteFile(badSnap, []byte(strings.Repeat("not-sqlite-", 20)), 0o644); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}
	if _, err := RestoreSQLite(ctx, badSnap, targetDBPath); err == nil {
		t.Fatalf("expected error restoring corrupted snapshot")
	}
	gotAfterReject, _ := os.ReadFile(targetDBPath)
	if !bytes.Equal(gotAfterReject, oldBytes) {
		t.Fatalf("target DB modified on rejected restore")
	}

	// Valid restore creates .pre-restore backup and replaces target DB cleanly.
	res, err := RestoreSQLite(ctx, snapPath, targetDBPath)
	if err != nil {
		t.Fatalf("RestoreSQLite failed: %v", err)
	}
	if res.PreRestoreBackup == "" || res.BytesRestored < 100 {
		t.Fatalf("unexpected RestoreResult: %+v", res)
	}
	bakBytes, err := os.ReadFile(res.PreRestoreBackup)
	if err != nil || !bytes.Equal(bakBytes, oldBytes) {
		t.Fatalf("expected .pre-restore backup with old contents, err=%v", err)
	}

	restoredStore, err := store.Open(ctx, store.Config{Driver: "sqlite", SQLitePath: targetDBPath, SQLiteReadConns: 2})
	if err != nil {
		t.Fatalf("open restored db: %v", err)
	}
	defer func() { _ = restoredStore.Close() }()
	u, err := restoredStore.GetUserByUsername(ctx, "restored_admin")
	if err != nil || u.Name != "Restored Admin" {
		t.Fatalf("expected restored user in target db, got %+v (err=%v)", u, err)
	}
}

func TestCollectDiagnostics(t *testing.T) {
	ctx := context.Background()
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "diag.db")
	st, err := store.Open(ctx, store.Config{Driver: "sqlite", SQLitePath: dbPath, SQLiteReadConns: 2})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer func() { _ = st.Close() }()

	cfg := config.Config{
		AppEnv:           "development",
		DBDriver:         "sqlite",
		SQLiteDBPath:     dbPath,
		BackupEnabled:    true,
		BackupDir:        filepath.Join(tmpDir, "backups"),
		BackupRetainDays: 14,
		UploadDir:        filepath.Join(tmpDir, "uploads"),
	}
	diag := CollectDiagnostics(ctx, DiagnosticsInput{
		Version:    "0.3.2",
		Cfg:        cfg,
		Store:      st,
		SSEClients: 3,
		StartedAt:  time.Now().Add(-5 * time.Second),
	})
	if diag.Version != "0.3.2" || diag.SSEClients != 3 || diag.DBSizeBytes <= 0 || len(diag.Checks) != 6 {
		t.Fatalf("unexpected diagnostics: %+v", diag)
	}
}
