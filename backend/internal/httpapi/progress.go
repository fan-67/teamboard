package httpapi

import (
	"net/http"
	"time"

	"teamboard/internal/auth"
	"teamboard/internal/service"
)

func (s *Server) handleProgressStats(w http.ResponseWriter, r *http.Request) {
	cur := auth.CurrentUser(r.Context())
	if !service.IsReviewer(cur) {
		writeError(w, http.StatusForbidden, "仅负责人、指导老师或管理员可查看进度分析")
		return
	}
	projectID, ok := parseOptionalProjectID(r)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "无效的 project_id")
		return
	}
	overview, err := s.analyticsService().GetProgressOverview(r.Context(), projectID, time.Now().Format("2006-01-02"))
	if err != nil {
		writeDomainError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, overview)
}
