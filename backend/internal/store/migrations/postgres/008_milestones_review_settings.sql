CREATE TABLE IF NOT EXISTS system_settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

INSERT INTO system_settings (key, value, updated_at)
VALUES ('task_review_required', 'true', '2026-01-01T00:00:00Z')
ON CONFLICT (key) DO NOTHING;

CREATE TABLE IF NOT EXISTS milestones (
    id BIGSERIAL PRIMARY KEY,
    project_id BIGINT NOT NULL DEFAULT 1,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    due_date TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'open',
    creator_id BIGINT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_milestones_project ON milestones(project_id, status, due_date);

ALTER TABLE tasks ADD COLUMN IF NOT EXISTS milestone_id BIGINT NULL;
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS review_note TEXT NOT NULL DEFAULT '';
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS reviewed_by BIGINT NULL;
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS reviewed_at TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_tasks_milestone ON tasks(milestone_id, is_deleted);
