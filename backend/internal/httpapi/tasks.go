package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"teamboard/internal/auth"
	"teamboard/internal/store"
)

type taskResp struct {
	store.Task
	IsOverdue bool `json:"is_overdue"`
}

func decorateTask(t store.Task) taskResp {
	today := time.Now().Format("2006-01-02")
	overdue := t.DueDate != "" && t.Status != "done" && t.DueDate < today
	return taskResp{Task: t, IsOverdue: overdue}
}

type taskPayload struct {
	Title       string `json:"title"`
	AssigneeID  *int64 `json:"assignee_id"`
	DueDate     string `json:"due_date"`
	Status      string `json:"status"`
	Description string `json:"description"`
	Progress    int    `json:"progress"`
	Priority    string `json:"priority"`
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
	return "", true
}

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.ListTasks(r.Context())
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
	cur := auth.CurrentUser(r.Context())
	// creator_id and source are strictly server-controlled.
	created, err := s.Store.CreateTask(r.Context(), &store.Task{
		Title:       p.Title,
		AssigneeID:  p.AssigneeID,
		DueDate:     p.DueDate,
		Status:      p.Status,
		Description: p.Description,
		Progress:    p.Progress,
		Priority:    p.Priority,
		Source:      "manual",
		CreatorID:   cur.ID,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "任务创建失败")
		return
	}
	s.audit(r, "create_task", "task", fmt.Sprintf("%d", created.ID), created.Title)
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
	updated, err := s.Store.UpdateTask(r.Context(), &store.Task{
		ID:          id,
		Title:       p.Title,
		AssigneeID:  p.AssigneeID,
		DueDate:     p.DueDate,
		Status:      p.Status,
		Description: p.Description,
		Progress:    p.Progress,
		Priority:    p.Priority,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "任务更新失败")
		return
	}
	s.audit(r, "update_task", "task", fmt.Sprintf("%d", id), updated.Title)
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
	writeJSON(w, http.StatusOK, map[string]any{"status": "success", "message": "任务已删除", "id": id})
}
