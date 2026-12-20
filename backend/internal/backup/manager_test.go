package backup

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"teamboard/internal/store"
)

func TestManagerRunPruneListAndResolve(t *testing.T) {
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "app.db")
	st, err := store.Open(context.Background(), store.Config{
		Driver:          "sqlite",
		SQLitePath:      dbPath,
		SQLiteReadConns: 2,
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	backupDir := filepath.Join(tmp, "backups")
	mgr := &Manager{
		Store:         st,
		Dir:           backupDir,
		Enabled:       true,
		IntervalHours: 24,
		RetainDays:    7,
		Logger:        slog.New(slog.NewTextHandler(io.Discard, nil)),
	}

	if !mgr.Supported() {
		t.Fatalf("expected sqlite backup to be supported")
	}

	// Empty dir before first run returns empty slice
	items, err := mgr.List()
	if err != nil || len(items) != 0 {
		t.Fatalf("expected empty list, got items=%v err=%v", items, err)
	}

	// Seed an expired backup file and an unrelated file
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	expiredPath := filepath.Join(backupDir, "teamboard-20200101-000000.db")
	if err := os.WriteFile(expiredPath, []byte("old"), 0o644); err != nil {
		t.Fatalf("write expired: %v", err)
	}
	oldTime := time.Now().AddDate(0, 0, -10)
	if err := os.Chtimes(expiredPath, oldTime, oldTime); err != nil {
		t.Fatalf("chtimes: %v", err)
	}
	keepOther := filepath.Join(backupDir, "notes.txt")
	if err := os.WriteFile(keepOther, []byte("keep"), 0o644); err != nil {
		t.Fatalf("write notes: %v", err)
	}

	// Run two backups within the same second to test collision handling & pruning
	info1, err := mgr.RunNow(context.Background())
	if err != nil {
		t.Fatalf("RunNow 1: %v", err)
	}
	info2, err := mgr.RunNow(context.Background())
	if err != nil {
		t.Fatalf("RunNow 2: %v", err)
	}
	if info1.Name == info2.Name {
		t.Fatalf("expected unique backup names on collision, both got %s", info1.Name)
	}

	// Expired backup should have been pruned; unrelated file untouched
	if _, err := os.Stat(expiredPath); !os.IsNotExist(err) {
		t.Fatalf("expected expired backup %s to be pruned", expiredPath)
	}
	if _, err := os.Stat(keepOther); err != nil {
		t.Fatalf("expected unrelated file %s to remain: %v", keepOther, err)
	}

	// List should return the 2 fresh backups sorted newest-first
	items, err = mgr.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(items) != 2 {
		t.Fatalf("expected 2 backups, got %d (%+v)", len(items), items)
	}

	// Path traversal checks
	for _, bad := range []string{"", "../etc/passwd", `..\secret.db`, "other.db", "teamboard-bad.txt", "sub/teamboard-1.db"} {
		if _, err := mgr.ResolvePath(bad); err == nil {
			t.Fatalf("expected ResolvePath(%q) to fail", bad)
		}
	}

	// Delete one
	if err := mgr.Delete(info1.Name); err != nil {
		t.Fatalf("Delete(%s): %v", info1.Name, err)
	}
	if _, err := mgr.ResolvePath(info1.Name); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}
