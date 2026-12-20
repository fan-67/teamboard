package httpapi

import (
	"context"
	"os"
	"testing"
	"time"

	"teamboard/internal/auth"
	"teamboard/internal/store"
)

// TestPostgresSmoke runs only when TEST_DATABASE_URL is provided (e.g. in CI).
func TestPostgresSmoke(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping PostgreSQL smoke test")
	}
	ctx := context.Background()
	st, err := store.Open(ctx, store.Config{
		Driver:      "postgres",
		DatabaseURL: dsn,
		PGMaxConns:  8,
	})
	if err != nil {
		t.Fatalf("open postgres: %v", err)
	}
	defer func() { _ = st.Close() }()

	if err := st.Ping(ctx); err != nil {
		t.Fatalf("ping postgres: %v", err)
	}
	templates, err := st.ListFlowTemplates(ctx)
	if err != nil || len(templates) < 6 {
		t.Fatalf("expected >=6 seeded flow templates on postgres, got %d (err=%v)", len(templates), err)
	}
	hash, _ := auth.HashPassword("pg-smoke-pass")
	uname := "pg_smoke_" + time.Now().Format("150405000")
	u, err := st.CreateUser(ctx, &store.User{
		Username:     uname,
		Name:         "PG Smoke",
		Role:         "管理员",
		Initials:     "PG",
		IsAdmin:      true,
		Permissions:  []string{"team:manage"},
		PasswordHash: hash,
		IsActive:     true,
	})
	if err != nil {
		t.Fatalf("create user on postgres: %v", err)
	}
	task, err := st.CreateTask(ctx, &store.Task{
		Title:     "PG task smoke",
		Priority:  "high",
		Status:    "todo",
		Source:    "manual",
		CreatorID: u.ID,
	})
	if err != nil || task.ID < 1 {
		t.Fatalf("create task on postgres failed: %v", err)
	}
	if err := st.SoftDeleteTask(ctx, task.ID); err != nil {
		t.Fatalf("soft delete task on postgres failed: %v", err)
	}
	t.Logf("POSTGRES_SMOKE_OK driver=%s templates=%d user_id=%d task_id=%d", st.Driver(), len(templates), u.ID, task.ID)
}
