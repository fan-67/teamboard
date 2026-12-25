package store

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed migrations/*/*.sql
var migrationsFS embed.FS

// Sentinel errors returned by all Store implementations.
var (
	ErrNotFound     = errors.New("record not found")
	ErrConflict     = errors.New("record conflict")
	ErrInvalidState = errors.New("invalid state transition")
)

// Config configures database initialization through the pluggable driver seam.
type Config struct {
	Driver          string
	SQLitePath      string
	DatabaseURL     string
	SQLiteReadConns int
	PGMaxConns      int
}

// Factory opens and initializes a Store for a registered database driver.
type Factory func(ctx context.Context, cfg Config) (Store, error)

var (
	registryMu sync.RWMutex
	registry   = map[string]Factory{}
)

// Register adds a database driver factory to the global registry.
// Additional databases (MySQL, MSSQL, TiDB, etc.) plug in via this seam
// without changing handlers or business services.
func Register(driver string, factory Factory) {
	key := normalizeDriver(driver)
	registryMu.Lock()
	defer registryMu.Unlock()
	registry[key] = factory
}

// RegisteredDrivers returns the sorted list of available database drivers.
func RegisteredDrivers() []string {
	registryMu.RLock()
	defer registryMu.RUnlock()
	out := make([]string, 0, len(registry))
	for k := range registry {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Open resolves and initializes the configured database driver.
func Open(ctx context.Context, cfg Config) (Store, error) {
	key := normalizeDriver(cfg.Driver)
	registryMu.RLock()
	factory, ok := registry[key]
	registryMu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("unsupported DB_DRIVER %q (registered: %s)", cfg.Driver, strings.Join(RegisteredDrivers(), ", "))
	}
	return factory(ctx, cfg)
}

func normalizeDriver(driver string) string {
	switch strings.ToLower(strings.TrimSpace(driver)) {
	case "", "sqlite", "sqlite3":
		return "sqlite"
	case "pg", "postgres", "postgresql":
		return "postgres"
	default:
		return strings.ToLower(strings.TrimSpace(driver))
	}
}

func loadMigrations(driver string) ([]migrationFile, error) {
	dir := "migrations/" + normalizeDriver(driver)
	entries, err := fs.ReadDir(migrationsFS, dir)
	if err != nil {
		return nil, fmt.Errorf("read migrations %s: %w", dir, err)
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
	var files []migrationFile
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		data, err := migrationsFS.ReadFile(dir + "/" + entry.Name())
		if err != nil {
			return nil, fmt.Errorf("read migration %s: %w", entry.Name(), err)
		}
		files = append(files, migrationFile{Version: entry.Name(), SQL: string(data)})
	}
	return files, nil
}

type migrationFile struct {
	Version string
	SQL     string
}

// --- Domain Models ---

type User struct {
	ID                 int64    `json:"id"`
	Username           string   `json:"username"`
	Name               string   `json:"name"`
	Role               string   `json:"role"`
	TeamRole           string   `json:"team_role"`
	College            string   `json:"college"`
	JoinedAt           string   `json:"joined_at"`
	StudentID          string   `json:"student_id"`
	Initials           string   `json:"initials"`
	IsAdmin            bool     `json:"is_admin"`
	Permissions        []string `json:"permissions"`
	PasswordHash       string   `json:"-"`
	MustChangePassword bool     `json:"must_change_password"`
	IsActive           bool     `json:"is_active"`
}

// AssigneeSummary is the redacted member projection returned for ?purpose=assignee.
type AssigneeSummary struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	TeamRole string `json:"team_role"`
	Initials string `json:"initials"`
}

type Session struct {
	TokenHash  string
	UserID     int64
	CreatedAt  time.Time
	ExpiresAt  time.Time
	LastSeenAt time.Time
}

type Project struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	KeyCode     string `json:"key_code"`
	Description string `json:"description"`
	Color       string `json:"color"`
	IsArchived  bool   `json:"is_archived"`
	CreatorID   *int64 `json:"creator_id"`
	CreatedAt   string `json:"created_at"`
}

type Task struct {
	ID             int64    `json:"id"`
	ProjectID      int64    `json:"project_id"`
	MilestoneID    *int64   `json:"milestone_id"`
	MilestoneTitle string   `json:"milestone_title"`
	Title          string   `json:"title"`
	AssigneeID     *int64   `json:"assignee_id"`
	Assignee       string   `json:"assignee"`
	DueDate        string   `json:"due_date"`
	Status         string   `json:"status"`
	Description    string   `json:"description"`
	Progress       int      `json:"progress"`
	Priority       string   `json:"priority"`
	Tags           []string `json:"tags"`
	Source         string   `json:"source"`
	FlowInstanceID *int64   `json:"flow_instance_id"`
	CreatorID      int64    `json:"creator_id"`
	ReviewNote     string   `json:"review_note"`
	ReviewedBy     *int64   `json:"reviewed_by"`
	ReviewedByName string   `json:"reviewed_by_name"`
	ReviewedAt     string   `json:"reviewed_at"`
	CommentCount   int      `json:"comment_count"`
	SubtaskTotal   int      `json:"subtask_total"`
	SubtaskDone    int      `json:"subtask_done"`
	CreatedAt      string   `json:"created_at"`
	UpdatedAt      string   `json:"updated_at"`
	FinishedAt     string   `json:"finished_at,omitempty"`
}

type Milestone struct {
	ID             int64   `json:"id"`
	ProjectID      int64   `json:"project_id"`
	Title          string  `json:"title"`
	Description    string  `json:"description"`
	DueDate        string  `json:"due_date"`
	Status         string  `json:"status"`
	CreatorID      *int64  `json:"creator_id"`
	TotalTasks     int     `json:"total_tasks"`
	DoneTasks      int     `json:"done_tasks"`
	ReviewTasks    int     `json:"review_tasks"`
	OverdueTasks   int     `json:"overdue_tasks"`
	CompletionRate float64 `json:"completion_rate"`
	IsOverdue      bool    `json:"is_overdue"`
	DaysLeft       int     `json:"days_left"`
	CreatedAt      string  `json:"created_at"`
	UpdatedAt      string  `json:"updated_at"`
}

type TaskComment struct {
	ID         int64  `json:"id"`
	TaskID     int64  `json:"task_id"`
	AuthorID   *int64 `json:"author_id"`
	AuthorName string `json:"author_name"`
	Initials   string `json:"initials"`
	Content    string `json:"content"`
	CreatedAt  string `json:"created_at"`
}

type TaskSubtask struct {
	ID        int64  `json:"id"`
	TaskID    int64  `json:"task_id"`
	Title     string `json:"title"`
	IsDone    bool   `json:"is_done"`
	SortOrder int    `json:"sort_order"`
	CreatedAt string `json:"created_at"`
}

type Notification struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	EventType string `json:"event_type"`
	Title     string `json:"title"`
	Body      string `json:"body"`
	Link      string `json:"link"`
	IsRead    bool   `json:"is_read"`
	CreatedAt string `json:"created_at"`
}

type Webhook struct {
	ID              int64    `json:"id"`
	Name            string   `json:"name"`
	URL             string   `json:"url"`
	Secret          string   `json:"-"`
	HasSecret       bool     `json:"has_secret"`
	Events          []string `json:"events"`
	IsActive        bool     `json:"is_active"`
	LastStatus      string   `json:"last_status"`
	LastError       string   `json:"last_error"`
	LastTriggeredAt string   `json:"last_triggered_at"`
	CreatedBy       *int64   `json:"created_by"`
	CreatedAt       string   `json:"created_at"`
}

type NotificationChannel struct {
	ID              int64             `json:"id"`
	Name            string            `json:"name"`
	Provider        string            `json:"provider"`
	Config          map[string]string `json:"config"`
	Events          []string          `json:"events"`
	IsActive        bool              `json:"is_active"`
	LastStatus      string            `json:"last_status"`
	LastError       string            `json:"last_error"`
	LastTriggeredAt string            `json:"last_triggered_at"`
	CreatedBy       *int64            `json:"created_by"`
	CreatedAt       string            `json:"created_at"`
}

type FlowTemplate struct {
	ID                 int64   `json:"id"`
	Name               string  `json:"name"`
	Description        string  `json:"description"`
	Icon               string  `json:"icon"`
	Color              string  `json:"color"`
	EstimatedMinutes   int     `json:"estimated_minutes"`
	FormSchemaJSON     string  `json:"-"`
	IsActive           bool    `json:"is_active"`
	SortOrder          int     `json:"sort_order"`
	ApprovalMode       string  `json:"approval_mode"`
	DefaultApproverIDs []int64 `json:"default_approver_ids"`
	DefaultCCIDs       []int64 `json:"default_cc_ids"`
	AllowSelfApproval  bool    `json:"allow_self_approval"`
}

type FlowInstance struct {
	ID            int64  `json:"id"`
	TemplateID    int64  `json:"template_id"`
	TemplateName  string `json:"template_name"`
	TemplateIcon  string `json:"template_icon"`
	TemplateColor string `json:"template_color"`
	Title         string `json:"title"`
	ApplicantID   int64  `json:"applicant_id"`
	ApplicantName string `json:"applicant_name"`
	AssigneeID    *int64 `json:"assignee_id"`
	AssigneeName  string `json:"assignee_name"`
	Status        string `json:"status"`
	FormDataJSON  string `json:"-"`
	Priority      string `json:"priority"`
	DueDate       string `json:"due_date"`
	Progress      int    `json:"progress"`
	Remark        string `json:"remark"`
	CurrentStep   int    `json:"current_step"`
	TotalSteps    int    `json:"total_steps"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
	FinishedAt    string `json:"finished_at,omitempty"`
}

type FlowStep struct {
	ID           int64  `json:"id"`
	InstanceID   int64  `json:"instance_id"`
	StepOrder    int    `json:"step_order"`
	ApproverID   int64  `json:"approver_id"`
	ApproverName string `json:"approver_name"`
	Initials     string `json:"initials"`
	Status       string `json:"status"`
	Comment      string `json:"comment"`
	ActedAt      string `json:"acted_at"`
	CreatedAt    string `json:"created_at"`
}

type FlowLog struct {
	ID           int64  `json:"id"`
	InstanceID   int64  `json:"instance_id"`
	Action       string `json:"action"`
	OperatorID   int64  `json:"operator_id"`
	OperatorName string `json:"operator_name"`
	Comment      string `json:"comment"`
	CreatedAt    string `json:"created_at"`
}

type FlowDetail struct {
	FlowInstance
	Logs    []FlowLog         `json:"logs"`
	Steps   []FlowStep        `json:"steps"`
	CCUsers []AssigneeSummary `json:"cc_users"`
}

type AutomationCondition struct {
	Field string `json:"field"`
	Op    string `json:"op"`
	Value string `json:"value"`
}

type AutomationAction struct {
	Type   string            `json:"type"`
	Params map[string]string `json:"params"`
}

type AutomationRule struct {
	ID           int64                 `json:"id"`
	Name         string                `json:"name"`
	Description  string                `json:"description"`
	ProjectID    int64                 `json:"project_id"`
	TriggerEvent string                `json:"trigger_event"`
	Conditions   []AutomationCondition `json:"conditions"`
	Actions      []AutomationAction    `json:"actions"`
	IsActive     bool                  `json:"is_active"`
	RunCount     int                   `json:"run_count"`
	LastRunAt    string                `json:"last_run_at"`
	LastStatus   string                `json:"last_status"`
	CreatedBy    *int64                `json:"created_by"`
	CreatedAt    string                `json:"created_at"`
	UpdatedAt    string                `json:"updated_at"`
}

type AutomationRun struct {
	ID        int64  `json:"id"`
	RuleID    int64  `json:"rule_id"`
	RuleName  string `json:"rule_name"`
	EventType string `json:"event_type"`
	TargetID  int64  `json:"target_id"`
	Status    string `json:"status"`
	Summary   string `json:"summary"`
	CreatedAt string `json:"created_at"`
}

type Attachment struct {
	ID           int64  `json:"id"`
	TargetType   string `json:"target_type"`
	TargetID     int64  `json:"target_id"`
	Filename     string `json:"filename"`
	StoredName   string `json:"-"`
	MimeType     string `json:"mime_type"`
	SizeBytes    int64  `json:"size_bytes"`
	UploaderID   *int64 `json:"uploader_id"`
	UploaderName string `json:"uploader_name"`
	CreatedAt    string `json:"created_at"`
}

type CalendarEvent struct {
	ID          int64  `json:"id"`
	ProjectID   int64  `json:"project_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	EventType   string `json:"event_type"`
	StartTime   string `json:"start_time"`
	EndTime     string `json:"end_time"`
	AllDay      bool   `json:"all_day"`
	Location    string `json:"location"`
	CreatorID   *int64 `json:"creator_id"`
	CreatorName string `json:"creator_name"`
	CreatedAt   string `json:"created_at"`
}

type MeetingPollSlot struct {
	ID    string `json:"id"`
	Start string `json:"start"`
	End   string `json:"end"`
	Label string `json:"label"`
}

type MeetingPollVote struct {
	PollID    int64    `json:"poll_id"`
	UserID    int64    `json:"user_id"`
	UserName  string   `json:"user_name"`
	SlotIDs   []string `json:"slot_ids"`
	UpdatedAt string   `json:"updated_at"`
}

type MeetingPoll struct {
	ID               int64             `json:"id"`
	ProjectID        int64             `json:"project_id"`
	Title            string            `json:"title"`
	Description      string            `json:"description"`
	Location         string            `json:"location"`
	Slots            []MeetingPollSlot `json:"slots"`
	Votes            []MeetingPollVote `json:"votes"`
	Status           string            `json:"status"`
	ScheduledSlotID  string            `json:"scheduled_slot_id"`
	ScheduledEventID *int64            `json:"scheduled_event_id"`
	CreatorID        *int64            `json:"creator_id"`
	CreatorName      string            `json:"creator_name"`
	CreatedAt        string            `json:"created_at"`
}

type AuditLog struct {
	ID         int64  `json:"id"`
	ActorID    *int64 `json:"actor_id"`
	ActorName  string `json:"actor_name"`
	Action     string `json:"action"`
	TargetType string `json:"target_type"`
	TargetID   string `json:"target_id"`
	Detail     string `json:"detail"`
	IP         string `json:"ip"`
	CreatedAt  string `json:"created_at"`
}

type DashboardStats struct {
	TodoFlows    int `json:"todo_flows"`
	TotalTasks   int `json:"total_tasks"`
	TodoTasks    int `json:"todo_tasks"`
	DoingTasks   int `json:"doing_tasks"`
	ReviewTasks  int `json:"review_tasks"`
	DoneTasks    int `json:"done_tasks"`
	OverdueTasks int `json:"overdue_tasks"`
	TotalMembers int `json:"total_members"`
	PendingFlows int `json:"pending_flows"`
}

type UserStore interface {
	CountUsers(ctx context.Context) (int, error)
	GetUserByID(ctx context.Context, id int64) (*User, error)
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	ListUsers(ctx context.Context) ([]User, error)
	ListAssignees(ctx context.Context) ([]AssigneeSummary, error)
	CreateUser(ctx context.Context, u *User) (*User, error)
	UpdateUserPassword(ctx context.Context, id int64, passwordHash string, mustChange bool) error
	UpdateUserProfile(ctx context.Context, id int64, name, teamRole, college, initials string) (*User, error)
	AdminUpdateUser(ctx context.Context, id int64, name, role, teamRole, college, studentID, initials string, isAdmin bool, permissions []string, isActive bool) (*User, error)
}

type SessionStore interface {
	CreateSession(ctx context.Context, s Session) error
	GetSessionUser(ctx context.Context, tokenHash string, now time.Time) (*User, *Session, error)
	TouchSession(ctx context.Context, tokenHash string, now time.Time) error
	DeleteSession(ctx context.Context, tokenHash string) error
	DeleteUserSessions(ctx context.Context, userID int64) error
}

type ProjectStore interface {
	ListProjects(ctx context.Context) ([]Project, error)
	GetProject(ctx context.Context, id int64) (*Project, error)
	CreateProject(ctx context.Context, p *Project) (*Project, error)
	UpdateProject(ctx context.Context, p *Project) (*Project, error)
	DeleteProject(ctx context.Context, id int64) error
}

type TaskStore interface {
	ListTasks(ctx context.Context, projectID int64) ([]Task, error)
	GetTask(ctx context.Context, id int64) (*Task, error)
	CreateTask(ctx context.Context, t *Task) (*Task, error)
	UpdateTask(ctx context.Context, t *Task) (*Task, error)
	UpdateTaskReviewState(ctx context.Context, taskID int64, status, reviewNote string, reviewedBy *int64, reviewedAt string, progress int) (*Task, error)
	SoftDeleteTask(ctx context.Context, id int64) error
	ListTaskComments(ctx context.Context, taskID int64) ([]TaskComment, error)
	GetTaskComment(ctx context.Context, taskID, commentID int64) (*TaskComment, error)
	CreateTaskComment(ctx context.Context, c *TaskComment) (*TaskComment, error)
	DeleteTaskComment(ctx context.Context, taskID, commentID int64) error
	ListTaskSubtasks(ctx context.Context, taskID int64) ([]TaskSubtask, error)
	GetTaskSubtask(ctx context.Context, taskID, subtaskID int64) (*TaskSubtask, error)
	CreateTaskSubtask(ctx context.Context, st *TaskSubtask) (*TaskSubtask, error)
	UpdateTaskSubtask(ctx context.Context, st *TaskSubtask) (*TaskSubtask, error)
	DeleteTaskSubtask(ctx context.Context, taskID, subtaskID int64) error
}

type FlowStore interface {
	ListFlowTemplates(ctx context.Context) ([]FlowTemplate, error)
	ListAllFlowTemplates(ctx context.Context) ([]FlowTemplate, error)
	GetFlowTemplate(ctx context.Context, id int64) (*FlowTemplate, error)
	CreateFlowTemplate(ctx context.Context, tpl *FlowTemplate) (*FlowTemplate, error)
	UpdateFlowTemplate(ctx context.Context, tpl *FlowTemplate) (*FlowTemplate, error)
	DeactivateFlowTemplate(ctx context.Context, id int64) error
	ListActiveAdminIDs(ctx context.Context) ([]int64, error)
	CreateFlowInstance(ctx context.Context, inst *FlowInstance, approverIDs []int64, ccUserIDs []int64, createLinkedTask bool) (*FlowDetail, error)
	ListFlowInstances(ctx context.Context, userID int64, scope string) ([]FlowInstance, error)
	ListApprovedFlows(ctx context.Context) ([]FlowInstance, error)
	GetFlowDetail(ctx context.Context, id int64) (*FlowDetail, error)
	TransitionFlow(ctx context.Context, id, operatorID int64, action, comment string) (*FlowDetail, error)
	UpdateFlowProgress(ctx context.Context, id, operatorID int64, progress int, comment string) (*FlowDetail, error)
}

type NotifyStore interface {
	CreateNotification(ctx context.Context, n *Notification) (*Notification, error)
	ListNotifications(ctx context.Context, userID int64, limit int) ([]Notification, error)
	CountUnreadNotifications(ctx context.Context, userID int64) (int, error)
	MarkNotificationsRead(ctx context.Context, userID int64, ids []int64) error
	ListWebhooks(ctx context.Context) ([]Webhook, error)
	GetWebhook(ctx context.Context, id int64) (*Webhook, error)
	CreateWebhook(ctx context.Context, w *Webhook) (*Webhook, error)
	UpdateWebhook(ctx context.Context, w *Webhook) (*Webhook, error)
	DeleteWebhook(ctx context.Context, id int64) error
	UpdateWebhookDelivery(ctx context.Context, id int64, status, errMsg, triggeredAt string) error
	ListNotificationChannels(ctx context.Context) ([]NotificationChannel, error)
	GetNotificationChannel(ctx context.Context, id int64) (*NotificationChannel, error)
	CreateNotificationChannel(ctx context.Context, ch *NotificationChannel) (*NotificationChannel, error)
	UpdateNotificationChannel(ctx context.Context, ch *NotificationChannel) (*NotificationChannel, error)
	DeleteNotificationChannel(ctx context.Context, id int64) error
	UpdateNotificationChannelDelivery(ctx context.Context, id int64, status, errMsg, triggeredAt string) error
}

type AuditStore interface {
	GetDashboardStats(ctx context.Context, userID int64, todayISO string) (*DashboardStats, error)
	AddAuditLog(ctx context.Context, log AuditLog) error
	ListAuditLogs(ctx context.Context, limit int) ([]AuditLog, error)
}

type AutomationStore interface {
	ListAutomationRules(ctx context.Context) ([]AutomationRule, error)
	ListActiveAutomationRulesByEvent(ctx context.Context, triggerEvent string) ([]AutomationRule, error)
	GetAutomationRule(ctx context.Context, id int64) (*AutomationRule, error)
	CreateAutomationRule(ctx context.Context, r *AutomationRule) (*AutomationRule, error)
	UpdateAutomationRule(ctx context.Context, r *AutomationRule) (*AutomationRule, error)
	DeleteAutomationRule(ctx context.Context, id int64) error
	RecordAutomationRun(ctx context.Context, run AutomationRun) error
	ListAutomationRuns(ctx context.Context, ruleID int64, limit int) ([]AutomationRun, error)
}

type AttachmentStore interface {
	ListAttachments(ctx context.Context, targetType string, targetID int64) ([]Attachment, error)
	GetAttachment(ctx context.Context, id int64) (*Attachment, error)
	CreateAttachment(ctx context.Context, a *Attachment) (*Attachment, error)
	UpdateAttachmentSize(ctx context.Context, id int64, sizeBytes int64) error
	DeleteAttachment(ctx context.Context, id int64) error
}

type CalendarStore interface {
	ListCalendarEvents(ctx context.Context, projectID int64) ([]CalendarEvent, error)
	GetCalendarEvent(ctx context.Context, id int64) (*CalendarEvent, error)
	CreateCalendarEvent(ctx context.Context, ev *CalendarEvent) (*CalendarEvent, error)
	UpdateCalendarEvent(ctx context.Context, ev *CalendarEvent) (*CalendarEvent, error)
	DeleteCalendarEvent(ctx context.Context, id int64) error
	ListMeetingPolls(ctx context.Context, projectID int64) ([]MeetingPoll, error)
	GetMeetingPoll(ctx context.Context, id int64) (*MeetingPoll, error)
	CreateMeetingPoll(ctx context.Context, p *MeetingPoll) (*MeetingPoll, error)
	UpsertMeetingPollVote(ctx context.Context, v *MeetingPollVote) error
	FinalizeMeetingPoll(ctx context.Context, pollID int64, slotID string, eventID int64) (*MeetingPoll, error)
	DeleteMeetingPoll(ctx context.Context, id int64) error
}

type MilestoneStore interface {
	ListMilestones(ctx context.Context, projectID int64) ([]Milestone, error)
	GetMilestone(ctx context.Context, id int64) (*Milestone, error)
	CreateMilestone(ctx context.Context, m *Milestone) (*Milestone, error)
	UpdateMilestone(ctx context.Context, m *Milestone) (*Milestone, error)
	DeleteMilestone(ctx context.Context, id int64) error
}

type SettingStore interface {
	GetSetting(ctx context.Context, key string) (string, error)
	SetSetting(ctx context.Context, key, value string) error
	ListSettings(ctx context.Context) (map[string]string, error)
}

// Store is the database-agnostic persistence seam for TeamBoard.
// Handlers and services depend ONLY on this interface.
type Store interface {
	Driver() string
	Ping(ctx context.Context) error
	Migrate(ctx context.Context) error
	Close() error
	Backup(ctx context.Context, destPath string) error

	UserStore
	SessionStore
	ProjectStore
	TaskStore
	FlowStore
	NotifyStore
	AuditStore
	AutomationStore
	AttachmentStore
	CalendarStore
	MilestoneStore
	SettingStore
}
