package httpapi

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"teamboard/internal/auth"
	"teamboard/internal/store"
)

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	username := strings.TrimSpace(req.Username)
	if username == "" || req.Password == "" {
		writeError(w, http.StatusUnprocessableEntity, "请输入账号和密码")
		return
	}

	ipKey := "ip:" + clientIP(r)
	userKey := "user:" + strings.ToLower(username)
	if ok, retry := s.Limiter.Allow(ipKey, userKey); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(retry))
		writeError(w, http.StatusTooManyRequests, "登录失败次数过多，请稍后再试")
		return
	}

	u, err := s.Store.GetUserByUsername(r.Context(), username)
	if err != nil {
		// Run dummy bcrypt check to avoid timing enumeration.
		_ = auth.VerifyPassword("", req.Password)
		s.Limiter.RecordFailure(ipKey, userKey)
		writeError(w, http.StatusUnauthorized, "账号或密码错误")
		return
	}
	if !auth.VerifyPassword(u.PasswordHash, req.Password) {
		s.Limiter.RecordFailure(ipKey, userKey)
		writeError(w, http.StatusUnauthorized, "账号或密码错误")
		return
	}
	if !u.IsActive {
		writeError(w, http.StatusForbidden, "账号已被停用，请联系管理员")
		return
	}

	s.Limiter.Reset(ipKey, userKey)
	if _, err := s.Auth.IssueSession(r.Context(), w, u.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "会话创建失败")
		return
	}
	_ = s.Store.AddAuditLog(r.Context(), store.AuditLog{
		ActorID:    &u.ID,
		ActorName:  u.Name,
		Action:     "login",
		TargetType: "user",
		TargetID:   fmt.Sprintf("%d", u.ID),
		IP:         clientIP(r),
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "success",
		"message": "登录成功",
		"user":    u,
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	s.Auth.ClearSession(r.Context(), w, r)
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "success",
		"message": "已退出登录",
	})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "success",
		"user":   auth.CurrentUser(r.Context()),
	})
}

type createUserReq struct {
	Username  string `json:"username"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	TeamRole  string `json:"team_role"`
	College   string `json:"college"`
	StudentID string `json:"student_id"`
	JoinedAt  string `json:"joined_at"`
	Password  string `json:"password"`
}

var allowedRoles = map[string]bool{
	"成员":    true,
	"负责人":   true,
	"管理员":   true,
	"系统管理员": true,
	"指导老师":  true,
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	purpose := strings.TrimSpace(r.URL.Query().Get("purpose"))
	cur := auth.CurrentUser(r.Context())
	if cur == nil || !cur.IsAdmin {
		if purpose != "assignee" {
			writeError(w, http.StatusForbidden, "仅系统管理员或指导老师可执行此操作")
			return
		}
		list, err := s.Store.ListAssignees(r.Context())
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "数据库暂时不可用")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "success", "total": len(list), "members": list})
		return
	}

	if purpose == "assignee" {
		list, err := s.Store.ListAssignees(r.Context())
		if err != nil {
			writeError(w, http.StatusServiceUnavailable, "数据库暂时不可用")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "success", "total": len(list), "members": list})
		return
	}

	list, err := s.Store.ListUsers(r.Context())
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "数据库暂时不可用")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"status": "success", "total": len(list), "members": list})
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req createUserReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	username := strings.TrimSpace(req.Username)
	name := strings.TrimSpace(req.Name)
	role := strings.TrimSpace(req.Role)
	if role == "" {
		role = "成员"
	}
	if username == "" || name == "" {
		writeError(w, http.StatusUnprocessableEntity, "账号和姓名不能为空")
		return
	}
	if !allowedRoles[role] {
		writeError(w, http.StatusUnprocessableEntity, "无效的角色类型")
		return
	}

	initPwd := strings.TrimSpace(req.Password)
	if initPwd == "" {
		if sid := strings.TrimSpace(req.StudentID); sid != "" {
			initPwd = "tb@" + sid
		} else {
			initPwd = "tb@" + username
		}
	}
	if len(initPwd) < 6 {
		writeError(w, http.StatusUnprocessableEntity, "初始密码至少 6 位")
		return
	}
	hash, err := auth.HashPassword(initPwd)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "密码处理失败")
		return
	}
	joined := strings.TrimSpace(req.JoinedAt)
	if joined == "" {
		joined = time.Now().Format("2006-01-02")
	}
	isAdmin := role == "管理员" || role == "系统管理员"
	perms := []string{}
	if isAdmin {
		perms = []string{"team:manage", "task:manage", "flow:manage", "admin:access"}
	}

	created, err := s.Store.CreateUser(r.Context(), &store.User{
		Username:           username,
		Name:               name,
		Role:               role,
		TeamRole:           strings.TrimSpace(req.TeamRole),
		College:            strings.TrimSpace(req.College),
		StudentID:          strings.TrimSpace(req.StudentID),
		JoinedAt:           joined,
		Initials:           makeInitials(name),
		IsAdmin:            isAdmin,
		Permissions:        perms,
		PasswordHash:       hash,
		MustChangePassword: true,
		IsActive:           true,
	})
	if err != nil {
		if err == store.ErrConflict {
			writeError(w, http.StatusConflict, "该账号已存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "数据库暂时不可用")
		return
	}
	s.audit(r, "create_user", "user", fmt.Sprintf("%d", created.ID), "username="+created.Username)
	writeJSON(w, http.StatusCreated, map[string]any{
		"status":  "success",
		"message": fmt.Sprintf("成员 %s 已创建（初始密码：%s，首次登录需修改）", created.Name, initPwd),
		"user":    created,
	})
}

type changePwdReq struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	var req changePwdReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	if len(req.NewPassword) < 6 {
		writeError(w, http.StatusUnprocessableEntity, "新密码至少 6 位")
		return
	}
	if req.OldPassword == req.NewPassword {
		writeError(w, http.StatusUnprocessableEntity, "新密码不能与当前密码相同")
		return
	}
	cur := auth.CurrentUser(r.Context())
	full, err := s.Store.GetUserByID(r.Context(), cur.ID)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "用户不存在")
		return
	}
	if !auth.VerifyPassword(full.PasswordHash, req.OldPassword) {
		writeError(w, http.StatusBadRequest, "当前密码不正确")
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "密码加密失败")
		return
	}
	if err := s.Store.UpdateUserPassword(r.Context(), cur.ID, hash, false); err != nil {
		writeError(w, http.StatusServiceUnavailable, "数据库暂时不可用")
		return
	}
	// Revoke other sessions and issue a fresh session for the current browser.
	_ = s.Store.DeleteUserSessions(r.Context(), cur.ID)
	_, _ = s.Auth.IssueSession(r.Context(), w, cur.ID)
	updated, _ := s.Store.GetUserByID(r.Context(), cur.ID)
	s.audit(r, "change_password", "user", fmt.Sprintf("%d", cur.ID), "")
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "success",
		"message": "密码修改成功",
		"user":    updated,
	})
}

type updateMeReq struct {
	Name     string `json:"name"`
	TeamRole string `json:"team_role"`
	College  string `json:"college"`
	Initials string `json:"initials"`
}

func (s *Server) handleUpdateMe(w http.ResponseWriter, r *http.Request) {
	var req updateMeReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len([]rune(name)) > 40 {
		writeError(w, http.StatusUnprocessableEntity, "姓名需为 1-40 个字符")
		return
	}
	initials := strings.TrimSpace(req.Initials)
	if initials == "" {
		initials = makeInitials(name)
	} else if len([]rune(initials)) > 4 {
		initials = string([]rune(initials)[:4])
	}
	cur := auth.CurrentUser(r.Context())
	updated, err := s.Store.UpdateUserProfile(r.Context(), cur.ID, name, strings.TrimSpace(req.TeamRole), strings.TrimSpace(req.College), initials)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "个人资料更新失败")
		return
	}
	s.audit(r, "update_profile", "user", fmt.Sprintf("%d", cur.ID), updated.Name)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "success",
		"message": "个人资料已更新",
		"user":    updated,
	})
}

type adminUpdateUserReq struct {
	Name        *string   `json:"name"`
	Role        *string   `json:"role"`
	TeamRole    *string   `json:"team_role"`
	College     *string   `json:"college"`
	StudentID   *string   `json:"student_id"`
	Initials    *string   `json:"initials"`
	IsAdmin     *bool     `json:"is_admin"`
	Permissions *[]string `json:"permissions"`
	IsActive    *bool     `json:"is_active"`
}

func (s *Server) handleAdminUpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "成员不存在")
		return
	}
	existing, err := s.Store.GetUserByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "成员不存在")
		return
	}
	var req adminUpdateUserReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}

	name := existing.Name
	if req.Name != nil {
		name = strings.TrimSpace(*req.Name)
		if name == "" || len([]rune(name)) > 40 {
			writeError(w, http.StatusUnprocessableEntity, "姓名需为 1-40 个字符")
			return
		}
	}
	role := existing.Role
	if req.Role != nil {
		role = strings.TrimSpace(*req.Role)
		if !allowedRoles[role] {
			writeError(w, http.StatusUnprocessableEntity, "无效的角色类型")
			return
		}
	}
	teamRole := existing.TeamRole
	if req.TeamRole != nil {
		teamRole = strings.TrimSpace(*req.TeamRole)
	}
	college := existing.College
	if req.College != nil {
		college = strings.TrimSpace(*req.College)
	}
	studentID := existing.StudentID
	if req.StudentID != nil {
		studentID = strings.TrimSpace(*req.StudentID)
	}
	initials := existing.Initials
	if req.Initials != nil {
		initials = strings.TrimSpace(*req.Initials)
	}
	if initials == "" {
		initials = makeInitials(name)
	} else if len([]rune(initials)) > 4 {
		initials = string([]rune(initials)[:4])
	}

	isAdmin := existing.IsAdmin
	if req.IsAdmin != nil {
		isAdmin = *req.IsAdmin
	} else if req.Role != nil {
		isAdmin = role == "管理员" || role == "系统管理员"
	}

	perms := existing.Permissions
	if req.Permissions != nil {
		perms = *req.Permissions
	} else if req.IsAdmin != nil || req.Role != nil {
		if isAdmin {
			perms = []string{"team:manage", "task:manage", "flow:manage", "admin:access"}
		} else {
			perms = []string{}
		}
	}

	isActive := existing.IsActive
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	cur := auth.CurrentUser(r.Context())
	if id == cur.ID && !isActive {
		writeError(w, http.StatusBadRequest, "不能停用当前登录账号")
		return
	}

	updated, err := s.Store.AdminUpdateUser(r.Context(), id, name, role, teamRole, college, studentID, initials, isAdmin, perms, isActive)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "成员信息更新失败")
		return
	}
	if !isActive {
		_ = s.Store.DeleteUserSessions(r.Context(), id)
	}
	s.audit(r, "update_user", "user", fmt.Sprintf("%d", id), fmt.Sprintf("active=%v role=%s", isActive, role))
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "success",
		"message": "成员信息已更新",
		"user":    updated,
	})
}

type resetPasswordReq struct {
	Password string `json:"password"`
}

func (s *Server) handleResetUserPassword(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "成员不存在")
		return
	}
	target, err := s.Store.GetUserByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "成员不存在")
		return
	}
	var req resetPasswordReq
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	newPwd := strings.TrimSpace(req.Password)
	if newPwd == "" {
		if target.StudentID != "" {
			newPwd = "tb@" + target.StudentID
		} else {
			newPwd = "tb@" + target.Username
		}
	}
	if len(newPwd) < 6 {
		writeError(w, http.StatusUnprocessableEntity, "重置密码至少 6 位")
		return
	}
	hash, err := auth.HashPassword(newPwd)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "密码处理失败")
		return
	}
	if err := s.Store.UpdateUserPassword(r.Context(), id, hash, true); err != nil {
		writeError(w, http.StatusServiceUnavailable, "密码重置失败")
		return
	}
	_ = s.Store.DeleteUserSessions(r.Context(), id)
	s.audit(r, "reset_password", "user", fmt.Sprintf("%d", id), target.Username)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":               "success",
		"message":              fmt.Sprintf("已重置 %s 的密码（临时密码：%s，下次登录需修改）", target.Name, newPwd),
		"must_change_password": true,
	})
}
