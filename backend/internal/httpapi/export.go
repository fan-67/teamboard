package httpapi

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"teamboard/internal/auth"
	"teamboard/internal/store"
)

func parseExportProjectID(r *http.Request) (int64, bool) {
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

func taskStatusLabel(s string) string {
	switch s {
	case "todo":
		return "待处理"
	case "doing":
		return "进行中"
	case "review":
		return "待验收"
	case "done":
		return "已完成"
	default:
		return s
	}
}

func taskPriorityLabel(p string) string {
	switch p {
	case "high":
		return "高"
	case "medium":
		return "中"
	case "low":
		return "低"
	default:
		return p
	}
}

func taskSourceLabel(src string) string {
	switch src {
	case "manual":
		return "手动创建"
	case "flow":
		return "流程转入"
	case "automation":
		return "自动化规则"
	default:
		return src
	}
}

func flowStatusLabel(s string) string {
	switch s {
	case "pending":
		return "审批中"
	case "approved":
		return "已通过"
	case "rejected":
		return "已驳回"
	case "cancelled":
		return "已撤销"
	default:
		return s
	}
}

func formatDatePart(ts string) string {
	ts = strings.TrimSpace(ts)
	if ts == "" {
		return "-"
	}
	if len(ts) >= 10 {
		return ts[:10]
	}
	return ts
}

func parseTimestamp(ts string) (time.Time, bool) {
	ts = strings.TrimSpace(ts)
	if ts == "" {
		return time.Time{}, false
	}
	if t, err := time.Parse(time.RFC3339, ts); err == nil {
		return t, true
	}
	if t, err := time.Parse("2006-01-02", ts); err == nil {
		return t, true
	}
	return time.Time{}, false
}

func (s *Server) listVisibleFlows(r *http.Request, userID int64) ([]store.FlowInstance, error) {
	seen := make(map[int64]store.FlowInstance)
	for _, scope := range []string{"todo", "mine", "handled", "cc"} {
		items, err := s.Store.ListFlowInstances(r.Context(), userID, scope)
		if err != nil {
			return nil, err
		}
		for _, fi := range items {
			seen[fi.ID] = fi
		}
	}
	out := make([]store.FlowInstance, 0, len(seen))
	for _, fi := range seen {
		out = append(out, fi)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	if len(out) > 20 {
		out = out[:20]
	}
	return out, nil
}

func (s *Server) handleExportMarkdown(w http.ResponseWriter, r *http.Request) {
	projectID, ok := parseExportProjectID(r)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "无效的 project_id")
		return
	}
	days := 7
	if rawDays := strings.TrimSpace(r.URL.Query().Get("days")); rawDays != "" {
		if parsed, err := strconv.Atoi(rawDays); err == nil && parsed > 0 {
			if parsed > 365 {
				parsed = 365
			}
			days = parsed
		}
	}

	spaceName := "全部项目空间"
	if projectID > 0 {
		proj, err := s.Store.GetProject(r.Context(), projectID)
		if err != nil {
			writeError(w, http.StatusNotFound, "项目空间不存在")
			return
		}
		spaceName = fmt.Sprintf("%s (%s)", proj.Name, proj.KeyCode)
	}

	tasks, err := s.Store.ListTasks(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "导出任务数据失败")
		return
	}
	cur := auth.CurrentUser(r.Context())
	flows, err := s.listVisibleFlows(r, cur.ID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "导出审批动态失败")
		return
	}

	now := time.Now()
	today := now.Format("2006-01-02")
	cutoff := now.UTC().AddDate(0, 0, -days)

	var todoTasks, doingTasks, reviewTasks, allDoneTasks, recentDoneTasks []store.Task
	overdueCount := 0
	for _, t := range tasks {
		if t.DueDate != "" && t.Status != "done" && t.DueDate < today {
			overdueCount++
		}
		switch t.Status {
		case "done":
			allDoneTasks = append(allDoneTasks, t)
			ts := t.FinishedAt
			if ts == "" {
				ts = t.UpdatedAt
			}
			if parsed, ok := parseTimestamp(ts); !ok || !parsed.Before(cutoff) {
				recentDoneTasks = append(recentDoneTasks, t)
			}
		case "review":
			reviewTasks = append(reviewTasks, t)
		case "doing":
			doingTasks = append(doingTasks, t)
		default:
			todoTasks = append(todoTasks, t)
		}
	}

	totalCount := len(tasks)
	doneCount := len(allDoneTasks)
	completionRate := 0.0
	if totalCount > 0 {
		completionRate = float64(doneCount) * 100 / float64(totalCount)
	}

	var b strings.Builder
	b.WriteString("# TeamBoard 团队协作周报\n\n")
	fmt.Fprintf(&b, "- **项目空间**: %s\n", spaceName)
	fmt.Fprintf(&b, "- **生成时间**: %s\n", now.Format("2006-01-02 15:04:05"))
	fmt.Fprintf(&b, "- **统计周期**: 最近 %d 天（截至 %s）\n\n", days, today)

	b.WriteString("## 概览指标\n\n")
	b.WriteString("| 总任务数 | 待处理 | 进行中 | 待验收 | 已完成 | 已逾期 | 完成率 |\n")
	b.WriteString("| :---: | :---: | :---: | :---: | :---: | :---: | :---: |\n")
	fmt.Fprintf(&b, "| %d | %d | %d | %d | %d | %d | %.1f%% |\n\n",
		totalCount, len(todoTasks), len(doingTasks), len(reviewTasks), doneCount, overdueCount, completionRate)

	b.WriteString("## 本期已完成任务\n\n")
	if len(recentDoneTasks) == 0 {
		b.WriteString("_暂无已完成任务_\n\n")
	} else {
		for _, t := range recentDoneTasks {
			assignee := t.Assignee
			if assignee == "" {
				assignee = "未指派"
			}
			tagsStr := ""
			if len(t.Tags) > 0 {
				tagsStr = " · 标签: " + strings.Join(t.Tags, ", ")
			}
			finished := formatDatePart(t.FinishedAt)
			if finished == "-" {
				finished = formatDatePart(t.UpdatedAt)
			}
			fmt.Fprintf(&b, "- **%s**（负责人: %s%s · 完成于 %s）\n", t.Title, assignee, tagsStr, finished)
		}
		b.WriteString("\n")
	}

	b.WriteString("## 待验收任务\n\n")
	if len(reviewTasks) == 0 {
		b.WriteString("_暂无待验收任务_\n\n")
	} else {
		for _, t := range reviewTasks {
			assignee := t.Assignee
			if assignee == "" {
				assignee = "未指派"
			}
			due := t.DueDate
			if due == "" {
				due = "无"
			}
			fmt.Fprintf(&b, "- **%s**（进度: %d%% · 负责人: %s · 截止: %s）\n",
				t.Title, t.Progress, assignee, due)
		}
		b.WriteString("\n")
	}

	b.WriteString("## 进行中任务\n\n")
	if len(doingTasks) == 0 {
		b.WriteString("_暂无进行中任务_\n\n")
	} else {
		for _, t := range doingTasks {
			assignee := t.Assignee
			if assignee == "" {
				assignee = "未指派"
			}
			due := t.DueDate
			if due == "" {
				due = "无"
			}
			fmt.Fprintf(&b, "- **%s**（进度: %d%% · 负责人: %s · 截止: %s · 子任务: %d/%d）\n",
				t.Title, t.Progress, assignee, due, t.SubtaskDone, t.SubtaskTotal)
		}
		b.WriteString("\n")
	}

	b.WriteString("## 待处理任务\n\n")
	if len(todoTasks) == 0 {
		b.WriteString("_暂无待处理任务_\n\n")
	} else {
		for _, t := range todoTasks {
			assignee := t.Assignee
			if assignee == "" {
				assignee = "未指派"
			}
			due := t.DueDate
			if due == "" {
				due = "无"
			}
			fmt.Fprintf(&b, "- **%s**（优先级: %s · 负责人: %s · 截止: %s）\n",
				t.Title, taskPriorityLabel(t.Priority), assignee, due)
		}
		b.WriteString("\n")
	}

	b.WriteString("## 审批动态\n\n")
	if len(flows) == 0 {
		b.WriteString("_暂无可见审批动态_\n")
	} else {
		for _, fi := range flows {
			assignee := fi.AssigneeName
			if assignee == "" {
				assignee = "未指定"
			}
			totalSteps := fi.TotalSteps
			if totalSteps < 1 {
				totalSteps = 1
			}
			fmt.Fprintf(&b, "- [%s] **%s**（%s · 步骤 %d/%d · 发起人: %s · 当前处理人: %s）\n",
				fi.TemplateName, fi.Title, flowStatusLabel(fi.Status), fi.CurrentStep, totalSteps, fi.ApplicantName, assignee)
		}
	}

	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	if r.URL.Query().Get("preview") != "1" {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="teamboard-report-%s.md"`, today))
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(b.String()))
}

func sanitizeCSVCell(s string) string {
	if s == "" {
		return s
	}
	switch s[0] {
	case '=', '+', '-', '@', '\t', '\r':
		return "'" + s
	}
	return s
}

func (s *Server) handleExportCSV(w http.ResponseWriter, r *http.Request) {
	projectID, ok := parseExportProjectID(r)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "无效的 project_id")
		return
	}
	if projectID > 0 {
		if _, err := s.Store.GetProject(r.Context(), projectID); err != nil {
			writeError(w, http.StatusNotFound, "项目空间不存在")
			return
		}
	}
	tasks, err := s.Store.ListTasks(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "导出任务数据失败")
		return
	}

	var buf bytes.Buffer
	// Write UTF-8 BOM so Microsoft Excel detects UTF-8 Chinese characters properly.
	buf.Write([]byte{0xEF, 0xBB, 0xBF})

	cw := csv.NewWriter(&buf)
	_ = cw.Write([]string{
		"ID", "空间ID", "标题", "状态", "优先级", "负责人",
		"进度", "截止日期", "标签", "子任务进度", "评论数", "来源", "创建时间", "完成时间",
	})
	for _, t := range tasks {
		assignee := t.Assignee
		if assignee == "" {
			assignee = "未指派"
		}
		_ = cw.Write([]string{
			strconv.FormatInt(t.ID, 10),
			strconv.FormatInt(t.ProjectID, 10),
			sanitizeCSVCell(t.Title),
			taskStatusLabel(t.Status),
			taskPriorityLabel(t.Priority),
			sanitizeCSVCell(assignee),
			fmt.Sprintf("%d%%", t.Progress),
			t.DueDate,
			sanitizeCSVCell(strings.Join(t.Tags, "; ")),
			fmt.Sprintf("%d/%d", t.SubtaskDone, t.SubtaskTotal),
			strconv.Itoa(t.CommentCount),
			taskSourceLabel(t.Source),
			t.CreatedAt,
			t.FinishedAt,
		})
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		writeError(w, http.StatusInternalServerError, "CSV 编码失败")
		return
	}

	today := time.Now().Format("2006-01-02")
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="teamboard-tasks-%s.csv"`, today))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(buf.Bytes())
}
