package httpapi

import (
	"encoding/json"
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

type flowTemplateResp struct {
	store.FlowTemplate
	FormSchema map[string]any `json:"form_schema"`
}

type flowInstanceResp struct {
	store.FlowInstance
	FormData map[string]any `json:"form_data"`
}

type flowDetailResp struct {
	flowInstanceResp
	Logs []store.FlowLog `json:"logs"`
}

func toTemplateResp(t store.FlowTemplate) flowTemplateResp {
	schema := map[string]any{"fields": []any{}}
	_ = json.Unmarshal([]byte(t.FormSchemaJSON), &schema)
	return flowTemplateResp{FlowTemplate: t, FormSchema: schema}
}

func toInstanceResp(fi store.FlowInstance) flowInstanceResp {
	data := map[string]any{}
	_ = json.Unmarshal([]byte(fi.FormDataJSON), &data)
	return flowInstanceResp{FlowInstance: fi, FormData: data}
}

func toDetailResp(d *store.FlowDetail) flowDetailResp {
	return flowDetailResp{flowInstanceResp: toInstanceResp(d.FlowInstance), Logs: d.Logs}
}

func (s *Server) handleListFlowTemplates(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.ListFlowTemplates(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "数据库暂时不可用")
		return
	}
	out := make([]flowTemplateResp, 0, len(items))
	for _, t := range items {
		out = append(out, toTemplateResp(t))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "total": len(out)})
}

type createFlowReq struct {
	TemplateID int64          `json:"template_id"`
	FormData   map[string]any `json:"form_data"`
}

func strVal(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok && v != nil {
			s := strings.TrimSpace(fmt.Sprintf("%v", v))
			if s != "" {
				return s
			}
		}
	}
	return ""
}

func (s *Server) handleCreateFlowInstance(w http.ResponseWriter, r *http.Request) {
	var req createFlowReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	tpl, err := s.Store.GetFlowTemplate(r.Context(), req.TemplateID)
	if err != nil {
		writeError(w, http.StatusNotFound, "流程模板不存在")
		return
	}
	fd := req.FormData
	if fd == nil {
		fd = map[string]any{}
	}
	title := strVal(fd, "task_name", "title")
	if title == "" {
		title = tpl.Name
	}
	var assigneeID *int64
	if rawA := strVal(fd, "assignee", "assignee_id"); rawA != "" {
		parsed, err := strconv.ParseInt(rawA, 10, 64)
		if err != nil || parsed < 1 {
			writeError(w, http.StatusUnprocessableEntity, "无效的审批人/负责人")
			return
		}
		assigneeID = &parsed
	}
	priority := strVal(fd, "priority")
	if priority == "normal" || priority == "" {
		priority = "medium"
	}
	if priority != "high" && priority != "medium" && priority != "low" {
		priority = "medium"
	}
	dueDate := strVal(fd, "due_date")
	if dueDate != "" {
		if _, err := time.Parse("2006-01-02", dueDate); err != nil {
			writeError(w, http.StatusUnprocessableEntity, "日期格式应为 YYYY-MM-DD")
			return
		}
	}
	rawJSON, _ := json.Marshal(fd)
	cur := auth.CurrentUser(r.Context())

	detail, err := s.Store.CreateFlowInstance(r.Context(), &store.FlowInstance{
		TemplateID:   tpl.ID,
		Title:        title,
		ApplicantID:  cur.ID,
		AssigneeID:   assigneeID,
		FormDataJSON: string(rawJSON),
		Priority:     priority,
		DueDate:      dueDate,
		Remark:       strVal(fd, "description", "remark"),
	}, tpl.Name == "任务安排")
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "流程发起失败")
		return
	}
	s.audit(r, "create_flow", "flow", fmt.Sprintf("%d", detail.ID), tpl.Name+": "+title)
	s.publishEvent(r, events.Event{
		Type:         "flow.created",
		TargetType:   "flow",
		TargetID:     detail.ID,
		Title:        fmt.Sprintf("新流程申请：%s", detail.Title),
		Body:         fmt.Sprintf("%s 发起了「%s」：%s", cur.Name, tpl.Name, detail.Title),
		Link:         fmt.Sprintf("/flows?id=%d", detail.ID),
		RecipientIDs: collectRecipients(detail.AssigneeID),
	})
	writeJSON(w, http.StatusCreated, toDetailResp(detail))
}

func (s *Server) handleListFlowInstances(w http.ResponseWriter, r *http.Request) {
	scope := strings.TrimSpace(r.URL.Query().Get("type"))
	if scope == "" {
		scope = "todo"
	}
	cur := auth.CurrentUser(r.Context())
	items, err := s.Store.ListFlowInstances(r.Context(), cur.ID, scope)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "数据库暂时不可用")
		return
	}
	out := make([]flowInstanceResp, 0, len(items))
	for _, fi := range items {
		out = append(out, toInstanceResp(fi))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "total": len(out)})
}

func (s *Server) handleGetFlowInstance(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "流程不存在")
		return
	}
	detail, err := s.Store.GetFlowDetail(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "流程不存在")
		return
	}
	cur := auth.CurrentUser(r.Context())
	canView := cur.IsAdmin || detail.ApplicantID == cur.ID || (detail.AssigneeID != nil && *detail.AssigneeID == cur.ID)
	if !canView {
		for _, l := range detail.Logs {
			if l.OperatorID == cur.ID {
				canView = true
				break
			}
		}
	}
	if !canView {
		writeError(w, http.StatusForbidden, "无权限查看该流程")
		return
	}
	writeJSON(w, http.StatusOK, toDetailResp(detail))
}

type flowCommentReq struct {
	Comment string `json:"comment"`
	Remark  string `json:"remark"`
}

func (s *Server) handleFlowAction(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
		if err != nil || id < 1 {
			writeError(w, http.StatusNotFound, "流程不存在")
			return
		}
		detail, err := s.Store.GetFlowDetail(r.Context(), id)
		if err != nil {
			writeError(w, http.StatusNotFound, "流程不存在")
			return
		}
		cur := auth.CurrentUser(r.Context())
		if action == "cancel" {
			if detail.ApplicantID != cur.ID {
				writeError(w, http.StatusForbidden, "仅发起人可撤销申请")
				return
			}
		} else {
			if detail.AssigneeID == nil || *detail.AssigneeID != cur.ID {
				writeError(w, http.StatusForbidden, "仅当前审批人/负责人可操作")
				return
			}
		}
		var req flowCommentReq
		_ = decodeJSON(r, &req)
		comment := strings.TrimSpace(req.Comment)
		if comment == "" {
			comment = strings.TrimSpace(req.Remark)
		}
		updated, err := s.Store.TransitionFlow(r.Context(), id, cur.ID, action, comment)
		if err != nil {
			if err == store.ErrInvalidState {
				writeError(w, http.StatusBadRequest, "当前流程状态不允许该操作")
				return
			}
			writeError(w, http.StatusServiceUnavailable, "操作失败")
			return
		}
		s.audit(r, "flow_"+action, "flow", fmt.Sprintf("%d", id), comment)
		evType := "flow." + action + "d"
		if action == "cancel" {
			evType = "flow.cancelled"
		}
		evTitle := "流程状态更新：" + updated.Title
		switch evType {
		case "flow.approved":
			evTitle = "流程已通过：" + updated.Title
		case "flow.rejected":
			evTitle = "流程已驳回：" + updated.Title
		case "flow.cancelled":
			evTitle = "流程已撤销：" + updated.Title
		}
		s.publishEvent(r, events.Event{
			Type:         evType,
			TargetType:   "flow",
			TargetID:     id,
			Title:        evTitle,
			Body:         fmt.Sprintf("%s 操作了「%s」（%s）", cur.Name, updated.Title, action),
			Link:         fmt.Sprintf("/flows?id=%d", id),
			RecipientIDs: collectRecipients(&updated.ApplicantID, updated.AssigneeID),
		})
		writeJSON(w, http.StatusOK, toDetailResp(updated))
	}
}

type flowProgressReq struct {
	Progress int    `json:"progress"`
	Comment  string `json:"comment"`
}

func (s *Server) handleFlowProgress(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "流程不存在")
		return
	}
	detail, err := s.Store.GetFlowDetail(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "流程不存在")
		return
	}
	cur := auth.CurrentUser(r.Context())
	if detail.AssigneeID == nil || *detail.AssigneeID != cur.ID {
		writeError(w, http.StatusForbidden, "仅当前负责人可更新进度")
		return
	}
	var req flowProgressReq
	if err := decodeJSON(r, &req); err != nil || req.Progress < 0 || req.Progress > 100 {
		writeError(w, http.StatusUnprocessableEntity, "进度需为 0-100 的整数")
		return
	}
	updated, err := s.Store.UpdateFlowProgress(r.Context(), id, cur.ID, req.Progress, strings.TrimSpace(req.Comment))
	if err != nil {
		if err == store.ErrInvalidState {
			writeError(w, http.StatusBadRequest, "当前流程状态不可更新进度")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "进度更新失败")
		return
	}
	writeJSON(w, http.StatusOK, toDetailResp(updated))
}

func (s *Server) handleDashboardStats(w http.ResponseWriter, r *http.Request) {
	cur := auth.CurrentUser(r.Context())
	st, err := s.Store.GetDashboardStats(r.Context(), cur.ID, time.Now().Format("2006-01-02"))
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "统计数据获取失败")
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleListAuditLogs(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	items, err := s.Store.ListAuditLogs(r.Context(), limit)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "审计日志读取失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}
