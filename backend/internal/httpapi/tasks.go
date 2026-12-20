package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"teamboard/internal/auth"
	"teamboard/internal/events"
	"teamboard/internal/store"
)

type taskResp struct {
	store.Task
	IsOverdue bool `json:"is_overdue"`
}

type taskDetailResp struct {
	taskResp
	Comments []store.TaskComment `json:"comments"`
	Subtasks []store.TaskSubtask `json:"subtasks"`
}

func decorateTask(t store.Task) taskResp {
	today := time.Now().Format("2006-01-02")
	overdue := t.DueDate != "" && t.Status != "done" && t.DueDate < today
	if t.Tags == nil {
		t.Tags = []string{}
	}
	return taskResp{Task: t, IsOverdue: overdue}
}

func taskEventPayload(t *store.Task) map[string]any {
	if t == nil {
		return nil
	}
	var assigneeVal int64
	if t.AssigneeID != nil {
		assigneeVal = *t.AssigneeID
	}
	tags := t.Tags
	if tags == nil {
		tags = []string{}
	}
	return map[string]any{
		"title":       t.Title,
		"status":      t.Status,
		"priority":    t.Priority,
		"project_id":  t.ProjectID,
		"assignee_id": assigneeVal,
		"creator_id":  t.CreatorID,
		"tags":        tags,
	}
}

type taskPayload struct {
	ProjectID   int64    `json:"project_id"`
	Title       string   `json:"title"`
	AssigneeID  *int64   `json:"assignee_id"`
	DueDate     string   `json:"due_date"`
	Status      string   `json:"status"`
	Description string   `json:"description"`
	Progress    int      `json:"progress"`
	Priority    string   `json:"priority"`
	Tags        []string `json:"tags"`
}

var (
	validTaskStatus   = map[string]bool{"todo": true, "doing": true, "done": true}
	validTaskPriority = map[string]bool{"high": true, "medium": true, "low": true}
)

func (p *taskPayload) normalize() (string, bool) {
	p.Title = strings.TrimSpace(p.Title)
	p.Description = strings.TrimSpace(p.Description)
	p.DueDate = strings.TrimSpace(p.DueDate)
	if p.Title == "" || len([]rune(p.Title)) > 80 {
		return "任务名称需为 1-80 个字符", false
	}
	if p.Status == "" {
		p.Status = "todo"
	}
	if !validTaskStatus[p.Status] {
		return "无效的任务状态", false
	}
	if p.Priority == "" {
		p.Priority = "medium"
	}
	if !validTaskPriority[p.Priority] {
		return "无效的任务优先级", false
	}
	if p.Progress < 0 || p.Progress > 100 {
		return "进度需在 0-100 之间", false
	}
	if p.DueDate != "" {
		if _, err := time.Parse("2006-01-02", p.DueDate); err != nil {
			return "截止日期格式应为 YYYY-MM-DD", false
		}
	}
	p.Tags = normalizeTags(p.Tags)
	return "", true
}

func normalizeTags(raw []string) []string {
	if len(raw) == 0 {
		return []string{}
	}
	seen := make(map[string]bool, len(raw))
	out := make([]string, 0, len(raw))
	for _, t := range raw {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if len([]rune(t)) > 24 {
			t = string([]rune(t)[:24])
		}
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
			if len(out) >= 10 {
				break
			}
		}
	}
	return out
}

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	var projectID int64
	if raw := strings.TrimSpace(r.URL.Query().Get("project_id")); raw != "" {
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || parsed < 0 {
			writeError(w, http.StatusUnprocessableEntity, "无效的 project_id")
			return
		}
		projectID = parsed
	}
	items, err := s.Store.ListTasks(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "数据库暂时不可用")
		return
	}
	out := make([]taskResp, 0, len(items))
	for _, t := range items {
		out = append(out, decorateTask(t))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "total": len(out)})
}

func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	t, err := s.Store.GetTask(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	comments, err := s.Store.ListTaskComments(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "任务评论加载失败")
		return
	}
	subtasks, err := s.Store.ListTaskSubtasks(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "子任务加载失败")
		return
	}
	writeJSON(w, http.StatusOK, taskDetailResp{
		taskResp: decorateTask(*t),
		Comments: comments,
		Subtasks: subtasks,
	})
}

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var p taskPayload
	if err := decodeJSON(r, &p); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	if msg, ok := p.normalize(); !ok {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	if p.DueDate != "" && p.DueDate < time.Now().Format("2006-01-02") {
		writeError(w, http.StatusUnprocessableEntity, "截止日期不能早于今天")
		return
	}
	projectID := p.ProjectID
	if projectID <= 0 {
		projectID = 1
	} else if _, err := s.Store.GetProject(r.Context(), projectID); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "目标项目空间不存在")
		return
	}
	cur := auth.CurrentUser(r.Context())
	// creator_id and source are strictly server-controlled.
	created, err := s.Store.CreateTask(r.Context(), &store.Task{
		ProjectID:   projectID,
		Title:       p.Title,
		AssigneeID:  p.AssigneeID,
		DueDate:     p.DueDate,
		Status:      p.Status,
		Description: p.Description,
		Progress:    p.Progress,
		Priority:    p.Priority,
		Tags:        p.Tags,
		Source:      "manual",
		CreatorID:   cur.ID,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "任务创建失败")
		return
	}
	s.audit(r, "create_task", "task", fmt.Sprintf("%d", created.ID), created.Title)
	s.publishEvent(r, events.Event{
		Type:         "task.created",
		TargetType:   "task",
		TargetID:     created.ID,
		ProjectID:    created.ProjectID,
		Title:        "新任务：" + created.Title,
		Body:         fmt.Sprintf("%s 创建了任务「%s」", cur.Name, created.Title),
		Link:         fmt.Sprintf("/tasks?id=%d", created.ID),
		RecipientIDs: collectRecipients(created.AssigneeID),
		Payload:      taskEventPayload(created),
	})
	writeJSON(w, http.StatusCreated, decorateTask(*created))
}

func (s *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	existing, err := s.Store.GetTask(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	cur := auth.CurrentUser(r.Context())
	isAssignee := existing.AssigneeID != nil && *existing.AssigneeID == cur.ID
	if !cur.IsAdmin && existing.CreatorID != cur.ID && !isAssignee {
		writeError(w, http.StatusForbidden, "无权限修改该任务")
		return
	}
	if existing.Source == "flow" {
		writeError(w, http.StatusBadRequest, "流程关联任务请在流程中心操作")
		return
	}
	var p taskPayload
	if err := decodeJSON(r, &p); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	if msg, ok := p.normalize(); !ok {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	today := time.Now().Format("2006-01-02")
	if p.DueDate != "" && p.DueDate < today && p.DueDate != existing.DueDate {
		writeError(w, http.StatusUnprocessableEntity, "截止日期不能早于今天")
		return
	}
	projectID := p.ProjectID
	if projectID <= 0 {
		projectID = existing.ProjectID
	} else if projectID != existing.ProjectID {
		if _, err := s.Store.GetProject(r.Context(), projectID); err != nil {
			writeError(w, http.StatusUnprocessableEntity, "目标项目空间不存在")
			return
		}
	}
	updated, err := s.Store.UpdateTask(r.Context(), &store.Task{
		ID:          id,
		ProjectID:   projectID,
		Title:       p.Title,
		AssigneeID:  p.AssigneeID,
		DueDate:     p.DueDate,
		Status:      p.Status,
		Description: p.Description,
		Progress:    p.Progress,
		Priority:    p.Priority,
		Tags:        p.Tags,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "任务更新失败")
		return
	}
	s.audit(r, "update_task", "task", fmt.Sprintf("%d", id), updated.Title)
	s.publishEvent(r, events.Event{
		Type:         "task.updated",
		TargetType:   "task",
		TargetID:     updated.ID,
		ProjectID:    updated.ProjectID,
		Title:        "任务更新：" + updated.Title,
		Body:         fmt.Sprintf("%s 更新了任务「%s」（状态：%s）", cur.Name, updated.Title, updated.Status),
		Link:         fmt.Sprintf("/tasks?id=%d", updated.ID),
		RecipientIDs: collectRecipients(&existing.CreatorID, updated.AssigneeID),
		Payload:      taskEventPayload(updated),
	})
	writeJSON(w, http.StatusOK, decorateTask(*updated))
}

func (s *Server) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	existing, err := s.Store.GetTask(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	cur := auth.CurrentUser(r.Context())
	if !cur.IsAdmin && existing.CreatorID != cur.ID {
		writeError(w, http.StatusForbidden, "无权限删除该任务")
		return
	}
	if existing.Source == "flow" {
		writeError(w, http.StatusBadRequest, "流程关联任务请在流程中心撤销或驳回")
		return
	}
	if err := s.Store.SoftDeleteTask(r.Context(), id); err != nil {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	s.audit(r, "delete_task", "task", fmt.Sprintf("%d", id), existing.Title)
	s.publishEvent(r, events.Event{
		Type:         "task.deleted",
		TargetType:   "task",
		TargetID:     id,
		ProjectID:    existing.ProjectID,
		Title:        "任务已删除：" + existing.Title,
		Body:         fmt.Sprintf("%s 删除了任务「%s」", cur.Name, existing.Title),
		RecipientIDs: collectRecipients(&existing.CreatorID, existing.AssigneeID),
		Payload:      taskEventPayload(existing),
	})
	writeJSON(w, http.StatusOK, map[string]any{"status": "success", "message": "任务已删除", "id": id})
}

type taskCommentReq struct {
	Content string `json:"content"`
}

func (s *Server) handleCreateTaskComment(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || taskID < 1 {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	task, err := s.Store.GetTask(r.Context(), taskID)
	if err != nil {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	var req taskCommentReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	content := strings.TrimSpace(req.Content)
	if content == "" || len([]rune(content)) > 1000 {
		writeError(w, http.StatusUnprocessableEntity, "评论内容需为 1-1000 个字符")
		return
	}
	cur := auth.CurrentUser(r.Context())
	created, err := s.Store.CreateTaskComment(r.Context(), &store.TaskComment{
		TaskID:   taskID,
		AuthorID: &cur.ID,
		Content:  content,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "评论发送失败")
		return
	}
	s.audit(r, "create_comment", "task", fmt.Sprintf("%d", taskID), content)
	s.publishEvent(r, events.Event{
		Type:         "task.commented",
		TargetType:   "task",
		TargetID:     taskID,
		ProjectID:    task.ProjectID,
		Title:        "新评论：" + task.Title,
		Body:         fmt.Sprintf("%s 评论了「%s」：%s", cur.Name, task.Title, content),
		Link:         fmt.Sprintf("/tasks?id=%d", taskID),
		RecipientIDs: collectRecipients(&task.CreatorID, task.AssigneeID),
		Payload:      taskEventPayload(task),
	})
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleDeleteTaskComment(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || taskID < 1 {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	commentID, err := strconv.ParseInt(chi.URLParam(r, "commentId"), 10, 64)
	if err != nil || commentID < 1 {
		writeError(w, http.StatusNotFound, "评论不存在")
		return
	}
	comment, err := s.Store.GetTaskComment(r.Context(), taskID, commentID)
	if err != nil {
		writeError(w, http.StatusNotFound, "评论不存在")
		return
	}
	cur := auth.CurrentUser(r.Context())
	if !cur.IsAdmin && (comment.AuthorID == nil || *comment.AuthorID != cur.ID) {
		writeError(w, http.StatusForbidden, "无权限删除该评论")
		return
	}
	if err := s.Store.DeleteTaskComment(r.Context(), taskID, commentID); err != nil {
		writeError(w, http.StatusNotFound, "评论不存在")
		return
	}
	s.audit(r, "delete_comment", "task", fmt.Sprintf("%d", taskID), fmt.Sprintf("comment=%d", commentID))
	writeJSON(w, http.StatusOK, map[string]any{"status": "success", "id": commentID})
}

type createSubtaskReq struct {
	Title     string `json:"title"`
	IsDone    bool   `json:"is_done"`
	SortOrder int    `json:"sort_order"`
}

type updateSubtaskReq struct {
	Title     *string `json:"title"`
	IsDone    *bool   `json:"is_done"`
	SortOrder *int    `json:"sort_order"`
}

func canEditTask(cur *store.User, task *store.Task) bool {
	if cur == nil || task == nil {
		return false
	}
	if cur.IsAdmin || task.CreatorID == cur.ID {
		return true
	}
	return task.AssigneeID != nil && *task.AssigneeID == cur.ID
}

func (s *Server) handleCreateTaskSubtask(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || taskID < 1 {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	task, err := s.Store.GetTask(r.Context(), taskID)
	if err != nil {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	cur := auth.CurrentUser(r.Context())
	if !canEditTask(cur, task) {
		writeError(w, http.StatusForbidden, "无权限编辑该任务子项")
		return
	}
	var req createSubtaskReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" || len([]rune(title)) > 120 {
		writeError(w, http.StatusUnprocessableEntity, "子任务标题需为 1-120 个字符")
		return
	}
	created, err := s.Store.CreateTaskSubtask(r.Context(), &store.TaskSubtask{
		TaskID:    taskID,
		Title:     title,
		IsDone:    req.IsDone,
		SortOrder: req.SortOrder,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "子任务创建失败")
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleUpdateTaskSubtask(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || taskID < 1 {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	subtaskID, err := strconv.ParseInt(chi.URLParam(r, "subtaskId"), 10, 64)
	if err != nil || subtaskID < 1 {
		writeError(w, http.StatusNotFound, "子任务不存在")
		return
	}
	task, err := s.Store.GetTask(r.Context(), taskID)
	if err != nil {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	cur := auth.CurrentUser(r.Context())
	if !canEditTask(cur, task) {
		writeError(w, http.StatusForbidden, "无权限编辑该任务子项")
		return
	}
	existing, err := s.Store.GetTaskSubtask(r.Context(), taskID, subtaskID)
	if err != nil {
		writeError(w, http.StatusNotFound, "子任务不存在")
		return
	}
	var req updateSubtaskReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	title := existing.Title
	if req.Title != nil {
		title = strings.TrimSpace(*req.Title)
		if title == "" || len([]rune(title)) > 120 {
			writeError(w, http.StatusUnprocessableEntity, "子任务标题需为 1-120 个字符")
			return
		}
	}
	isDone := existing.IsDone
	if req.IsDone != nil {
		isDone = *req.IsDone
	}
	sortOrder := existing.SortOrder
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}
	updated, err := s.Store.UpdateTaskSubtask(r.Context(), &store.TaskSubtask{
		ID:        subtaskID,
		TaskID:    taskID,
		Title:     title,
		IsDone:    isDone,
		SortOrder: sortOrder,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "子任务更新失败")
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteTaskSubtask(w http.ResponseWriter, r *http.Request) {
	taskID, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || taskID < 1 {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	subtaskID, err := strconv.ParseInt(chi.URLParam(r, "subtaskId"), 10, 64)
	if err != nil || subtaskID < 1 {
		writeError(w, http.StatusNotFound, "子任务不存在")
		return
	}
	task, err := s.Store.GetTask(r.Context(), taskID)
	if err != nil {
		writeError(w, http.StatusNotFound, "任务不存在")
		return
	}
	cur := auth.CurrentUser(r.Context())
	if !canEditTask(cur, task) {
		writeError(w, http.StatusForbidden, "无权限编辑该任务子项")
		return
	}
	if err := s.Store.DeleteTaskSubtask(r.Context(), taskID, subtaskID); err != nil {
		writeError(w, http.StatusNotFound, "子任务不存在")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "success", "id": subtaskID})
}
