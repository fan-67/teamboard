package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"teamboard/internal/auth"
	"teamboard/internal/events"
	"teamboard/internal/service"
	"teamboard/internal/store"
)

var validMilestoneStatus = map[string]bool{
	"open":      true,
	"completed": true,
	"closed":    true,
}

type milestoneReq struct {
	ProjectID   *int64  `json:"project_id"`
	Title       *string `json:"title"`
	Description *string `json:"description"`
	DueDate     *string `json:"due_date"`
	Status      *string `json:"status"`
}

func (s *Server) handleListMilestones(w http.ResponseWriter, r *http.Request) {
	projectID, ok := parseOptionalProjectID(r)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "无效的 project_id")
		return
	}
	items, err := s.Store.ListMilestones(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "里程碑列表加载失败")
		return
	}
	if items == nil {
		items = []store.Milestone{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func validateMilestoneFields(title, dueDate, status string) (string, bool) {
	if title == "" || len([]rune(title)) > 100 {
		return "里程碑名称需为 1-100 个字符", false
	}
	if dueDate != "" {
		if _, err := time.Parse("2006-01-02", dueDate); err != nil {
			return "截止日期格式应为 YYYY-MM-DD", false
		}
	}
	if !validMilestoneStatus[status] {
		return "里程碑状态必须为 open、completed 或 closed", false
	}
	return "", true
}

func (s *Server) handleCreateMilestone(w http.ResponseWriter, r *http.Request) {
	cur := auth.CurrentUser(r.Context())
	if !service.IsReviewer(cur) {
		writeError(w, http.StatusForbidden, "仅负责人、指导老师或管理员可创建里程碑")
		return
	}
	var req milestoneReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	title := ""
	if req.Title != nil {
		title = strings.TrimSpace(*req.Title)
	}
	description := ""
	if req.Description != nil {
		description = strings.TrimSpace(*req.Description)
	}
	dueDate := ""
	if req.DueDate != nil {
		dueDate = strings.TrimSpace(*req.DueDate)
	}
	status := "open"
	if req.Status != nil && strings.TrimSpace(*req.Status) != "" {
		status = strings.ToLower(strings.TrimSpace(*req.Status))
	}

	if msg, ok := validateMilestoneFields(title, dueDate, status); !ok {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}

	projectID := int64(1)
	if req.ProjectID != nil && *req.ProjectID > 0 {
		projectID = *req.ProjectID
		if _, err := s.Store.GetProject(r.Context(), projectID); err != nil {
			writeError(w, http.StatusUnprocessableEntity, "目标项目空间不存在")
			return
		}
	}

	created, err := s.Store.CreateMilestone(r.Context(), &store.Milestone{
		ProjectID:   projectID,
		Title:       title,
		Description: description,
		DueDate:     dueDate,
		Status:      status,
		CreatorID:   &cur.ID,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "里程碑创建失败")
		return
	}
	s.audit(r, "create_milestone", "milestone", fmt.Sprintf("%d", created.ID), created.Title)
	s.publishEvent(r, events.Event{
		Type:       "milestone.created",
		TargetType: "milestone",
		TargetID:   created.ID,
		ProjectID:  created.ProjectID,
		Title:      "新里程碑：" + created.Title,
		Body:       fmt.Sprintf("%s 创建了里程碑「%s」", cur.Name, created.Title),
		Link:       fmt.Sprintf("/tasks?project_id=%d", created.ProjectID),
	})
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleUpdateMilestone(w http.ResponseWriter, r *http.Request) {
	cur := auth.CurrentUser(r.Context())
	if !service.IsReviewer(cur) {
		writeError(w, http.StatusForbidden, "仅负责人、指导老师或管理员可修改里程碑")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "里程碑不存在")
		return
	}
	existing, err := s.Store.GetMilestone(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "里程碑不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "里程碑加载失败")
		return
	}

	var req milestoneReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	if req.ProjectID != nil && *req.ProjectID > 0 && *req.ProjectID != existing.ProjectID {
		if _, err := s.Store.GetProject(r.Context(), *req.ProjectID); err != nil {
			writeError(w, http.StatusUnprocessableEntity, "目标项目空间不存在")
			return
		}
		existing.ProjectID = *req.ProjectID
	}
	if req.Title != nil {
		existing.Title = strings.TrimSpace(*req.Title)
	}
	if req.Description != nil {
		existing.Description = strings.TrimSpace(*req.Description)
	}
	if req.DueDate != nil {
		existing.DueDate = strings.TrimSpace(*req.DueDate)
	}
	if req.Status != nil && strings.TrimSpace(*req.Status) != "" {
		existing.Status = strings.ToLower(strings.TrimSpace(*req.Status))
	}

	if msg, ok := validateMilestoneFields(existing.Title, existing.DueDate, existing.Status); !ok {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}

	updated, err := s.Store.UpdateMilestone(r.Context(), existing)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "里程碑不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "里程碑更新失败")
		return
	}
	s.audit(r, "update_milestone", "milestone", fmt.Sprintf("%d", updated.ID), updated.Title)
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteMilestone(w http.ResponseWriter, r *http.Request) {
	cur := auth.CurrentUser(r.Context())
	if !service.IsReviewer(cur) {
		writeError(w, http.StatusForbidden, "仅负责人、指导老师或管理员可删除里程碑")
		return
	}
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "里程碑不存在")
		return
	}
	existing, err := s.Store.GetMilestone(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "里程碑不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "里程碑加载失败")
		return
	}
	if err := s.Store.DeleteMilestone(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "里程碑不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "里程碑删除失败")
		return
	}
	s.audit(r, "delete_milestone", "milestone", fmt.Sprintf("%d", id), existing.Title)
	writeJSON(w, http.StatusOK, map[string]any{"status": "success", "id": id})
}
