package httpapi

import (
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"teamboard/internal/auth"
	"teamboard/internal/events"
	"teamboard/internal/notify"
	"teamboard/internal/store"
)

var validProjectKeyRe = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]{1,15}$`)

type projectReq struct {
	Name        *string `json:"name"`
	KeyCode     *string `json:"key_code"`
	Description *string `json:"description"`
	Color       *string `json:"color"`
	IsArchived  *bool   `json:"is_archived"`
}

func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.ListProjects(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "项目列表加载失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	var req projectReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	name := ""
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
	}
	if name == "" || len([]rune(name)) > 60 {
		writeError(w, http.StatusUnprocessableEntity, "项目名称需为 1-60 个字符")
		return
	}
	keyCode := ""
	if req.KeyCode != nil {
		keyCode = strings.ToUpper(strings.TrimSpace(*req.KeyCode))
	}
	if !validProjectKeyRe.MatchString(keyCode) {
		writeError(w, http.StatusUnprocessableEntity, "项目标识需为 2-16 位大写字母、数字、下划线或短横线")
		return
	}
	desc := ""
	if req.Description != nil {
		desc = strings.TrimSpace(*req.Description)
	}
	color := "indigo"
	if req.Color != nil && strings.TrimSpace(*req.Color) != "" {
		color = strings.TrimSpace(*req.Color)
	}
	cur := auth.CurrentUser(r.Context())
	created, err := s.Store.CreateProject(r.Context(), &store.Project{
		Name:        name,
		KeyCode:     keyCode,
		Description: desc,
		Color:       color,
		IsArchived:  req.IsArchived != nil && *req.IsArchived,
		CreatorID:   &cur.ID,
	})
	if err != nil {
		if err == store.ErrConflict {
			writeError(w, http.StatusConflict, "项目标识已存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "项目创建失败")
		return
	}
	s.audit(r, "create_project", "project", fmt.Sprintf("%d", created.ID), created.KeyCode+":"+created.Name)
	s.publishEvent(r, events.Event{
		Type:       "project.created",
		TargetType: "project",
		TargetID:   created.ID,
		ProjectID:  created.ID,
		Title:      "新项目空间：" + created.Name,
		Body:       fmt.Sprintf("%s 创建了项目空间「%s」(%s)", cur.Name, created.Name, created.KeyCode),
		Link:       fmt.Sprintf("/tasks?project_id=%d", created.ID),
	})
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleUpdateProject(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "项目不存在")
		return
	}
	existing, err := s.Store.GetProject(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "项目不存在")
		return
	}
	var req projectReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	name := existing.Name
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
		if name == "" || len([]rune(name)) > 60 {
			writeError(w, http.StatusUnprocessableEntity, "项目名称需为 1-60 个字符")
			return
		}
	}
	keyCode := existing.KeyCode
	if req.KeyCode != nil {
		keyCode = strings.ToUpper(strings.TrimSpace(*req.KeyCode))
		if !validProjectKeyRe.MatchString(keyCode) {
			writeError(w, http.StatusUnprocessableEntity, "项目标识需为 2-16 位大写字母、数字、下划线或短横线")
			return
		}
	}
	desc := existing.Description
	if req.Description != nil {
		desc = strings.TrimSpace(*req.Description)
	}
	color := existing.Color
	if req.Color != nil && strings.TrimSpace(*req.Color) != "" {
		color = strings.TrimSpace(*req.Color)
	}
	archived := existing.IsArchived
	if req.IsArchived != nil {
		archived = *req.IsArchived
	}
	updated, err := s.Store.UpdateProject(r.Context(), &store.Project{
		ID:          id,
		Name:        name,
		KeyCode:     keyCode,
		Description: desc,
		Color:       color,
		IsArchived:  archived,
	})
	if err != nil {
		if err == store.ErrConflict {
			writeError(w, http.StatusConflict, "项目标识已存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "项目更新失败")
		return
	}
	s.audit(r, "update_project", "project", fmt.Sprintf("%d", id), updated.KeyCode+":"+updated.Name)
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteProject(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "项目不存在")
		return
	}
	if id == 1 {
		writeError(w, http.StatusBadRequest, "默认项目空间不可删除")
		return
	}
	if err := s.Store.DeleteProject(r.Context(), id); err != nil {
		if err == store.ErrNotFound {
			writeError(w, http.StatusNotFound, "项目不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "项目删除失败")
		return
	}
	s.audit(r, "delete_project", "project", fmt.Sprintf("%d", id), "")
	writeJSON(w, http.StatusOK, map[string]any{"status": "success", "message": "项目已删除", "id": id})
}

// --- Notifications ---

func (s *Server) handleListNotifications(w http.ResponseWriter, r *http.Request) {
	limit := 30
	if raw := strings.TrimSpace(r.URL.Query().Get("limit")); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 {
			limit = n
		}
	}
	cur := auth.CurrentUser(r.Context())
	items, err := s.Store.ListNotifications(r.Context(), cur.ID, limit)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "通知加载失败")
		return
	}
	unread, err := s.Store.CountUnreadNotifications(r.Context(), cur.ID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "通知统计失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":        items,
		"unread_count": unread,
	})
}

type markReadReq struct {
	IDs []int64 `json:"ids"`
}

func (s *Server) handleMarkNotificationsRead(w http.ResponseWriter, r *http.Request) {
	var req markReadReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	cur := auth.CurrentUser(r.Context())
	if err := s.Store.MarkNotificationsRead(r.Context(), cur.ID, req.IDs); err != nil {
		writeError(w, http.StatusServiceUnavailable, "标记已读失败")
		return
	}
	unread, _ := s.Store.CountUnreadNotifications(r.Context(), cur.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":       "success",
		"unread_count": unread,
	})
}

// --- Webhooks ---

type webhookReq struct {
	Name     *string   `json:"name"`
	URL      *string   `json:"url"`
	Secret   *string   `json:"secret"`
	Events   *[]string `json:"events"`
	IsActive *bool     `json:"is_active"`
}

func (s *Server) allowPrivateWebhooks() bool {
	if s.Cfg.AllowPrivateWebhooks {
		return true
	}
	return s.Webhook != nil && s.Webhook.AllowPrivate
}

func normalizeWebhookEvents(items []string) []string {
	if len(items) == 0 {
		return []string{"*"}
	}
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item != "" && !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	if len(out) == 0 {
		return []string{"*"}
	}
	return out
}

func (s *Server) handleListWebhooks(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.ListWebhooks(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "Webhook 列表加载失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

func (s *Server) handleCreateWebhook(w http.ResponseWriter, r *http.Request) {
	var req webhookReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	name := ""
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
	}
	if name == "" || len([]rune(name)) > 60 {
		writeError(w, http.StatusUnprocessableEntity, "Webhook 名称需为 1-60 个字符")
		return
	}
	rawURL := ""
	if req.URL != nil {
		rawURL = strings.TrimSpace(*req.URL)
	}
	if err := notify.ValidateWebhookURL(r.Context(), rawURL, s.allowPrivateWebhooks()); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	secret := ""
	if req.Secret != nil {
		secret = strings.TrimSpace(*req.Secret)
	}
	evs := []string{"*"}
	if req.Events != nil {
		evs = normalizeWebhookEvents(*req.Events)
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	cur := auth.CurrentUser(r.Context())
	created, err := s.Store.CreateWebhook(r.Context(), &store.Webhook{
		Name:      name,
		URL:       rawURL,
		Secret:    secret,
		Events:    evs,
		IsActive:  active,
		CreatedBy: &cur.ID,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "Webhook 创建失败")
		return
	}
	s.audit(r, "create_webhook", "webhook", fmt.Sprintf("%d", created.ID), created.Name)
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleUpdateWebhook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "Webhook 不存在")
		return
	}
	existing, err := s.Store.GetWebhook(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Webhook 不存在")
		return
	}
	var req webhookReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	name := existing.Name
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
		if name == "" || len([]rune(name)) > 60 {
			writeError(w, http.StatusUnprocessableEntity, "Webhook 名称需为 1-60 个字符")
			return
		}
	}
	rawURL := existing.URL
	if req.URL != nil {
		rawURL = strings.TrimSpace(*req.URL)
		if err := notify.ValidateWebhookURL(r.Context(), rawURL, s.allowPrivateWebhooks()); err != nil {
			writeError(w, http.StatusUnprocessableEntity, err.Error())
			return
		}
	}
	secret := existing.Secret
	if req.Secret != nil {
		secret = strings.TrimSpace(*req.Secret)
	}
	evs := existing.Events
	if req.Events != nil {
		evs = normalizeWebhookEvents(*req.Events)
	}
	active := existing.IsActive
	if req.IsActive != nil {
		active = *req.IsActive
	}
	updated, err := s.Store.UpdateWebhook(r.Context(), &store.Webhook{
		ID:       id,
		Name:     name,
		URL:      rawURL,
		Secret:   secret,
		Events:   evs,
		IsActive: active,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "Webhook 更新失败")
		return
	}
	s.audit(r, "update_webhook", "webhook", fmt.Sprintf("%d", id), updated.Name)
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeleteWebhook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "Webhook 不存在")
		return
	}
	if err := s.Store.DeleteWebhook(r.Context(), id); err != nil {
		writeError(w, http.StatusNotFound, "Webhook 不存在")
		return
	}
	s.audit(r, "delete_webhook", "webhook", fmt.Sprintf("%d", id), "")
	writeJSON(w, http.StatusOK, map[string]any{"status": "success", "id": id})
}

func (s *Server) handleTestWebhook(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "Webhook 不存在")
		return
	}
	wh, err := s.Store.GetWebhook(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "Webhook 不存在")
		return
	}
	cur := auth.CurrentUser(r.Context())
	wn := s.Webhook
	if wn == nil {
		wn = notify.NewWebhookNotifier(s.Store, s.allowPrivateWebhooks(), nil)
	}
	ev := events.Event{
		Type:       "webhook.test",
		ActorID:    cur.ID,
		ActorName:  cur.Name,
		TargetType: "webhook",
		TargetID:   wh.ID,
		Title:      "TeamBoard Webhook 测试事件",
		Body:       fmt.Sprintf("由 %s 触发的测试推送", cur.Name),
		Timestamp:  time.Now().UTC().Format(time.RFC3339),
	}
	status, errMsg, sendErr := wn.SendWebhook(r.Context(), *wh, ev)
	updated, _ := s.Store.GetWebhook(r.Context(), id)
	s.audit(r, "test_webhook", "webhook", fmt.Sprintf("%d", id), status)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      sendErr == nil,
		"status":  status,
		"error":   errMsg,
		"webhook": updated,
	})
}

// --- SSE ---

func (s *Server) handleSSE(w http.ResponseWriter, r *http.Request) {
	if s.SSE == nil {
		writeError(w, http.StatusServiceUnavailable, "实时事件服务未启用")
		return
	}
	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Time{})

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "不支持流式响应")
		return
	}

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	ch, cancel := s.SSE.Subscribe()
	defer cancel()

	_, _ = w.Write([]byte(": connected\n\n"))
	flusher.Flush()

	ticker := time.NewTicker(25 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case frame, open := <-ch:
			if !open {
				return
			}
			if _, err := w.Write(frame); err != nil {
				return
			}
			flusher.Flush()
		case <-ticker.C:
			if _, err := w.Write([]byte(": heartbeat\n\n")); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}
