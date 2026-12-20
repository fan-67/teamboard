ALTER TABLE flow_instances ADD COLUMN current_step INTEGER NOT NULL DEFAULT 1;
ALTER TABLE flow_instances ADD COLUMN total_steps INTEGER NOT NULL DEFAULT 1;

CREATE TABLE IF NOT EXISTS flow_steps (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    instance_id INTEGER NOT NULL REFERENCES flow_instances(id) ON DELETE CASCADE,
    step_order INTEGER NOT NULL,
    approver_id INTEGER NOT NULL REFERENCES users(id),
    status TEXT NOT NULL DEFAULT 'pending',
    comment TEXT NOT NULL DEFAULT '',
    acted_at TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_flow_steps_instance ON flow_steps(instance_id, step_order);
CREATE INDEX IF NOT EXISTS idx_flow_steps_approver ON flow_steps(approver_id, status);

CREATE TABLE IF NOT EXISTS flow_cc (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    instance_id INTEGER NOT NULL REFERENCES flow_instances(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TEXT NOT NULL,
    UNIQUE(instance_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_flow_cc_user ON flow_cc(user_id, instance_id);

CREATE TABLE IF NOT EXISTS automation_rules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    project_id INTEGER NOT NULL DEFAULT 0,
    trigger_event TEXT NOT NULL,
    conditions_json TEXT NOT NULL DEFAULT '[]',
    actions_json TEXT NOT NULL DEFAULT '[]',
    is_active INTEGER NOT NULL DEFAULT 1,
    run_count INTEGER NOT NULL DEFAULT 0,
    last_run_at TEXT NOT NULL DEFAULT '',
    last_status TEXT NOT NULL DEFAULT '',
    created_by INTEGER REFERENCES users(id),
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_automation_rules_trigger ON automation_rules(is_active, trigger_event);

CREATE TABLE IF NOT EXISTS automation_runs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    rule_id INTEGER NOT NULL REFERENCES automation_rules(id) ON DELETE CASCADE,
    rule_name TEXT NOT NULL DEFAULT '',
    event_type TEXT NOT NULL,
    target_id INTEGER NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'success',
    summary TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_automation_runs_rule ON automation_runs(rule_id, id DESC);
CREATE INDEX IF NOT EXISTS idx_automation_runs_recent ON automation_runs(id DESC);
