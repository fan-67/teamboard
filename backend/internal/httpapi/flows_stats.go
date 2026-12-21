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
	FormSchema       map[string]any          `json:"form_schema"`
	DefaultApprovers []store.AssigneeSummary `json:"default_approvers"`
	DefaultCCUsers   []store.AssigneeSummary `json:"default_cc_users"`
}

type flowInstanceResp struct {
	store.FlowInstance
	FormData map[string]any `json:"form_data"`
}

type flowDetailResp struct {
	flowInstanceResp
	Logs    []store.FlowLog         `json:"logs"`
	Steps   []store.FlowStep        `json:"steps"`
	CCUsers []store.AssigneeSummary `json:"cc_users"`
}

const defaultCustomFormSchemaJSON = `{"fields":[{"name":"title","label":"申请标题","type":"text","required":true,"maxlength":120},{"name":"due_date","label":"期望日期","type":"date","required":false},{"name":"description","label":"详细说明","type":"textarea","required":false,"maxlength":1000}]}`

func resolveUserSummaries(ids []int64, userMap map[int64]store.AssigneeSummary) []store.AssigneeSummary {
	out := make([]store.AssigneeSummary, 0, len(ids))
	seen := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		if u, ok := userMap[id]; ok {
			seen[id] = true
			out = append(out, u)
		}
	}
	return out
}

func toTemplateResp(t store.FlowTemplate, userMap map[int64]store.AssigneeSummary, adminIDs []int64) flowTemplateResp {
	schema := map[string]any{"fields": []any{}}
	_ = json.Unmarshal([]byte(t.FormSchemaJSON), &schema)
	if t.DefaultApproverIDs == nil {
		t.DefaultApproverIDs = []int64{}
	}
	if t.DefaultCCIDs == nil {
		t.DefaultCCIDs = []int64{}
	}
	if t.ApprovalMode == "" {
		t.ApprovalMode = "custom"
	}
	effectiveApprovers := t.DefaultApproverIDs
	if t.ApprovalMode == "fixed" && len(effectiveApprovers) == 0 && len(adminIDs) > 0 {
		effectiveApprovers = []int64{adminIDs[0]}
	}
	return flowTemplateResp{
		FlowTemplate:     t,
		FormSchema:       schema,
		DefaultApprovers: resolveUserSummaries(effectiveApprovers, userMap),
		DefaultCCUsers:   resolveUserSummaries(t.DefaultCCIDs, userMap),
	}
}

func toInstanceResp(fi store.FlowInstance) flowInstanceResp {
	data := map[string]any{}
	_ = json.Unmarshal([]byte(fi.FormDataJSON), &data)
	return flowInstanceResp{FlowInstance: fi, FormData: data}
}

func toDetailResp(d *store.FlowDetail) flowDetailResp {
	logs := d.Logs
	if logs == nil {
		logs = []store.FlowLog{}
	}
	steps := d.Steps
	if steps == nil {
		steps = []store.FlowStep{}
	}
	ccUsers := d.CCUsers
	if ccUsers == nil {
		ccUsers = []store.AssigneeSummary{}
	}
	return flowDetailResp{
		flowInstanceResp: toInstanceResp(d.FlowInstance),
		Logs:             logs,
		Steps:            steps,
		CCUsers:          ccUsers,
	}
}

func (s *Server) buildTemplateResp(r *http.Request, tpl store.FlowTemplate) (flowTemplateResp, error) {
	assignees, err := s.Store.ListAssignees(r.Context())
	if err != nil {
		return flowTemplateResp{}, err
	}
	adminIDs, err := s.Store.ListActiveAdminIDs(r.Context())
	if err != nil {
		return flowTemplateResp{}, err
	}
	userMap := make(map[int64]store.AssigneeSummary, len(assignees))
	for _, a := range assignees {
		userMap[a.ID] = a
	}
	return toTemplateResp(tpl, userMap, adminIDs), nil
}

func (s *Server) handleListFlowTemplates(w http.ResponseWriter, r *http.Request) {
	cur := auth.CurrentUser(r.Context())
	includeAll := r.URL.Query().Get("all") == "1" && cur != nil && cur.IsAdmin
	var (
		items []store.FlowTemplate
		err   error
	)
	if includeAll {
		items, err = s.Store.ListAllFlowTemplates(r.Context())
	} else {
		items, err = s.Store.ListFlowTemplates(r.Context())
	}
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "数据库暂时不可用")
		return
	}
	assignees, err := s.Store.ListAssignees(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "数据库暂时不可用")
		return
	}
	adminIDs, err := s.Store.ListActiveAdminIDs(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "数据库暂时不可用")
		return
	}
	userMap := make(map[int64]store.AssigneeSummary, len(assignees))
	for _, a := range assignees {
		userMap[a.ID] = a
	}
	out := make([]flowTemplateResp, 0, len(items))
	for _, t := range items {
		out = append(out, toTemplateResp(t, userMap, adminIDs))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "total": len(out)})
}

type flowTemplateReq struct {
	Name               *string        `json:"name"`
	Description        *string        `json:"description"`
	Icon               *string        `json:"icon"`
	Color              *string        `json:"color"`
	EstimatedMinutes   *int           `json:"estimated_minutes"`
	ApprovalMode       *string        `json:"approval_mode"`
	DefaultApproverIDs *[]int64       `json:"default_approver_ids"`
	DefaultCCIDs       *[]int64       `json:"default_cc_ids"`
	AllowSelfApproval  *bool          `json:"allow_self_approval"`
	IsActive           *bool          `json:"is_active"`
	SortOrder          *int           `json:"sort_order"`
	FormSchema         map[string]any `json:"form_schema"`
}

func (s *Server) validateTemplateUserIDs(r *http.Request, ids []int64, label string) ([]int64, string, bool) {
	seen := make(map[int64]bool, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id < 1 {
			return nil, fmt.Sprintf("无效的%s ID", label), false
		}
		if seen[id] {
			continue
		}
		if _, err := s.Store.GetUserByID(r.Context(), id); err != nil {
			return nil, fmt.Sprintf("%s不存在", label), false
		}
		seen[id] = true
		out = append(out, id)
	}
	return out, "", true
}

func (s *Server) handleCreateFlowTemplate(w http.ResponseWriter, r *http.Request) {
	var req flowTemplateReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	name := ""
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
	}
	if name == "" || len([]rune(name)) > 60 {
		writeError(w, http.StatusUnprocessableEntity, "模板名称需为 1-60 个字符")
		return
	}
	mode := "custom"
	if req.ApprovalMode != nil && strings.TrimSpace(*req.ApprovalMode) != "" {
		mode = strings.TrimSpace(*req.ApprovalMode)
	}
	if mode != "fixed" && mode != "custom" {
		writeError(w, http.StatusUnprocessableEntity, "approval_mode 仅支持 fixed 或 custom")
		return
	}
	var approverIDs []int64
	if req.DefaultApproverIDs != nil {
		var msg string
		var ok bool
		approverIDs, msg, ok = s.validateTemplateUserIDs(r, *req.DefaultApproverIDs, "默认审批人")
		if !ok {
			writeError(w, http.StatusUnprocessableEntity, msg)
			return
		}
	}
	var ccIDs []int64
	if req.DefaultCCIDs != nil {
		var msg string
		var ok bool
		ccIDs, msg, ok = s.validateTemplateUserIDs(r, *req.DefaultCCIDs, "默认抄送人")
		if !ok {
			writeError(w, http.StatusUnprocessableEntity, msg)
			return
		}
	}
	desc := ""
	if req.Description != nil {
		desc = strings.TrimSpace(*req.Description)
	}
	icon := "file-text"
	if req.Icon != nil && strings.TrimSpace(*req.Icon) != "" {
		icon = strings.TrimSpace(*req.Icon)
	}
	color := "indigo"
	if req.Color != nil && strings.TrimSpace(*req.Color) != "" {
		color = strings.TrimSpace(*req.Color)
	}
	est := 2
	if req.EstimatedMinutes != nil && *req.EstimatedMinutes > 0 {
		est = *req.EstimatedMinutes
	}
	sortOrder := 100
	if req.SortOrder != nil {
		sortOrder = *req.SortOrder
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	allowSelf := false
	if req.AllowSelfApproval != nil {
		allowSelf = *req.AllowSelfApproval
	}
	schemaJSON := defaultCustomFormSchemaJSON
	if req.FormSchema != nil {
		if _, hasFields := req.FormSchema["fields"]; !hasFields {
			req.FormSchema["fields"] = []any{}
		}
		b, err := json.Marshal(req.FormSchema)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, "表单配置格式错误")
			return
		}
		schemaJSON = string(b)
	}

	created, err := s.Store.CreateFlowTemplate(r.Context(), &store.FlowTemplate{
		Name:               name,
		Description:        desc,
		Icon:               icon,
		Color:              color,
		EstimatedMinutes:   est,
		FormSchemaJSON:     schemaJSON,
		IsActive:           isActive,
		SortOrder:          sortOrder,
		ApprovalMode:       mode,
		DefaultApproverIDs: approverIDs,
		DefaultCCIDs:       ccIDs,
		AllowSelfApproval:  allowSelf,
	})
	if err != nil {
		if err == store.ErrConflict {
			writeError(w, http.StatusConflict, "流程模板名称已存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "流程模板创建失败")
		return
	}
	s.audit(r, "create_flow_template", "flow_template", fmt.Sprintf("%d", created.ID), created.Name)
	resp, err := s.buildTemplateResp(r, *created)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "流程模板读取失败")
		return
	}
	writeJSON(w, http.StatusCreated, resp)
}

func (s *Server) handleUpdateFlowTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "流程模板不存在")
		return
	}
	existing, err := s.Store.GetFlowTemplate(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "流程模板不存在")
		return
	}
	var req flowTemplateReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	tpl := *existing
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" || len([]rune(name)) > 60 {
			writeError(w, http.StatusUnprocessableEntity, "模板名称需为 1-60 个字符")
			return
		}
		tpl.Name = name
	}
	if req.Description != nil {
		tpl.Description = strings.TrimSpace(*req.Description)
	}
	if req.Icon != nil && strings.TrimSpace(*req.Icon) != "" {
		tpl.Icon = strings.TrimSpace(*req.Icon)
	}
	if req.Color != nil && strings.TrimSpace(*req.Color) != "" {
		tpl.Color = strings.TrimSpace(*req.Color)
	}
	if req.EstimatedMinutes != nil && *req.EstimatedMinutes > 0 {
		tpl.EstimatedMinutes = *req.EstimatedMinutes
	}
	if req.SortOrder != nil {
		tpl.SortOrder = *req.SortOrder
	}
	if req.IsActive != nil {
		tpl.IsActive = *req.IsActive
	}
	if req.AllowSelfApproval != nil {
		tpl.AllowSelfApproval = *req.AllowSelfApproval
	}
	if req.ApprovalMode != nil {
		mode := strings.TrimSpace(*req.ApprovalMode)
		if mode != "fixed" && mode != "custom" {
			writeError(w, http.StatusUnprocessableEntity, "approval_mode 仅支持 fixed 或 custom")
			return
		}
		tpl.ApprovalMode = mode
	}
	if req.DefaultApproverIDs != nil {
		ids, msg, ok := s.validateTemplateUserIDs(r, *req.DefaultApproverIDs, "默认审批人")
		if !ok {
			writeError(w, http.StatusUnprocessableEntity, msg)
			return
		}
		tpl.DefaultApproverIDs = ids
	}
	if req.DefaultCCIDs != nil {
		ids, msg, ok := s.validateTemplateUserIDs(r, *req.DefaultCCIDs, "默认抄送人")
		if !ok {
			writeError(w, http.StatusUnprocessableEntity, msg)
			return
		}
		tpl.DefaultCCIDs = ids
	}
	if req.FormSchema != nil {
		if _, hasFields := req.FormSchema["fields"]; !hasFields {
			req.FormSchema["fields"] = []any{}
		}
		b, err := json.Marshal(req.FormSchema)
		if err != nil {
			writeError(w, http.StatusUnprocessableEntity, "表单配置格式错误")
			return
		}
		tpl.FormSchemaJSON = string(b)
	}

	updated, err := s.Store.UpdateFlowTemplate(r.Context(), &tpl)
	if err != nil {
		if err == store.ErrConflict {
			writeError(w, http.StatusConflict, "流程模板名称已存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "流程模板更新失败")
		return
	}
	s.audit(r, "update_flow_template", "flow_template", fmt.Sprintf("%d", id), updated.Name)
	resp, err := s.buildTemplateResp(r, *updated)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "流程模板读取失败")
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleDeleteFlowTemplate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "流程模板不存在")
		return
	}
	if err := s.Store.DeactivateFlowTemplate(r.Context(), id); err != nil {
		writeError(w, http.StatusNotFound, "流程模板不存在")
		return
	}
	s.audit(r, "deactivate_flow_template", "flow_template", fmt.Sprintf("%d", id), "")
	writeJSON(w, http.StatusOK, map[string]any{"status": "success", "id": id})
}

type createFlowReq struct {
	TemplateID  int64          `json:"template_id"`
	FormData    map[string]any `json:"form_data"`
	ApproverIDs []int64        `json:"approver_ids"`
	CCUserIDs   []int64        `json:"cc_user_ids"`
}

func parseIDSlice(raw any) ([]int64, bool) {
	if raw == nil {
		return nil, true
	}
	items, ok := raw.([]any)
	if !ok {
		return nil, false
	}
	out := make([]int64, 0, len(items))
	for _, item := range items {
		parsed, err := strconv.ParseInt(strings.TrimSpace(fmt.Sprintf("%v", item)), 10, 64)
		if err != nil || parsed < 1 {
			return nil, false
		}
		out = append(out, parsed)
	}
	return out, true
}

func collectFlowRecipients(d *store.FlowDetail, includeApplicant, includeAssignee, includeCC bool) []int64 {
	if d == nil {
		return nil
	}
	seen := make(map[int64]bool)
	out := make([]int64, 0)
	add := func(id int64) {
		if id > 0 && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	if includeApplicant {
		add(d.ApplicantID)
	}
	if includeAssignee && d.AssigneeID != nil {
		add(*d.AssigneeID)
	}
	if includeCC {
		for _, u := range d.CCUsers {
			add(u.ID)
		}
	}
	return out
}

func flowEventPayload(d *store.FlowDetail) map[string]any {
	var assigneeVal int64
	if d.AssigneeID != nil {
		assigneeVal = *d.AssigneeID
	}
	return map[string]any{
		"title":         d.Title,
		"status":        d.Status,
		"priority":      d.Priority,
		"template_name": d.TemplateName,
		"applicant_id":  d.ApplicantID,
		"assignee_id":   assigneeVal,
		"current_step":  d.CurrentStep,
		"total_steps":   d.TotalSteps,
	}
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

func mergeUniqueIDs(groups ...[]int64) []int64 {
	seen := make(map[int64]bool)
	out := make([]int64, 0)
	for _, g := range groups {
		for _, id := range g {
			if id > 0 && !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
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
	if !tpl.IsActive {
		writeError(w, http.StatusBadRequest, "该流程模板已停用")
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

	cur := auth.CurrentUser(r.Context())
	var assigneeID *int64
	var approverIDs []int64

	if tpl.ApprovalMode == "fixed" {
		// Fixed-mode templates enforce server-configured approvers and ignore client-supplied routing.
		approverIDs = append(approverIDs, tpl.DefaultApproverIDs...)
		if len(approverIDs) == 0 {
			adminIDs, err := s.Store.ListActiveAdminIDs(r.Context())
			if err != nil {
				writeError(w, http.StatusServiceUnavailable, "数据库暂时不可用")
				return
			}
			if len(adminIDs) == 0 {
				writeError(w, http.StatusBadRequest, "该流程未配置固定审批人且暂无可用管理员")
				return
			}
			approverIDs = []int64{adminIDs[0]}
		}
		for _, aid := range approverIDs {
			if aid < 1 {
				writeError(w, http.StatusBadRequest, "模板审批人配置无效")
				return
			}
			u, err := s.Store.GetUserByID(r.Context(), aid)
			if err != nil || !u.IsActive {
				writeError(w, http.StatusBadRequest, "模板配置的审批人不存在或已停用")
				return
			}
		}
		first := approverIDs[0]
		assigneeID = &first
	} else {
		if rawA := strVal(fd, "assignee", "assignee_id"); rawA != "" {
			parsed, err := strconv.ParseInt(rawA, 10, 64)
			if err != nil || parsed < 1 {
				writeError(w, http.StatusUnprocessableEntity, "无效的审批人/负责人")
				return
			}
			assigneeID = &parsed
		}
		approverIDs = req.ApproverIDs
		if len(approverIDs) == 0 {
			if rawList, ok := fd["approver_ids"]; ok {
				parsedList, valid := parseIDSlice(rawList)
				if !valid {
					writeError(w, http.StatusUnprocessableEntity, "无效的多级审批人列表")
					return
				}
				approverIDs = parsedList
			}
		}
		for _, aid := range approverIDs {
			if aid < 1 {
				writeError(w, http.StatusUnprocessableEntity, "无效的审批人 ID")
				return
			}
			u, err := s.Store.GetUserByID(r.Context(), aid)
			if err != nil || !u.IsActive {
				writeError(w, http.StatusUnprocessableEntity, "审批人不存在或已停用")
				return
			}
		}
		if len(approverIDs) > 0 {
			first := approverIDs[0]
			assigneeID = &first
		} else if assigneeID != nil {
			u, err := s.Store.GetUserByID(r.Context(), *assigneeID)
			if err != nil || !u.IsActive {
				writeError(w, http.StatusUnprocessableEntity, "审批人/负责人不存在或已停用")
				return
			}
			approverIDs = []int64{*assigneeID}
		}

		// Anti-self-approval guard for custom-mode templates.
		if !tpl.AllowSelfApproval && !cur.IsAdmin {
			for _, aid := range approverIDs {
				if aid == cur.ID {
					writeError(w, http.StatusBadRequest, "该流程不允许发起人自审，请选择其他审批人")
					return
				}
			}
		}
	}

	clientCC := req.CCUserIDs
	if len(clientCC) == 0 {
		if rawCC, ok := fd["cc_user_ids"]; ok {
			parsedCC, valid := parseIDSlice(rawCC)
			if !valid {
				writeError(w, http.StatusUnprocessableEntity, "无效的抄送人列表")
				return
			}
			clientCC = parsedCC
		}
	}
	for _, uid := range clientCC {
		if uid < 1 {
			writeError(w, http.StatusUnprocessableEntity, "无效的抄送人 ID")
			return
		}
		if _, err := s.Store.GetUserByID(r.Context(), uid); err != nil {
			writeError(w, http.StatusUnprocessableEntity, "抄送人不存在")
			return
		}
	}
	ccUserIDs := mergeUniqueIDs(tpl.DefaultCCIDs, clientCC)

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

	detail, err := s.Store.CreateFlowInstance(r.Context(), &store.FlowInstance{
		TemplateID:   tpl.ID,
		Title:        title,
		ApplicantID:  cur.ID,
		AssigneeID:   assigneeID,
		FormDataJSON: string(rawJSON),
		Priority:     priority,
		DueDate:      dueDate,
		Remark:       strVal(fd, "description", "remark"),
	}, approverIDs, ccUserIDs, tpl.Name == "任务安排")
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
		RecipientIDs: collectFlowRecipients(detail, false, true, true),
		Payload:      flowEventPayload(detail),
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
		for _, st := range detail.Steps {
			if st.ApproverID == cur.ID {
				canView = true
				break
			}
		}
	}
	if !canView {
		for _, cc := range detail.CCUsers {
			if cc.ID == cur.ID {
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
		adminFallback := false
		if action == "cancel" {
			if detail.ApplicantID != cur.ID {
				writeError(w, http.StatusForbidden, "仅发起人可撤销申请")
				return
			}
		} else {
			if detail.AssigneeID == nil || *detail.AssigneeID != cur.ID {
				// Allow System Admin to resolve a pending flow if the assigned approver has been disabled mid-flight.
				if cur.IsAdmin && detail.AssigneeID != nil {
					if assigneeUser, uErr := s.Store.GetUserByID(r.Context(), *detail.AssigneeID); uErr == nil && !assigneeUser.IsActive {
						adminFallback = true
					}
				}
				if !adminFallback {
					writeError(w, http.StatusForbidden, "仅当前审批人/负责人可操作")
					return
				}
			}
		}
		var req flowCommentReq
		_ = decodeJSON(r, &req)
		comment := strings.TrimSpace(req.Comment)
		if comment == "" {
			comment = strings.TrimSpace(req.Remark)
		}
		if adminFallback && !strings.HasPrefix(comment, "[管理员代处理]") {
			if comment == "" {
				comment = "[管理员代处理] 原审批人已停用"
			} else {
				comment = "[管理员代处理] " + comment
			}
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
		evTitle := "流程状态更新：" + updated.Title
		evBody := fmt.Sprintf("%s 操作了「%s」（%s）", cur.Name, updated.Title, action)
		var recipients []int64

		switch action {
		case "approve":
			if updated.Status == "pending" {
				evType = "flow.step_approved"
				evTitle = fmt.Sprintf("流程第 %d 步已通过：%s", updated.CurrentStep-1, updated.Title)
				evBody = fmt.Sprintf("%s 通过了当前节点，已转交第 %d 步审批", cur.Name, updated.CurrentStep)
				recipients = collectFlowRecipients(updated, true, true, false)
			} else {
				evType = "flow.approved"
				evTitle = "流程已通过：" + updated.Title
				recipients = collectFlowRecipients(updated, true, false, true)
			}
		case "reject":
			evType = "flow.rejected"
			evTitle = "流程已驳回：" + updated.Title
			recipients = collectFlowRecipients(updated, true, false, true)
		case "cancel":
			evType = "flow.cancelled"
			evTitle = "流程已撤销：" + updated.Title
			recipients = collectFlowRecipients(updated, false, true, true)
		}

		s.publishEvent(r, events.Event{
			Type:         evType,
			TargetType:   "flow",
			TargetID:     id,
			Title:        evTitle,
			Body:         evBody,
			Link:         fmt.Sprintf("/flows?id=%d", id),
			RecipientIDs: recipients,
			Payload:      flowEventPayload(updated),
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

func (s *Server) handleAdminStats(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	cur := auth.CurrentUser(ctx)

	users, err := s.Store.ListUsers(ctx)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "管理概览读取失败")
		return
	}
	activeUsers := 0
	for _, u := range users {
		if u.IsActive {
			activeUsers++
		}
	}
	projects, err := s.Store.ListProjects(ctx)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "管理概览读取失败")
		return
	}
	templates, err := s.Store.ListAllFlowTemplates(ctx)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "管理概览读取失败")
		return
	}
	automations, err := s.Store.ListAutomationRules(ctx)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "管理概览读取失败")
		return
	}
	webhooks, err := s.Store.ListWebhooks(ctx)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "管理概览读取失败")
		return
	}
	dash, err := s.Store.GetDashboardStats(ctx, cur.ID, time.Now().Format("2006-01-02"))
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "管理概览读取失败")
		return
	}

	writeJSON(w, http.StatusOK, map[string]int{
		"total_users":       len(users),
		"active_users":      activeUsers,
		"total_projects":    len(projects),
		"total_templates":   len(templates),
		"total_automations": len(automations),
		"total_webhooks":    len(webhooks),
		"total_tasks":       dash.TotalTasks,
		"pending_flows":     dash.PendingFlows,
	})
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
