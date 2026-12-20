package automation

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"teamboard/internal/events"
	"teamboard/internal/notify"
	"teamboard/internal/store"
)

// Engine evaluates declarative automation rules on domain events and executes actions safely.
type Engine struct {
	Store   store.Store
	Bus     *events.Bus
	Webhook *notify.WebhookNotifier
	Logger  *slog.Logger
}

func NewEngine(st store.Store, bus *events.Bus, webhook *notify.WebhookNotifier, logger *slog.Logger) *Engine {
	if logger == nil {
		logger = slog.Default()
	}
	return &Engine{
		Store:   st,
		Bus:     bus,
		Webhook: webhook,
		Logger:  logger,
	}
}

// HandleEvent processes an event from the event bus. Events marked automated=true are skipped to prevent loops.
func (e *Engine) HandleEvent(ctx context.Context, ev events.Event) {
	if e == nil || e.Store == nil {
		return
	}
	if ev.Payload != nil {
		if automated, ok := ev.Payload["automated"].(bool); ok && automated {
			return
		}
	}

	rules, err := e.Store.ListActiveAutomationRulesByEvent(ctx, ev.Type)
	if err != nil {
		e.Logger.Warn("load automation rules failed", "event", ev.Type, "err", err)
		return
	}
	for _, rule := range rules {
		if rule.ProjectID > 0 && ev.ProjectID != rule.ProjectID {
			continue
		}
		if !MatchConditions(rule.Conditions, ev) {
			continue
		}
		run := e.ExecuteRule(ctx, rule, ev)
		if err := e.Store.RecordAutomationRun(ctx, run); err != nil {
			e.Logger.Warn("record automation run failed", "rule_id", rule.ID, "err", err)
		}
	}
}

// TestRule runs a specific rule against a synthetic event and persists the execution log.
func (e *Engine) TestRule(ctx context.Context, rule store.AutomationRule, ev events.Event) (store.AutomationRun, error) {
	if ev.Timestamp == "" {
		ev.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	run := e.ExecuteRule(ctx, rule, ev)
	if err := e.Store.RecordAutomationRun(ctx, run); err != nil {
		return run, err
	}
	if runs, err := e.Store.ListAutomationRuns(ctx, rule.ID, 1); err == nil && len(runs) > 0 {
		return runs[0], nil
	}
	return run, nil
}

// ExecuteRule executes all actions in the rule sequentially and builds an AutomationRun summary.
func (e *Engine) ExecuteRule(ctx context.Context, rule store.AutomationRule, ev events.Event) store.AutomationRun {
	summaries := make([]string, 0, len(rule.Actions))
	status := "success"
	for _, act := range rule.Actions {
		msg, err := e.executeAction(ctx, rule, act, ev)
		if err != nil {
			status = "error"
			summaries = append(summaries, fmt.Sprintf("%s 失败: %v", act.Type, err))
		} else if msg != "" {
			summaries = append(summaries, msg)
		}
	}
	if len(summaries) == 0 {
		summaries = append(summaries, "规则已执行")
	}
	return store.AutomationRun{
		RuleID:    rule.ID,
		RuleName:  rule.Name,
		EventType: ev.Type,
		TargetID:  ev.TargetID,
		Status:    status,
		Summary:   strings.Join(summaries, "；"),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// MatchConditions checks whether all conditions match the event (AND semantics).
func MatchConditions(conds []store.AutomationCondition, ev events.Event) bool {
	for _, c := range conds {
		if !matchCondition(c, ev) {
			return false
		}
	}
	return true
}

func matchCondition(c store.AutomationCondition, ev events.Event) bool {
	field := strings.ToLower(strings.TrimSpace(c.Field))
	op := strings.ToLower(strings.TrimSpace(c.Op))
	expected := strings.TrimSpace(c.Value)

	actual, listVals := extractField(ev, field)
	if len(listVals) > 0 {
		switch op {
		case "eq":
			for _, item := range listVals {
				if strings.EqualFold(strings.TrimSpace(item), expected) {
					return true
				}
			}
			return strings.EqualFold(strings.TrimSpace(actual), expected)
		case "neq":
			for _, item := range listVals {
				if strings.EqualFold(strings.TrimSpace(item), expected) {
					return false
				}
			}
			return !strings.EqualFold(strings.TrimSpace(actual), expected)
		case "contains":
			expLower := strings.ToLower(expected)
			for _, item := range listVals {
				if strings.Contains(strings.ToLower(item), expLower) {
					return true
				}
			}
			return strings.Contains(strings.ToLower(actual), expLower)
		default:
			return false
		}
	}

	switch op {
	case "eq":
		return strings.EqualFold(strings.TrimSpace(actual), expected)
	case "neq":
		return !strings.EqualFold(strings.TrimSpace(actual), expected)
	case "contains":
		return strings.Contains(strings.ToLower(actual), strings.ToLower(expected))
	default:
		return false
	}
}

func extractField(ev events.Event, field string) (string, []string) {
	switch field {
	case "project_id":
		if ev.ProjectID > 0 {
			return strconv.FormatInt(ev.ProjectID, 10), nil
		}
		if v := payloadString(ev.Payload, "project_id"); v != "" {
			return v, nil
		}
		return "0", nil
	case "actor_id":
		return strconv.FormatInt(ev.ActorID, 10), nil
	case "title":
		if v := payloadString(ev.Payload, "title"); v != "" {
			return v, nil
		}
		return ev.Title, nil
	case "event", "type", "trigger_event":
		return ev.Type, nil
	case "tags":
		tags := payloadStringSlice(ev.Payload, "tags")
		return strings.Join(tags, ","), tags
	default:
		return payloadString(ev.Payload, field), nil
	}
}

func payloadString(payload map[string]any, key string) string {
	if payload == nil {
		return ""
	}
	v, ok := payload[key]
	if !ok || v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case int:
		return strconv.Itoa(val)
	case int64:
		return strconv.FormatInt(val, 10)
	case float64:
		return strconv.FormatInt(int64(val), 10)
	case bool:
		return strconv.FormatBool(val)
	default:
		return fmt.Sprintf("%v", val)
	}
}

func payloadInt64(payload map[string]any, key string) int64 {
	if payload == nil {
		return 0
	}
	v, ok := payload[key]
	if !ok || v == nil {
		return 0
	}
	switch val := v.(type) {
	case int64:
		return val
	case int:
		return int64(val)
	case float64:
		return int64(val)
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(val), 10, 64)
		return n
	default:
		n, _ := strconv.ParseInt(strings.TrimSpace(fmt.Sprintf("%v", val)), 10, 64)
		return n
	}
}

func payloadStringSlice(payload map[string]any, key string) []string {
	if payload == nil {
		return nil
	}
	v, ok := payload[key]
	if !ok || v == nil {
		return nil
	}
	switch arr := v.(type) {
	case []string:
		return arr
	case []any:
		out := make([]string, 0, len(arr))
		for _, item := range arr {
			if item != nil {
				s := strings.TrimSpace(fmt.Sprintf("%v", item))
				if s != "" {
					out = append(out, s)
				}
			}
		}
		return out
	case string:
		if strings.TrimSpace(arr) == "" {
			return nil
		}
		parts := strings.Split(arr, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			p = strings.TrimSpace(p)
			if p != "" {
				out = append(out, p)
			}
		}
		return out
	default:
		return nil
	}
}

func renderTemplate(tpl string, ev events.Event) string {
	if tpl == "" {
		return ""
	}
	replacer := strings.NewReplacer(
		"{{title}}", ev.Title,
		"{{actor}}", ev.ActorName,
		"{{event}}", ev.Type,
	)
	return replacer.Replace(tpl)
}

func (e *Engine) resolveTargetUserID(ctx context.Context, target, explicitID string, ev events.Event) int64 {
	if target == "" && strings.TrimSpace(explicitID) != "" {
		target = "user_id"
	}
	switch target {
	case "user_id":
		uid, _ := strconv.ParseInt(strings.TrimSpace(explicitID), 10, 64)
		return uid
	case "assignee":
		if uid := payloadInt64(ev.Payload, "assignee_id"); uid > 0 {
			return uid
		}
		if ev.TargetType == "task" && ev.TargetID > 0 {
			if t, err := e.Store.GetTask(ctx, ev.TargetID); err == nil && t.AssigneeID != nil {
				return *t.AssigneeID
			}
		}
		if ev.TargetType == "flow" && ev.TargetID > 0 {
			if d, err := e.Store.GetFlowDetail(ctx, ev.TargetID); err == nil && d.AssigneeID != nil {
				return *d.AssigneeID
			}
		}
	case "applicant":
		if uid := payloadInt64(ev.Payload, "applicant_id"); uid > 0 {
			return uid
		}
		if ev.TargetType == "flow" && ev.TargetID > 0 {
			if d, err := e.Store.GetFlowDetail(ctx, ev.TargetID); err == nil {
				return d.ApplicantID
			}
		}
	case "creator":
		if uid := payloadInt64(ev.Payload, "creator_id"); uid > 0 {
			return uid
		}
		if ev.TargetType == "task" && ev.TargetID > 0 {
			if t, err := e.Store.GetTask(ctx, ev.TargetID); err == nil {
				return t.CreatorID
			}
		}
		return ev.ActorID
	}
	return 0
}

func (e *Engine) executeAction(ctx context.Context, rule store.AutomationRule, act store.AutomationAction, ev events.Event) (string, error) {
	params := act.Params
	if params == nil {
		params = map[string]string{}
	}

	switch act.Type {
	case "notify_user":
		uid := e.resolveTargetUserID(ctx, strings.TrimSpace(params["target"]), params["user_id"], ev)
		if uid <= 0 {
			return "", fmt.Errorf("无法解析通知目标用户")
		}
		title := strings.TrimSpace(renderTemplate(params["title"], ev))
		if title == "" {
			title = "自动化通知：" + ev.Title
		}
		body := strings.TrimSpace(renderTemplate(params["body"], ev))
		if body == "" {
			body = fmt.Sprintf("规则「%s」已触发（%s）", rule.Name, ev.Type)
		}
		if _, err := e.Store.CreateNotification(ctx, &store.Notification{
			UserID:    uid,
			EventType: "automation." + ev.Type,
			Title:     title,
			Body:      body,
			Link:      ev.Link,
			CreatedAt: time.Now().UTC().Format(time.RFC3339),
		}); err != nil {
			return "", err
		}
		return fmt.Sprintf("已发送站内通知给用户#%d", uid), nil

	case "add_tag":
		tag := strings.TrimSpace(params["tag"])
		if tag == "" {
			return "", fmt.Errorf("缺少标签内容")
		}
		if ev.TargetType != "task" || ev.TargetID <= 0 {
			return "跳过添加标签（非任务事件）", nil
		}
		task, err := e.Store.GetTask(ctx, ev.TargetID)
		if err != nil {
			return "", err
		}
		for _, existing := range task.Tags {
			if existing == tag {
				return fmt.Sprintf("任务#%d已包含标签「%s」", task.ID, tag), nil
			}
		}
		task.Tags = append(task.Tags, tag)
		if _, err := e.Store.UpdateTask(ctx, task); err != nil {
			return "", err
		}
		return fmt.Sprintf("已为任务#%d添加标签「%s」", task.ID, tag), nil

	case "assign_user":
		uid, err := strconv.ParseInt(strings.TrimSpace(params["user_id"]), 10, 64)
		if err != nil || uid <= 0 {
			return "", fmt.Errorf("无效的指派用户 ID")
		}
		if ev.TargetType != "task" || ev.TargetID <= 0 {
			return "跳过指派负责人（非任务事件）", nil
		}
		u, err := e.Store.GetUserByID(ctx, uid)
		if err != nil {
			return "", fmt.Errorf("目标用户不存在")
		}
		task, err := e.Store.GetTask(ctx, ev.TargetID)
		if err != nil {
			return "", err
		}
		task.AssigneeID = &uid
		if _, err := e.Store.UpdateTask(ctx, task); err != nil {
			return "", err
		}
		return fmt.Sprintf("已将任务#%d指派给 %s", task.ID, u.Name), nil

	case "create_task":
		title := strings.TrimSpace(renderTemplate(params["title"], ev))
		if title == "" {
			title = "自动化任务：" + ev.Title
		}
		if runes := []rune(title); len(runes) > 80 {
			title = string(runes[:80])
		}
		desc := strings.TrimSpace(renderTemplate(params["description"], ev))
		priority := strings.TrimSpace(params["priority"])
		if priority != "high" && priority != "medium" && priority != "low" {
			priority = "medium"
		}
		projectID := ev.ProjectID
		if rawProj := strings.TrimSpace(params["project_id"]); rawProj != "" {
			if parsed, err := strconv.ParseInt(rawProj, 10, 64); err == nil && parsed > 0 {
				projectID = parsed
			}
		}
		if projectID <= 0 {
			projectID = 1
		}

		var assigneeID *int64
		rawAssignee := strings.TrimSpace(params["assignee_id"])
		switch rawAssignee {
		case "":
		case "applicant":
			if uid := e.resolveTargetUserID(ctx, "applicant", "", ev); uid > 0 {
				assigneeID = &uid
			}
		case "assignee":
			if uid := e.resolveTargetUserID(ctx, "assignee", "", ev); uid > 0 {
				assigneeID = &uid
			}
		case "actor", "creator":
			if ev.ActorID > 0 {
				v := ev.ActorID
				assigneeID = &v
			}
		default:
			if uid, err := strconv.ParseInt(rawAssignee, 10, 64); err == nil && uid > 0 {
				assigneeID = &uid
			}
		}

		creatorID := ev.ActorID
		if creatorID <= 0 && rule.CreatedBy != nil && *rule.CreatedBy > 0 {
			creatorID = *rule.CreatedBy
		}
		if creatorID <= 0 {
			creatorID = 1
		}

		created, err := e.Store.CreateTask(ctx, &store.Task{
			ProjectID:   projectID,
			Title:       title,
			AssigneeID:  assigneeID,
			Priority:    priority,
			Status:      "todo",
			Description: desc,
			Tags:        []string{},
			Source:      "automation",
			CreatorID:   creatorID,
		})
		if err != nil {
			return "", err
		}
		if e.Bus != nil {
			var recipients []int64
			var assigneeVal int64
			if created.AssigneeID != nil && *created.AssigneeID > 0 {
				assigneeVal = *created.AssigneeID
				recipients = []int64{*created.AssigneeID}
			}
			e.Bus.Publish(events.Event{
				Type:         "task.created",
				ActorID:      creatorID,
				ActorName:    "自动化引擎",
				TargetType:   "task",
				TargetID:     created.ID,
				ProjectID:    created.ProjectID,
				Title:        "新任务：" + created.Title,
				Body:         fmt.Sprintf("自动化规则「%s」创建了任务「%s」", rule.Name, created.Title),
				Link:         fmt.Sprintf("/tasks?id=%d", created.ID),
				RecipientIDs: recipients,
				Payload: map[string]any{
					"automated":   true,
					"title":       created.Title,
					"status":      created.Status,
					"priority":    created.Priority,
					"project_id":  created.ProjectID,
					"assignee_id": assigneeVal,
					"creator_id":  created.CreatorID,
					"tags":        created.Tags,
				},
			})
		}
		return fmt.Sprintf("已创建任务#%d「%s」", created.ID, created.Title), nil

	case "send_webhook":
		whID, err := strconv.ParseInt(strings.TrimSpace(params["webhook_id"]), 10, 64)
		if err != nil || whID <= 0 {
			return "", fmt.Errorf("无效的 Webhook ID")
		}
		wh, err := e.Store.GetWebhook(ctx, whID)
		if err != nil {
			return "", fmt.Errorf("Webhook 不存在")
		}
		if e.Webhook == nil {
			return "", fmt.Errorf("Webhook 投递服务未启用")
		}
		if err := e.Webhook.SendToWebhook(ctx, *wh, ev); err != nil {
			return "", err
		}
		return fmt.Sprintf("已推送 Webhook「%s」", wh.Name), nil

	default:
		return "", fmt.Errorf("不支持的动作类型: %s", act.Type)
	}
}
