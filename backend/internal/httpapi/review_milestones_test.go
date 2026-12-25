package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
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

func TestTaskReviewEdgeCasesAndConcurrency(t *testing.T) {
	_, h, st := newTestServer(t)
	adminCookie := loginCookie(t, h, "admin", "admin123456")

	leadID, leadCookie := createUserWithRole(t, h, adminCookie, "race_lead", "验收负责人", "负责人", "20260401")
	mem1ID, mem1Cookie := createUserWithRole(t, h, adminCookie, "race_mem1", "开发成员一", "成员", "20260402")
	_, mem2Cookie := createUserWithRole(t, h, adminCookie, "race_mem2", "开发成员二", "成员", "20260403")
	_ = leadID

	// 1. Concurrent double-review race: 10 goroutines race on POST /api/tasks/{id}/review.
	rec := doJSON(h, "POST", "/api/tasks", map[string]any{
		"title":       "并发验收防重入任务",
		"status":      "doing",
		"progress":    70,
		"assignee_id": mem1ID,
	}, mem1Cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create race task failed: %d %s", rec.Code, rec.Body.String())
	}
	var raceTask store.Task
	_ = json.Unmarshal(rec.Body.Bytes(), &raceTask)

	rec = doJSON(h, "POST", fmt.Sprintf("/api/tasks/%d/submit-review", raceTask.ID), map[string]any{
		"note": "请求并发验收",
	}, mem1Cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("submit race task failed: %d %s", rec.Code, rec.Body.String())
	}

	const racers = 10
	startCh := make(chan struct{})
	codes := make(chan int, racers)
	var wg sync.WaitGroup
	for i := 0; i < racers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-startCh
			cookie := leadCookie
			if idx%2 == 1 {
				cookie = adminCookie
			}
			decision := "approve"
			if idx%3 == 0 {
				decision = "reject"
			}
			r := doJSON(h, "POST", fmt.Sprintf("/api/tasks/%d/review", raceTask.ID), map[string]any{
				"decision": decision,
				"note":     fmt.Sprintf("racer-%d", idx),
			}, cookie)
			codes <- r.Code
		}(i)
	}
	close(startCh)
	wg.Wait()
	close(codes)

	okCount := 0
	conflictOrBadCount := 0
	for code := range codes {
		switch code {
		case http.StatusOK:
			okCount++
		case http.StatusBadRequest, http.StatusConflict:
			conflictOrBadCount++
		default:
			t.Fatalf("unexpected status code in concurrent review race: %d", code)
		}
	}
	if okCount != 1 || conflictOrBadCount != racers-1 {
		t.Fatalf("expected exactly 1 winner and %d rejected/conflicted, got ok=%d conflictOrBad=%d", racers-1, okCount, conflictOrBadCount)
	}

	// 2. Cross-project milestone mismatch (Project 1 task referencing Project 2 milestone -> 422).
	rec = doJSON(h, "POST", "/api/projects", map[string]any{
		"name":     "第二空间",
		"key_code": "PROJ2",
	}, adminCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create project 2 failed: %d %s", rec.Code, rec.Body.String())
	}
	var proj2 store.Project
	_ = json.Unmarshal(rec.Body.Bytes(), &proj2)

	rec = doJSON(h, "POST", "/api/milestones", map[string]any{
		"project_id": proj2.ID,
		"title":      "空间2里程碑",
	}, leadCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create milestone in project 2 failed: %d %s", rec.Code, rec.Body.String())
	}
	var msProj2 store.Milestone
	_ = json.Unmarshal(rec.Body.Bytes(), &msProj2)

	// Create task in project 1 with project 2 milestone -> 422.
	rec = doJSON(h, "POST", "/api/tasks", map[string]any{
		"project_id":   1,
		"milestone_id": msProj2.ID,
		"title":        "跨空间里程碑创建",
	}, leadCookie)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for cross-project milestone on create, got %d %s", rec.Code, rec.Body.String())
	}

	// Update existing task in project 1 with project 2 milestone -> 422.
	rec = doJSON(h, "POST", "/api/tasks", map[string]any{
		"project_id": 1,
		"title":      "空间1普通任务",
	}, mem1Cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create task in project 1 failed: %d %s", rec.Code, rec.Body.String())
	}
	var proj1Task store.Task
	_ = json.Unmarshal(rec.Body.Bytes(), &proj1Task)

	rec = doJSON(h, "PUT", fmt.Sprintf("/api/tasks/%d", proj1Task.ID), map[string]any{
		"project_id":   1,
		"milestone_id": msProj2.ID,
		"title":        proj1Task.Title,
		"status":       "doing",
	}, mem1Cookie)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for cross-project milestone on update, got %d %s", rec.Code, rec.Body.String())
	}

	// 3. RBAC & Anti-Bypass checks.
	// Member attempting to reopen an accepted done task when task_review_required=true -> 403.
	doneTask, err := st.CreateTask(context.Background(), &store.Task{
		ProjectID:  1,
		Title:      "已验收任务不可重开",
		AssigneeID: &mem1ID,
		Status:     "done",
		Progress:   100,
		Priority:   "medium",
		Source:     "manual",
		CreatorID:  mem1ID,
	})
	if err != nil {
		t.Fatalf("seed done task: %v", err)
	}
	rec = doJSON(h, "PUT", fmt.Sprintf("/api/tasks/%d", doneTask.ID), map[string]any{
		"title":    doneTask.Title,
		"status":   "doing",
		"progress": 50,
	}, mem1Cookie)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 reopening done task as member, got %d %s", rec.Code, rec.Body.String())
	}

	// Member attempting DELETE on another user's task -> 403.
	rec = doJSON(h, "DELETE", fmt.Sprintf("/api/tasks/%d", proj1Task.ID), nil, mem2Cookie)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 deleting another user's task, got %d %s", rec.Code, rec.Body.String())
	}

	// Lead (non-admin) attempting PUT /api/admin/settings -> 403.
	rec = doJSON(h, "PUT", "/api/admin/settings", map[string]any{"task_review_required": false}, leadCookie)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for lead updating admin settings, got %d %s", rec.Code, rec.Body.String())
	}

	// Member attempting GET /api/stats/progress, POST /api/milestones, PUT /api/admin/settings -> 403.
	if r := doJSON(h, "GET", "/api/stats/progress", nil, mem1Cookie); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for member GET /api/stats/progress, got %d %s", r.Code, r.Body.String())
	}
	if r := doJSON(h, "POST", "/api/milestones", map[string]any{"title": "m"}, mem1Cookie); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for member POST /api/milestones, got %d %s", r.Code, r.Body.String())
	}
	if r := doJSON(h, "PUT", "/api/admin/settings", map[string]any{"task_review_required": false}, mem1Cookie); r.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for member PUT /api/admin/settings, got %d %s", r.Code, r.Body.String())
	}

	// 4. Delete Milestone Unlinking.
	rec = doJSON(h, "POST", "/api/milestones", map[string]any{
		"project_id": 1,
		"title":      "待删除里程碑",
	}, leadCookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create milestone in project 1 failed: %d %s", rec.Code, rec.Body.String())
	}
	var msProj1 store.Milestone
	_ = json.Unmarshal(rec.Body.Bytes(), &msProj1)

	rec = doJSON(h, "PUT", fmt.Sprintf("/api/tasks/%d", proj1Task.ID), map[string]any{
		"project_id":   1,
		"milestone_id": msProj1.ID,
		"title":        proj1Task.Title,
		"status":       "doing",
		"progress":     30,
	}, mem1Cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("attach task to milestone failed: %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(h, "DELETE", fmt.Sprintf("/api/milestones/%d", msProj1.ID), nil, leadCookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete milestone failed: %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSON(h, "GET", fmt.Sprintf("/api/tasks/%d", proj1Task.ID), nil, mem1Cookie)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected task to remain after milestone delete, got %d %s", rec.Code, rec.Body.String())
	}
	var afterUnlink store.Task
	_ = json.Unmarshal(rec.Body.Bytes(), &afterUnlink)
	if afterUnlink.MilestoneID != nil || afterUnlink.MilestoneTitle != "" {
		t.Fatalf("expected milestone unlinked after delete, got %+v", afterUnlink)
	}
}
