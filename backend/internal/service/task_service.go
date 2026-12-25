package service

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"teamboard/internal/store"
)

const SettingTaskReviewRequired = "task_review_required"

var (
	validTaskStatus   = map[string]bool{"todo": true, "doing": true, "review": true, "done": true}
	validTaskPriority = map[string]bool{"high": true, "medium": true, "low": true}
)

type TaskInput struct {
	ProjectID   int64
	MilestoneID *int64
	Title       string
	AssigneeID  *int64
	DueDate     string
	Status      string
	Description string
	Progress    int
	Priority    string
	Tags        []string
}

type TaskService struct {
	Store store.Store
}

func NewTaskService(st store.Store) *TaskService {
	return &TaskService{Store: st}
}

func (s *TaskService) TaskReviewRequired(ctx context.Context) bool {
	val, err := s.Store.GetSetting(ctx, SettingTaskReviewRequired)
	if err != nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(val)) != "false"
}

func (s *TaskService) SetTaskReviewRequired(ctx context.Context, required bool) error {
	val := "true"
	if !required {
		val = "false"
	}
	if err := s.Store.SetSetting(ctx, SettingTaskReviewRequired, val); err != nil {
		return ErrUnavailable("保存系统设置失败")
	}
	return nil
}

func normalizeTaskInput(in *TaskInput) error {
	in.Title = strings.TrimSpace(in.Title)
	in.Description = strings.TrimSpace(in.Description)
	in.DueDate = strings.TrimSpace(in.DueDate)
	if in.Title == "" || len([]rune(in.Title)) > 80 {
		return ErrValidation("任务名称需为 1-80 个字符")
	}
	if in.Status == "" {
		in.Status = "todo"
	}
	if !validTaskStatus[in.Status] {
		return ErrValidation("无效的任务状态")
	}
	if in.Priority == "" {
		in.Priority = "medium"
	}
	if !validTaskPriority[in.Priority] {
		return ErrValidation("无效的任务优先级")
	}
	if in.Progress < 0 || in.Progress > 100 {
		return ErrValidation("进度需在 0-100 之间")
	}
	if in.DueDate != "" {
		if _, err := time.Parse("2006-01-02", in.DueDate); err != nil {
			return ErrValidation("截止日期格式应为 YYYY-MM-DD")
		}
	}
	in.Tags = normalizeTags(in.Tags)
	if in.MilestoneID != nil && *in.MilestoneID <= 0 {
		in.MilestoneID = nil
	}
	return nil
}

func normalizeTags(raw []string) []string {
	if len(raw) == 0 {
		return []string{}
	}
	seen := make(map[string]bool, len(raw))
	out := make([]string, 0, len(raw))
	for _, t := range raw {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		if len([]rune(t)) > 24 {
			t = string([]rune(t)[:24])
		}
		if !seen[t] {
			seen[t] = true
			out = append(out, t)
			if len(out) >= 10 {
				break
			}
		}
	}
	return out
}

func applyStatusProgress(status string, progress int) int {
	switch status {
	case "done":
		return 100
	case "review":
		if progress < 95 {
			return 95
		}
	}
	return progress
}

func (s *TaskService) validateMilestone(ctx context.Context, milestoneID *int64, projectID int64) error {
	if milestoneID == nil || *milestoneID <= 0 {
		return nil
	}
	m, err := s.Store.GetMilestone(ctx, *milestoneID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return ErrValidation("目标里程碑不存在")
		}
		return ErrUnavailable("校验里程碑失败")
	}
	if m.ProjectID != projectID {
		return ErrValidation("里程碑与任务所属项目空间不一致")
	}
	return nil
}

func (s *TaskService) CreateTask(ctx context.Context, cur *store.User, in TaskInput) (*store.Task, error) {
	if err := normalizeTaskInput(&in); err != nil {
		return nil, err
	}
	if in.DueDate != "" && in.DueDate < time.Now().Format("2006-01-02") {
		return nil, ErrValidation("截止日期不能早于今天")
	}
	if s.TaskReviewRequired(ctx) && !IsReviewer(cur) && in.Status == "done" {
		return nil, ErrValidation("普通成员不可直接标记完成，请先提交验收")
	}

	projectID := in.ProjectID
	if projectID <= 0 {
		projectID = 1
	} else if _, err := s.Store.GetProject(ctx, projectID); err != nil {
		return nil, ErrValidation("目标项目空间不存在")
	}

	if err := s.validateMilestone(ctx, in.MilestoneID, projectID); err != nil {
		return nil, err
	}

	progress := applyStatusProgress(in.Status, in.Progress)
	created, err := s.Store.CreateTask(ctx, &store.Task{
		ProjectID:   projectID,
		MilestoneID: in.MilestoneID,
		Title:       in.Title,
		AssigneeID:  in.AssigneeID,
		DueDate:     in.DueDate,
		Status:      in.Status,
		Description: in.Description,
		Progress:    progress,
		Priority:    in.Priority,
		Tags:        in.Tags,
		Source:      "manual",
		CreatorID:   cur.ID,
	})
	if err != nil {
		return nil, ErrUnavailable("任务创建失败")
	}
	return created, nil
}

func (s *TaskService) UpdateTask(ctx context.Context, cur *store.User, id int64, in TaskInput) (*store.Task, *store.Task, error) {
	existing, err := s.Store.GetTask(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, nil, ErrNotFound("任务不存在")
		}
		return nil, nil, ErrUnavailable("任务加载失败")
	}
	isAssignee := existing.AssigneeID != nil && *existing.AssigneeID == cur.ID
	if !IsReviewer(cur) && existing.CreatorID != cur.ID && !isAssignee {
		return nil, nil, ErrForbidden("无权限修改该任务")
	}

	if err := normalizeTaskInput(&in); err != nil {
		return nil, nil, err
	}
	today := time.Now().Format("2006-01-02")
	if in.DueDate != "" && in.DueDate < today && in.DueDate != existing.DueDate {
		return nil, nil, ErrValidation("截止日期不能早于今天")
	}

	if s.TaskReviewRequired(ctx) && !IsReviewer(cur) {
		if in.Status == "done" && existing.Status != "done" {
			return nil, nil, ErrValidation("普通成员不可直接标记完成，请先提交验收")
		}
		if existing.Status == "done" && in.Status != "done" {
			return nil, nil, ErrForbidden("已验收完成的任务仅负责人或管理员可重新打开")
		}
	}

	projectID := in.ProjectID
	if projectID <= 0 {
		projectID = existing.ProjectID
	} else if projectID != existing.ProjectID {
		if _, err := s.Store.GetProject(ctx, projectID); err != nil {
			return nil, nil, ErrValidation("目标项目空间不存在")
		}
	}

	if err := s.validateMilestone(ctx, in.MilestoneID, projectID); err != nil {
		return nil, nil, err
	}

	progress := applyStatusProgress(in.Status, in.Progress)
	updated, err := s.Store.UpdateTask(ctx, &store.Task{
		ID:          id,
		ProjectID:   projectID,
		MilestoneID: in.MilestoneID,
		Title:       in.Title,
		AssigneeID:  in.AssigneeID,
		DueDate:     in.DueDate,
		Status:      in.Status,
		Description: in.Description,
		Progress:    progress,
		Priority:    in.Priority,
		Tags:        in.Tags,
		ReviewNote:  existing.ReviewNote,
		ReviewedBy:  existing.ReviewedBy,
		ReviewedAt:  existing.ReviewedAt,
	})
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, nil, ErrNotFound("任务不存在")
		}
		return nil, nil, ErrUnavailable("任务更新失败")
	}
	return updated, existing, nil
}

func (s *TaskService) SubmitForReview(ctx context.Context, cur *store.User, taskID int64, note string) (*store.Task, error) {
	existing, err := s.Store.GetTask(ctx, taskID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, ErrNotFound("任务不存在")
		}
		return nil, ErrUnavailable("任务加载失败")
	}
	isAssignee := existing.AssigneeID != nil && *existing.AssigneeID == cur.ID
	if !IsReviewer(cur) && existing.CreatorID != cur.ID && !isAssignee {
		return nil, ErrForbidden("无权限提交该任务验收")
	}
	if existing.Status == "done" {
		return nil, ErrBadRequest("已完成的任务无需重复提交验收")
	}
	progress := applyStatusProgress("review", existing.Progress)
	updated, err := s.Store.UpdateTaskReviewState(ctx, taskID, "review", strings.TrimSpace(note), nil, "", progress)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, ErrNotFound("任务不存在")
		}
		if errors.Is(err, store.ErrInvalidState) {
			return nil, ErrBadRequest("已完成的任务无需重复提交验收")
		}
		return nil, ErrUnavailable("提交验收失败")
	}
	return updated, nil
}

func (s *TaskService) ReviewTask(ctx context.Context, cur *store.User, taskID int64, decision, note string) (*store.Task, error) {
	if !IsReviewer(cur) {
		return nil, ErrForbidden("仅负责人或管理员可执行验收操作")
	}
	existing, err := s.Store.GetTask(ctx, taskID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, ErrNotFound("任务不存在")
		}
		return nil, ErrUnavailable("任务加载失败")
	}
	if existing.Status != "review" {
		return nil, ErrBadRequest("当前任务不在待验收状态")
	}

	dec := strings.ToLower(strings.TrimSpace(decision))
	trimmedNote := strings.TrimSpace(note)
	now := time.Now().UTC().Format(time.RFC3339)

	var nextStatus string
	var nextProgress int
	switch dec {
	case "approve":
		nextStatus = "done"
		nextProgress = 100
	case "reject":
		nextStatus = "doing"
		nextProgress = existing.Progress
		if nextProgress > 80 {
			nextProgress = 80
		}
		if trimmedNote == "" {
			trimmedNote = "请根据反馈修改后重新提交"
		}
	default:
		return nil, ErrValidation("验收决定必须为 approve 或 reject")
	}

	updated, err := s.Store.UpdateTaskReviewState(ctx, taskID, nextStatus, trimmedNote, &cur.ID, now, nextProgress)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, ErrNotFound("任务不存在")
		}
		if errors.Is(err, store.ErrInvalidState) {
			return nil, &DomainError{Code: http.StatusConflict, Message: "该任务已被其他验收人处理，请刷新后重试"}
		}
		return nil, ErrUnavailable("验收操作失败")
	}
	return updated, nil
}

func (s *TaskService) DeleteTask(ctx context.Context, cur *store.User, id int64) (*store.Task, error) {
	existing, err := s.Store.GetTask(ctx, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, ErrNotFound("任务不存在")
		}
		return nil, ErrUnavailable("任务加载失败")
	}
	if !IsReviewer(cur) && existing.CreatorID != cur.ID {
		return nil, ErrForbidden("无权限删除该任务")
	}
	if err := s.Store.SoftDeleteTask(ctx, id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, ErrNotFound("任务不存在")
		}
		return nil, ErrUnavailable("任务删除失败")
	}
	return existing, nil
}
