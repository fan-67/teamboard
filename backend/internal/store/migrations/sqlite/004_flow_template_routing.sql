ALTER TABLE flow_templates ADD COLUMN approval_mode TEXT NOT NULL DEFAULT 'custom';
ALTER TABLE flow_templates ADD COLUMN default_approver_ids TEXT NOT NULL DEFAULT '[]';
ALTER TABLE flow_templates ADD COLUMN default_cc_ids TEXT NOT NULL DEFAULT '[]';
ALTER TABLE flow_templates ADD COLUMN allow_self_approval INTEGER NOT NULL DEFAULT 0;

UPDATE flow_templates SET approval_mode = 'fixed' WHERE name IN ('活动审批', '预算申请', '请假申请', '物资借用');
