package main

import (
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"testing"

	"teamboard/internal/store"
)

func TestSeedDemoDataIdempotent(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "demo.db")
	st, err := store.Open(ctx, store.Config{
		Driver:          "sqlite",
		SQLitePath:      dbPath,
		SQLiteReadConns: 2,
	})
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	defer func() { _ = st.Close() }()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	if err := seedDemoData(ctx, st, logger); err != nil {
		t.Fatalf("first seedDemoData failed: %v", err)
	}
	users1, err := st.CountUsers(ctx)
	if err != nil || users1 != 4 {
		t.Fatalf("expected 4 demo users, got %d (err=%v)", users1, err)
	}
	tasks1, err := st.ListTasks(ctx, 0)
	if err != nil || len(tasks1) < 6 {
		t.Fatalf("expected >=6 demo tasks, got %d (err=%v)", len(tasks1), err)
	}

	// Second call must be a strict no-op
	if err := seedDemoData(ctx, st, logger); err != nil {
		t.Fatalf("second seedDemoData failed: %v", err)
	}
	users2, _ := st.CountUsers(ctx)
	tasks2, _ := st.ListTasks(ctx, 0)
	if users2 != users1 || len(tasks2) != len(tasks1) {
		t.Fatalf("seedDemoData not idempotent: users %d->%d, tasks %d->%d", users1, users2, len(tasks1), len(tasks2))
	}
}
