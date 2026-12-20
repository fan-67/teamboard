package httpapi

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"teamboard/internal/auth"
	"teamboard/internal/store"
)

var validSetupUsernameRe = regexp.MustCompile(`^[A-Za-z0-9._-]{3,32}$`)

type setupInitReq struct {
	Username      string `json:"username"`
	Name          string `json:"name"`
	Role          string `json:"role"`
	Password      string `json:"password"`
	WorkspaceName string `json:"workspace_name"`
	Initials      string `json:"initials"`
}

func (s *Server) handleSetupStatus(w http.ResponseWriter, r *http.Request) {
	count, err := s.Store.CountUsers(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "数据库暂时不可用")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"initialized": count > 0,
		"system":      "TeamBoard",
		"version":     Version,
	})
}

func (s *Server) handleSetupInit(w http.ResponseWriter, r *http.Request) {
	s.setupMu.Lock()
	defer s.setupMu.Unlock()

	count, err := s.Store.CountUsers(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "数据库暂时不可用")
		return
	}
	if count > 0 {
		writeError(w, http.StatusForbidden, "系统已完成初始化，禁止重复操作")
		return
	}

	var req setupInitReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}

	username := strings.TrimSpace(req.Username)
	if !validSetupUsernameRe.MatchString(username) {
		writeError(w, http.StatusUnprocessableEntity, "管理员账号需为 3-32 位字母、数字、点、下划线或短横线")
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" || len([]rune(name)) > 40 {
		writeError(w, http.StatusUnprocessableEntity, "管理员姓名需为 1-40 个字符")
		return
	}

	role := strings.TrimSpace(req.Role)
	if role == "" {
		role = "系统管理员"
	}
	if role != "系统管理员" && role != "指导老师" {
		writeError(w, http.StatusUnprocessableEntity, "管理员角色仅支持 系统管理员 或 指导老师")
		return
	}

	if strings.TrimSpace(req.Password) == "" || len([]rune(req.Password)) < 8 {
		writeError(w, http.StatusUnprocessableEntity, "管理员密码至少 8 位")
		return
	}

	workspaceName := strings.TrimSpace(req.WorkspaceName)
	if len([]rune(workspaceName)) > 60 {
		writeError(w, http.StatusUnprocessableEntity, "工作区名称需为 1-60 个字符")
		return
	}

	initials := strings.TrimSpace(req.Initials)
	if initials == "" {
		initials = makeInitials(name)
	} else if len([]rune(initials)) > 4 {
		initials = string([]rune(initials)[:4])
	}

	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "密码处理失败")
		return
	}

	created, err := s.Store.CreateUser(r.Context(), &store.User{
		Username:           username,
		Name:               name,
		Role:               role,
		TeamRole:           role,
		JoinedAt:           time.Now().Format("2006-01-02"),
		Initials:           initials,
		IsAdmin:            true,
		Permissions:        []string{"team:manage", "task:manage", "flow:manage", "admin:access"},
		PasswordHash:       hash,
		MustChangePassword: false,
		IsActive:           true,
	})
	if err != nil {
		if err == store.ErrConflict {
			writeError(w, http.StatusConflict, "该账号已存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "管理员创建失败")
		return
	}

	if workspaceName != "" {
		if proj, err := s.Store.GetProject(r.Context(), 1); err == nil && proj != nil {
			proj.Name = workspaceName
			_, _ = s.Store.UpdateProject(r.Context(), proj)
		}
	}

	if _, err := s.Auth.IssueSession(r.Context(), w, created.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "会话创建失败")
		return
	}

	_ = s.Store.AddAuditLog(r.Context(), store.AuditLog{
		ActorID:    &created.ID,
		ActorName:  created.Name,
		Action:     "system.setup",
		TargetType: "system",
		TargetID:   fmt.Sprintf("%d", created.ID),
		Detail:     fmt.Sprintf("username=%s role=%s workspace=%s", created.Username, created.Role, workspaceName),
		IP:         clientIP(r),
	})

	writeJSON(w, http.StatusCreated, map[string]any{
		"status":  "success",
		"message": "系统初始化完成",
		"user":    created,
	})
}
