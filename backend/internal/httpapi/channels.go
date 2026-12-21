package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"teamboard/internal/auth"
	"teamboard/internal/notify"
	"teamboard/internal/store"
)

const maskedChannelSecret = "******"

var channelSecretFields = []string{"password", "access_token", "app_secret", "secret"}

type notificationChannelReq struct {
	Name     *string            `json:"name"`
	Provider *string            `json:"provider"`
	Config   *map[string]string `json:"config"`
	Events   *[]string          `json:"events"`
	IsActive *bool              `json:"is_active"`
}

func (s *Server) channelNotifier() *notify.ChannelNotifier {
	if s.Channels != nil {
		return s.Channels
	}
	return notify.NewChannelNotifier(s.Store, s.allowPrivateWebhooks(), nil)
}

func cloneStringMap(src map[string]string) map[string]string {
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func maskNotificationChannel(ch store.NotificationChannel) store.NotificationChannel {
	masked := cloneStringMap(ch.Config)
	for _, key := range channelSecretFields {
		if v, ok := masked[key]; ok && v != "" {
			masked[key] = maskedChannelSecret
		}
	}
	ch.Config = masked
	return ch
}

func (s *Server) handleListNotificationChannels(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.ListNotificationChannels(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "通知渠道列表加载失败")
		return
	}
	masked := make([]store.NotificationChannel, 0, len(items))
	for _, item := range items {
		masked = append(masked, maskNotificationChannel(item))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": masked, "total": len(masked)})
}

func (s *Server) handleCreateNotificationChannel(w http.ResponseWriter, r *http.Request) {
	var req notificationChannelReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	name := ""
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
	}
	if name == "" || len([]rune(name)) > 60 {
		writeError(w, http.StatusUnprocessableEntity, "通知渠道名称需为 1-60 个字符")
		return
	}
	provider := ""
	if req.Provider != nil {
		provider = strings.ToLower(strings.TrimSpace(*req.Provider))
	}
	if provider == "" {
		writeError(w, http.StatusUnprocessableEntity, "通知渠道类型不能为空")
		return
	}
	cfg := map[string]string{}
	if req.Config != nil {
		cfg = cloneStringMap(*req.Config)
	}
	if err := s.channelNotifier().Validate(provider, cfg); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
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
	var createdBy *int64
	if cur != nil {
		id := cur.ID
		createdBy = &id
	}
	created, err := s.Store.CreateNotificationChannel(r.Context(), &store.NotificationChannel{
		Name:      name,
		Provider:  provider,
		Config:    cfg,
		Events:    evs,
		IsActive:  active,
		CreatedBy: createdBy,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "通知渠道创建失败")
		return
	}
	s.audit(r, "create_notification_channel", "notification_channel", fmt.Sprintf("%d", created.ID), created.Name)
	writeJSON(w, http.StatusCreated, maskNotificationChannel(*created))
}

func (s *Server) handleUpdateNotificationChannel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "通知渠道不存在")
		return
	}
	existing, err := s.Store.GetNotificationChannel(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "通知渠道不存在")
		return
	}
	var req notificationChannelReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}

	name := existing.Name
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
		if name == "" || len([]rune(name)) > 60 {
			writeError(w, http.StatusUnprocessableEntity, "通知渠道名称需为 1-60 个字符")
			return
		}
	}
	provider := existing.Provider
	if req.Provider != nil {
		provider = strings.ToLower(strings.TrimSpace(*req.Provider))
		if provider == "" {
			writeError(w, http.StatusUnprocessableEntity, "通知渠道类型不能为空")
			return
		}
	}
	cfg := cloneStringMap(existing.Config)
	if req.Config != nil {
		cfg = cloneStringMap(*req.Config)
		for _, key := range channelSecretFields {
			if existingVal := existing.Config[key]; existingVal != "" {
				incomingVal, present := cfg[key]
				if !present || incomingVal == maskedChannelSecret {
					cfg[key] = existingVal
				}
			}
		}
	}
	if err := s.channelNotifier().Validate(provider, cfg); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	evs := existing.Events
	if req.Events != nil {
		evs = normalizeWebhookEvents(*req.Events)
	}
	active := existing.IsActive
	if req.IsActive != nil {
		active = *req.IsActive
	}

	updated, err := s.Store.UpdateNotificationChannel(r.Context(), &store.NotificationChannel{
		ID:       id,
		Name:     name,
		Provider: provider,
		Config:   cfg,
		Events:   evs,
		IsActive: active,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "通知渠道更新失败")
		return
	}
	s.audit(r, "update_notification_channel", "notification_channel", fmt.Sprintf("%d", id), updated.Name)
	writeJSON(w, http.StatusOK, maskNotificationChannel(*updated))
}

func (s *Server) handleDeleteNotificationChannel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "通知渠道不存在")
		return
	}
	if err := s.Store.DeleteNotificationChannel(r.Context(), id); err != nil {
		writeError(w, http.StatusNotFound, "通知渠道不存在")
		return
	}
	s.audit(r, "delete_notification_channel", "notification_channel", fmt.Sprintf("%d", id), "")
	writeJSON(w, http.StatusOK, map[string]any{"status": "success", "id": id})
}

func (s *Server) handleTestNotificationChannel(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "通知渠道不存在")
		return
	}
	ch, err := s.Store.GetNotificationChannel(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "通知渠道不存在")
		return
	}
	sendErr := s.channelNotifier().SendTest(r.Context(), ch)
	updated, _ := s.Store.GetNotificationChannel(r.Context(), id)

	status := "success"
	errMsg := ""
	if sendErr != nil {
		status = "error"
		errMsg = sendErr.Error()
	}
	var maskedCh any
	if updated != nil {
		if updated.LastStatus != "" {
			status = updated.LastStatus
		}
		errMsg = updated.LastError
		maskedCh = maskNotificationChannel(*updated)
	}
	s.audit(r, "test_notification_channel", "notification_channel", fmt.Sprintf("%d", id), status)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      sendErr == nil,
		"status":  status,
		"error":   errMsg,
		"channel": maskedCh,
	})
}
