CREATE TABLE IF NOT EXISTS system_settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

INSERT OR IGNORE INTO system_settings (key, value, updated_at)
VALUES ('task_review_required', 'true', '2026-01-01T00:00:00Z');

CREATE TABLE IF NOT EXISTS milestones (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    project_id INTEGER NOT NULL DEFAULT 1,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    due_date TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'open',
    creator_id INTEGER NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_milestones_project ON milestones(project_id, status, due_date);

ALTER TABLE tasks ADD COLUMN milestone_id INTEGER NULL;
ALTER TABLE tasks ADD COLUMN review_note TEXT NOT NULL DEFAULT '';
ALTER TABLE tasks ADD COLUMN reviewed_by INTEGER NULL;
ALTER TABLE tasks ADD COLUMN reviewed_at TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_tasks_milestone ON tasks(milestone_id, is_deleted);
