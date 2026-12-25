package httpapi

import (
	"context"
	"errors"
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
	// Settings smoke check
	reviewReq, err := st.GetSetting(ctx, "task_review_required")
	if err != nil || reviewReq != "true" {
		t.Fatalf("expected default task_review_required='true' on postgres, got %q (err=%v)", reviewReq, err)
	}
	if err := st.SetSetting(ctx, "task_review_required", "false"); err != nil {
		t.Fatalf("set setting on postgres failed: %v", err)
	}
	if v, err := st.GetSetting(ctx, "task_review_required"); err != nil || v != "false" {
		t.Fatalf("expected updated task_review_required='false', got %q (err=%v)", v, err)
	}
	_ = st.SetSetting(ctx, "task_review_required", "true")

	// Milestone CRUD + task review CAS + unlink smoke check
	ms, err := st.CreateMilestone(ctx, &store.Milestone{
		ProjectID:   1,
		Title:       "PG Smoke Milestone",
		Description: "Verify PG 17 milestones",
		DueDate:     time.Now().AddDate(0, 0, 7).Format("2006-01-02"),
		Status:      "open",
		CreatorID:   &u.ID,
	})
	if err != nil || ms.ID < 1 {
		t.Fatalf("create milestone on postgres failed: %v", err)
	}
	msList, err := st.ListMilestones(ctx, 1)
	if err != nil || len(msList) == 0 {
		t.Fatalf("list milestones on postgres failed: len=%d err=%v", len(msList), err)
	}

	task, err := st.CreateTask(ctx, &store.Task{
		ProjectID:   1,
		MilestoneID: &ms.ID,
		Title:       "PG task smoke",
		Priority:    "high",
		Status:      "review",
		Progress:    95,
		Source:      "manual",
		CreatorID:   u.ID,
	})
	if err != nil || task.ID < 1 {
		t.Fatalf("create task on postgres failed: %v", err)
	}

	now := time.Now().UTC().Format(time.RFC3339)
	reviewed, err := st.UpdateTaskReviewState(ctx, task.ID, "done", "PG smoke approved", &u.ID, now, 100)
	if err != nil || reviewed.Status != "done" || reviewed.Progress != 100 || reviewed.ReviewedBy == nil || *reviewed.ReviewedBy != u.ID {
		t.Fatalf("review transition review->done on postgres failed: %+v (err=%v)", reviewed, err)
	}
	if _, casErr := st.UpdateTaskReviewState(ctx, task.ID, "doing", "late reject", &u.ID, now, 50); !errors.Is(casErr, store.ErrInvalidState) {
		t.Fatalf("expected ErrInvalidState on stale review transition, got %v", casErr)
	}

	if err := st.DeleteMilestone(ctx, ms.ID); err != nil {
		t.Fatalf("delete milestone on postgres failed: %v", err)
	}
	unlinked, err := st.GetTask(ctx, task.ID)
	if err != nil || unlinked.MilestoneID != nil {
		t.Fatalf("expected task unlinked after milestone delete on postgres, got %+v (err=%v)", unlinked, err)
	}

	if err := st.SoftDeleteTask(ctx, task.ID); err != nil {
		t.Fatalf("soft delete task on postgres failed: %v", err)
	}
	t.Logf("POSTGRES_SMOKE_OK driver=%s templates=%d user_id=%d task_id=%d", st.Driver(), len(templates), u.ID, task.ID)
}
