package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"teamboard/internal/store"
)

const (
	SessionCookieName = "tb_session"
	lastSeenThrottle  = 5 * time.Minute
)

type ctxKey string

const (
	userCtxKey  ctxKey = "tb_user"
	tokenCtxKey ctxKey = "tb_token_hash"
)

// Manager manages opaque server-side sessions and HTTP auth middleware.
type Manager struct {
	Store        store.Store
	SessionTTL   time.Duration
	CookieSecure bool
}

func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (m *Manager) IssueSession(ctx context.Context, w http.ResponseWriter, userID int64) (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	raw := base64.RawURLEncoding.EncodeToString(buf)
	now := time.Now().UTC()
	sess := store.Session{
		TokenHash:  HashToken(raw),
		UserID:     userID,
		CreatedAt:  now,
		ExpiresAt:  now.Add(m.SessionTTL),
		LastSeenAt: now,
	}
	if err := m.Store.CreateSession(ctx, sess); err != nil {
		return "", err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    raw,
		Path:     "/",
		HttpOnly: true,
		Secure:   m.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(m.SessionTTL.Seconds()),
	})
	return raw, nil
}

func (m *Manager) ClearSession(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	if raw := ExtractToken(r); raw != "" {
		_ = m.Store.DeleteSession(ctx, HashToken(raw))
	}
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   m.CookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
}

func ExtractToken(r *http.Request) string {
	if c, err := r.Cookie(SessionCookieName); err == nil && strings.TrimSpace(c.Value) != "" {
		return strings.TrimSpace(c.Value)
	}
	h := strings.TrimSpace(r.Header.Get("Authorization"))
	if scheme, val, ok := strings.Cut(h, " "); ok && strings.EqualFold(scheme, "Bearer") {
		return strings.TrimSpace(val)
	}
	return ""
}

func CurrentUser(ctx context.Context) *store.User {
	u, _ := ctx.Value(userCtxKey).(*store.User)
	return u
}

func HasPermission(u *store.User, perm string) bool {
	if u == nil {
		return false
	}
	if u.IsAdmin {
		return true
	}
	for _, p := range u.Permissions {
		if p == perm {
			return true
		}
	}
	return false
}

func writeJSONErr(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"detail": msg})
}

// RequireAuth ensures the request carries a valid, unexpired session.
func (m *Manager) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := ExtractToken(r)
		if raw == "" {
			writeJSONErr(w, http.StatusUnauthorized, "未登录或会话已过期，请重新登录")
			return
		}
		tokenHash := HashToken(raw)
		now := time.Now().UTC()
		u, sess, err := m.Store.GetSessionUser(r.Context(), tokenHash, now)
		if err != nil {
			writeJSONErr(w, http.StatusUnauthorized, "未登录或会话已过期，请重新登录")
			return
		}
		// Throttle last_seen_at writes so read requests stay lock-free on SQLite.
		if now.Sub(sess.LastSeenAt) >= lastSeenThrottle {
			go func(hash string, t time.Time) {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				_ = m.Store.TouchSession(ctx, hash, t)
			}(tokenHash, now)
		}
		ctx := context.WithValue(r.Context(), userCtxKey, u)
		ctx = context.WithValue(ctx, tokenCtxKey, tokenHash)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireActive blocks users who still must rotate their initial password.
func RequireActive(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := CurrentUser(r.Context())
		if u == nil {
			writeJSONErr(w, http.StatusUnauthorized, "未登录或会话已过期，请重新登录")
			return
		}
		if u.MustChangePassword {
			writeJSONErr(w, http.StatusForbidden, "首次登录请先修改初始密码")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireAdmin enforces that the authenticated user holds administrator privileges.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := CurrentUser(r.Context())
		if u == nil || !u.IsAdmin {
			writeJSONErr(w, http.StatusForbidden, "仅系统管理员或指导老师可执行此操作")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequirePermission enforces RBAC permission on top of RequireActive.
func RequirePermission(perm string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u := CurrentUser(r.Context())
			if !HasPermission(u, perm) {
				writeJSONErr(w, http.StatusForbidden, "权限不足")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
