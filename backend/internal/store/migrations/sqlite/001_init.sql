CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    role TEXT NOT NULL DEFAULT '成员',
    team_role TEXT NOT NULL DEFAULT '',
    college TEXT NOT NULL DEFAULT '',
    joined_at TEXT NOT NULL DEFAULT '',
    student_id TEXT NOT NULL DEFAULT '',
    initials TEXT NOT NULL DEFAULT '',
    is_admin INTEGER NOT NULL DEFAULT 0,
    permissions TEXT NOT NULL DEFAULT '',
    password_hash TEXT NOT NULL,
    must_change_password INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now'))
);

CREATE TABLE IF NOT EXISTS sessions (
    token_hash TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TEXT NOT NULL,
    expires_at TEXT NOT NULL,
    last_seen_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS flow_templates (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    icon TEXT NOT NULL DEFAULT 'folder',
    color TEXT NOT NULL DEFAULT 'blue',
    estimated_minutes INTEGER NOT NULL DEFAULT 2,
    form_schema TEXT NOT NULL DEFAULT '{"fields":[]}',
    is_active INTEGER NOT NULL DEFAULT 1,
    sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS flow_instances (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    template_id INTEGER NOT NULL REFERENCES flow_templates(id),
    title TEXT NOT NULL,
    applicant_id INTEGER NOT NULL REFERENCES users(id),
    assignee_id INTEGER REFERENCES users(id),
    status TEXT NOT NULL DEFAULT 'pending',
    form_data TEXT NOT NULL DEFAULT '{}',
    priority TEXT NOT NULL DEFAULT 'medium',
    due_date TEXT NOT NULL DEFAULT '',
    progress INTEGER NOT NULL DEFAULT 0,
    remark TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    finished_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS tasks (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    assignee_id INTEGER REFERENCES users(id),
    priority TEXT NOT NULL DEFAULT 'medium',
    status TEXT NOT NULL DEFAULT 'todo',
    due_date TEXT NOT NULL DEFAULT '',
    progress INTEGER NOT NULL DEFAULT 0,
    description TEXT NOT NULL DEFAULT '',
    source TEXT NOT NULL DEFAULT 'manual',
    creator_id INTEGER NOT NULL REFERENCES users(id),
    flow_instance_id INTEGER REFERENCES flow_instances(id),
    is_deleted INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    finished_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS flow_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    instance_id INTEGER NOT NULL REFERENCES flow_instances(id) ON DELETE CASCADE,
    action TEXT NOT NULL,
    operator_id INTEGER NOT NULL REFERENCES users(id),
    comment TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS audit_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    actor_id INTEGER REFERENCES users(id),
    actor_name TEXT NOT NULL DEFAULT '',
    action TEXT NOT NULL,
    target_type TEXT NOT NULL DEFAULT '',
    target_id TEXT NOT NULL DEFAULT '',
    detail TEXT NOT NULL DEFAULT '',
    ip TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_sessions_user ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_tasks_active ON tasks(is_deleted, status, id DESC);
CREATE INDEX IF NOT EXISTS idx_tasks_flow ON tasks(flow_instance_id);
CREATE INDEX IF NOT EXISTS idx_flow_instances_assignee_status ON flow_instances(assignee_id, status);
CREATE INDEX IF NOT EXISTS idx_flow_instances_applicant ON flow_instances(applicant_id);
CREATE INDEX IF NOT EXISTS idx_flow_logs_instance ON flow_logs(instance_id, id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created ON audit_logs(id DESC);

INSERT OR IGNORE INTO flow_templates (name, description, icon, color, estimated_minutes, form_schema, is_active, sort_order) VALUES
('任务安排', '分配团队任务并跟踪进度', 'task', 'indigo', 2,
 '{"fields":[{"name":"task_name","label":"任务名称","type":"text","required":true,"maxlength":120},{"name":"assignee","label":"负责人","type":"select","options_source":"users","required":true},{"name":"priority","label":"优先级","type":"radio","default":"medium","required":true,"options":[{"value":"high","label":"高"},{"value":"medium","label":"中"},{"value":"low","label":"低"}]},{"name":"due_date","label":"截止日期","type":"date","required":true},{"name":"description","label":"任务说明","type":"textarea","required":false,"maxlength":500}]}', 1, 1),
('活动审批', '提交活动方案与执行申请', 'calendar', 'teal', 3,
 '{"fields":[{"name":"title","label":"活动名称","type":"text","required":true,"maxlength":120},{"name":"assignee","label":"审批人","type":"select","options_source":"users","required":true},{"name":"due_date","label":"活动日期","type":"date","required":true},{"name":"description","label":"方案说明","type":"textarea","required":true,"maxlength":1000}]}', 1, 2),
('预算申请', '申请活动经费与物资预算', 'wallet', 'amber', 2,
 '{"fields":[{"name":"title","label":"申请事项","type":"text","required":true,"maxlength":120},{"name":"assignee","label":"审批人","type":"select","options_source":"users","required":true},{"name":"amount","label":"预算金额（元）","type":"text","required":true,"maxlength":32},{"name":"description","label":"明细说明","type":"textarea","required":true,"maxlength":1000}]}', 1, 3),
('请假申请', '提交请假申请并同步负责人', 'clock', 'cyan', 1,
 '{"fields":[{"name":"title","label":"请假事由","type":"text","required":true,"maxlength":120},{"name":"assignee","label":"审批人","type":"select","options_source":"users","required":true},{"name":"due_date","label":"开始日期","type":"date","required":true},{"name":"description","label":"补充说明","type":"textarea","required":false,"maxlength":500}]}', 1, 4),
('周报提交', '提交本周工作进展与下周计划', 'file-text', 'indigo', 3,
 '{"fields":[{"name":"title","label":"周报标题","type":"text","required":true,"maxlength":120},{"name":"assignee","label":"审阅人","type":"select","options_source":"users","required":true},{"name":"description","label":"本周进展与计划","type":"textarea","required":true,"maxlength":1000}]}', 1, 5),
('物资借用', '借用设备或物资并登记归还日期', 'package', 'ai', 1,
 '{"fields":[{"name":"title","label":"借用物资","type":"text","required":true,"maxlength":120},{"name":"assignee","label":"管理员","type":"select","options_source":"users","required":true},{"name":"due_date","label":"预计归还日期","type":"date","required":true},{"name":"description","label":"用途备注","type":"textarea","required":false,"maxlength":500}]}', 1, 6);
