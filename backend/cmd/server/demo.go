package main

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"teamboard/internal/auth"
	"teamboard/internal/store"
)

const demoPassword = "DemoPass123!"

// seedDemoData populates a fresh database with realistic sample spaces, members,
// tasks, subtasks, comments, approval flows, and an automation rule for quick evaluation.
// It is strictly a no-op if users already exist so production databases are never touched.
func seedDemoData(ctx context.Context, st store.Store, logger *slog.Logger) error {
	count, err := st.CountUsers(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		logger.Info("database already has users; skipping seed-demo to protect existing data", "users", count)
		return nil
	}

	hash, err := auth.HashPassword(demoPassword)
	if err != nil {
		return err
	}
	today := time.Now().Format("2006-01-02")
	dayOffset := func(days int) string {
		return time.Now().AddDate(0, 0, days).Format("2006-01-02")
	}

	usersSpec := []store.User{
		{
			Username: "demo_admin", Name: "林致远（管理员）", Role: "系统管理员", TeamRole: "系统管理员",
			College: "计算机学院", JoinedAt: today, Initials: "林", IsAdmin: true,
			Permissions:  []string{"team:manage", "task:manage", "flow:manage", "admin:access"},
			PasswordHash: hash, MustChangePassword: false, IsActive: true,
		},
		{
			Username: "demo_lead", Name: "陈思琪（负责人）", Role: "负责人", TeamRole: "研发负责人",
			College: "软件学院", JoinedAt: today, Initials: "陈", IsAdmin: false,
			Permissions:  []string{"task:manage", "flow:manage"},
			PasswordHash: hash, MustChangePassword: false, IsActive: true,
		},
		{
			Username: "demo_alice", Name: "周明宇", Role: "成员", TeamRole: "前端开发",
			College: "软件学院", JoinedAt: today, Initials: "周", IsAdmin: false,
			Permissions: []string{}, PasswordHash: hash, MustChangePassword: false, IsActive: true,
		},
		{
			Username: "demo_bob", Name: "许嘉禾", Role: "成员", TeamRole: "后端与运维",
			College: "计算机学院", JoinedAt: today, Initials: "许", IsAdmin: false,
			Permissions: []string{}, PasswordHash: hash, MustChangePassword: false, IsActive: true,
		},
	}

	createdUsers := make(map[string]*store.User, len(usersSpec))
	for i := range usersSpec {
		u, err := st.CreateUser(ctx, &usersSpec[i])
		if err != nil {
			return fmt.Errorf("create demo user %s: %w", usersSpec[i].Username, err)
		}
		createdUsers[u.Username] = u
	}

	admin := createdUsers["demo_admin"]
	lead := createdUsers["demo_lead"]
	alice := createdUsers["demo_alice"]
	bob := createdUsers["demo_bob"]

	// Create a second project space alongside default space (id=1)
	space2, err := st.CreateProject(ctx, &store.Project{
		Name:        "2026 春季竞赛冲刺",
		KeyCode:     "SPRINT",
		Description: "用于演示多项目空间隔离、看板排期与跨角色审批流转",
		Color:       "emerald",
		CreatorID:   &admin.ID,
	})
	if err != nil {
		return fmt.Errorf("create demo project: %w", err)
	}

	// Seed milestones across both spaces
	ms1, err := st.CreateMilestone(ctx, &store.Milestone{
		ProjectID:   1,
		Title:       "v0.3 核心协作交付",
		Description: "完成通知渠道抽象、团队日历与任务轻量验收闭环",
		DueDate:     dayOffset(5),
		Status:      "open",
		CreatorID:   &lead.ID,
	})
	if err != nil {
		return fmt.Errorf("create demo milestone 1: %w", err)
	}
	ms2, err := st.CreateMilestone(ctx, &store.Milestone{
		ProjectID:   space2.ID,
		Title:       "春季赛原型答辩",
		Description: "完成答辩演示脚本与极端低资源环境验证",
		DueDate:     dayOffset(10),
		Status:      "open",
		CreatorID:   &lead.ID,
	})
	if err != nil {
		return fmt.Errorf("create demo milestone 2: %w", err)
	}

	// Seed realistic tasks across both spaces
	tasksSpec := []struct {
		projectID  int64
		milestone  *store.Milestone
		title      string
		desc       string
		status     string
		priority   string
		assignee   *store.User
		progress   int
		due        string
		reviewNote string
		tags       []string
		subtasks   []struct {
			title string
			done  bool
		}
		comment string
	}{
		{
			projectID: 1, milestone: ms1, title: "完成 v0.3 通知渠道抽象层设计", desc: "优先支持 SMTP 邮件与 OneBot v11 QQ 机器人，并兼容飞书/钉钉/企微。",
			status: "doing", priority: "high", assignee: bob, progress: 60, due: dayOffset(2),
			tags: []string{"后端", "通知"},
			subtasks: []struct {
				title string
				done  bool
			}{
				{"定义 ChannelProvider 抽象接口", true},
				{"实现 SMTP TLS 邮件投递与测试发信", true},
				{"对接 OneBot v11 群消息推送", false},
			},
			comment: "接口定义已评审通过，本周内完成 SMTP + QQ 联调。",
		},
		{
			projectID: 1, milestone: ms1, title: "优化移动端审批抽屉手势体验", desc: "确保小屏手机单手可快速查看多级审批节点与抄送人。",
			status: "review", priority: "medium", assignee: alice, progress: 95, due: dayOffset(4),
			reviewNote: "已完成移动端抽屉适配，请负责人验收",
			tags:       []string{"前端", "移动端"},
			subtasks: []struct {
				title string
				done  bool
			}{
				{"调整抽屉头部操作区间距", true},
				{"补充窄屏滚动边界测试", true},
			},
		},
		{
			projectID: 1, milestone: ms1, title: "配置 Linux 生产环境自动备份与监控", desc: "开启每日 SQLite VACUUM INTO 热备份并保留 14 天快照。",
			status: "done", priority: "high", assignee: bob, progress: 100, due: dayOffset(-1),
			tags:    []string{"运维", "Linux"},
			comment: "已在 0.5C / 128M 容器验证通过，内存稳定在 27 MiB 以内。",
		},
		{
			projectID: 1, milestone: ms1, title: "整理本周团队进展与风险周报", desc: "使用一键 Markdown 周报导出功能生成并同步指导老师。",
			status: "doing", priority: "low", assignee: lead, progress: 45, due: dayOffset(-2),
			tags: []string{"周报"},
		},
		{
			projectID: space2.ID, milestone: ms2, title: "竞赛答辩 PPT 与现场 Demo 演练", desc: "重点演示多级审批防绕过、无代码自动化与高并发低内存表现。",
			status: "doing", priority: "high", assignee: lead, progress: 50, due: dayOffset(3),
			tags: []string{"答辩", "重点"},
			subtasks: []struct {
				title string
				done  bool
			}{
				{"完成架构图与压测数据页", true},
				{"录制 3 分钟备用演示视频", false},
			},
		},
		{
			projectID: space2.ID, milestone: ms2, title: "采购演示用树莓派与电源模块", desc: "验证 0.25C / 64M 极限部署场景。",
			status: "done", priority: "medium", assignee: alice, progress: 100, due: dayOffset(-2),
			tags: []string{"硬件", "预算"},
		},
	}

	for _, ts := range tasksSpec {
		assigneeID := ts.assignee.ID
		var milestoneID *int64
		if ts.milestone != nil {
			mid := ts.milestone.ID
			milestoneID = &mid
		}
		created, err := st.CreateTask(ctx, &store.Task{
			ProjectID:   ts.projectID,
			MilestoneID: milestoneID,
			Title:       ts.title,
			Description: ts.desc,
			Status:      ts.status,
			Priority:    ts.priority,
			AssigneeID:  &assigneeID,
			Assignee:    ts.assignee.Name,
			Progress:    ts.progress,
			DueDate:     ts.due,
			ReviewNote:  ts.reviewNote,
			Tags:        ts.tags,
			Source:      "manual",
			CreatorID:   lead.ID,
		})
		if err != nil {
			return fmt.Errorf("create demo task %q: %w", ts.title, err)
		}
		for _, sub := range ts.subtasks {
			s, err := st.CreateTaskSubtask(ctx, &store.TaskSubtask{
				TaskID: created.ID,
				Title:  sub.title,
				IsDone: sub.done,
			})
			if err != nil {
				return fmt.Errorf("create demo subtask: %w", err)
			}
			if sub.done && !s.IsDone {
				s.IsDone = true
				_, _ = st.UpdateTaskSubtask(ctx, s)
			}
		}
		if ts.comment != "" {
			aid := ts.assignee.ID
			_, _ = st.CreateTaskComment(ctx, &store.TaskComment{
				TaskID:   created.ID,
				AuthorID: &aid,
				Content:  ts.comment,
			})
		}
	}

	// Seed sample approval flows (1 pending multi-step, 1 approved)
	tpls, err := st.ListFlowTemplates(ctx)
	if err == nil && len(tpls) > 0 {
		var customTpl, fixedTpl *store.FlowTemplate
		for i := range tpls {
			if tpls[i].ApprovalMode == "fixed" && fixedTpl == nil {
				fixedTpl = &tpls[i]
			} else if tpls[i].ApprovalMode != "fixed" && customTpl == nil {
				customTpl = &tpls[i]
			}
		}
		if fixedTpl != nil {
			_, _ = st.CreateFlowInstance(ctx, &store.FlowInstance{
				TemplateID:   fixedTpl.ID,
				Title:        "竞赛服务器与域名年度续费预算申请",
				ApplicantID:  alice.ID,
				AssigneeID:   &lead.ID,
				FormDataJSON: `{"title":"竞赛服务器与域名年度续费预算申请","amount":"680 元","reason":"用于团队线上部署与 HTTPS 演示环境"}`,
				Priority:     "high",
			}, []int64{lead.ID, admin.ID}, []int64{bob.ID}, false)
		}
		if customTpl != nil {
			det, err := st.CreateFlowInstance(ctx, &store.FlowInstance{
				TemplateID:   customTpl.ID,
				Title:        "周末线上联调安排",
				ApplicantID:  bob.ID,
				AssigneeID:   &lead.ID,
				FormDataJSON: `{"title":"周末线上联调安排","detail":"周六下午 14:00 进行全链路压测复盘"}`,
				Priority:     "medium",
			}, []int64{lead.ID}, []int64{alice.ID}, false)
			if err == nil && det != nil {
				_, _ = st.TransitionFlow(ctx, det.ID, lead.ID, "approve", "时间没问题，按计划执行")
			}
		}
	}

	// Seed 1 sample no-code automation rule
	_, _ = st.CreateAutomationRule(ctx, &store.AutomationRule{
		Name:         "高优先级任务自动通知管理员",
		Description:  "新建高优先级任务时自动向系统管理员发送站内提醒",
		TriggerEvent: "task.created",
		IsActive:     true,
		Conditions: []store.AutomationCondition{
			{Field: "priority", Op: "eq", Value: "high"},
		},
		Actions: []store.AutomationAction{
			{Type: "notify_user", Params: map[string]string{
				"user_id": fmt.Sprintf("%d", admin.ID),
				"title":   "高优先级任务提醒",
				"body":    "团队新增了一条高优先级任务，请关注进度。",
			}},
		},
		CreatedBy: &admin.ID,
	})

	fmt.Println("============================================================")
	fmt.Println("TeamBoard demo data seeded successfully! (FOR LOCAL DEMO ONLY)")
	fmt.Println("------------------------------------------------------------")
	fmt.Printf("  System Admin : demo_admin / %s\n", demoPassword)
	fmt.Printf("  Team Lead    : demo_lead  / %s\n", demoPassword)
	fmt.Printf("  Member Alice : demo_alice / %s\n", demoPassword)
	fmt.Printf("  Member Bob   : demo_bob   / %s\n", demoPassword)
	fmt.Println("============================================================")
	return nil
}
