package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"teamboard/internal/auth"
	"teamboard/internal/automation"
	"teamboard/internal/events"
	"teamboard/internal/store"
)

var (
	validConditionOps = map[string]bool{
		"eq":       true,
		"neq":      true,
		"contains": true,
	}
	validActionTypes = map[string]bool{
		"notify_user":  true,
		"add_tag":      true,
		"assign_user":  true,
		"create_task":  true,
		"send_webhook": true,
	}
)

type automationRuleReq struct {
	Name         *string                      `json:"name"`
	Description  *string                      `json:"description"`
	ProjectID    *int64                       `json:"project_id"`
	TriggerEvent *string                      `json:"trigger_event"`
	Conditions   *[]store.AutomationCondition `json:"conditions"`
	Actions      *[]store.AutomationAction    `json:"actions"`
	IsActive     *bool                        `json:"is_active"`
}

func validateAutomationFields(name, triggerEvent string, conditions []store.AutomationCondition, actions []store.AutomationAction) (string, []store.AutomationCondition, []store.AutomationAction, bool) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 80 {
		return "规则名称需为 1-80 个字符", nil, nil, false
	}
	triggerEvent = strings.TrimSpace(triggerEvent)
	if triggerEvent == "" || len([]rune(triggerEvent)) > 64 {
		return "触发事件不能为空", nil, nil, false
	}
	normConds := make([]store.AutomationCondition, 0, len(conditions))
	for _, c := range conditions {
		field := strings.TrimSpace(c.Field)
		op := strings.ToLower(strings.TrimSpace(c.Op))
		if field == "" {
			return "条件字段不能为空", nil, nil, false
		}
		if !validConditionOps[op] {
			return fmt.Sprintf("不支持的条件操作符：%s", c.Op), nil, nil, false
		}
		normConds = append(normConds, store.AutomationCondition{
			Field: field,
			Op:    op,
			Value: strings.TrimSpace(c.Value),
		})
	}
	if len(actions) == 0 {
		return "请至少配置一个执行动作", nil, nil, false
	}
	normActs := make([]store.AutomationAction, 0, len(actions))
	for _, a := range actions {
		typ := strings.TrimSpace(a.Type)
		if !validActionTypes[typ] {
			return fmt.Sprintf("不支持的动作类型：%s", a.Type), nil, nil, false
		}
		params := make(map[string]string, len(a.Params))
		for k, v := range a.Params {
			params[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
		normActs = append(normActs, store.AutomationAction{
			Type:   typ,
			Params: params,
		})
	}
	return "", normConds, normActs, true
}

func (s *Server) handleListAutomations(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.ListAutomationRules(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "自动化规则加载失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) handleCreateAutomation(w http.ResponseWriter, r *http.Request) {
	var req automationRuleReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	var name, desc, triggerEvent string
	var projectID int64
	var conds []store.AutomationCondition
	var acts []store.AutomationAction
	isActive := true

	if req.Name != nil {
		name = *req.Name
	}
	if req.Description != nil {
		desc = strings.TrimSpace(*req.Description)
	}
	if req.ProjectID != nil && *req.ProjectID > 0 {
		projectID = *req.ProjectID
		if _, err := s.Store.GetProject(r.Context(), projectID); err != nil {
			writeError(w, http.StatusUnprocessableEntity, "目标项目空间不存在")
			return
		}
	}
	if req.TriggerEvent != nil {
		triggerEvent = *req.TriggerEvent
	}
	if req.Conditions != nil {
		conds = *req.Conditions
	}
	if req.Actions != nil {
		acts = *req.Actions
	}
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	msg, normConds, normActs, ok := validateAutomationFields(name, triggerEvent, conds, acts)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}

	cur := auth.CurrentUser(r.Context())
	created, err := s.Store.CreateAutomationRule(r.Context(), &store.AutomationRule{
		Name:         strings.TrimSpace(name),
		Description:  desc,
		ProjectID:    projectID,
		TriggerEvent: strings.TrimSpace(triggerEvent),
		Conditions:   normConds,
		Actions:      normActs,
		IsActive:     isActive,
		CreatedBy:    &cur.ID,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "自动化规则创建失败")
		return
	}
	s.audit(r, "create_automation", "automation", fmt.Sprintf("%d", created.ID), created.Name)
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleUpdateAutomation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "自动化规则不存在")
		return
	}
	existing, err := s.Store.GetAutomationRule(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "自动化规则不存在")
		return
	}
	var req automationRuleReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}

	name := existing.Name
	if req.Name != nil {
		name = *req.Name
	}
	desc := existing.Description
	if req.Description != nil {
		desc = strings.TrimSpace(*req.Description)
	}
	projectID := existing.ProjectID
	if req.ProjectID != nil {
		if *req.ProjectID <= 0 {
			projectID = 0
		} else {
			projectID = *req.ProjectID
			if _, err := s.Store.GetProject(r.Context(), projectID); err != nil {
				writeError(w, http.StatusUnprocessableEntity, "目标项目空间不存在")
				return
			}
		}
	}
	triggerEvent := existing.TriggerEvent
	if req.TriggerEvent != nil {
		triggerEvent = *req.TriggerEvent
	}
	conds := existing.Conditions
	if req.Conditions != nil {
		conds = *req.Conditions
	}
	acts := existing.Actions
	if req.Actions != nil {
		acts = *req.Actions
	}
	isActive := existing.IsActive
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	msg, normConds, normActs, ok := validateAutomationFields(name, triggerEvent, conds, acts)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}

	updated, err := s.Store.UpdateAutomationRule(r.Context(), &store.AutomationRule{
		ID:           id,
		Name:         strings.TrimSpace(name),
		Description:  desc,
		ProjectID:    projectID,
		TriggerEvent: strings.TrimSpace(triggerEvent),
		Conditions:   normConds,
		Actions:      normActs,
		IsActive:     isActive,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "自动化规则更新失败")
		return
	}
	s.audit(r, "update_automation", "automation", fmt.Sprintf("%d", id), updated.Name)
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteAutomation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "自动化规则不存在")
		return
	}
	if err := s.Store.DeleteAutomationRule(r.Context(), id); err != nil {
		writeError(w, http.StatusNotFound, "自动化规则不存在")
		return
	}
	s.audit(r, "delete_automation", "automation", fmt.Sprintf("%d", id), "")
	writeJSON(w, http.StatusOK, map[string]any{"status": "success", "id": id})
}

func (s *Server) handleListAutomationRuns(w http.ResponseWriter, r *http.Request) {
	var ruleID int64
	if raw := strings.TrimSpace(r.URL.Query().Get("rule_id")); raw != "" {
		if n, err := strconv.ParseInt(raw, 10, 64); err == nil && n > 0 {
			ruleID = n
		}
	}
	limit := 50
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	items, err := s.Store.ListAutomationRuns(r.Context(), ruleID, limit)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "自动化运行记录加载失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

type testAutomationReq struct {
	EventType  string         `json:"event_type"`
	TargetType string         `json:"target_type"`
	TargetID   int64          `json:"target_id"`
	ProjectID  int64          `json:"project_id"`
	Title      string         `json:"title"`
	Payload    map[string]any `json:"payload"`
}

func (s *Server) handleTestAutomation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "自动化规则不存在")
		return
	}
	rule, err := s.Store.GetAutomationRule(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "自动化规则不存在")
		return
	}

	var req testAutomationReq
	_ = decodeJSON(r, &req)

	cur := auth.CurrentUser(r.Context())
	evType := strings.TrimSpace(req.EventType)
	if evType == "" {
		evType = rule.TriggerEvent
	}
	if evType == "*" || evType == "" {
		evType = "task.created"
	}
	targetType := strings.TrimSpace(req.TargetType)
	if targetType == "" {
		if strings.HasPrefix(evType, "flow.") {
			targetType = "flow"
		} else {
			targetType = "task"
		}
	}
	projectID := req.ProjectID
	if projectID <= 0 {
		projectID = rule.ProjectID
	}
	if projectID <= 0 {
		projectID = 1
	}
	title := strings.TrimSpace(req.Title)
	if title == "" {
		title = "测试触发：" + rule.Name
	}

	payload := map[string]any{
		"title":        title,
		"status":       "pending",
		"priority":     "medium",
		"project_id":   projectID,
		"applicant_id": cur.ID,
		"assignee_id":  cur.ID,
		"creator_id":   cur.ID,
	}
	for k, v := range req.Payload {
		payload[k] = v
	}

	ev := events.Event{
		Type:       evType,
		ActorID:    cur.ID,
		ActorName:  cur.Name,
		TargetType: targetType,
		TargetID:   req.TargetID,
		ProjectID:  projectID,
		Title:      title,
		Body:       fmt.Sprintf("由 %s 手动测试触发规则「%s」", cur.Name, rule.Name),
		Payload:    payload,
	}

	engine := s.Automation
	if engine == nil {
		engine = automation.NewEngine(s.Store, s.Bus, s.Webhook, nil)
	}
	run, err := engine.TestRule(r.Context(), *rule, ev)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "自动化测试执行失败")
		return
	}
	s.audit(r, "test_automation", "automation", fmt.Sprintf("%d", id), run.Status)
	writeJSON(w, http.StatusOK, map[string]any{"status": "success", "run": run})
}
