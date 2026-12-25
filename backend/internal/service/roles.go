package service

import (
	"strings"

	"teamboard/internal/store"
)

// IsReviewer reports whether u holds lead, mentor, or admin privileges
// to review tasks, manage milestones, and view team progress analytics.
func IsReviewer(u *store.User) bool {
	if u == nil {
		return false
	}
	if u.IsAdmin {
		return true
	}
	role := strings.TrimSpace(u.Role)
	return role == "负责人" || role == "指导老师" || role == "系统管理员" || role == "管理员"
}
