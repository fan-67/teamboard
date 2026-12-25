package service

import (
	"context"
	"math"
	"sort"
	"strings"
	"time"

	"teamboard/internal/store"
)

type ProgressSummary struct {
	TotalTasks         int     `json:"total_tasks"`
	TodoTasks          int     `json:"todo_tasks"`
	DoingTasks         int     `json:"doing_tasks"`
	ReviewTasks        int     `json:"review_tasks"`
	DoneTasks          int     `json:"done_tasks"`
	OverdueTasks       int     `json:"overdue_tasks"`
	DueSoonTasks       int     `json:"due_soon_tasks"`
	CompletionRate     float64 `json:"completion_rate"`
	TaskReviewRequired bool    `json:"task_review_required"`
}

type ProjectProgress struct {
	ID             int64   `json:"id"`
	Name           string  `json:"name"`
	KeyCode        string  `json:"key_code"`
	Color          string  `json:"color"`
	Total          int     `json:"total"`
	Todo           int     `json:"todo"`
	Doing          int     `json:"doing"`
	Review         int     `json:"review"`
	Done           int     `json:"done"`
	Overdue        int     `json:"overdue"`
	CompletionRate float64 `json:"completion_rate"`
}

type MemberProgress struct {
	ID             int64   `json:"id"`
	Name           string  `json:"name"`
	Username       string  `json:"username"`
	Initials       string  `json:"initials"`
	Role           string  `json:"role"`
	TeamRole       string  `json:"team_role"`
	Total          int     `json:"total"`
	Todo           int     `json:"todo"`
	Doing          int     `json:"doing"`
	Review         int     `json:"review"`
	Done           int     `json:"done"`
	Overdue        int     `json:"overdue"`
	CompletionRate float64 `json:"completion_rate"`
}

type OverdueTaskItem struct {
	ID             int64  `json:"id"`
	ProjectID      int64  `json:"project_id"`
	Title          string `json:"title"`
	Status         string `json:"status"`
	Priority       string `json:"priority"`
	Assignee       string `json:"assignee"`
	AssigneeID     *int64 `json:"assignee_id"`
	DueDate        string `json:"due_date"`
	MilestoneTitle string `json:"milestone_title"`
	DaysOverdue    int    `json:"days_overdue"`
	DaysLeft       int    `json:"days_left"`
}

type ProgressOverview struct {
	Summary            ProgressSummary   `json:"summary"`
	Projects           []ProjectProgress `json:"projects"`
	Milestones         []store.Milestone `json:"milestones"`
	Members            []MemberProgress  `json:"members"`
	OverdueTasks       []OverdueTaskItem `json:"overdue_tasks"`
	DueSoonTasks       []OverdueTaskItem `json:"due_soon_tasks"`
	PendingReviewTasks []store.Task      `json:"pending_review_tasks"`
}

type AnalyticsService struct {
	Store store.Store
}

func NewAnalyticsService(st store.Store) *AnalyticsService {
	return &AnalyticsService{Store: st}
}

func calcRate(done, total int) float64 {
	if total <= 0 {
		return 0
	}
	return math.Round(float64(done)*1000/float64(total)) / 10
}

func (s *AnalyticsService) GetProgressOverview(ctx context.Context, projectID int64, todayISO string) (*ProgressOverview, error) {
	if todayISO == "" {
		todayISO = time.Now().Format("2006-01-02")
	}
	todayTime, err := time.Parse("2006-01-02", todayISO)
	if err != nil {
		todayTime = time.Now().UTC().Truncate(24 * time.Hour)
		todayISO = todayTime.Format("2006-01-02")
	}

	tasks, err := s.Store.ListTasks(ctx, projectID)
	if err != nil {
		return nil, ErrUnavailable("任务统计加载失败")
	}
	projects, err := s.Store.ListProjects(ctx)
	if err != nil {
		return nil, ErrUnavailable("项目空间统计加载失败")
	}
	milestones, err := s.Store.ListMilestones(ctx, projectID)
	if err != nil {
		return nil, ErrUnavailable("里程碑统计加载失败")
	}
	users, err := s.Store.ListUsers(ctx)
	if err != nil {
		return nil, ErrUnavailable("成员统计加载失败")
	}

	reviewRequired := true
	if raw, sErr := s.Store.GetSetting(ctx, SettingTaskReviewRequired); sErr == nil {
		reviewRequired = strings.ToLower(strings.TrimSpace(raw)) != "false"
	}

	summary := ProgressSummary{
		TaskReviewRequired: reviewRequired,
	}

	projStats := make(map[int64]*ProjectProgress)
	projList := make([]ProjectProgress, 0, len(projects))
	for _, p := range projects {
		if projectID > 0 && p.ID != projectID {
			continue
		}
		if projectID == 0 && p.IsArchived {
			continue
		}
		pp := ProjectProgress{
			ID:      p.ID,
			Name:    p.Name,
			KeyCode: p.KeyCode,
			Color:   p.Color,
		}
		projList = append(projList, pp)
		projStats[p.ID] = &projList[len(projList)-1]
	}

	milestoneIdx := make(map[int64]int, len(milestones))
	for i := range milestones {
		milestones[i].TotalTasks = 0
		milestones[i].DoneTasks = 0
		milestones[i].ReviewTasks = 0
		milestones[i].OverdueTasks = 0
		milestones[i].CompletionRate = 0
		milestones[i].IsOverdue = false
		milestones[i].DaysLeft = 0
		if milestones[i].DueDate != "" {
			if dueTime, pErr := time.Parse("2006-01-02", milestones[i].DueDate); pErr == nil {
				milestones[i].DaysLeft = int(dueTime.Sub(todayTime) / (24 * time.Hour))
				if milestones[i].Status == "open" && milestones[i].DueDate < todayISO {
					milestones[i].IsOverdue = true
				}
			}
		}
		milestoneIdx[milestones[i].ID] = i
	}

	memberList := make([]MemberProgress, 0, len(users))
	memberStats := make(map[int64]*MemberProgress)
	for _, u := range users {
		if !u.IsActive {
			continue
		}
		mp := MemberProgress{
			ID:       u.ID,
			Name:     u.Name,
			Username: u.Username,
			Initials: u.Initials,
			Role:     u.Role,
			TeamRole: u.TeamRole,
		}
		memberList = append(memberList, mp)
		memberStats[u.ID] = &memberList[len(memberList)-1]
	}

	overdueItems := make([]OverdueTaskItem, 0)
	dueSoonItems := make([]OverdueTaskItem, 0)
	pendingReview := make([]store.Task, 0)

	for _, t := range tasks {
		if t.Tags == nil {
			t.Tags = []string{}
		}
		summary.TotalTasks++
		switch t.Status {
		case "todo":
			summary.TodoTasks++
		case "doing":
			summary.DoingTasks++
		case "review":
			summary.ReviewTasks++
			pendingReview = append(pendingReview, t)
		case "done":
			summary.DoneTasks++
		}

		isOverdue := false
		isDueSoon := false
		daysOverdue := 0
		daysLeft := 0
		if t.Status != "done" && strings.TrimSpace(t.DueDate) != "" {
			if dueTime, pErr := time.Parse("2006-01-02", t.DueDate); pErr == nil {
				daysLeft = int(dueTime.Sub(todayTime) / (24 * time.Hour))
				if t.DueDate < todayISO {
					isOverdue = true
					daysOverdue = -daysLeft
					summary.OverdueTasks++
					overdueItems = append(overdueItems, OverdueTaskItem{
						ID:             t.ID,
						ProjectID:      t.ProjectID,
						Title:          t.Title,
						Status:         t.Status,
						Priority:       t.Priority,
						Assignee:       t.Assignee,
						AssigneeID:     t.AssigneeID,
						DueDate:        t.DueDate,
						MilestoneTitle: t.MilestoneTitle,
						DaysOverdue:    daysOverdue,
						DaysLeft:       daysLeft,
					})
				} else if daysLeft <= 2 {
					isDueSoon = true
					summary.DueSoonTasks++
					dueSoonItems = append(dueSoonItems, OverdueTaskItem{
						ID:             t.ID,
						ProjectID:      t.ProjectID,
						Title:          t.Title,
						Status:         t.Status,
						Priority:       t.Priority,
						Assignee:       t.Assignee,
						AssigneeID:     t.AssigneeID,
						DueDate:        t.DueDate,
						MilestoneTitle: t.MilestoneTitle,
						DaysOverdue:    0,
						DaysLeft:       daysLeft,
					})
				}
			}
		}
		_ = isDueSoon

		if pp, ok := projStats[t.ProjectID]; ok {
			pp.Total++
			switch t.Status {
			case "todo":
				pp.Todo++
			case "doing":
				pp.Doing++
			case "review":
				pp.Review++
			case "done":
				pp.Done++
			}
			if isOverdue {
				pp.Overdue++
			}
		}

		if t.MilestoneID != nil {
			if idx, ok := milestoneIdx[*t.MilestoneID]; ok {
				milestones[idx].TotalTasks++
				switch t.Status {
				case "done":
					milestones[idx].DoneTasks++
				case "review":
					milestones[idx].ReviewTasks++
				}
				if isOverdue {
					milestones[idx].OverdueTasks++
				}
			}
		}

		if t.AssigneeID != nil {
			if mp, ok := memberStats[*t.AssigneeID]; ok {
				mp.Total++
				switch t.Status {
				case "todo":
					mp.Todo++
				case "doing":
					mp.Doing++
				case "review":
					mp.Review++
				case "done":
					mp.Done++
				}
				if isOverdue {
					mp.Overdue++
				}
			}
		}
	}

	summary.CompletionRate = calcRate(summary.DoneTasks, summary.TotalTasks)
	for i := range projList {
		projList[i].CompletionRate = calcRate(projList[i].Done, projList[i].Total)
	}
	for i := range milestones {
		milestones[i].CompletionRate = calcRate(milestones[i].DoneTasks, milestones[i].TotalTasks)
	}
	for i := range memberList {
		memberList[i].CompletionRate = calcRate(memberList[i].Done, memberList[i].Total)
	}

	sort.Slice(memberList, func(i, j int) bool {
		if memberList[i].Total != memberList[j].Total {
			return memberList[i].Total > memberList[j].Total
		}
		if memberList[i].Overdue != memberList[j].Overdue {
			return memberList[i].Overdue > memberList[j].Overdue
		}
		return memberList[i].ID < memberList[j].ID
	})
	sort.Slice(overdueItems, func(i, j int) bool {
		if overdueItems[i].DaysOverdue != overdueItems[j].DaysOverdue {
			return overdueItems[i].DaysOverdue > overdueItems[j].DaysOverdue
		}
		return overdueItems[i].ID < overdueItems[j].ID
	})
	sort.Slice(dueSoonItems, func(i, j int) bool {
		if dueSoonItems[i].DaysLeft != dueSoonItems[j].DaysLeft {
			return dueSoonItems[i].DaysLeft < dueSoonItems[j].DaysLeft
		}
		return dueSoonItems[i].ID < dueSoonItems[j].ID
	})

	return &ProgressOverview{
		Summary:            summary,
		Projects:           projList,
		Milestones:         milestones,
		Members:            memberList,
		OverdueTasks:       overdueItems,
		DueSoonTasks:       dueSoonItems,
		PendingReviewTasks: pendingReview,
	}, nil
}
