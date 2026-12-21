package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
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

var validCalendarEventTypes = map[string]bool{
	"meeting":   true,
	"milestone": true,
	"leave":     true,
	"other":     true,
}

type calendarLeaveItem struct {
	ID            int64  `json:"id"`
	Title         string `json:"title"`
	ApplicantName string `json:"applicant_name"`
	StartDate     string `json:"start_date"`
	EndDate       string `json:"end_date"`
}

func parseOptionalProjectID(r *http.Request) (int64, bool) {
	raw := strings.TrimSpace(r.URL.Query().Get("project_id"))
	if raw == "" {
		return 0, true
	}
	parsed, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || parsed < 0 {
		return 0, false
	}
	return parsed, true
}

func parseCalendarTime(raw string) (time.Time, bool, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, false, false
	}
	if t, err := time.Parse(time.RFC3339Nano, s); err == nil {
		return t, false, true
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, false, true
	}
	for _, layout := range []string{
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, false, true
		}
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t, true, true
	}
	return time.Time{}, false, false
}

func (s *Server) calendarICSMAC(uid int64) []byte {
	mac := hmac.New(sha256.New, []byte(s.Cfg.SecretKey))
	_, _ = fmt.Fprintf(mac, "ics:%d", uid)
	return mac.Sum(nil)
}

func (s *Server) calendarICSToken(uid int64) string {
	return hex.EncodeToString(s.calendarICSMAC(uid))
}

func (s *Server) handleCalendarOverview(w http.ResponseWriter, r *http.Request) {
	projectID, ok := parseOptionalProjectID(r)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "无效的 project_id")
		return
	}

	calEvents, err := s.Store.ListCalendarEvents(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "日历事件加载失败")
		return
	}
	if calEvents == nil {
		calEvents = []store.CalendarEvent{}
	}

	allTasks, err := s.Store.ListTasks(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "任务加载失败")
		return
	}
	dueTasks := make([]store.Task, 0)
	for _, t := range allTasks {
		if strings.TrimSpace(t.DueDate) == "" {
			continue
		}
		if t.Tags == nil {
			t.Tags = []string{}
		}
		dueTasks = append(dueTasks, t)
	}

	approvedFlows, err := s.Store.ListApprovedFlows(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "请假数据加载失败")
		return
	}
	leaves := make([]calendarLeaveItem, 0)
	for _, fi := range approvedFlows {
		if !strings.Contains(fi.TemplateName, "请假") {
			continue
		}
		var fd map[string]any
		if strings.TrimSpace(fi.FormDataJSON) != "" {
			_ = json.Unmarshal([]byte(fi.FormDataJSON), &fd)
		}
		startDate := strVal(fd, "start_date", "due_date")
		if startDate == "" {
			startDate = strings.TrimSpace(fi.DueDate)
		}
		if startDate == "" {
			if part := formatDatePart(fi.CreatedAt); part != "-" {
				startDate = part
			}
		}
		endDate := strVal(fd, "end_date")
		if endDate == "" {
			endDate = startDate
		}
		leaves = append(leaves, calendarLeaveItem{
			ID:            fi.ID,
			Title:         fi.Title,
			ApplicantName: fi.ApplicantName,
			StartDate:     startDate,
			EndDate:       endDate,
		})
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"events": calEvents,
		"tasks":  dueTasks,
		"leaves": leaves,
	})
}

type calendarEventReq struct {
	ProjectID   *int64  `json:"project_id"`
	Title       *string `json:"title"`
	Description *string `json:"description"`
	EventType   *string `json:"event_type"`
	StartTime   *string `json:"start_time"`
	EndTime     *string `json:"end_time"`
	AllDay      *bool   `json:"all_day"`
	Location    *string `json:"location"`
}

func validateCalendarEventFields(title, eventType, startTime, endTime string) (string, bool) {
	if title == "" || len([]rune(title)) > 120 {
		return "日程标题需为 1-120 个字符", false
	}
	if !validCalendarEventTypes[eventType] {
		return "日程类型必须为 meeting、milestone、leave 或 other", false
	}
	st, _, ok := parseCalendarTime(startTime)
	if !ok {
		return "开始时间格式无效", false
	}
	et, _, ok := parseCalendarTime(endTime)
	if !ok {
		return "结束时间格式无效", false
	}
	if et.Before(st) {
		return "结束时间不能早于开始时间", false
	}
	return "", true
}

func (s *Server) handleCreateCalendarEvent(w http.ResponseWriter, r *http.Request) {
	var req calendarEventReq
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
	eventType := "meeting"
	if req.EventType != nil && strings.TrimSpace(*req.EventType) != "" {
		eventType = strings.ToLower(strings.TrimSpace(*req.EventType))
	}
	startTime := ""
	if req.StartTime != nil {
		startTime = strings.TrimSpace(*req.StartTime)
	}
	endTime := ""
	if req.EndTime != nil {
		endTime = strings.TrimSpace(*req.EndTime)
	}
	location := ""
	if req.Location != nil {
		location = strings.TrimSpace(*req.Location)
	}
	allDay := req.AllDay != nil && *req.AllDay

	if msg, ok := validateCalendarEventFields(title, eventType, startTime, endTime); !ok {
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

	cur := auth.CurrentUser(r.Context())
	created, err := s.Store.CreateCalendarEvent(r.Context(), &store.CalendarEvent{
		ProjectID:   projectID,
		Title:       title,
		Description: description,
		EventType:   eventType,
		StartTime:   startTime,
		EndTime:     endTime,
		AllDay:      allDay,
		Location:    location,
		CreatorID:   &cur.ID,
		CreatorName: cur.Name,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "日程创建失败")
		return
	}

	s.audit(r, "calendar_event_create", "calendar_event", fmt.Sprintf("%d", created.ID), created.Title)
	s.publishEvent(r, events.Event{
		Type:       "calendar.event_created",
		TargetType: "calendar_event",
		TargetID:   created.ID,
		ProjectID:  created.ProjectID,
		Title:      "新日程：" + created.Title,
		Body:       fmt.Sprintf("%s 创建了日程「%s」", cur.Name, created.Title),
		Link:       "/calendar",
		Payload: map[string]any{
			"title":      created.Title,
			"event_type": created.EventType,
			"start_time": created.StartTime,
			"end_time":   created.EndTime,
			"location":   created.Location,
			"project_id": created.ProjectID,
		},
	})
	writeJSON(w, http.StatusCreated, map[string]any{"event": created})
}

func (s *Server) handleUpdateCalendarEvent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "日程不存在")
		return
	}
	existing, err := s.Store.GetCalendarEvent(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "日程不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "日程加载失败")
		return
	}
	cur := auth.CurrentUser(r.Context())
	isCreator := existing.CreatorID != nil && *existing.CreatorID == cur.ID
	if !cur.IsAdmin && !isCreator {
		writeError(w, http.StatusForbidden, "仅创建者或管理员可修改该日程")
		return
	}

	var req calendarEventReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	if req.ProjectID != nil && *req.ProjectID > 0 {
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
	if req.EventType != nil {
		existing.EventType = strings.ToLower(strings.TrimSpace(*req.EventType))
	}
	if req.StartTime != nil {
		existing.StartTime = strings.TrimSpace(*req.StartTime)
	}
	if req.EndTime != nil {
		existing.EndTime = strings.TrimSpace(*req.EndTime)
	}
	if req.AllDay != nil {
		existing.AllDay = *req.AllDay
	}
	if req.Location != nil {
		existing.Location = strings.TrimSpace(*req.Location)
	}

	if msg, ok := validateCalendarEventFields(existing.Title, existing.EventType, existing.StartTime, existing.EndTime); !ok {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}

	updated, err := s.Store.UpdateCalendarEvent(r.Context(), existing)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "日程不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "日程更新失败")
		return
	}
	s.audit(r, "calendar_event_update", "calendar_event", fmt.Sprintf("%d", updated.ID), updated.Title)
	writeJSON(w, http.StatusOK, map[string]any{"event": updated})
}

func (s *Server) handleDeleteCalendarEvent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "日程不存在")
		return
	}
	existing, err := s.Store.GetCalendarEvent(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "日程不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "日程加载失败")
		return
	}
	cur := auth.CurrentUser(r.Context())
	isCreator := existing.CreatorID != nil && *existing.CreatorID == cur.ID
	if !cur.IsAdmin && !isCreator {
		writeError(w, http.StatusForbidden, "仅创建者或管理员可删除该日程")
		return
	}
	if err := s.Store.DeleteCalendarEvent(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "日程不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "日程删除失败")
		return
	}
	s.audit(r, "calendar_event_delete", "calendar_event", fmt.Sprintf("%d", id), existing.Title)
	writeJSON(w, http.StatusOK, map[string]any{"status": "success", "id": id})
}

func (s *Server) handleListMeetingPolls(w http.ResponseWriter, r *http.Request) {
	projectID, ok := parseOptionalProjectID(r)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "无效的 project_id")
		return
	}
	items, err := s.Store.ListMeetingPolls(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "会议投票列表加载失败")
		return
	}
	if items == nil {
		items = []store.MeetingPoll{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "total": len(items)})
}

type meetingPollCreateReq struct {
	ProjectID   int64                   `json:"project_id"`
	Title       string                  `json:"title"`
	Description string                  `json:"description"`
	Location    string                  `json:"location"`
	Slots       []store.MeetingPollSlot `json:"slots"`
}

func (s *Server) handleCreateMeetingPoll(w http.ResponseWriter, r *http.Request) {
	var req meetingPollCreateReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	title := strings.TrimSpace(req.Title)
	if title == "" || len([]rune(title)) > 120 {
		writeError(w, http.StatusUnprocessableEntity, "会议主题需为 1-120 个字符")
		return
	}
	if len(req.Slots) < 1 || len(req.Slots) > 20 {
		writeError(w, http.StatusUnprocessableEntity, "候选时间段需在 1-20 个之间")
		return
	}

	seenSlotIDs := make(map[string]bool, len(req.Slots))
	slots := make([]store.MeetingPollSlot, 0, len(req.Slots))
	for i, rawSlot := range req.Slots {
		slotID := strings.TrimSpace(rawSlot.ID)
		if slotID == "" {
			slotID = fmt.Sprintf("s%d", i+1)
		}
		if seenSlotIDs[slotID] {
			writeError(w, http.StatusUnprocessableEntity, "候选时间段 ID 不能重复")
			return
		}
		seenSlotIDs[slotID] = true

		start := strings.TrimSpace(rawSlot.Start)
		end := strings.TrimSpace(rawSlot.End)
		st, _, ok := parseCalendarTime(start)
		if !ok {
			writeError(w, http.StatusUnprocessableEntity, "候选时间段开始时间格式无效")
			return
		}
		et, _, ok := parseCalendarTime(end)
		if !ok {
			writeError(w, http.StatusUnprocessableEntity, "候选时间段结束时间格式无效")
			return
		}
		if et.Before(st) {
			writeError(w, http.StatusUnprocessableEntity, "候选时间段结束时间不能早于开始时间")
			return
		}
		slots = append(slots, store.MeetingPollSlot{
			ID:    slotID,
			Start: start,
			End:   end,
			Label: strings.TrimSpace(rawSlot.Label),
		})
	}

	projectID := req.ProjectID
	if projectID <= 0 {
		projectID = 1
	} else if _, err := s.Store.GetProject(r.Context(), projectID); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "目标项目空间不存在")
		return
	}

	cur := auth.CurrentUser(r.Context())
	created, err := s.Store.CreateMeetingPoll(r.Context(), &store.MeetingPoll{
		ProjectID:   projectID,
		Title:       title,
		Description: strings.TrimSpace(req.Description),
		Location:    strings.TrimSpace(req.Location),
		Slots:       slots,
		Status:      "open",
		CreatorID:   &cur.ID,
		CreatorName: cur.Name,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "创建会议投票失败")
		return
	}
	s.audit(r, "meeting_poll_create", "meeting_poll", fmt.Sprintf("%d", created.ID), created.Title)
	writeJSON(w, http.StatusCreated, map[string]any{"poll": created})
}

type meetingPollVoteReq struct {
	SlotIDs []string `json:"slot_ids"`
}

func (s *Server) handleVoteMeetingPoll(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "会议投票不存在")
		return
	}
	poll, err := s.Store.GetMeetingPoll(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "会议投票不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "会议投票加载失败")
		return
	}
	if poll.Status != "open" {
		writeError(w, http.StatusBadRequest, "该会议投票已结束，无法继续投票")
		return
	}

	var req meetingPollVoteReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}

	validSlots := make(map[string]bool, len(poll.Slots))
	for _, sl := range poll.Slots {
		validSlots[sl.ID] = true
	}

	seen := make(map[string]bool, len(req.SlotIDs))
	chosen := make([]string, 0, len(req.SlotIDs))
	for _, sid := range req.SlotIDs {
		sid = strings.TrimSpace(sid)
		if sid == "" || !validSlots[sid] {
			writeError(w, http.StatusUnprocessableEntity, "包含无效的候选时间段 ID")
			return
		}
		if !seen[sid] {
			seen[sid] = true
			chosen = append(chosen, sid)
		}
	}

	cur := auth.CurrentUser(r.Context())
	if err := s.Store.UpsertMeetingPollVote(r.Context(), &store.MeetingPollVote{
		PollID:   poll.ID,
		UserID:   cur.ID,
		UserName: cur.Name,
		SlotIDs:  chosen,
	}); err != nil {
		writeError(w, http.StatusServiceUnavailable, "提交投票失败")
		return
	}

	updated, err := s.Store.GetMeetingPoll(r.Context(), poll.ID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "加载更新后投票失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"poll": updated})
}

type meetingPollFinalizeReq struct {
	SlotID string `json:"slot_id"`
}

func (s *Server) handleFinalizeMeetingPoll(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "会议投票不存在")
		return
	}
	poll, err := s.Store.GetMeetingPoll(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "会议投票不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "会议投票加载失败")
		return
	}

	cur := auth.CurrentUser(r.Context())
	isCreator := poll.CreatorID != nil && *poll.CreatorID == cur.ID
	if !cur.IsAdmin && !isCreator {
		writeError(w, http.StatusForbidden, "仅发起人或管理员可确认定档")
		return
	}
	if poll.Status != "open" {
		writeError(w, http.StatusBadRequest, "该会议投票已定档或关闭")
		return
	}

	var req meetingPollFinalizeReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	slotID := strings.TrimSpace(req.SlotID)
	var winningSlot *store.MeetingPollSlot
	for i := range poll.Slots {
		if poll.Slots[i].ID == slotID {
			winningSlot = &poll.Slots[i]
			break
		}
	}
	if winningSlot == nil {
		writeError(w, http.StatusUnprocessableEntity, "指定的候选时间段不存在")
		return
	}

	ev, err := s.Store.CreateCalendarEvent(r.Context(), &store.CalendarEvent{
		ProjectID:   poll.ProjectID,
		Title:       poll.Title,
		Description: poll.Description,
		EventType:   "meeting",
		StartTime:   winningSlot.Start,
		EndTime:     winningSlot.End,
		AllDay:      false,
		Location:    poll.Location,
		CreatorID:   &cur.ID,
		CreatorName: cur.Name,
	})
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "创建会议日程失败")
		return
	}

	finalized, err := s.Store.FinalizeMeetingPoll(r.Context(), poll.ID, winningSlot.ID, ev.ID)
	if err != nil {
		_ = s.Store.DeleteCalendarEvent(r.Context(), ev.ID)
		if errors.Is(err, store.ErrInvalidState) {
			writeError(w, http.StatusBadRequest, "该会议投票已定档或关闭")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "更新会议投票状态失败")
		return
	}

	seenRec := map[int64]bool{}
	var recipients []int64
	for _, v := range poll.Votes {
		if v.UserID > 0 && !seenRec[v.UserID] {
			seenRec[v.UserID] = true
			recipients = append(recipients, v.UserID)
		}
	}

	s.audit(r, "meeting_poll_finalize", "meeting_poll", fmt.Sprintf("%d", finalized.ID),
		fmt.Sprintf("slot=%s event=%d", winningSlot.ID, ev.ID))
	s.publishEvent(r, events.Event{
		Type:         "calendar.meeting_scheduled",
		TargetType:   "meeting_poll",
		TargetID:     finalized.ID,
		ProjectID:    finalized.ProjectID,
		Title:        "会议已定档：" + finalized.Title,
		Body:         fmt.Sprintf("%s 确认了会议「%s」时间：%s - %s", cur.Name, finalized.Title, winningSlot.Start, winningSlot.End),
		Link:         "/calendar",
		RecipientIDs: recipients,
		Payload: map[string]any{
			"poll_id":    finalized.ID,
			"event_id":   ev.ID,
			"slot_id":    winningSlot.ID,
			"start_time": ev.StartTime,
			"end_time":   ev.EndTime,
			"location":   ev.Location,
			"project_id": finalized.ProjectID,
		},
	})
	writeJSON(w, http.StatusOK, map[string]any{"poll": finalized, "event": ev})
}

func (s *Server) handleDeleteMeetingPoll(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "会议投票不存在")
		return
	}
	poll, err := s.Store.GetMeetingPoll(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "会议投票不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "会议投票加载失败")
		return
	}
	cur := auth.CurrentUser(r.Context())
	isCreator := poll.CreatorID != nil && *poll.CreatorID == cur.ID
	if !cur.IsAdmin && !isCreator {
		writeError(w, http.StatusForbidden, "仅发起人或管理员可删除该会议投票")
		return
	}
	if err := s.Store.DeleteMeetingPoll(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "会议投票不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "删除会议投票失败")
		return
	}
	s.audit(r, "meeting_poll_delete", "meeting_poll", fmt.Sprintf("%d", id), poll.Title)
	writeJSON(w, http.StatusOK, map[string]any{"status": "success", "id": id})
}

func (s *Server) handleCalendarFeedURL(w http.ResponseWriter, r *http.Request) {
	cur := auth.CurrentUser(r.Context())
	sig := s.calendarICSToken(cur.ID)
	writeJSON(w, http.StatusOK, map[string]any{
		"path": fmt.Sprintf("/api/calendar/feed.ics?uid=%d&sig=%s", cur.ID, sig),
	})
}

func escapeICSText(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, "\r\n", `\n`)
	s = strings.ReplaceAll(s, "\n", `\n`)
	s = strings.ReplaceAll(s, "\r", `\n`)
	s = strings.ReplaceAll(s, ";", `\;`)
	s = strings.ReplaceAll(s, ",", `\,`)
	return s
}

func formatICSDateOrTime(raw string, allDay, isEnd bool) string {
	t, dateOnly, ok := parseCalendarTime(raw)
	if !ok {
		return ""
	}
	if allDay || dateOnly {
		if isEnd {
			t = t.AddDate(0, 0, 1)
		}
		return ";VALUE=DATE:" + t.Format("20060102")
	}
	return ":" + t.UTC().Format("20060102T150405Z")
}

func (s *Server) handleCalendarICSFeed(w http.ResponseWriter, r *http.Request) {
	uidRaw := strings.TrimSpace(r.URL.Query().Get("uid"))
	sigRaw := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("sig")))
	uid, err := strconv.ParseInt(uidRaw, 10, 64)
	if err != nil || uid < 1 || sigRaw == "" {
		writeError(w, http.StatusUnauthorized, "无效的日历订阅签名")
		return
	}
	sigBytes, err := hex.DecodeString(sigRaw)
	if err != nil || len(sigBytes) != sha256.Size {
		writeError(w, http.StatusUnauthorized, "无效的日历订阅签名")
		return
	}
	expected := s.calendarICSMAC(uid)
	if !hmac.Equal(sigBytes, expected) {
		writeError(w, http.StatusUnauthorized, "无效的日历订阅签名")
		return
	}

	u, err := s.Store.GetUserByID(r.Context(), uid)
	if err != nil || !u.IsActive {
		writeError(w, http.StatusUnauthorized, "订阅用户无效或已停用")
		return
	}

	calEvents, err := s.Store.ListCalendarEvents(r.Context(), 0)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "日历事件加载失败")
		return
	}
	tasks, err := s.Store.ListTasks(r.Context(), 0)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "任务数据加载失败")
		return
	}

	dtStamp := time.Now().UTC().Format("20060102T150405Z")
	var b strings.Builder
	b.WriteString("BEGIN:VCALENDAR\r\n")
	b.WriteString("VERSION:2.0\r\n")
	b.WriteString("PRODID:-//TeamBoard//Calendar//CN\r\n")
	b.WriteString("CALSCALE:GREGORIAN\r\n")
	b.WriteString("METHOD:PUBLISH\r\n")
	b.WriteString("X-WR-CALNAME:TeamBoard 团队日历\r\n")

	for _, ev := range calEvents {
		dtStart := formatICSDateOrTime(ev.StartTime, ev.AllDay, false)
		dtEnd := formatICSDateOrTime(ev.EndTime, ev.AllDay, true)
		if dtStart == "" {
			continue
		}
		if dtEnd == "" {
			dtEnd = dtStart
		}
		b.WriteString("BEGIN:VEVENT\r\n")
		fmt.Fprintf(&b, "UID:event-%d@teamboard\r\n", ev.ID)
		fmt.Fprintf(&b, "DTSTAMP:%s\r\n", dtStamp)
		fmt.Fprintf(&b, "DTSTART%s\r\n", dtStart)
		fmt.Fprintf(&b, "DTEND%s\r\n", dtEnd)
		fmt.Fprintf(&b, "SUMMARY:%s\r\n", escapeICSText(ev.Title))
		if ev.Description != "" {
			fmt.Fprintf(&b, "DESCRIPTION:%s\r\n", escapeICSText(ev.Description))
		}
		if ev.Location != "" {
			fmt.Fprintf(&b, "LOCATION:%s\r\n", escapeICSText(ev.Location))
		}
		if ev.EventType != "" {
			fmt.Fprintf(&b, "CATEGORIES:%s\r\n", escapeICSText(ev.EventType))
		}
		b.WriteString("END:VEVENT\r\n")
	}

	for _, t := range tasks {
		if strings.TrimSpace(t.DueDate) == "" {
			continue
		}
		dtStart := formatICSDateOrTime(t.DueDate, true, false)
		dtEnd := formatICSDateOrTime(t.DueDate, true, true)
		if dtStart == "" {
			continue
		}
		b.WriteString("BEGIN:VEVENT\r\n")
		fmt.Fprintf(&b, "UID:task-%d@teamboard\r\n", t.ID)
		fmt.Fprintf(&b, "DTSTAMP:%s\r\n", dtStamp)
		fmt.Fprintf(&b, "DTSTART%s\r\n", dtStart)
		fmt.Fprintf(&b, "DTEND%s\r\n", dtEnd)
		fmt.Fprintf(&b, "SUMMARY:%s\r\n", escapeICSText("[任务] "+t.Title))
		descParts := []string{}
		if t.Assignee != "" {
			descParts = append(descParts, "负责人: "+t.Assignee)
		}
		descParts = append(descParts, "状态: "+taskStatusLabel(t.Status))
		if t.Description != "" {
			descParts = append(descParts, t.Description)
		}
		fmt.Fprintf(&b, "DESCRIPTION:%s\r\n", escapeICSText(strings.Join(descParts, "\n")))
		b.WriteString("CATEGORIES:task\r\n")
		b.WriteString("END:VEVENT\r\n")
	}

	b.WriteString("END:VCALENDAR\r\n")

	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `inline; filename="teamboard-calendar.ics"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}
