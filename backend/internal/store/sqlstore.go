package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// SQLStore is a shared database/sql implementation of Store parameterized by Dialect.
// It supports separate read and write pools (critical for lock-free SQLite concurrency).
type SQLStore struct {
	driver  string
	readDB  *sql.DB
	writeDB *sql.DB
	dialect Dialect
	dbPath  string // non-empty for SQLite backup
}

func (s *SQLStore) Driver() string { return s.driver }

func (s *SQLStore) Ping(ctx context.Context) error {
	if err := s.readDB.PingContext(ctx); err != nil {
		return err
	}
	return s.writeDB.PingContext(ctx)
}

func (s *SQLStore) Close() error {
	var err1, err2 error
	if s.readDB != nil && s.readDB != s.writeDB {
		err1 = s.readDB.Close()
	}
	if s.writeDB != nil {
		err2 = s.writeDB.Close()
	}
	return errors.Join(err1, err2)
}

func (s *SQLStore) Backup(ctx context.Context, destPath string) error {
	if s.driver != "sqlite" {
		return fmt.Errorf("online file backup is only supported for sqlite (for %s use native tools like pg_dump)", s.driver)
	}
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}
	escaped := strings.ReplaceAll(destPath, "'", "''")
	_, err := s.writeDB.ExecContext(ctx, fmt.Sprintf("VACUUM INTO '%s'", escaped))
	return err
}

func (s *SQLStore) Migrate(ctx context.Context) error {
	if _, err := s.writeDB.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TEXT NOT NULL
		)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	files, err := loadMigrations(s.driver)
	if err != nil {
		return err
	}

	for _, mf := range files {
		var exists int
		err := s.readDB.QueryRowContext(ctx, s.dialect.Rebind("SELECT 1 FROM schema_migrations WHERE version = ?"), mf.Version).Scan(&exists)
		if err == nil {
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("check migration %s: %w", mf.Version, err)
		}

		tx, err := s.writeDB.BeginTx(ctx, nil)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, mf.SQL); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("apply migration %s: %w", mf.Version, err)
		}
		now := time.Now().UTC().Format(time.RFC3339)
		if _, err := tx.ExecContext(ctx, s.dialect.Rebind("INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)"), mf.Version, now); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %s: %w", mf.Version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %s: %w", mf.Version, err)
		}
	}
	return nil
}

func (s *SQLStore) insertAndID(ctx context.Context, execer interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, query string, args ...any) (int64, error) {
	q, useReturning := s.dialect.InsertIDQuery(s.dialect.Rebind(query))
	if useReturning {
		var id int64
		if err := execer.QueryRowContext(ctx, q, args...).Scan(&id); err != nil {
			return 0, err
		}
		return id, nil
	}
	res, err := execer.ExecContext(ctx, q, args...)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func joinPerms(perms []string) string {
	seen := map[string]bool{}
	out := make([]string, 0, len(perms))
	for _, p := range perms {
		p = strings.TrimSpace(p)
		if p != "" && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	return strings.Join(out, ",")
}

func splitPerms(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func nullableID(p *int64) any {
	if p == nil || *p <= 0 {
		return nil
	}
	return *p
}

func toNullInt64Ptr(n sql.NullInt64) *int64 {
	if !n.Valid {
		return nil
	}
	v := n.Int64
	return &v
}

func encodeStringSlice(items []string) string {
	if len(items) == 0 {
		return "[]"
	}
	b, err := json.Marshal(items)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func decodeStringSlice(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return []string{}
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []string{}
	}
	return out
}

func encodeStringMap(m map[string]string) string {
	if len(m) == 0 {
		return "{}"
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func decodeStringMap(raw string) map[string]string {
	if strings.TrimSpace(raw) == "" {
		return map[string]string{}
	}
	var out map[string]string
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return map[string]string{}
	}
	return out
}

// --- Users ---

const userSelectCols = `id, username, name, role, team_role, college, joined_at, student_id, initials, is_admin, permissions, password_hash, must_change_password, is_active`

func scanUser(scanner interface{ Scan(...any) error }) (*User, error) {
	var u User
	var isAdmin, mustChange, isActive int
	var perms string
	err := scanner.Scan(
		&u.ID, &u.Username, &u.Name, &u.Role, &u.TeamRole, &u.College,
		&u.JoinedAt, &u.StudentID, &u.Initials, &isAdmin, &perms,
		&u.PasswordHash, &mustChange, &isActive,
	)
	if err != nil {
		return nil, err
	}
	u.IsAdmin = isAdmin != 0
	u.MustChangePassword = mustChange != 0
	u.IsActive = isActive != 0
	u.Permissions = splitPerms(perms)
	return &u, nil
}

func (s *SQLStore) CountUsers(ctx context.Context) (int, error) {
	var n int
	err := s.readDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM users").Scan(&n)
	return n, err
}

func (s *SQLStore) GetUserByID(ctx context.Context, id int64) (*User, error) {
	row := s.readDB.QueryRowContext(ctx, s.dialect.Rebind("SELECT "+userSelectCols+" FROM users WHERE id = ?"), id)
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

func (s *SQLStore) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	row := s.readDB.QueryRowContext(ctx, s.dialect.Rebind("SELECT "+userSelectCols+" FROM users WHERE username = ?"), username)
	u, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

func (s *SQLStore) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.readDB.QueryContext(ctx, "SELECT "+userSelectCols+" FROM users ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]User, 0)
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}

func (s *SQLStore) ListAssignees(ctx context.Context) ([]AssigneeSummary, error) {
	rows, err := s.readDB.QueryContext(ctx, "SELECT id, username, name, role, team_role, initials FROM users WHERE is_active = 1 ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AssigneeSummary, 0)
	for rows.Next() {
		var a AssigneeSummary
		if err := rows.Scan(&a.ID, &a.Username, &a.Name, &a.Role, &a.TeamRole, &a.Initials); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *SQLStore) CreateUser(ctx context.Context, u *User) (*User, error) {
	id, err := s.insertAndID(ctx, s.writeDB,
		`INSERT INTO users (username, name, role, team_role, college, joined_at, student_id, initials, is_admin, permissions, password_hash, must_change_password, is_active)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.Username, u.Name, u.Role, u.TeamRole, u.College, u.JoinedAt, u.StudentID, u.Initials,
		boolToInt(u.IsAdmin), joinPerms(u.Permissions), u.PasswordHash, boolToInt(u.MustChangePassword), boolToInt(u.IsActive),
	)
	if err != nil {
		if s.dialect.IsUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return s.GetUserByID(ctx, id)
}

func (s *SQLStore) UpdateUserPassword(ctx context.Context, id int64, passwordHash string, mustChange bool) error {
	res, err := s.writeDB.ExecContext(ctx,
		s.dialect.Rebind("UPDATE users SET password_hash = ?, must_change_password = ? WHERE id = ?"),
		passwordHash, boolToInt(mustChange), id,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) UpdateUserProfile(ctx context.Context, id int64, name, teamRole, college, initials string) (*User, error) {
	res, err := s.writeDB.ExecContext(ctx,
		s.dialect.Rebind("UPDATE users SET name = ?, team_role = ?, college = ?, initials = ? WHERE id = ?"),
		name, teamRole, college, initials, id,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetUserByID(ctx, id)
}

func (s *SQLStore) AdminUpdateUser(ctx context.Context, id int64, name, role, teamRole, college, studentID, initials string, isAdmin bool, permissions []string, isActive bool) (*User, error) {
	res, err := s.writeDB.ExecContext(ctx,
		s.dialect.Rebind(`
			UPDATE users
			SET name = ?, role = ?, team_role = ?, college = ?, student_id = ?, initials = ?, is_admin = ?, permissions = ?, is_active = ?
			WHERE id = ?`),
		name, role, teamRole, college, studentID, initials, boolToInt(isAdmin), joinPerms(permissions), boolToInt(isActive), id,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetUserByID(ctx, id)
}

// --- Sessions ---

func (s *SQLStore) CreateSession(ctx context.Context, sess Session) error {
	_, err := s.writeDB.ExecContext(ctx,
		s.dialect.Rebind("INSERT INTO sessions (token_hash, user_id, created_at, expires_at, last_seen_at) VALUES (?, ?, ?, ?, ?)"),
		sess.TokenHash, sess.UserID,
		sess.CreatedAt.UTC().Format(time.RFC3339),
		sess.ExpiresAt.UTC().Format(time.RFC3339),
		sess.LastSeenAt.UTC().Format(time.RFC3339),
	)
	return err
}

func (s *SQLStore) GetSessionUser(ctx context.Context, tokenHash string, now time.Time) (*User, *Session, error) {
	row := s.readDB.QueryRowContext(ctx, s.dialect.Rebind(`
		SELECT u.id, u.username, u.name, u.role, u.team_role, u.college, u.joined_at, u.student_id, u.initials,
		       u.is_admin, u.permissions, u.password_hash, u.must_change_password, u.is_active,
		       s.token_hash, s.user_id, s.created_at, s.expires_at, s.last_seen_at
		FROM sessions s
		JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ?`), tokenHash)

	var u User
	var isAdmin, mustChange, isActive int
	var perms, createdStr, expiresStr, lastSeenStr string
	var sess Session
	err := row.Scan(
		&u.ID, &u.Username, &u.Name, &u.Role, &u.TeamRole, &u.College, &u.JoinedAt, &u.StudentID, &u.Initials,
		&isAdmin, &perms, &u.PasswordHash, &mustChange, &isActive,
		&sess.TokenHash, &sess.UserID, &createdStr, &expiresStr, &lastSeenStr,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil, ErrNotFound
	}
	if err != nil {
		return nil, nil, err
	}
	sess.CreatedAt, _ = time.Parse(time.RFC3339, createdStr)
	sess.ExpiresAt, _ = time.Parse(time.RFC3339, expiresStr)
	sess.LastSeenAt, _ = time.Parse(time.RFC3339, lastSeenStr)
	if !sess.ExpiresAt.After(now.UTC()) || isActive == 0 {
		_ = s.DeleteSession(ctx, tokenHash)
		return nil, nil, ErrNotFound
	}
	u.IsAdmin = isAdmin != 0
	u.MustChangePassword = mustChange != 0
	u.IsActive = true
	u.Permissions = splitPerms(perms)
	return &u, &sess, nil
}

func (s *SQLStore) TouchSession(ctx context.Context, tokenHash string, now time.Time) error {
	_, err := s.writeDB.ExecContext(ctx,
		s.dialect.Rebind("UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?"),
		now.UTC().Format(time.RFC3339), tokenHash,
	)
	return err
}

func (s *SQLStore) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind("DELETE FROM sessions WHERE token_hash = ?"), tokenHash)
	return err
}

func (s *SQLStore) DeleteUserSessions(ctx context.Context, userID int64) error {
	_, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind("DELETE FROM sessions WHERE user_id = ?"), userID)
	return err
}

// --- Projects ---

const projectSelectCols = `id, name, key_code, description, color, is_archived, creator_id, created_at`

func scanProject(scanner interface{ Scan(...any) error }) (*Project, error) {
	var p Project
	var archived int
	var creatorID sql.NullInt64
	if err := scanner.Scan(&p.ID, &p.Name, &p.KeyCode, &p.Description, &p.Color, &archived, &creatorID, &p.CreatedAt); err != nil {
		return nil, err
	}
	p.IsArchived = archived != 0
	p.CreatorID = toNullInt64Ptr(creatorID)
	return &p, nil
}

func (s *SQLStore) ListProjects(ctx context.Context) ([]Project, error) {
	rows, err := s.readDB.QueryContext(ctx, "SELECT "+projectSelectCols+" FROM projects ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Project, 0)
	for rows.Next() {
		p, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (s *SQLStore) GetProject(ctx context.Context, id int64) (*Project, error) {
	row := s.readDB.QueryRowContext(ctx, s.dialect.Rebind("SELECT "+projectSelectCols+" FROM projects WHERE id = ?"), id)
	p, err := scanProject(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return p, err
}

func (s *SQLStore) CreateProject(ctx context.Context, p *Project) (*Project, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	color := p.Color
	if color == "" {
		color = "indigo"
	}
	id, err := s.insertAndID(ctx, s.writeDB,
		`INSERT INTO projects (name, key_code, description, color, is_archived, creator_id, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.Name, p.KeyCode, p.Description, color, boolToInt(p.IsArchived), nullableID(p.CreatorID), now,
	)
	if err != nil {
		if s.dialect.IsUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return s.GetProject(ctx, id)
}

func (s *SQLStore) UpdateProject(ctx context.Context, p *Project) (*Project, error) {
	color := p.Color
	if color == "" {
		color = "indigo"
	}
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(`
		UPDATE projects SET name = ?, key_code = ?, description = ?, color = ?, is_archived = ?
		WHERE id = ?`),
		p.Name, p.KeyCode, p.Description, color, boolToInt(p.IsArchived), p.ID,
	)
	if err != nil {
		if s.dialect.IsUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetProject(ctx, p.ID)
}

func (s *SQLStore) DeleteProject(ctx context.Context, id int64) error {
	if id <= 1 {
		return ErrInvalidState
	}
	tx, err := s.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, s.dialect.Rebind("UPDATE tasks SET project_id = 1 WHERE project_id = ?"), id); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, s.dialect.Rebind("DELETE FROM projects WHERE id = ?"), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

// --- Tasks ---

const taskSelectSQL = `
	SELECT t.id, t.project_id, t.milestone_id, COALESCE(m.title, ''), t.title, t.assignee_id, COALESCE(u.name, ''), t.due_date, t.status, t.description,
	       t.progress, t.priority, t.tags, t.source, t.flow_instance_id, t.creator_id,
	       t.review_note, t.reviewed_by, COALESCE(ur.name, ''), t.reviewed_at,
	       (SELECT COUNT(*) FROM task_comments tc WHERE tc.task_id = t.id) AS comment_count,
	       (SELECT COUNT(*) FROM task_subtasks ts WHERE ts.task_id = t.id) AS subtask_total,
	       (SELECT COUNT(*) FROM task_subtasks ts WHERE ts.task_id = t.id AND ts.is_done = 1) AS subtask_done,
	       t.created_at, t.updated_at, t.finished_at
	FROM tasks t
	LEFT JOIN users u ON u.id = t.assignee_id
	LEFT JOIN milestones m ON m.id = t.milestone_id
	LEFT JOIN users ur ON ur.id = t.reviewed_by`

func scanTask(scanner interface{ Scan(...any) error }) (*Task, error) {
	var t Task
	var milestoneID, assigneeID, flowID, reviewedBy sql.NullInt64
	var tagsRaw string
	err := scanner.Scan(
		&t.ID, &t.ProjectID, &milestoneID, &t.MilestoneTitle, &t.Title, &assigneeID, &t.Assignee, &t.DueDate, &t.Status, &t.Description,
		&t.Progress, &t.Priority, &tagsRaw, &t.Source, &flowID, &t.CreatorID,
		&t.ReviewNote, &reviewedBy, &t.ReviewedByName, &t.ReviewedAt,
		&t.CommentCount, &t.SubtaskTotal, &t.SubtaskDone,
		&t.CreatedAt, &t.UpdatedAt, &t.FinishedAt,
	)
	if err != nil {
		return nil, err
	}
	t.MilestoneID = toNullInt64Ptr(milestoneID)
	t.AssigneeID = toNullInt64Ptr(assigneeID)
	t.FlowInstanceID = toNullInt64Ptr(flowID)
	t.ReviewedBy = toNullInt64Ptr(reviewedBy)
	t.Tags = decodeStringSlice(tagsRaw)
	return &t, nil
}

func (s *SQLStore) ListTasks(ctx context.Context, projectID int64) ([]Task, error) {
	var rows *sql.Rows
	var err error
	if projectID > 0 {
		rows, err = s.readDB.QueryContext(ctx, s.dialect.Rebind(taskSelectSQL+" WHERE t.is_deleted = 0 AND t.project_id = ? ORDER BY t.id DESC"), projectID)
	} else {
		rows, err = s.readDB.QueryContext(ctx, taskSelectSQL+" WHERE t.is_deleted = 0 ORDER BY t.id DESC")
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Task, 0)
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *t)
	}
	return out, rows.Err()
}

func (s *SQLStore) GetTask(ctx context.Context, id int64) (*Task, error) {
	row := s.readDB.QueryRowContext(ctx, s.dialect.Rebind(taskSelectSQL+" WHERE t.id = ? AND t.is_deleted = 0"), id)
	t, err := scanTask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return t, err
}

func (s *SQLStore) CreateTask(ctx context.Context, t *Task) (*Task, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	finished := ""
	if t.Status == "done" {
		t.Progress = 100
		finished = now
	}
	projectID := t.ProjectID
	if projectID <= 0 {
		projectID = 1
	}
	id, err := s.insertAndID(ctx, s.writeDB,
		`INSERT INTO tasks (project_id, milestone_id, title, assignee_id, priority, status, due_date, progress, description, tags, source, creator_id, flow_instance_id, review_note, reviewed_by, reviewed_at, is_deleted, created_at, updated_at, finished_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?)`,
		projectID, nullableID(t.MilestoneID), t.Title, nullableID(t.AssigneeID), t.Priority, t.Status, t.DueDate, t.Progress,
		t.Description, encodeStringSlice(t.Tags), t.Source, t.CreatorID, nullableID(t.FlowInstanceID), t.ReviewNote, nullableID(t.ReviewedBy), t.ReviewedAt, now, now, finished,
	)
	if err != nil {
		return nil, err
	}
	return s.GetTask(ctx, id)
}

func (s *SQLStore) UpdateTask(ctx context.Context, t *Task) (*Task, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	finished := ""
	if t.Status == "done" {
		t.Progress = 100
		finished = now
	}
	projectID := t.ProjectID
	if projectID <= 0 {
		projectID = 1
	}
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(`
		UPDATE tasks
		SET project_id = ?, milestone_id = ?, title = ?, assignee_id = ?, priority = ?, status = ?, due_date = ?,
		    progress = ?, description = ?, tags = ?, review_note = ?, reviewed_by = ?, reviewed_at = ?, updated_at = ?, finished_at = ?
		WHERE id = ? AND is_deleted = 0`),
		projectID, nullableID(t.MilestoneID), t.Title, nullableID(t.AssigneeID), t.Priority, t.Status, t.DueDate,
		t.Progress, t.Description, encodeStringSlice(t.Tags), t.ReviewNote, nullableID(t.ReviewedBy), t.ReviewedAt, now, finished, t.ID,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetTask(ctx, t.ID)
}

func (s *SQLStore) UpdateTaskReviewState(ctx context.Context, taskID int64, status, reviewNote string, reviewedBy *int64, reviewedAt string, progress int) (*Task, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	finished := ""
	condition := "status <> 'done'"
	if status == "done" {
		progress = 100
		finished = now
		condition = "status = 'review'"
	} else if status != "review" {
		condition = "status = 'review'"
	}
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(`
		UPDATE tasks
		SET status = ?, review_note = ?, reviewed_by = ?, reviewed_at = ?, progress = ?, updated_at = ?, finished_at = ?
		WHERE id = ? AND is_deleted = 0 AND `+condition),
		status, reviewNote, nullableID(reviewedBy), reviewedAt, progress, now, finished, taskID,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		var exists int
		checkErr := s.readDB.QueryRowContext(ctx, s.dialect.Rebind(
			"SELECT 1 FROM tasks WHERE id = ? AND is_deleted = 0"), taskID).Scan(&exists)
		if errors.Is(checkErr, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		if checkErr != nil {
			return nil, checkErr
		}
		return nil, ErrInvalidState
	}
	return s.GetTask(ctx, taskID)
}

func (s *SQLStore) SoftDeleteTask(ctx context.Context, id int64) error {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.writeDB.ExecContext(ctx,
		s.dialect.Rebind("UPDATE tasks SET is_deleted = 1, updated_at = ? WHERE id = ? AND is_deleted = 0"),
		now, id,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

const taskCommentSelectSQL = `
	SELECT c.id, c.task_id, c.author_id, COALESCE(u.name, ''), COALESCE(u.initials, ''), c.content, c.created_at
	FROM task_comments c
	LEFT JOIN users u ON u.id = c.author_id`

func scanTaskComment(scanner interface{ Scan(...any) error }) (*TaskComment, error) {
	var c TaskComment
	var authorID sql.NullInt64
	if err := scanner.Scan(&c.ID, &c.TaskID, &authorID, &c.AuthorName, &c.Initials, &c.Content, &c.CreatedAt); err != nil {
		return nil, err
	}
	c.AuthorID = toNullInt64Ptr(authorID)
	return &c, nil
}

func (s *SQLStore) ListTaskComments(ctx context.Context, taskID int64) ([]TaskComment, error) {
	rows, err := s.readDB.QueryContext(ctx, s.dialect.Rebind(taskCommentSelectSQL+" WHERE c.task_id = ? ORDER BY c.id ASC"), taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]TaskComment, 0)
	for rows.Next() {
		c, err := scanTaskComment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *c)
	}
	return out, rows.Err()
}

func (s *SQLStore) GetTaskComment(ctx context.Context, taskID, commentID int64) (*TaskComment, error) {
	row := s.readDB.QueryRowContext(ctx, s.dialect.Rebind(taskCommentSelectSQL+" WHERE c.task_id = ? AND c.id = ?"), taskID, commentID)
	c, err := scanTaskComment(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return c, err
}

func (s *SQLStore) CreateTaskComment(ctx context.Context, c *TaskComment) (*TaskComment, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	id, err := s.insertAndID(ctx, s.writeDB,
		`INSERT INTO task_comments (task_id, author_id, content, created_at) VALUES (?, ?, ?, ?)`,
		c.TaskID, nullableID(c.AuthorID), c.Content, now,
	)
	if err != nil {
		return nil, err
	}
	return s.GetTaskComment(ctx, c.TaskID, id)
}

func (s *SQLStore) DeleteTaskComment(ctx context.Context, taskID, commentID int64) error {
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind("DELETE FROM task_comments WHERE task_id = ? AND id = ?"), taskID, commentID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

const taskSubtaskSelectSQL = `SELECT id, task_id, title, is_done, sort_order, created_at FROM task_subtasks`

func scanTaskSubtask(scanner interface{ Scan(...any) error }) (*TaskSubtask, error) {
	var st TaskSubtask
	var isDone int
	if err := scanner.Scan(&st.ID, &st.TaskID, &st.Title, &isDone, &st.SortOrder, &st.CreatedAt); err != nil {
		return nil, err
	}
	st.IsDone = isDone != 0
	return &st, nil
}

func (s *SQLStore) ListTaskSubtasks(ctx context.Context, taskID int64) ([]TaskSubtask, error) {
	rows, err := s.readDB.QueryContext(ctx, s.dialect.Rebind(taskSubtaskSelectSQL+" WHERE task_id = ? ORDER BY sort_order ASC, id ASC"), taskID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]TaskSubtask, 0)
	for rows.Next() {
		st, err := scanTaskSubtask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *st)
	}
	return out, rows.Err()
}

func (s *SQLStore) GetTaskSubtask(ctx context.Context, taskID, subtaskID int64) (*TaskSubtask, error) {
	row := s.readDB.QueryRowContext(ctx, s.dialect.Rebind(taskSubtaskSelectSQL+" WHERE task_id = ? AND id = ?"), taskID, subtaskID)
	st, err := scanTaskSubtask(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return st, err
}

func (s *SQLStore) CreateTaskSubtask(ctx context.Context, st *TaskSubtask) (*TaskSubtask, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	id, err := s.insertAndID(ctx, s.writeDB,
		`INSERT INTO task_subtasks (task_id, title, is_done, sort_order, created_at) VALUES (?, ?, ?, ?, ?)`,
		st.TaskID, st.Title, boolToInt(st.IsDone), st.SortOrder, now,
	)
	if err != nil {
		return nil, err
	}
	return s.GetTaskSubtask(ctx, st.TaskID, id)
}

func (s *SQLStore) UpdateTaskSubtask(ctx context.Context, st *TaskSubtask) (*TaskSubtask, error) {
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(`
		UPDATE task_subtasks SET title = ?, is_done = ?, sort_order = ?
		WHERE task_id = ? AND id = ?`),
		st.Title, boolToInt(st.IsDone), st.SortOrder, st.TaskID, st.ID,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetTaskSubtask(ctx, st.TaskID, st.ID)
}

func (s *SQLStore) DeleteTaskSubtask(ctx context.Context, taskID, subtaskID int64) error {
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind("DELETE FROM task_subtasks WHERE task_id = ? AND id = ?"), taskID, subtaskID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Flows ---

func encodeInt64Slice(items []int64) string {
	norm := normalizeUniquePositiveIDs(items)
	if len(norm) == 0 {
		return "[]"
	}
	b, err := json.Marshal(norm)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func decodeInt64Slice(raw string) []int64 {
	if strings.TrimSpace(raw) == "" {
		return []int64{}
	}
	var out []int64
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []int64{}
	}
	norm := normalizeUniquePositiveIDs(out)
	if norm == nil {
		return []int64{}
	}
	return norm
}

const flowTemplateSelectCols = `id, name, description, icon, color, estimated_minutes, form_schema, is_active, sort_order, approval_mode, default_approver_ids, default_cc_ids, allow_self_approval`

func scanFlowTemplate(scanner interface{ Scan(...any) error }) (*FlowTemplate, error) {
	var ft FlowTemplate
	var active, allowSelf int
	var approversRaw, ccRaw string
	if err := scanner.Scan(
		&ft.ID, &ft.Name, &ft.Description, &ft.Icon, &ft.Color, &ft.EstimatedMinutes,
		&ft.FormSchemaJSON, &active, &ft.SortOrder,
		&ft.ApprovalMode, &approversRaw, &ccRaw, &allowSelf,
	); err != nil {
		return nil, err
	}
	ft.IsActive = active != 0
	ft.AllowSelfApproval = allowSelf != 0
	if ft.ApprovalMode != "fixed" {
		ft.ApprovalMode = "custom"
	}
	ft.DefaultApproverIDs = decodeInt64Slice(approversRaw)
	ft.DefaultCCIDs = decodeInt64Slice(ccRaw)
	return &ft, nil
}

func (s *SQLStore) queryFlowTemplates(ctx context.Context, where string) ([]FlowTemplate, error) {
	query := "SELECT " + flowTemplateSelectCols + " FROM flow_templates"
	if where != "" {
		query += " " + where
	}
	query += " ORDER BY sort_order ASC, id ASC"
	rows, err := s.readDB.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]FlowTemplate, 0)
	for rows.Next() {
		ft, err := scanFlowTemplate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *ft)
	}
	return out, rows.Err()
}

func (s *SQLStore) ListFlowTemplates(ctx context.Context) ([]FlowTemplate, error) {
	return s.queryFlowTemplates(ctx, "WHERE is_active = 1")
}

func (s *SQLStore) ListAllFlowTemplates(ctx context.Context) ([]FlowTemplate, error) {
	return s.queryFlowTemplates(ctx, "")
}

func (s *SQLStore) GetFlowTemplate(ctx context.Context, id int64) (*FlowTemplate, error) {
	row := s.readDB.QueryRowContext(ctx, s.dialect.Rebind(
		"SELECT "+flowTemplateSelectCols+" FROM flow_templates WHERE id = ?"), id)
	ft, err := scanFlowTemplate(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return ft, err
}

func (s *SQLStore) CreateFlowTemplate(ctx context.Context, tpl *FlowTemplate) (*FlowTemplate, error) {
	icon := tpl.Icon
	if icon == "" {
		icon = "folder"
	}
	color := tpl.Color
	if color == "" {
		color = "indigo"
	}
	est := tpl.EstimatedMinutes
	if est <= 0 {
		est = 2
	}
	schema := tpl.FormSchemaJSON
	if strings.TrimSpace(schema) == "" {
		schema = `{"fields":[]}`
	}
	mode := tpl.ApprovalMode
	if mode != "fixed" {
		mode = "custom"
	}
	id, err := s.insertAndID(ctx, s.writeDB, `
		INSERT INTO flow_templates (name, description, icon, color, estimated_minutes, form_schema, is_active, sort_order, approval_mode, default_approver_ids, default_cc_ids, allow_self_approval)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		tpl.Name, tpl.Description, icon, color, est, schema,
		boolToInt(tpl.IsActive), tpl.SortOrder, mode,
		encodeInt64Slice(tpl.DefaultApproverIDs), encodeInt64Slice(tpl.DefaultCCIDs), boolToInt(tpl.AllowSelfApproval),
	)
	if err != nil {
		if s.dialect.IsUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	return s.GetFlowTemplate(ctx, id)
}

func (s *SQLStore) UpdateFlowTemplate(ctx context.Context, tpl *FlowTemplate) (*FlowTemplate, error) {
	mode := tpl.ApprovalMode
	if mode != "fixed" {
		mode = "custom"
	}
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(`
		UPDATE flow_templates
		SET name = ?, description = ?, icon = ?, color = ?, estimated_minutes = ?,
		    form_schema = ?, is_active = ?, sort_order = ?,
		    approval_mode = ?, default_approver_ids = ?, default_cc_ids = ?, allow_self_approval = ?
		WHERE id = ?`),
		tpl.Name, tpl.Description, tpl.Icon, tpl.Color, tpl.EstimatedMinutes,
		tpl.FormSchemaJSON, boolToInt(tpl.IsActive), tpl.SortOrder,
		mode, encodeInt64Slice(tpl.DefaultApproverIDs), encodeInt64Slice(tpl.DefaultCCIDs), boolToInt(tpl.AllowSelfApproval),
		tpl.ID,
	)
	if err != nil {
		if s.dialect.IsUniqueViolation(err) {
			return nil, ErrConflict
		}
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetFlowTemplate(ctx, tpl.ID)
}

func (s *SQLStore) DeactivateFlowTemplate(ctx context.Context, id int64) error {
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind("UPDATE flow_templates SET is_active = 0 WHERE id = ?"), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) ListActiveAdminIDs(ctx context.Context) ([]int64, error) {
	rows, err := s.readDB.QueryContext(ctx, "SELECT id FROM users WHERE is_active = 1 AND is_admin = 1 ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]int64, 0)
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

const flowSelectSQL = `
	SELECT fi.id, fi.template_id, ft.name, ft.icon, ft.color, fi.title,
	       fi.applicant_id, COALESCE(ua.name, ''), fi.assignee_id, COALESCE(ub.name, ''),
	       fi.status, fi.form_data, fi.priority, fi.due_date, fi.progress, fi.remark,
	       fi.current_step, fi.total_steps,
	       fi.created_at, fi.updated_at, fi.finished_at
	FROM flow_instances fi
	JOIN flow_templates ft ON ft.id = fi.template_id
	LEFT JOIN users ua ON ua.id = fi.applicant_id
	LEFT JOIN users ub ON ub.id = fi.assignee_id`

func scanFlowInstance(scanner interface{ Scan(...any) error }) (*FlowInstance, error) {
	var fi FlowInstance
	var assigneeID sql.NullInt64
	err := scanner.Scan(
		&fi.ID, &fi.TemplateID, &fi.TemplateName, &fi.TemplateIcon, &fi.TemplateColor, &fi.Title,
		&fi.ApplicantID, &fi.ApplicantName, &assigneeID, &fi.AssigneeName,
		&fi.Status, &fi.FormDataJSON, &fi.Priority, &fi.DueDate, &fi.Progress, &fi.Remark,
		&fi.CurrentStep, &fi.TotalSteps,
		&fi.CreatedAt, &fi.UpdatedAt, &fi.FinishedAt,
	)
	if err != nil {
		return nil, err
	}
	fi.AssigneeID = toNullInt64Ptr(assigneeID)
	return &fi, nil
}

func normalizeUniquePositiveIDs(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	seen := make(map[int64]bool, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func (s *SQLStore) CreateFlowInstance(ctx context.Context, inst *FlowInstance, approverIDs []int64, ccUserIDs []int64, createLinkedTask bool) (*FlowDetail, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	if inst.Priority == "" {
		inst.Priority = "medium"
	}
	if inst.FormDataJSON == "" {
		inst.FormDataJSON = "{}"
	}

	steps := make([]int64, 0, len(approverIDs))
	for _, aid := range approverIDs {
		if aid > 0 {
			steps = append(steps, aid)
		}
	}
	if len(steps) == 0 && inst.AssigneeID != nil && *inst.AssigneeID > 0 {
		steps = append(steps, *inst.AssigneeID)
	}
	assigneeID := inst.AssigneeID
	totalSteps := 1
	if len(steps) > 0 {
		first := steps[0]
		assigneeID = &first
		totalSteps = len(steps)
	}

	id, err := s.insertAndID(ctx, tx, `
		INSERT INTO flow_instances (template_id, title, applicant_id, assignee_id, status, form_data, priority, due_date, progress, remark, current_step, total_steps, created_at, updated_at, finished_at)
		VALUES (?, ?, ?, ?, 'pending', ?, ?, ?, 0, ?, 1, ?, ?, ?, '')`,
		inst.TemplateID, inst.Title, inst.ApplicantID, nullableID(assigneeID),
		inst.FormDataJSON, inst.Priority, inst.DueDate, inst.Remark, totalSteps, now, now,
	)
	if err != nil {
		return nil, err
	}
	for i, aid := range steps {
		if _, err := tx.ExecContext(ctx, s.dialect.Rebind(
			"INSERT INTO flow_steps (instance_id, step_order, approver_id, status, comment, acted_at, created_at) VALUES (?, ?, ?, 'pending', '', '', ?)"),
			id, i+1, aid, now,
		); err != nil {
			return nil, err
		}
	}
	for _, ccID := range normalizeUniquePositiveIDs(ccUserIDs) {
		if _, err := tx.ExecContext(ctx, s.dialect.Rebind(
			"INSERT INTO flow_cc (instance_id, user_id, created_at) VALUES (?, ?, ?)"),
			id, ccID, now,
		); err != nil {
			return nil, err
		}
	}
	if _, err := tx.ExecContext(ctx, s.dialect.Rebind(
		"INSERT INTO flow_logs (instance_id, action, operator_id, comment, created_at) VALUES (?, 'submit', ?, ?, ?)"),
		id, inst.ApplicantID, "发起申请", now,
	); err != nil {
		return nil, err
	}
	if createLinkedTask {
		if _, err := tx.ExecContext(ctx, s.dialect.Rebind(`
			INSERT INTO tasks (title, assignee_id, priority, status, due_date, progress, description, source, creator_id, flow_instance_id, is_deleted, created_at, updated_at, finished_at)
			VALUES (?, ?, ?, 'todo', ?, 0, ?, 'flow', ?, ?, 0, ?, ?, '')`),
			inst.Title, nullableID(assigneeID), inst.Priority, inst.DueDate,
			inst.Remark, inst.ApplicantID, id, now, now,
		); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetFlowDetail(ctx, id)
}

func (s *SQLStore) ListFlowInstances(ctx context.Context, userID int64, scope string) ([]FlowInstance, error) {
	var query string
	var args []any
	switch scope {
	case "mine":
		query = flowSelectSQL + " WHERE fi.applicant_id = ? ORDER BY fi.id DESC"
		args = []any{userID}
	case "handled":
		query = flowSelectSQL + ` WHERE fi.id IN (SELECT DISTINCT instance_id FROM flow_logs WHERE operator_id = ? AND action IN ('approve','step_approved','reject','cancel')) ORDER BY fi.id DESC`
		args = []any{userID}
	case "cc":
		query = flowSelectSQL + " JOIN flow_cc fc ON fc.instance_id = fi.id WHERE fc.user_id = ? ORDER BY fi.id DESC"
		args = []any{userID}
	default: // todo
		query = flowSelectSQL + " WHERE fi.assignee_id = ? AND fi.status = 'pending' ORDER BY fi.id DESC"
		args = []any{userID}
	}
	rows, err := s.readDB.QueryContext(ctx, s.dialect.Rebind(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]FlowInstance, 0)
	for rows.Next() {
		fi, err := scanFlowInstance(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *fi)
	}
	return out, rows.Err()
}

func (s *SQLStore) ListApprovedFlows(ctx context.Context) ([]FlowInstance, error) {
	rows, err := s.readDB.QueryContext(ctx, flowSelectSQL+" WHERE fi.status = 'approved' ORDER BY fi.id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]FlowInstance, 0)
	for rows.Next() {
		fi, err := scanFlowInstance(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *fi)
	}
	return out, rows.Err()
}

func (s *SQLStore) GetFlowDetail(ctx context.Context, id int64) (*FlowDetail, error) {
	fi, err := scanFlowInstance(s.readDB.QueryRowContext(ctx, s.dialect.Rebind(flowSelectSQL+" WHERE fi.id = ?"), id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	rows, err := s.readDB.QueryContext(ctx, s.dialect.Rebind(`
		SELECT l.id, l.instance_id, l.action, l.operator_id, COALESCE(u.name, ''), l.comment, l.created_at
		FROM flow_logs l
		LEFT JOIN users u ON u.id = l.operator_id
		WHERE l.instance_id = ?
		ORDER BY l.id ASC`), id)
	if err != nil {
		return nil, err
	}
	logs := make([]FlowLog, 0)
	for rows.Next() {
		var l FlowLog
		if err := rows.Scan(&l.ID, &l.InstanceID, &l.Action, &l.OperatorID, &l.OperatorName, &l.Comment, &l.CreatedAt); err != nil {
			_ = rows.Close()
			return nil, err
		}
		logs = append(logs, l)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()

	stepRows, err := s.readDB.QueryContext(ctx, s.dialect.Rebind(`
		SELECT fs.id, fs.instance_id, fs.step_order, fs.approver_id, COALESCE(u.name, ''), COALESCE(u.initials, ''),
		       fs.status, fs.comment, fs.acted_at, fs.created_at
		FROM flow_steps fs
		LEFT JOIN users u ON u.id = fs.approver_id
		WHERE fs.instance_id = ?
		ORDER BY fs.step_order ASC, fs.id ASC`), id)
	if err != nil {
		return nil, err
	}
	steps := make([]FlowStep, 0)
	for stepRows.Next() {
		var st FlowStep
		if err := stepRows.Scan(
			&st.ID, &st.InstanceID, &st.StepOrder, &st.ApproverID, &st.ApproverName, &st.Initials,
			&st.Status, &st.Comment, &st.ActedAt, &st.CreatedAt,
		); err != nil {
			_ = stepRows.Close()
			return nil, err
		}
		steps = append(steps, st)
	}
	if err := stepRows.Err(); err != nil {
		_ = stepRows.Close()
		return nil, err
	}
	_ = stepRows.Close()

	ccRows, err := s.readDB.QueryContext(ctx, s.dialect.Rebind(`
		SELECT u.id, u.username, u.name, u.role, u.team_role, u.initials
		FROM flow_cc fc
		JOIN users u ON u.id = fc.user_id
		WHERE fc.instance_id = ?
		ORDER BY fc.id ASC`), id)
	if err != nil {
		return nil, err
	}
	ccUsers := make([]AssigneeSummary, 0)
	for ccRows.Next() {
		var u AssigneeSummary
		if err := ccRows.Scan(&u.ID, &u.Username, &u.Name, &u.Role, &u.TeamRole, &u.Initials); err != nil {
			_ = ccRows.Close()
			return nil, err
		}
		ccUsers = append(ccUsers, u)
	}
	if err := ccRows.Err(); err != nil {
		_ = ccRows.Close()
		return nil, err
	}
	_ = ccRows.Close()

	return &FlowDetail{
		FlowInstance: *fi,
		Logs:         logs,
		Steps:        steps,
		CCUsers:      ccUsers,
	}, nil
}

// TransitionFlow atomically transitions a pending flow instance or advances multi-step approval.
func (s *SQLStore) TransitionFlow(ctx context.Context, id, operatorID int64, action, comment string) (*FlowDetail, error) {
	if action != "approve" && action != "reject" && action != "cancel" {
		return nil, ErrInvalidState
	}

	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	var status string
	var currentStep, totalSteps int
	var assigneeID sql.NullInt64
	err = tx.QueryRowContext(ctx, s.dialect.Rebind(
		"SELECT status, current_step, total_steps, assignee_id FROM flow_instances WHERE id = ?"), id,
	).Scan(&status, &currentStep, &totalSteps, &assigneeID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if status != "pending" {
		return nil, ErrInvalidState
	}

	canActOnAssignee := func() bool {
		if !assigneeID.Valid || assigneeID.Int64 == operatorID {
			return true
		}
		// Allow an active system admin to resolve a flow whose current approver was disabled mid-flight.
		var assigneeActive, operatorAdmin, operatorActive int
		if err := tx.QueryRowContext(ctx, s.dialect.Rebind("SELECT is_active FROM users WHERE id = ?"), assigneeID.Int64).Scan(&assigneeActive); err != nil {
			return false
		}
		if assigneeActive != 0 {
			return false
		}
		if err := tx.QueryRowContext(ctx, s.dialect.Rebind("SELECT is_admin, is_active FROM users WHERE id = ?"), operatorID).Scan(&operatorAdmin, &operatorActive); err != nil {
			return false
		}
		return operatorAdmin == 1 && operatorActive == 1
	}

	switch action {
	case "approve":
		if !canActOnAssignee() {
			return nil, ErrInvalidState
		}
		if _, err := tx.ExecContext(ctx, s.dialect.Rebind(`
			UPDATE flow_steps
			SET status = 'approved', comment = ?, acted_at = ?
			WHERE instance_id = ? AND step_order = ? AND status = 'pending'`),
			comment, now, id, currentStep,
		); err != nil {
			return nil, err
		}
		if currentStep < totalSteps {
			nextStep := currentStep + 1
			var nextApproverID int64
			if err := tx.QueryRowContext(ctx, s.dialect.Rebind(
				"SELECT approver_id FROM flow_steps WHERE instance_id = ? AND step_order = ?"),
				id, nextStep,
			).Scan(&nextApproverID); err != nil {
				return nil, err
			}
			res, err := tx.ExecContext(ctx, s.dialect.Rebind(`
				UPDATE flow_instances
				SET current_step = ?, assignee_id = ?, remark = ?, updated_at = ?
				WHERE id = ? AND status = 'pending' AND current_step = ?`),
				nextStep, nextApproverID, comment, now, id, currentStep,
			)
			if err != nil {
				return nil, err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return nil, ErrInvalidState
			}
			if _, err := tx.ExecContext(ctx, s.dialect.Rebind(
				"INSERT INTO flow_logs (instance_id, action, operator_id, comment, created_at) VALUES (?, 'step_approved', ?, ?, ?)"),
				id, operatorID, comment, now,
			); err != nil {
				return nil, err
			}
		} else {
			res, err := tx.ExecContext(ctx, s.dialect.Rebind(`
				UPDATE flow_instances
				SET status = 'approved', remark = ?, updated_at = ?, finished_at = ?
				WHERE id = ? AND status = 'pending' AND current_step = ?`),
				comment, now, now, id, currentStep,
			)
			if err != nil {
				return nil, err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return nil, ErrInvalidState
			}
			if _, err := tx.ExecContext(ctx, s.dialect.Rebind(
				"INSERT INTO flow_logs (instance_id, action, operator_id, comment, created_at) VALUES (?, 'approve', ?, ?, ?)"),
				id, operatorID, comment, now,
			); err != nil {
				return nil, err
			}
			_, _ = tx.ExecContext(ctx, s.dialect.Rebind(
				"UPDATE tasks SET status = 'done', progress = 100, updated_at = ?, finished_at = ? WHERE flow_instance_id = ? AND is_deleted = 0"),
				now, now, id,
			)
		}
	case "reject":
		if !canActOnAssignee() {
			return nil, ErrInvalidState
		}
		if _, err := tx.ExecContext(ctx, s.dialect.Rebind(`
			UPDATE flow_steps
			SET status = 'rejected', comment = ?, acted_at = ?
			WHERE instance_id = ? AND step_order = ? AND status = 'pending'`),
			comment, now, id, currentStep,
		); err != nil {
			return nil, err
		}
		if _, err := tx.ExecContext(ctx, s.dialect.Rebind(`
			UPDATE flow_steps
			SET status = 'skipped', acted_at = ?
			WHERE instance_id = ? AND status = 'pending'`),
			now, id,
		); err != nil {
			return nil, err
		}
		res, err := tx.ExecContext(ctx, s.dialect.Rebind(`
			UPDATE flow_instances
			SET status = 'rejected', remark = ?, updated_at = ?, finished_at = ?
			WHERE id = ? AND status = 'pending'`),
			comment, now, now, id,
		)
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, ErrInvalidState
		}
		if _, err := tx.ExecContext(ctx, s.dialect.Rebind(
			"INSERT INTO flow_logs (instance_id, action, operator_id, comment, created_at) VALUES (?, 'reject', ?, ?, ?)"),
			id, operatorID, comment, now,
		); err != nil {
			return nil, err
		}
		_, _ = tx.ExecContext(ctx, s.dialect.Rebind(
			"UPDATE tasks SET is_deleted = 1, updated_at = ? WHERE flow_instance_id = ? AND is_deleted = 0"),
			now, id,
		)
	case "cancel":
		if _, err := tx.ExecContext(ctx, s.dialect.Rebind(`
			UPDATE flow_steps
			SET status = 'skipped', acted_at = ?
			WHERE instance_id = ? AND status = 'pending'`),
			now, id,
		); err != nil {
			return nil, err
		}
		res, err := tx.ExecContext(ctx, s.dialect.Rebind(`
			UPDATE flow_instances
			SET status = 'cancelled', remark = ?, updated_at = ?, finished_at = ?
			WHERE id = ? AND status = 'pending'`),
			comment, now, now, id,
		)
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return nil, ErrInvalidState
		}
		if _, err := tx.ExecContext(ctx, s.dialect.Rebind(
			"INSERT INTO flow_logs (instance_id, action, operator_id, comment, created_at) VALUES (?, 'cancel', ?, ?, ?)"),
			id, operatorID, comment, now,
		); err != nil {
			return nil, err
		}
		_, _ = tx.ExecContext(ctx, s.dialect.Rebind(
			"UPDATE tasks SET is_deleted = 1, updated_at = ? WHERE flow_instance_id = ? AND is_deleted = 0"),
			now, id,
		)
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetFlowDetail(ctx, id)
}

func (s *SQLStore) UpdateFlowProgress(ctx context.Context, id, operatorID int64, progress int, comment string) (*FlowDetail, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.ExecContext(ctx, s.dialect.Rebind(`
		UPDATE flow_instances
		SET progress = ?, updated_at = ?
		WHERE id = ? AND status IN ('pending', 'approved')`),
		progress, now, id,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrInvalidState
	}
	if _, err := tx.ExecContext(ctx, s.dialect.Rebind(
		"INSERT INTO flow_logs (instance_id, action, operator_id, comment, created_at) VALUES (?, 'update_progress', ?, ?, ?)"),
		id, operatorID, comment, now,
	); err != nil {
		return nil, err
	}
	taskStatus := "doing"
	finished := ""
	if progress >= 100 {
		taskStatus = "done"
		finished = now
	} else if progress == 0 {
		taskStatus = "todo"
	}
	_, _ = tx.ExecContext(ctx, s.dialect.Rebind(
		"UPDATE tasks SET progress = ?, status = ?, updated_at = ?, finished_at = ? WHERE flow_instance_id = ? AND is_deleted = 0"),
		progress, taskStatus, now, finished, id,
	)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.GetFlowDetail(ctx, id)
}

// --- Notifications & Webhooks ---

func (s *SQLStore) CreateNotification(ctx context.Context, n *Notification) (*Notification, error) {
	createdAt := n.CreatedAt
	if createdAt == "" {
		createdAt = time.Now().UTC().Format(time.RFC3339)
	}
	id, err := s.insertAndID(ctx, s.writeDB,
		`INSERT INTO notifications (user_id, event_type, title, body, link, is_read, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		n.UserID, n.EventType, n.Title, n.Body, n.Link, boolToInt(n.IsRead), createdAt,
	)
	if err != nil {
		return nil, err
	}
	out := *n
	out.ID = id
	out.CreatedAt = createdAt
	return &out, nil
}

func (s *SQLStore) ListNotifications(ctx context.Context, userID int64, limit int) ([]Notification, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	rows, err := s.readDB.QueryContext(ctx, s.dialect.Rebind(`
		SELECT id, user_id, event_type, title, body, link, is_read, created_at
		FROM notifications WHERE user_id = ? ORDER BY id DESC LIMIT ?`), userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Notification, 0)
	for rows.Next() {
		var n Notification
		var isRead int
		if err := rows.Scan(&n.ID, &n.UserID, &n.EventType, &n.Title, &n.Body, &n.Link, &isRead, &n.CreatedAt); err != nil {
			return nil, err
		}
		n.IsRead = isRead != 0
		out = append(out, n)
	}
	return out, rows.Err()
}

func (s *SQLStore) CountUnreadNotifications(ctx context.Context, userID int64) (int, error) {
	var count int
	err := s.readDB.QueryRowContext(ctx, s.dialect.Rebind(
		"SELECT COUNT(*) FROM notifications WHERE user_id = ? AND is_read = 0"), userID).Scan(&count)
	return count, err
}

func (s *SQLStore) MarkNotificationsRead(ctx context.Context, userID int64, ids []int64) error {
	if len(ids) == 0 {
		_, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(
			"UPDATE notifications SET is_read = 1 WHERE user_id = ? AND is_read = 0"), userID)
		return err
	}
	placeholders := make([]string, len(ids))
	args := make([]any, 0, len(ids)+1)
	args = append(args, userID)
	for i, id := range ids {
		placeholders[i] = "?"
		args = append(args, id)
	}
	query := fmt.Sprintf("UPDATE notifications SET is_read = 1 WHERE user_id = ? AND id IN (%s)", strings.Join(placeholders, ","))
	_, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(query), args...)
	return err
}

const webhookSelectCols = `id, name, url, secret, events, is_active, last_status, last_error, last_triggered_at, created_by, created_at`

func scanWebhook(scanner interface{ Scan(...any) error }) (*Webhook, error) {
	var w Webhook
	var eventsRaw string
	var isActive int
	var createdBy sql.NullInt64
	if err := scanner.Scan(
		&w.ID, &w.Name, &w.URL, &w.Secret, &eventsRaw, &isActive,
		&w.LastStatus, &w.LastError, &w.LastTriggeredAt, &createdBy, &w.CreatedAt,
	); err != nil {
		return nil, err
	}
	w.HasSecret = w.Secret != ""
	w.Events = decodeStringSlice(eventsRaw)
	w.IsActive = isActive != 0
	w.CreatedBy = toNullInt64Ptr(createdBy)
	return &w, nil
}

func (s *SQLStore) ListWebhooks(ctx context.Context) ([]Webhook, error) {
	rows, err := s.readDB.QueryContext(ctx, "SELECT "+webhookSelectCols+" FROM webhooks ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Webhook, 0)
	for rows.Next() {
		w, err := scanWebhook(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *w)
	}
	return out, rows.Err()
}

func (s *SQLStore) GetWebhook(ctx context.Context, id int64) (*Webhook, error) {
	row := s.readDB.QueryRowContext(ctx, s.dialect.Rebind("SELECT "+webhookSelectCols+" FROM webhooks WHERE id = ?"), id)
	w, err := scanWebhook(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return w, err
}

func (s *SQLStore) CreateWebhook(ctx context.Context, w *Webhook) (*Webhook, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	events := w.Events
	if len(events) == 0 {
		events = []string{"*"}
	}
	id, err := s.insertAndID(ctx, s.writeDB,
		`INSERT INTO webhooks (name, url, secret, events, is_active, created_by, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		w.Name, w.URL, w.Secret, encodeStringSlice(events), boolToInt(w.IsActive), nullableID(w.CreatedBy), now,
	)
	if err != nil {
		return nil, err
	}
	return s.GetWebhook(ctx, id)
}

func (s *SQLStore) UpdateWebhook(ctx context.Context, w *Webhook) (*Webhook, error) {
	events := w.Events
	if len(events) == 0 {
		events = []string{"*"}
	}
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(`
		UPDATE webhooks SET name = ?, url = ?, secret = ?, events = ?, is_active = ?
		WHERE id = ?`),
		w.Name, w.URL, w.Secret, encodeStringSlice(events), boolToInt(w.IsActive), w.ID,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetWebhook(ctx, w.ID)
}

func (s *SQLStore) DeleteWebhook(ctx context.Context, id int64) error {
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind("DELETE FROM webhooks WHERE id = ?"), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) UpdateWebhookDelivery(ctx context.Context, id int64, status, errMsg, triggeredAt string) error {
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(`
		UPDATE webhooks SET last_status = ?, last_error = ?, last_triggered_at = ?
		WHERE id = ?`),
		status, errMsg, triggeredAt, id,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Notification Channels ---

const notificationChannelSelectCols = `id, name, provider, config_json, events_json, is_active, last_status, last_error, last_triggered_at, created_by, created_at`

func scanNotificationChannel(scanner interface{ Scan(...any) error }) (*NotificationChannel, error) {
	var ch NotificationChannel
	var cfgRaw, eventsRaw string
	var isActive int
	var createdBy sql.NullInt64
	if err := scanner.Scan(
		&ch.ID, &ch.Name, &ch.Provider, &cfgRaw, &eventsRaw, &isActive,
		&ch.LastStatus, &ch.LastError, &ch.LastTriggeredAt, &createdBy, &ch.CreatedAt,
	); err != nil {
		return nil, err
	}
	ch.Config = decodeStringMap(cfgRaw)
	ch.Events = decodeStringSlice(eventsRaw)
	ch.IsActive = isActive != 0
	ch.CreatedBy = toNullInt64Ptr(createdBy)
	return &ch, nil
}

func (s *SQLStore) ListNotificationChannels(ctx context.Context) ([]NotificationChannel, error) {
	rows, err := s.readDB.QueryContext(ctx, "SELECT "+notificationChannelSelectCols+" FROM notification_channels ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]NotificationChannel, 0)
	for rows.Next() {
		ch, err := scanNotificationChannel(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *ch)
	}
	return out, rows.Err()
}

func (s *SQLStore) GetNotificationChannel(ctx context.Context, id int64) (*NotificationChannel, error) {
	row := s.readDB.QueryRowContext(ctx, s.dialect.Rebind("SELECT "+notificationChannelSelectCols+" FROM notification_channels WHERE id = ?"), id)
	ch, err := scanNotificationChannel(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return ch, err
}

func (s *SQLStore) CreateNotificationChannel(ctx context.Context, ch *NotificationChannel) (*NotificationChannel, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	events := ch.Events
	if len(events) == 0 {
		events = []string{"*"}
	}
	id, err := s.insertAndID(ctx, s.writeDB,
		`INSERT INTO notification_channels (name, provider, config_json, events_json, is_active, created_by, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ch.Name, ch.Provider, encodeStringMap(ch.Config), encodeStringSlice(events), boolToInt(ch.IsActive), nullableID(ch.CreatedBy), now,
	)
	if err != nil {
		return nil, err
	}
	return s.GetNotificationChannel(ctx, id)
}

func (s *SQLStore) UpdateNotificationChannel(ctx context.Context, ch *NotificationChannel) (*NotificationChannel, error) {
	events := ch.Events
	if len(events) == 0 {
		events = []string{"*"}
	}
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(`
		UPDATE notification_channels SET name = ?, provider = ?, config_json = ?, events_json = ?, is_active = ?
		WHERE id = ?`),
		ch.Name, ch.Provider, encodeStringMap(ch.Config), encodeStringSlice(events), boolToInt(ch.IsActive), ch.ID,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetNotificationChannel(ctx, ch.ID)
}

func (s *SQLStore) DeleteNotificationChannel(ctx context.Context, id int64) error {
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind("DELETE FROM notification_channels WHERE id = ?"), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) UpdateNotificationChannelDelivery(ctx context.Context, id int64, status, errMsg, triggeredAt string) error {
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(`
		UPDATE notification_channels SET last_status = ?, last_error = ?, last_triggered_at = ?
		WHERE id = ?`),
		status, errMsg, triggeredAt, id,
	)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Stats & Audit ---

func (s *SQLStore) GetDashboardStats(ctx context.Context, userID int64, todayISO string) (*DashboardStats, error) {
	st := &DashboardStats{}
	_ = s.readDB.QueryRowContext(ctx, s.dialect.Rebind(
		"SELECT COUNT(*) FROM flow_instances WHERE assignee_id = ? AND status = 'pending'"), userID).Scan(&st.TodoFlows)
	_ = s.readDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM flow_instances WHERE status = 'pending'").Scan(&st.PendingFlows)
	_ = s.readDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM users WHERE is_active = 1").Scan(&st.TotalMembers)
	_ = s.readDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM tasks WHERE is_deleted = 0").Scan(&st.TotalTasks)
	_ = s.readDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM tasks WHERE is_deleted = 0 AND status = 'todo'").Scan(&st.TodoTasks)
	_ = s.readDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM tasks WHERE is_deleted = 0 AND status = 'doing'").Scan(&st.DoingTasks)
	_ = s.readDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM tasks WHERE is_deleted = 0 AND status = 'review'").Scan(&st.ReviewTasks)
	_ = s.readDB.QueryRowContext(ctx, "SELECT COUNT(*) FROM tasks WHERE is_deleted = 0 AND status = 'done'").Scan(&st.DoneTasks)
	_ = s.readDB.QueryRowContext(ctx, s.dialect.Rebind(
		"SELECT COUNT(*) FROM tasks WHERE is_deleted = 0 AND status <> 'done' AND due_date <> '' AND due_date < ?"), todayISO).Scan(&st.OverdueTasks)
	return st, nil
}

func (s *SQLStore) AddAuditLog(ctx context.Context, log AuditLog) error {
	if log.CreatedAt == "" {
		log.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	}
	_, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(`
		INSERT INTO audit_logs (actor_id, actor_name, action, target_type, target_id, detail, ip, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`),
		nullableID(log.ActorID), log.ActorName, log.Action, log.TargetType, log.TargetID, log.Detail, log.IP, log.CreatedAt,
	)
	return err
}

func (s *SQLStore) ListAuditLogs(ctx context.Context, limit int) ([]AuditLog, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.readDB.QueryContext(ctx, s.dialect.Rebind(`
		SELECT id, actor_id, actor_name, action, target_type, target_id, detail, ip, created_at
		FROM audit_logs ORDER BY id DESC LIMIT ?`), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AuditLog, 0)
	for rows.Next() {
		var l AuditLog
		var actorID sql.NullInt64
		if err := rows.Scan(&l.ID, &actorID, &l.ActorName, &l.Action, &l.TargetType, &l.TargetID, &l.Detail, &l.IP, &l.CreatedAt); err != nil {
			return nil, err
		}
		l.ActorID = toNullInt64Ptr(actorID)
		out = append(out, l)
	}
	return out, rows.Err()
}

// --- Automation Rules & Runs ---

const automationRuleSelectCols = `id, name, description, project_id, trigger_event, conditions_json, actions_json, is_active, run_count, last_run_at, last_status, created_by, created_at, updated_at`

func scanAutomationRule(scanner interface{ Scan(...any) error }) (*AutomationRule, error) {
	var r AutomationRule
	var condJSON, actJSON string
	var isActive int
	var createdBy sql.NullInt64
	if err := scanner.Scan(
		&r.ID, &r.Name, &r.Description, &r.ProjectID, &r.TriggerEvent,
		&condJSON, &actJSON, &isActive, &r.RunCount, &r.LastRunAt, &r.LastStatus,
		&createdBy, &r.CreatedAt, &r.UpdatedAt,
	); err != nil {
		return nil, err
	}
	r.IsActive = isActive != 0
	r.CreatedBy = toNullInt64Ptr(createdBy)
	r.Conditions = make([]AutomationCondition, 0)
	if strings.TrimSpace(condJSON) != "" {
		_ = json.Unmarshal([]byte(condJSON), &r.Conditions)
		if r.Conditions == nil {
			r.Conditions = make([]AutomationCondition, 0)
		}
	}
	r.Actions = make([]AutomationAction, 0)
	if strings.TrimSpace(actJSON) != "" {
		_ = json.Unmarshal([]byte(actJSON), &r.Actions)
		if r.Actions == nil {
			r.Actions = make([]AutomationAction, 0)
		}
	}
	return &r, nil
}

func encodeAutomationConditions(items []AutomationCondition) string {
	if len(items) == 0 {
		return "[]"
	}
	b, err := json.Marshal(items)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func encodeAutomationActions(items []AutomationAction) string {
	if len(items) == 0 {
		return "[]"
	}
	b, err := json.Marshal(items)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func (s *SQLStore) ListAutomationRules(ctx context.Context) ([]AutomationRule, error) {
	rows, err := s.readDB.QueryContext(ctx, "SELECT "+automationRuleSelectCols+" FROM automation_rules ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AutomationRule, 0)
	for rows.Next() {
		r, err := scanAutomationRule(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, rows.Err()
}

func (s *SQLStore) ListActiveAutomationRulesByEvent(ctx context.Context, triggerEvent string) ([]AutomationRule, error) {
	rows, err := s.readDB.QueryContext(ctx, s.dialect.Rebind(
		"SELECT "+automationRuleSelectCols+" FROM automation_rules WHERE is_active = 1 AND (trigger_event = ? OR trigger_event = '*') ORDER BY id ASC"),
		triggerEvent,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AutomationRule, 0)
	for rows.Next() {
		r, err := scanAutomationRule(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *r)
	}
	return out, rows.Err()
}

func (s *SQLStore) GetAutomationRule(ctx context.Context, id int64) (*AutomationRule, error) {
	row := s.readDB.QueryRowContext(ctx, s.dialect.Rebind(
		"SELECT "+automationRuleSelectCols+" FROM automation_rules WHERE id = ?"), id)
	r, err := scanAutomationRule(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return r, err
}

func (s *SQLStore) CreateAutomationRule(ctx context.Context, r *AutomationRule) (*AutomationRule, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	id, err := s.insertAndID(ctx, s.writeDB, `
		INSERT INTO automation_rules (name, description, project_id, trigger_event, conditions_json, actions_json, is_active, run_count, last_run_at, last_status, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, 0, '', '', ?, ?, ?)`,
		r.Name, r.Description, r.ProjectID, r.TriggerEvent,
		encodeAutomationConditions(r.Conditions), encodeAutomationActions(r.Actions),
		boolToInt(r.IsActive), nullableID(r.CreatedBy), now, now,
	)
	if err != nil {
		return nil, err
	}
	return s.GetAutomationRule(ctx, id)
}

func (s *SQLStore) UpdateAutomationRule(ctx context.Context, r *AutomationRule) (*AutomationRule, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(`
		UPDATE automation_rules
		SET name = ?, description = ?, project_id = ?, trigger_event = ?, conditions_json = ?, actions_json = ?, is_active = ?, updated_at = ?
		WHERE id = ?`),
		r.Name, r.Description, r.ProjectID, r.TriggerEvent,
		encodeAutomationConditions(r.Conditions), encodeAutomationActions(r.Actions),
		boolToInt(r.IsActive), now, r.ID,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetAutomationRule(ctx, r.ID)
}

func (s *SQLStore) DeleteAutomationRule(ctx context.Context, id int64) error {
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind("DELETE FROM automation_rules WHERE id = ?"), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) RecordAutomationRun(ctx context.Context, run AutomationRun) error {
	createdAt := run.CreatedAt
	if createdAt == "" {
		createdAt = time.Now().UTC().Format(time.RFC3339)
	}
	status := run.Status
	if status == "" {
		status = "success"
	}
	tx, err := s.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, s.dialect.Rebind(`
		INSERT INTO automation_runs (rule_id, rule_name, event_type, target_id, status, summary, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`),
		run.RuleID, run.RuleName, run.EventType, run.TargetID, status, run.Summary, createdAt,
	); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, s.dialect.Rebind(`
		UPDATE automation_rules
		SET run_count = run_count + 1, last_run_at = ?, last_status = ?
		WHERE id = ?`),
		createdAt, status, run.RuleID,
	); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLStore) ListAutomationRuns(ctx context.Context, ruleID int64, limit int) ([]AutomationRun, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var rows *sql.Rows
	var err error
	if ruleID > 0 {
		rows, err = s.readDB.QueryContext(ctx, s.dialect.Rebind(`
			SELECT id, rule_id, rule_name, event_type, target_id, status, summary, created_at
			FROM automation_runs WHERE rule_id = ? ORDER BY id DESC LIMIT ?`), ruleID, limit)
	} else {
		rows, err = s.readDB.QueryContext(ctx, s.dialect.Rebind(`
			SELECT id, rule_id, rule_name, event_type, target_id, status, summary, created_at
			FROM automation_runs ORDER BY id DESC LIMIT ?`), limit)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]AutomationRun, 0)
	for rows.Next() {
		var r AutomationRun
		if err := rows.Scan(&r.ID, &r.RuleID, &r.RuleName, &r.EventType, &r.TargetID, &r.Status, &r.Summary, &r.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// --- Attachments ---

const attachmentSelectCols = `id, target_type, target_id, filename, stored_name, mime_type, size_bytes, uploader_id, uploader_name, created_at`

func scanAttachment(scanner interface{ Scan(...any) error }) (*Attachment, error) {
	var a Attachment
	var uploaderID sql.NullInt64
	if err := scanner.Scan(
		&a.ID, &a.TargetType, &a.TargetID, &a.Filename, &a.StoredName,
		&a.MimeType, &a.SizeBytes, &uploaderID, &a.UploaderName, &a.CreatedAt,
	); err != nil {
		return nil, err
	}
	a.UploaderID = toNullInt64Ptr(uploaderID)
	return &a, nil
}

func (s *SQLStore) ListAttachments(ctx context.Context, targetType string, targetID int64) ([]Attachment, error) {
	rows, err := s.readDB.QueryContext(ctx, s.dialect.Rebind(
		"SELECT "+attachmentSelectCols+" FROM attachments WHERE target_type = ? AND target_id = ? ORDER BY id DESC"),
		targetType, targetID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Attachment, 0)
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *a)
	}
	return out, rows.Err()
}

func (s *SQLStore) GetAttachment(ctx context.Context, id int64) (*Attachment, error) {
	row := s.readDB.QueryRowContext(ctx, s.dialect.Rebind(
		"SELECT "+attachmentSelectCols+" FROM attachments WHERE id = ?"), id)
	a, err := scanAttachment(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return a, err
}

func (s *SQLStore) CreateAttachment(ctx context.Context, a *Attachment) (*Attachment, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	mimeType := strings.TrimSpace(a.MimeType)
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	id, err := s.insertAndID(ctx, s.writeDB,
		`INSERT INTO attachments (target_type, target_id, filename, stored_name, mime_type, size_bytes, uploader_id, uploader_name, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.TargetType, a.TargetID, a.Filename, a.StoredName, mimeType, a.SizeBytes, nullableID(a.UploaderID), a.UploaderName, now,
	)
	if err != nil {
		return nil, err
	}
	return s.GetAttachment(ctx, id)
}

func (s *SQLStore) UpdateAttachmentSize(ctx context.Context, id int64, sizeBytes int64) error {
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(
		"UPDATE attachments SET size_bytes = ? WHERE id = ?"), sizeBytes, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) DeleteAttachment(ctx context.Context, id int64) error {
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(
		"DELETE FROM attachments WHERE id = ?"), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Calendar Events & Meeting Polls ---

const calendarEventSelectCols = `id, project_id, title, description, event_type, start_time, end_time, all_day, location, creator_id, creator_name, created_at`

func scanCalendarEvent(scanner interface{ Scan(...any) error }) (*CalendarEvent, error) {
	var ev CalendarEvent
	var allDay int
	var creatorID sql.NullInt64
	if err := scanner.Scan(
		&ev.ID, &ev.ProjectID, &ev.Title, &ev.Description, &ev.EventType,
		&ev.StartTime, &ev.EndTime, &allDay, &ev.Location,
		&creatorID, &ev.CreatorName, &ev.CreatedAt,
	); err != nil {
		return nil, err
	}
	ev.AllDay = allDay != 0
	ev.CreatorID = toNullInt64Ptr(creatorID)
	return &ev, nil
}

func (s *SQLStore) ListCalendarEvents(ctx context.Context, projectID int64) ([]CalendarEvent, error) {
	var rows *sql.Rows
	var err error
	if projectID > 0 {
		rows, err = s.readDB.QueryContext(ctx, s.dialect.Rebind(
			"SELECT "+calendarEventSelectCols+" FROM calendar_events WHERE project_id = ? ORDER BY start_time ASC, id ASC"),
			projectID,
		)
	} else {
		rows, err = s.readDB.QueryContext(ctx,
			"SELECT "+calendarEventSelectCols+" FROM calendar_events ORDER BY start_time ASC, id ASC")
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]CalendarEvent, 0)
	for rows.Next() {
		ev, err := scanCalendarEvent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *ev)
	}
	return out, rows.Err()
}

func (s *SQLStore) GetCalendarEvent(ctx context.Context, id int64) (*CalendarEvent, error) {
	row := s.readDB.QueryRowContext(ctx, s.dialect.Rebind(
		"SELECT "+calendarEventSelectCols+" FROM calendar_events WHERE id = ?"), id)
	ev, err := scanCalendarEvent(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return ev, err
}

func (s *SQLStore) CreateCalendarEvent(ctx context.Context, ev *CalendarEvent) (*CalendarEvent, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	projectID := ev.ProjectID
	if projectID <= 0 {
		projectID = 1
	}
	eventType := strings.TrimSpace(ev.EventType)
	if eventType == "" {
		eventType = "meeting"
	}
	id, err := s.insertAndID(ctx, s.writeDB,
		`INSERT INTO calendar_events (project_id, title, description, event_type, start_time, end_time, all_day, location, creator_id, creator_name, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		projectID, ev.Title, ev.Description, eventType, ev.StartTime, ev.EndTime,
		boolToInt(ev.AllDay), ev.Location, nullableID(ev.CreatorID), ev.CreatorName, now,
	)
	if err != nil {
		return nil, err
	}
	return s.GetCalendarEvent(ctx, id)
}

func (s *SQLStore) UpdateCalendarEvent(ctx context.Context, ev *CalendarEvent) (*CalendarEvent, error) {
	projectID := ev.ProjectID
	if projectID <= 0 {
		projectID = 1
	}
	eventType := strings.TrimSpace(ev.EventType)
	if eventType == "" {
		eventType = "meeting"
	}
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(
		`UPDATE calendar_events
		 SET project_id = ?, title = ?, description = ?, event_type = ?, start_time = ?, end_time = ?, all_day = ?, location = ?
		 WHERE id = ?`),
		projectID, ev.Title, ev.Description, eventType, ev.StartTime, ev.EndTime,
		boolToInt(ev.AllDay), ev.Location, ev.ID,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetCalendarEvent(ctx, ev.ID)
}

func (s *SQLStore) DeleteCalendarEvent(ctx context.Context, id int64) error {
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(
		"DELETE FROM calendar_events WHERE id = ?"), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

const meetingPollSelectCols = `id, project_id, title, description, location, slots_json, status, scheduled_slot_id, scheduled_event_id, creator_id, creator_name, created_at`

func encodeMeetingPollSlots(slots []MeetingPollSlot) string {
	if len(slots) == 0 {
		return "[]"
	}
	b, err := json.Marshal(slots)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func decodeMeetingPollSlots(raw string) []MeetingPollSlot {
	if strings.TrimSpace(raw) == "" {
		return []MeetingPollSlot{}
	}
	var out []MeetingPollSlot
	if err := json.Unmarshal([]byte(raw), &out); err != nil || out == nil {
		return []MeetingPollSlot{}
	}
	return out
}

func scanMeetingPoll(scanner interface{ Scan(...any) error }) (*MeetingPoll, error) {
	var p MeetingPoll
	var slotsRaw string
	var scheduledEventID, creatorID sql.NullInt64
	if err := scanner.Scan(
		&p.ID, &p.ProjectID, &p.Title, &p.Description, &p.Location,
		&slotsRaw, &p.Status, &p.ScheduledSlotID, &scheduledEventID,
		&creatorID, &p.CreatorName, &p.CreatedAt,
	); err != nil {
		return nil, err
	}
	p.Slots = decodeMeetingPollSlots(slotsRaw)
	p.Votes = []MeetingPollVote{}
	p.ScheduledEventID = toNullInt64Ptr(scheduledEventID)
	p.CreatorID = toNullInt64Ptr(creatorID)
	return &p, nil
}

func scanMeetingPollVote(scanner interface{ Scan(...any) error }) (*MeetingPollVote, error) {
	var v MeetingPollVote
	var slotIDsRaw string
	if err := scanner.Scan(&v.PollID, &v.UserID, &v.UserName, &slotIDsRaw, &v.UpdatedAt); err != nil {
		return nil, err
	}
	v.SlotIDs = decodeStringSlice(slotIDsRaw)
	return &v, nil
}

func (s *SQLStore) ListMeetingPolls(ctx context.Context, projectID int64) ([]MeetingPoll, error) {
	var rows *sql.Rows
	var err error
	if projectID > 0 {
		rows, err = s.readDB.QueryContext(ctx, s.dialect.Rebind(
			"SELECT "+meetingPollSelectCols+" FROM meeting_polls WHERE project_id = ? ORDER BY id DESC"),
			projectID,
		)
	} else {
		rows, err = s.readDB.QueryContext(ctx,
			"SELECT "+meetingPollSelectCols+" FROM meeting_polls ORDER BY id DESC")
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]MeetingPoll, 0)
	pollIndex := make(map[int64]int)
	var placeholders []string
	var args []any
	for rows.Next() {
		p, err := scanMeetingPoll(rows)
		if err != nil {
			return nil, err
		}
		pollIndex[p.ID] = len(out)
		out = append(out, *p)
		placeholders = append(placeholders, "?")
		args = append(args, p.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return out, nil
	}

	vRows, err := s.readDB.QueryContext(ctx, s.dialect.Rebind(
		"SELECT poll_id, user_id, user_name, slot_ids_json, updated_at FROM meeting_poll_votes WHERE poll_id IN ("+strings.Join(placeholders, ",")+") ORDER BY updated_at ASC, user_id ASC"),
		args...,
	)
	if err != nil {
		return nil, err
	}
	defer vRows.Close()
	for vRows.Next() {
		v, err := scanMeetingPollVote(vRows)
		if err != nil {
			return nil, err
		}
		if idx, ok := pollIndex[v.PollID]; ok {
			out[idx].Votes = append(out[idx].Votes, *v)
		}
	}
	return out, vRows.Err()
}

func (s *SQLStore) GetMeetingPoll(ctx context.Context, id int64) (*MeetingPoll, error) {
	row := s.readDB.QueryRowContext(ctx, s.dialect.Rebind(
		"SELECT "+meetingPollSelectCols+" FROM meeting_polls WHERE id = ?"), id)
	p, err := scanMeetingPoll(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	vRows, err := s.readDB.QueryContext(ctx, s.dialect.Rebind(
		"SELECT poll_id, user_id, user_name, slot_ids_json, updated_at FROM meeting_poll_votes WHERE poll_id = ? ORDER BY updated_at ASC, user_id ASC"), id)
	if err != nil {
		return nil, err
	}
	defer vRows.Close()
	for vRows.Next() {
		v, err := scanMeetingPollVote(vRows)
		if err != nil {
			return nil, err
		}
		p.Votes = append(p.Votes, *v)
	}
	if err := vRows.Err(); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *SQLStore) CreateMeetingPoll(ctx context.Context, p *MeetingPoll) (*MeetingPoll, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	projectID := p.ProjectID
	if projectID <= 0 {
		projectID = 1
	}
	status := strings.TrimSpace(p.Status)
	if status == "" {
		status = "open"
	}
	id, err := s.insertAndID(ctx, s.writeDB,
		`INSERT INTO meeting_polls (project_id, title, description, location, slots_json, status, scheduled_slot_id, scheduled_event_id, creator_id, creator_name, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		projectID, p.Title, p.Description, p.Location, encodeMeetingPollSlots(p.Slots),
		status, p.ScheduledSlotID, nullableID(p.ScheduledEventID), nullableID(p.CreatorID), p.CreatorName, now,
	)
	if err != nil {
		return nil, err
	}
	return s.GetMeetingPoll(ctx, id)
}

func (s *SQLStore) UpsertMeetingPollVote(ctx context.Context, v *MeetingPollVote) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(
		`INSERT INTO meeting_poll_votes (poll_id, user_id, user_name, slot_ids_json, updated_at)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(poll_id, user_id) DO UPDATE SET
		 user_name = excluded.user_name,
		 slot_ids_json = excluded.slot_ids_json,
		 updated_at = excluded.updated_at`),
		v.PollID, v.UserID, v.UserName, encodeStringSlice(v.SlotIDs), now,
	)
	return err
}

func (s *SQLStore) FinalizeMeetingPoll(ctx context.Context, pollID int64, slotID string, eventID int64) (*MeetingPoll, error) {
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(
		`UPDATE meeting_polls
		 SET status = 'scheduled', scheduled_slot_id = ?, scheduled_event_id = ?
		 WHERE id = ? AND status = 'open'`),
		slotID, eventID, pollID,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		if _, gErr := s.GetMeetingPoll(ctx, pollID); errors.Is(gErr, ErrNotFound) {
			return nil, ErrNotFound
		}
		return nil, ErrInvalidState
	}
	return s.GetMeetingPoll(ctx, pollID)
}

func (s *SQLStore) DeleteMeetingPoll(ctx context.Context, id int64) error {
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(
		"DELETE FROM meeting_polls WHERE id = ?"), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// --- Milestones ---

const milestoneSelectCols = `id, project_id, title, description, due_date, status, creator_id, created_at, updated_at`

func scanMilestone(scanner interface{ Scan(...any) error }) (*Milestone, error) {
	var m Milestone
	var creatorID sql.NullInt64
	if err := scanner.Scan(
		&m.ID, &m.ProjectID, &m.Title, &m.Description, &m.DueDate,
		&m.Status, &creatorID, &m.CreatedAt, &m.UpdatedAt,
	); err != nil {
		return nil, err
	}
	m.CreatorID = toNullInt64Ptr(creatorID)
	return &m, nil
}

func (s *SQLStore) populateMilestoneStats(ctx context.Context, items []Milestone) error {
	if len(items) == 0 {
		return nil
	}
	idxByID := make(map[int64]int, len(items))
	placeholders := make([]string, 0, len(items))
	args := make([]any, 0, len(items))
	todayISO := time.Now().Format("2006-01-02")
	todayTime, _ := time.Parse("2006-01-02", todayISO)

	for i := range items {
		idxByID[items[i].ID] = i
		placeholders = append(placeholders, "?")
		args = append(args, items[i].ID)
		if items[i].DueDate != "" {
			if dueTime, err := time.Parse("2006-01-02", items[i].DueDate); err == nil {
				items[i].DaysLeft = int(dueTime.Sub(todayTime) / (24 * time.Hour))
				if items[i].Status == "open" && items[i].DueDate < todayISO {
					items[i].IsOverdue = true
				}
			}
		}
	}

	rows, err := s.readDB.QueryContext(ctx, s.dialect.Rebind(
		"SELECT milestone_id, status, due_date FROM tasks WHERE is_deleted = 0 AND milestone_id IN ("+strings.Join(placeholders, ",")+")"),
		args...,
	)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var mID int64
		var status, dueDate string
		if err := rows.Scan(&mID, &status, &dueDate); err != nil {
			return err
		}
		idx, ok := idxByID[mID]
		if !ok {
			continue
		}
		items[idx].TotalTasks++
		switch status {
		case "done":
			items[idx].DoneTasks++
		case "review":
			items[idx].ReviewTasks++
		}
		if status != "done" && dueDate != "" && dueDate < todayISO {
			items[idx].OverdueTasks++
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range items {
		if items[i].TotalTasks > 0 {
			items[i].CompletionRate = float64(int(float64(items[i].DoneTasks)*1000/float64(items[i].TotalTasks)+0.5)) / 10
		}
	}
	return nil
}

func (s *SQLStore) ListMilestones(ctx context.Context, projectID int64) ([]Milestone, error) {
	var rows *sql.Rows
	var err error
	if projectID > 0 {
		rows, err = s.readDB.QueryContext(ctx, s.dialect.Rebind(
			"SELECT "+milestoneSelectCols+" FROM milestones WHERE project_id = ? ORDER BY CASE WHEN due_date = '' THEN 1 ELSE 0 END, due_date ASC, id DESC"),
			projectID,
		)
	} else {
		rows, err = s.readDB.QueryContext(ctx,
			"SELECT "+milestoneSelectCols+" FROM milestones ORDER BY CASE WHEN due_date = '' THEN 1 ELSE 0 END, due_date ASC, id DESC")
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Milestone, 0)
	for rows.Next() {
		m, err := scanMilestone(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := s.populateMilestoneStats(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *SQLStore) GetMilestone(ctx context.Context, id int64) (*Milestone, error) {
	row := s.readDB.QueryRowContext(ctx, s.dialect.Rebind(
		"SELECT "+milestoneSelectCols+" FROM milestones WHERE id = ?"), id)
	m, err := scanMilestone(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	items := []Milestone{*m}
	if err := s.populateMilestoneStats(ctx, items); err != nil {
		return nil, err
	}
	return &items[0], nil
}

func (s *SQLStore) CreateMilestone(ctx context.Context, m *Milestone) (*Milestone, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	projectID := m.ProjectID
	if projectID <= 0 {
		projectID = 1
	}
	status := strings.TrimSpace(m.Status)
	if status == "" {
		status = "open"
	}
	id, err := s.insertAndID(ctx, s.writeDB,
		`INSERT INTO milestones (project_id, title, description, due_date, status, creator_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		projectID, m.Title, m.Description, m.DueDate, status, nullableID(m.CreatorID), now, now,
	)
	if err != nil {
		return nil, err
	}
	return s.GetMilestone(ctx, id)
}

func (s *SQLStore) UpdateMilestone(ctx context.Context, m *Milestone) (*Milestone, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	projectID := m.ProjectID
	if projectID <= 0 {
		projectID = 1
	}
	status := strings.TrimSpace(m.Status)
	if status == "" {
		status = "open"
	}
	res, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(
		`UPDATE milestones
		 SET project_id = ?, title = ?, description = ?, due_date = ?, status = ?, updated_at = ?
		 WHERE id = ?`),
		projectID, m.Title, m.Description, m.DueDate, status, now, m.ID,
	)
	if err != nil {
		return nil, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, ErrNotFound
	}
	return s.GetMilestone(ctx, m.ID)
}

func (s *SQLStore) DeleteMilestone(ctx context.Context, id int64) error {
	tx, err := s.writeDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, s.dialect.Rebind(
		"UPDATE tasks SET milestone_id = NULL WHERE milestone_id = ?"), id); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, s.dialect.Rebind(
		"DELETE FROM milestones WHERE id = ?"), id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

// --- System Settings ---

func (s *SQLStore) GetSetting(ctx context.Context, key string) (string, error) {
	var val string
	err := s.readDB.QueryRowContext(ctx, s.dialect.Rebind(
		"SELECT value FROM system_settings WHERE key = ?"), key).Scan(&val)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return val, err
}

func (s *SQLStore) SetSetting(ctx context.Context, key, value string) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.writeDB.ExecContext(ctx, s.dialect.Rebind(
		`INSERT INTO system_settings (key, value, updated_at)
		 VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET
		 value = excluded.value,
		 updated_at = excluded.updated_at`),
		key, value, now,
	)
	return err
}

func (s *SQLStore) ListSettings(ctx context.Context) (map[string]string, error) {
	rows, err := s.readDB.QueryContext(ctx, "SELECT key, value FROM system_settings")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}
