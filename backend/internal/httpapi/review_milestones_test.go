package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"teamboard/internal/service"
	"teamboard/internal/store"
)

func createUserWithRole(t *testing.T, h http.Handler, adminCookie *http.Cookie, username, name, role, studentID string) (int64, *http.Cookie) {
	t.Helper()
	rec := doJSON(h, "POST", "/api/users", map[string]any{
		"username":   username,
		"name":       name,
		"role":       role,
		"student_id": studentID,
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create user %s failed: %d %s", username, rec.Code, rec.Body.String())
	}
	var resp struct {
		User store.User `json:"user"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	initPass := "tb@" + studentID
	cookie := loginCookie(t, h, username, initPass)
	rec = doJSON(h, "POST", "/api/users/change-password", map[string]string{
		"old_password": initPass,
		"new_password": "UserPass123!",
	}, cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("activate user %s failed: %d %s", username, rec.Code, rec.Body.String())
	}
	return resp.User.ID, loginCookie(t, h, username, "UserPass123!")
}

func TestTaskReviewWorkflowAndSettings(t *testing.T) {
	srv, h, st := newTestServer(t)
	adminCookie := loginCookie(t, h, "admin", "admin123456")

	leadID, leadCookie := createUserWithRole(t, h, adminCookie, "lead_u", "项目负责人", "负责人", "20260201")
	memberID, memberCookie := createUserWithRole(t, h, adminCookie, "mem_u", "普通成员", "成员", "20260202")

	// 1. Default setting should be task_review_required = true.
	rec := doJSON(h, "GET", "/api/settings", nil, memberCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("get settings failed: %d %s", rec.Code, rec.Body.String())
	}
	var setResp struct {
		TaskReviewRequired bool `json:"task_review_required"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &setResp)
	if !setResp.TaskReviewRequired {
		t.Fatalf("expected default task_review_required=true")
	}

	// 2. Normal member cannot create a task directly with status="done".
	rec = doJSON(h, "POST", "/api/tasks", map[string]any{
		"title":  "直接完成测试",
		"status": "done",
	}, memberCookie)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 when member creates done task, got %d %s", rec.Code, rec.Body.String())
	}

	// Member creates a doing task assigned to self.
	rec = doJSON(h, "POST", "/api/tasks", map[string]any{
		"title":       "实现验收流程",
		"status":      "doing",
		"progress":    60,
		"assignee_id": memberID,
	}, memberCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("member create task failed: %d %s", rec.Code, rec.Body.String())
	}
	var createdTask store.Task
	_ = json.Unmarshal(rec.Body.Bytes(), &createdTask)

	// Member cannot directly PUT status="done".
	rec = doJSON(h, "PUT", fmt.Sprintf("/api/tasks/%d", createdTask.ID), map[string]any{
		"title":    createdTask.Title,
		"status":   "done",
		"progress": 100,
	}, memberCookie)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 when member marks done directly, got %d %s", rec.Code, rec.Body.String())
	}

	// Member CAN submit for review.
	rec = doJSON(h, "POST", fmt.Sprintf("/api/tasks/%d/submit-review", createdTask.ID), map[string]any{
		"note": "已完成联调，请验收",
	}, memberCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("submit-review failed: %d %s", rec.Code, rec.Body.String())
	}
	var reviewTask store.Task
	_ = json.Unmarshal(rec.Body.Bytes(), &reviewTask)
	if reviewTask.Status != "review" || reviewTask.Progress != 95 || reviewTask.ReviewNote != "已完成联调，请验收" {
		t.Fatalf("unexpected task after submit-review: %+v", reviewTask)
	}

	// Verify lead received review submission notification.
	srv.Bus.Wait()
	notifs, err := st.ListNotifications(context.Background(), leadID, 20)
	if err != nil {
		t.Fatalf("list lead notifications: %v", err)
	}
	foundReviewSubNotif := false
	for _, n := range notifs {
		if n.EventType == "task.review_submitted" {
			foundReviewSubNotif = true
			break
		}
	}
	if !foundReviewSubNotif {
		t.Fatalf("expected lead to receive task.review_submitted notification, got %+v", notifs)
	}

	// Member cannot call /review -> 403.
	rec = doJSON(h, "POST", fmt.Sprintf("/api/tasks/%d/review", createdTask.ID), map[string]any{
		"decision": "approve",
	}, memberCookie)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when member calls /review, got %d %s", rec.Code, rec.Body.String())
	}

	// 3. Lead (non-admin) rejects the review -> status="doing", progress <= 80.
	rec = doJSON(h, "POST", fmt.Sprintf("/api/tasks/%d/review", createdTask.ID), map[string]any{
		"decision": "reject",
		"note":     "请补充单元测试",
	}, leadCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("lead reject failed: %d %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &reviewTask)
	if reviewTask.Status != "doing" || reviewTask.Progress > 80 || reviewTask.ReviewNote != "请补充单元测试" || reviewTask.ReviewedBy == nil || *reviewTask.ReviewedBy != leadID {
		t.Fatalf("unexpected task after reject: %+v", reviewTask)
	}

	// Member re-submits, then Lead approves -> status="done", progress=100, reviewed_by=leadID.
	rec = doJSON(h, "POST", fmt.Sprintf("/api/tasks/%d/submit-review", createdTask.ID), map[string]any{
		"note": "已补充单测",
	}, memberCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("re-submit review failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(h, "POST", fmt.Sprintf("/api/tasks/%d/review", createdTask.ID), map[string]any{
		"decision": "approve",
		"note":     "验收通过",
	}, leadCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("lead approve failed: %d %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &reviewTask)
	if reviewTask.Status != "done" || reviewTask.Progress != 100 || reviewTask.ReviewedBy == nil || *reviewTask.ReviewedBy != leadID || reviewTask.FinishedAt == "" {
		t.Fatalf("unexpected task after approve: %+v", reviewTask)
	}

	// Member cannot reopen an accepted task while task_review_required=true -> 403.
	rec = doJSON(h, "PUT", fmt.Sprintf("/api/tasks/%d", createdTask.ID), map[string]any{
		"title":    createdTask.Title,
		"status":   "doing",
		"progress": 50,
	}, memberCookie)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when member reopens done task, got %d %s", rec.Code, rec.Body.String())
	}

	// Verify Markdown & CSV export handles "review" status cleanly.
	rec = doJSON(h, "POST", "/api/tasks", map[string]any{
		"title":  "待验收导出任务",
		"status": "review",
	}, memberCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create review task failed: %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(h, "GET", "/api/export/markdown?preview=1", nil, memberCookie)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "待验收") || !strings.Contains(rec.Body.String(), "待验收导出任务") {
		t.Fatalf("markdown export missing review task: code=%d body=%s", rec.Code, rec.Body.String())
	}
	rec = doJSON(h, "GET", "/api/export/csv", nil, memberCookie)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "待验收") {
		t.Fatalf("csv export missing review label: code=%d body=%s", rec.Code, rec.Body.String())
	}

	// 4. Lead cannot toggle admin settings -> 403; Admin toggles task_review_required=false.
	rec = doJSON(h, "PUT", "/api/admin/settings", map[string]any{
		"task_review_required": false,
	}, leadCookie)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin settings update, got %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(h, "PUT", "/api/admin/settings", map[string]any{
		"task_review_required": false,
	}, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin update settings failed: %d %s", rec.Code, rec.Body.String())
	}

	// Now member CAN mark task done directly.
	rec = doJSON(h, "POST", "/api/tasks", map[string]any{
		"title":  "关闭开关后直接完成",
		"status": "done",
	}, memberCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 when task_review_required=false, got %d %s", rec.Code, rec.Body.String())
	}

	// 5. Flow-derived task (source="flow") is unlocked and editable/deletable.
	tpls, err := st.ListFlowTemplates(context.Background())
	if err != nil {
		t.Fatalf("list templates: %v", err)
	}
	var taskFlowTplID int64
	for _, tpl := range tpls {
		if tpl.Name == "任务安排" {
			taskFlowTplID = tpl.ID
			break
		}
	}
	if taskFlowTplID <= 0 {
		t.Fatalf("expected 任务安排 template")
	}
	flowDet, err := st.CreateFlowInstance(context.Background(), &store.FlowInstance{
		TemplateID:  taskFlowTplID,
		Title:       "流程派生可编辑任务",
		ApplicantID: memberID,
		AssigneeID:  &leadID,
		Priority:    "medium",
	}, []int64{leadID}, nil, true)
	if err != nil || flowDet == nil {
		t.Fatalf("create flow instance failed: %v", err)
	}

	allTasks, err := st.ListTasks(context.Background(), 0)
	if err != nil {
		t.Fatalf("list tasks: %v", err)
	}
	var flowTask *store.Task
	for i := range allTasks {
		if allTasks[i].Source == "flow" && allTasks[i].FlowInstanceID != nil && *allTasks[i].FlowInstanceID == flowDet.ID {
			flowTask = &allTasks[i]
			break
		}
	}
	if flowTask == nil {
		t.Fatalf("expected linked flow task")
	}

	rec = doJSON(h, "PUT", fmt.Sprintf("/api/tasks/%d", flowTask.ID), map[string]any{
		"title":       "流程派生可编辑任务-已更新",
		"status":      "doing",
		"progress":    40,
		"assignee_id": memberID,
	}, memberCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 updating flow-derived task, got %d %s", rec.Code, rec.Body.String())
	}
	rec = doJSON(h, "DELETE", fmt.Sprintf("/api/tasks/%d", flowTask.ID), nil, memberCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting flow-derived task, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestMilestonesAndProgressAnalytics(t *testing.T) {
	_, h, st := newTestServer(t)
	adminCookie := loginCookie(t, h, "admin", "admin123456")

	leadID, leadCookie := createUserWithRole(t, h, adminCookie, "lead_ms", "研发负责人", "负责人", "20260301")
	memberID, memberCookie := createUserWithRole(t, h, adminCookie, "mem_ms", "开发成员", "成员", "20260302")

	// 1. Member cannot create milestone -> 403.
	rec := doJSON(h, "POST", "/api/milestones", map[string]any{
		"title": "越权里程碑",
	}, memberCookie)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for member creating milestone, got %d %s", rec.Code, rec.Body.String())
	}

	// Lead creates milestone -> 201.
	dueSoonDate := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	overdueDate := time.Now().AddDate(0, 0, -2).Format("2006-01-02")
	rec = doJSON(h, "POST", "/api/milestones", map[string]any{
		"project_id":  1,
		"title":       "v0.4 里程碑",
		"description": "验收与进度分析上线",
		"due_date":    dueSoonDate,
	}, leadCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("lead create milestone failed: %d %s", rec.Code, rec.Body.String())
	}
	var ms store.Milestone
	_ = json.Unmarshal(rec.Body.Bytes(), &ms)
	if ms.ID <= 0 || ms.Title != "v0.4 里程碑" || ms.Status != "open" {
		t.Fatalf("unexpected milestone: %+v", ms)
	}

	// Lead updates milestone -> 200.
	rec = doJSON(h, "PUT", fmt.Sprintf("/api/milestones/%d", ms.ID), map[string]any{
		"title": "v0.4 核心里程碑",
	}, leadCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("lead update milestone failed: %d %s", rec.Code, rec.Body.String())
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &ms)
	if ms.Title != "v0.4 核心里程碑" {
		t.Fatalf("expected updated milestone title, got %+v", ms)
	}

	// Member can list milestones -> 200.
	rec = doJSON(h, "GET", "/api/milestones?project_id=1", nil, memberCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("list milestones failed: %d %s", rec.Code, rec.Body.String())
	}

	// 2. Create tasks assigned to milestone (1 done, 1 review, 1 due soon, 1 overdue).
	_, err := st.CreateTask(context.Background(), &store.Task{
		ProjectID:   1,
		MilestoneID: &ms.ID,
		Title:       "已完成里程碑任务",
		AssigneeID:  &memberID,
		Status:      "done",
		Priority:    "medium",
		Source:      "manual",
		CreatorID:   leadID,
	})
	if err != nil {
		t.Fatalf("seed done task: %v", err)
	}

	rec = doJSON(h, "POST", "/api/tasks", map[string]any{
		"project_id":   1,
		"milestone_id": ms.ID,
		"title":        "待验收里程碑任务",
		"assignee_id":  memberID,
		"status":       "review",
		"due_date":     dueSoonDate,
		"priority":     "high",
	}, memberCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create review task in milestone failed: %d %s", rec.Code, rec.Body.String())
	}

	overdueTask, err := st.CreateTask(context.Background(), &store.Task{
		ProjectID:   1,
		MilestoneID: &ms.ID,
		Title:       "已逾期里程碑任务",
		AssigneeID:  &memberID,
		DueDate:     overdueDate,
		Status:      "doing",
		Priority:    "high",
		Source:      "manual",
		CreatorID:   leadID,
	})
	if err != nil {
		t.Fatalf("seed overdue task: %v", err)
	}

	// 3. Progress analytics access control: Member -> 403, Lead -> 200, Admin -> 200.
	rec = doJSON(h, "GET", "/api/stats/progress", nil, memberCookie)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for member progress stats, got %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(h, "GET", "/api/stats/progress?project_id=1", nil, leadCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("lead progress stats failed: %d %s", rec.Code, rec.Body.String())
	}
	var prog service.ProgressOverview
	_ = json.Unmarshal(rec.Body.Bytes(), &prog)
	if prog.Summary.TotalTasks != 3 || prog.Summary.DoneTasks != 1 || prog.Summary.ReviewTasks != 1 ||
		prog.Summary.DoingTasks != 1 || prog.Summary.OverdueTasks != 1 || prog.Summary.DueSoonTasks != 1 ||
		!prog.Summary.TaskReviewRequired {
		t.Fatalf("unexpected progress summary: %+v", prog.Summary)
	}
	if len(prog.Milestones) != 1 || prog.Milestones[0].TotalTasks != 3 || prog.Milestones[0].DoneTasks != 1 || prog.Milestones[0].OverdueTasks != 1 {
		t.Fatalf("unexpected milestone stats: %+v", prog.Milestones)
	}
	if len(prog.OverdueTasks) != 1 || prog.OverdueTasks[0].ID != overdueTask.ID || prog.OverdueTasks[0].DaysOverdue != 2 {
		t.Fatalf("unexpected overdue tasks: %+v", prog.OverdueTasks)
	}
	if len(prog.DueSoonTasks) != 1 || prog.DueSoonTasks[0].DaysLeft != 1 {
		t.Fatalf("unexpected due soon tasks: %+v", prog.DueSoonTasks)
	}
	if len(prog.PendingReviewTasks) != 1 || prog.PendingReviewTasks[0].Title != "待验收里程碑任务" {
		t.Fatalf("unexpected pending review tasks: %+v", prog.PendingReviewTasks)
	}
	if len(prog.Members) < 3 || prog.Members[0].ID != memberID || prog.Members[0].Total != 3 || prog.Members[0].Overdue != 1 {
		t.Fatalf("unexpected member progress ordering/stats: %+v", prog.Members)
	}

	rec = doJSON(h, "GET", "/api/stats/progress", nil, adminCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("admin progress stats failed: %d %s", rec.Code, rec.Body.String())
	}

	// 4. Delete milestone clears milestone_id on tasks without deleting tasks.
	rec = doJSON(h, "DELETE", fmt.Sprintf("/api/milestones/%d", ms.ID), nil, leadCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("lead delete milestone failed: %d %s", rec.Code, rec.Body.String())
	}
	reloadedTask, err := st.GetTask(context.Background(), overdueTask.ID)
	if err != nil {
		t.Fatalf("expected task to remain after milestone delete: %v", err)
	}
	if reloadedTask.MilestoneID != nil || reloadedTask.MilestoneTitle != "" {
		t.Fatalf("expected milestone_id cleared after milestone delete, got %+v", reloadedTask)
	}
}
