package httpapi

import (
	"fmt"
	"net/http"

	"teamboard/internal/auth"
	"teamboard/internal/events"
)

type updateSettingsReq struct {
	TaskReviewRequired *bool `json:"task_review_required"`
}

func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	required := s.taskService().TaskReviewRequired(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{
		"task_review_required": required,
	})
}

func (s *Server) handleUpdateAdminSettings(w http.ResponseWriter, r *http.Request) {
	var req updateSettingsReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	if req.TaskReviewRequired == nil {
		writeError(w, http.StatusUnprocessableEntity, "缺少 task_review_required 字段")
		return
	}
	required := *req.TaskReviewRequired
	if err := s.taskService().SetTaskReviewRequired(r.Context(), required); err != nil {
		writeDomainError(w, err)
		return
	}
	cur := auth.CurrentUser(r.Context())
	s.audit(r, "update_settings", "settings", "task_review_required", fmt.Sprintf("%v", required))
	s.publishEvent(r, events.Event{
		Type:       "settings.updated",
		TargetType: "settings",
		TargetID:   0,
		Title:      "系统设置已更新",
		Body:       fmt.Sprintf("%s 将任务完成验收开关设置为 %v", cur.Name, required),
		Payload: map[string]any{
			"task_review_required": required,
		},
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"task_review_required": required,
	})
}
