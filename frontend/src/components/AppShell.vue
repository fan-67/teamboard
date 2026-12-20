<template>
  <div class="yc-shell">
    <div
      v-if="mobileMenuOpen"
      class="yc-sidebar-backdrop"
      @click="mobileMenuOpen = false"
    />

    <aside class="yc-sidebar" :class="{ 'is-open': mobileMenuOpen }">
      <div class="yc-brand">
        <RouterLink to="/dashboard" class="yc-brand-link" @click="mobileMenuOpen = false">
          <img
            v-if="!logoError"
            src="/static/images/logo-mark.png"
            alt="云创团队"
            class="yc-brand-logo"
            @error="logoError = true"
          />
          <span v-else class="yc-brand-fallback">YC</span>
          <div class="yc-brand-text">
            <span class="yc-brand-title">云创智慧调度</span>
            <span class="yc-brand-sub">Innovation Cloud</span>
          </div>
        </RouterLink>
      </div>

      <nav class="yc-nav" aria-label="主导航">
        <RouterLink
          v-for="item in navItems"
          :key="item.to"
          :to="item.to"
          class="yc-nav-item"
          active-class="is-active"
          @click="mobileMenuOpen = false"
        >
          <span class="yc-nav-icon" aria-hidden="true">
            <svg v-if="item.icon === 'dashboard'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <rect x="3" y="3" width="7" height="9" rx="1.5" />
              <rect x="14" y="3" width="7" height="5" rx="1.5" />
              <rect x="14" y="12" width="7" height="9" rx="1.5" />
              <rect x="3" y="16" width="7" height="5" rx="1.5" />
            </svg>
            <svg v-else-if="item.icon === 'tasks'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M9 11l3 3L22 4" />
              <path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11" />
            </svg>
            <svg v-else-if="item.icon === 'flows'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <circle cx="6" cy="6" r="3" />
              <circle cx="18" cy="18" r="3" />
              <path d="M6 9v6a3 3 0 0 0 3 3h6" />
              <path d="M18 15V9a3 3 0 0 0-3-3H9" />
            </svg>
            <svg v-else-if="item.icon === 'team'" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2" />
              <circle cx="9" cy="7" r="4" />
              <path d="M23 21v-2a4 4 0 0 0-3-3.87" />
              <path d="M16 3.13a4 4 0 0 1 0 7.75" />
            </svg>
            <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2" />
              <circle cx="12" cy="7" r="4" />
            </svg>
          </span>
          <span class="yc-nav-label">{{ item.label }}</span>
          <span v-if="item.badge > 0" class="yc-nav-badge">
            {{ item.badge > 99 ? '99+' : item.badge }}
          </span>
        </RouterLink>
      </nav>

      <div class="yc-sidebar-footer">
        <div class="yc-sidebar-note">
          <span class="yc-dot" />
          <span>团队协同在线</span>
        </div>
      </div>
    </aside>

    <div class="yc-main-wrap">
      <header class="yc-topbar">
        <div class="yc-topbar-left">
          <button
            type="button"
            class="yc-menu-toggle"
            aria-label="打开导航菜单"
            @click="mobileMenuOpen = !mobileMenuOpen"
          >
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2">
              <line x1="3" y1="6" x2="21" y2="6" />
              <line x1="3" y1="12" x2="21" y2="12" />
              <line x1="3" y1="18" x2="21" y2="18" />
            </svg>
          </button>
          <h1 class="yc-page-title">{{ pageTitle }}</h1>
        </div>

        <div class="yc-topbar-right">
          <RouterLink to="/personal" class="yc-user-pill">
            <span class="yc-avatar">{{ userInitials }}</span>
            <span class="yc-user-meta">
              <span class="yc-user-name">{{ user?.name || user?.username || '成员' }}</span>
              <span class="yc-user-role">{{ user?.team_role || user?.role || '团队成员' }}</span>
            </span>
          </RouterLink>

          <button
            type="button"
            class="yc-btn yc-btn-secondary yc-btn-sm"
            :disabled="loggingOut"
            @click="handleLogout"
          >
            {{ loggingOut ? '退出中...' : '退出登录' }}
          </button>
        </div>
      </header>

      <main class="yc-content">
        <RouterView />
      </main>
    </div>

    <!-- Mandatory Force Password Change Modal (non-dismissible) -->
    <div
      v-if="mustChangePassword"
      class="yc-force-backdrop"
      role="dialog"
      aria-modal="true"
      aria-labelledby="force-pwd-title"
      @keydown.esc.prevent.stop
    >
      <div class="yc-force-modal">
        <div class="yc-force-header">
          <div class="yc-force-icon" aria-hidden="true">!</div>
          <div>
            <h2 id="force-pwd-title" class="yc-force-title">首次登录需修改初始密码</h2>
            <p class="yc-force-desc">
              为保障账号安全，请先更新您的登录密码后继续使用系统。
            </p>
          </div>
        </div>

        <form class="yc-force-form" @submit.prevent="handleForcePasswordChange">
          <div v-if="pwdError" class="yc-alert yc-alert-error">
            {{ pwdError }}
          </div>

          <div class="yc-form-group">
            <label class="yc-label" for="force-old-pwd">当前密码</label>
            <input
              id="force-old-pwd"
              v-model="pwdForm.oldPassword"
              type="password"
              class="yc-input"
              autocomplete="current-password"
              placeholder="请输入当前使用的初始密码"
              :disabled="pwdSubmitting"
              required
            />
          </div>

          <div class="yc-form-group">
            <label class="yc-label" for="force-new-pwd">新密码</label>
            <input
              id="force-new-pwd"
              v-model="pwdForm.newPassword"
              type="password"
              class="yc-input"
              autocomplete="new-password"
              placeholder="至少 6 位，且不能与初始密码相同"
              :disabled="pwdSubmitting"
              required
            />
          </div>

          <div class="yc-form-group">
            <label class="yc-label" for="force-confirm-pwd">确认新密码</label>
            <input
              id="force-confirm-pwd"
              v-model="pwdForm.confirmPassword"
              type="password"
              class="yc-input"
              autocomplete="new-password"
              placeholder="请再次输入新密码"
              :disabled="pwdSubmitting"
              required
            />
          </div>

          <div class="yc-force-actions">
            <button
              type="button"
              class="yc-btn yc-btn-secondary"
              :disabled="pwdSubmitting || loggingOut"
              @click="handleLogout"
            >
              退出登录
            </button>
            <button
              type="submit"
              class="yc-btn yc-btn-primary"
              :disabled="pwdSubmitting"
            >
              {{ pwdSubmitting ? '正在保存...' : '确认修改并进入系统' }}
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Global Toast Banner -->
    <Transition name="yc-toast-fade">
      <div
        v-if="toast.visible"
        class="yc-toast"
        :class="`yc-toast-${toast.type || 'info'}`"
        role="status"
        aria-live="polite"
      >
        <span class="yc-toast-dot" />
        <span class="yc-toast-msg">{{ toast.message }}</span>
        <button
          type="button"
          class="yc-toast-close"
          aria-label="关闭提示"
          @click="dismissToast"
        >
          ×
        </button>
      </div>
    </Transition>
  </div>
</template>

<script setup>
import { computed, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuth } from '../stores/auth'

const route = useRoute()
const router = useRouter()
const {
  user,
  todoCount,
  toast,
  logout,
  changePassword,
  hasPermission,
  showToast,
} = useAuth()

const logoError = ref(false)
const mobileMenuOpen = ref(false)
const loggingOut = ref(false)

const pwdSubmitting = ref(false)
const pwdError = ref('')
const pwdForm = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: '',
})

const pageTitle = computed(() => route.meta?.title || '工作台')

const userInitials = computed(() => {
  const u = user.value
  if (!u) return 'U'
  if (u.initials) return u.initials
  if (u.name) return u.name.slice(0, 1)
  if (u.username) return u.username.slice(0, 1).toUpperCase()
  return 'U'
})

const mustChangePassword = computed(() => user.value?.must_change_password === true)

const navItems = computed(() => {
  const items = [
    { to: '/dashboard', label: '工作台', icon: 'dashboard', badge: 0 },
    { to: '/tasks', label: '任务看板', icon: 'tasks', badge: 0 },
    { to: '/flows', label: '流程中心', icon: 'flows', badge: todoCount.value },
  ]
  if (hasPermission('team:manage')) {
    items.push({ to: '/team', label: '成员管理', icon: 'team', badge: 0 })
  }
  items.push({ to: '/personal', label: '个人中心', icon: 'personal', badge: 0 })
  return items
})

watch(
  () => route.fullPath,
  () => {
    mobileMenuOpen.value = false
  }
)

function dismissToast() {
  toast.value = { ...toast.value, visible: false }
}

async function handleLogout() {
  if (loggingOut.value) return
  loggingOut.value = true
  try {
    await logout()
    router.replace('/login')
  } finally {
    loggingOut.value = false
  }
}

async function handleForcePasswordChange() {
  pwdError.value = ''
  const { oldPassword, newPassword, confirmPassword } = pwdForm

  if (!oldPassword || !newPassword || !confirmPassword) {
    pwdError.value = '请完整填写所有密码字段'
    return
  }
  if (newPassword.length < 6) {
    pwdError.value = '新密码长度不能少于 6 位'
    return
  }
  if (newPassword === oldPassword) {
    pwdError.value = '新密码不能与原密码相同'
    return
  }
  if (newPassword !== confirmPassword) {
    pwdError.value = '两次输入的新密码不一致'
    return
  }

  pwdSubmitting.value = true
  try {
    await changePassword(oldPassword, newPassword)
    pwdForm.oldPassword = ''
    pwdForm.newPassword = ''
    pwdForm.confirmPassword = ''
    showToast('密码修改成功，欢迎使用云创系统', 'success')
  } catch (err) {
    pwdError.value = err?.message || '密码修改失败，请重试'
  } finally {
    pwdSubmitting.value = false
  }
}
</script>

<style scoped>
.yc-shell {
  display: flex;
  min-height: 100vh;
  background-color: var(--yc-bg);
}

/* Sidebar */
.yc-sidebar {
  width: var(--yc-sidebar-width);
  flex-shrink: 0;
  background: linear-gradient(180deg, var(--yc-primary) 0%, var(--yc-primary-dark) 100%);
  color: #e2e8f0;
  display: flex;
  flex-direction: column;
  position: sticky;
  top: 0;
  height: 100vh;
  z-index: 30;
  box-shadow: 2px 0 16px rgba(11, 54, 110, 0.12);
}

.yc-brand {
  padding: 20px 18px 18px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}

.yc-brand-link {
  display: flex;
  align-items: center;
  gap: 12px;
}

.yc-brand-logo {
  width: 38px;
  height: 38px;
  border-radius: 10px;
  object-fit: contain;
  background: rgba(255, 255, 255, 0.12);
  padding: 4px;
  flex-shrink: 0;
}

.yc-brand-fallback {
  width: 38px;
  height: 38px;
  border-radius: 10px;
  background: var(--yc-accent);
  color: #ffffff;
  font-weight: 700;
  font-size: 14px;
  display: grid;
  place-items: center;
  flex-shrink: 0;
}

.yc-brand-text {
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.yc-brand-title {
  font-size: 15px;
  font-weight: 700;
  color: #ffffff;
  letter-spacing: 0.3px;
}

.yc-brand-sub {
  font-size: 11px;
  color: rgba(226, 232, 240, 0.72);
  letter-spacing: 0.4px;
}

.yc-nav {
  flex: 1;
  padding: 16px 12px;
  display: flex;
  flex-direction: column;
  gap: 6px;
  overflow-y: auto;
}

.yc-nav-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 14px;
  border-radius: 10px;
  color: rgba(241, 245, 249, 0.82);
  font-size: 14px;
  font-weight: 500;
  transition: background-color 0.16s ease, color 0.16s ease;
}

.yc-nav-item:hover {
  background-color: rgba(255, 255, 255, 0.1);
  color: #ffffff;
}

.yc-nav-item.is-active {
  background-color: var(--yc-accent);
  color: #ffffff;
  box-shadow: 0 4px 12px rgba(47, 111, 208, 0.36);
}

.yc-nav-icon {
  width: 18px;
  height: 18px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.yc-nav-icon svg {
  width: 18px;
  height: 18px;
}

.yc-nav-label {
  flex: 1;
}

.yc-nav-badge {
  min-width: 20px;
  height: 20px;
  padding: 0 6px;
  border-radius: 999px;
  background: #ef4444;
  color: #ffffff;
  font-size: 11px;
  font-weight: 700;
  display: inline-flex;
  align-items: center;
  justify-content: center;
}

.yc-sidebar-footer {
  padding: 14px 18px;
  border-top: 1px solid rgba(255, 255, 255, 0.1);
}

.yc-sidebar-note {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: rgba(226, 232, 240, 0.72);
}

.yc-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: #22c55e;
  box-shadow: 0 0 0 3px rgba(34, 197, 94, 0.25);
}

/* Main Layout */
.yc-main-wrap {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
}

.yc-topbar {
  height: var(--yc-topbar-height);
  background: var(--yc-surface);
  border-bottom: 1px solid var(--yc-border);
  padding: 0 24px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  position: sticky;
  top: 0;
  z-index: 20;
}

.yc-topbar-left {
  display: flex;
  align-items: center;
  gap: 12px;
  min-width: 0;
}

.yc-menu-toggle {
  display: none;
  width: 36px;
  height: 36px;
  border-radius: 8px;
  border: 1px solid var(--yc-border);
  background: var(--yc-surface);
  color: var(--yc-text);
  align-items: center;
  justify-content: center;
}

.yc-menu-toggle svg {
  width: 20px;
  height: 20px;
}

.yc-page-title {
  font-size: 18px;
  font-weight: 600;
  color: var(--yc-primary);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.yc-topbar-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.yc-user-pill {
  display: inline-flex;
  align-items: center;
  gap: 10px;
  padding: 4px 12px 4px 5px;
  border-radius: 999px;
  border: 1px solid var(--yc-border);
  background: var(--yc-surface-subtle);
  transition: border-color 0.16s ease, background-color 0.16s ease;
}

.yc-user-pill:hover {
  border-color: var(--yc-accent);
  background: var(--yc-accent-soft);
}

.yc-avatar {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: linear-gradient(135deg, var(--yc-primary) 0%, var(--yc-accent) 100%);
  color: #ffffff;
  font-size: 13px;
  font-weight: 600;
  display: grid;
  place-items: center;
  flex-shrink: 0;
}

.yc-user-meta {
  display: flex;
  flex-direction: column;
  line-height: 1.25;
}

.yc-user-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--yc-text);
}

.yc-user-role {
  font-size: 11px;
  color: var(--yc-text-muted);
}

.yc-content {
  flex: 1;
  padding: 24px;
  max-width: 1400px;
  width: 100%;
  margin: 0 auto;
}

/* Force Password Modal */
.yc-force-backdrop {
  position: fixed;
  inset: 0;
  z-index: 90;
  background: rgba(11, 24, 48, 0.65);
  backdrop-filter: blur(4px);
  display: grid;
  place-items: center;
  padding: 20px;
}

.yc-force-modal {
  width: 100%;
  max-width: 440px;
  background: var(--yc-surface);
  border-radius: var(--yc-radius-lg);
  box-shadow: var(--yc-shadow-lg);
  border: 1px solid var(--yc-border);
  overflow: hidden;
}

.yc-force-header {
  display: flex;
  align-items: flex-start;
  gap: 14px;
  padding: 22px 24px 16px;
  background: var(--yc-surface-subtle);
  border-bottom: 1px solid var(--yc-border);
}

.yc-force-icon {
  width: 36px;
  height: 36px;
  border-radius: 10px;
  background: var(--yc-warning-bg);
  color: var(--yc-warning);
  font-weight: 800;
  font-size: 18px;
  display: grid;
  place-items: center;
  flex-shrink: 0;
}

.yc-force-title {
  font-size: 17px;
  font-weight: 700;
  color: var(--yc-primary);
}

.yc-force-desc {
  margin-top: 4px;
  font-size: 13px;
  color: var(--yc-text-secondary);
}

.yc-force-form {
  padding: 20px 24px 24px;
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.yc-force-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 6px;
}

/* Global Toast */
.yc-toast {
  position: fixed;
  top: 20px;
  right: 24px;
  z-index: 100;
  display: flex;
  align-items: center;
  gap: 10px;
  min-width: 240px;
  max-width: 420px;
  padding: 12px 16px;
  border-radius: var(--yc-radius-md);
  background: var(--yc-surface);
  border: 1px solid var(--yc-border);
  box-shadow: var(--yc-shadow-lg);
  font-size: 14px;
  color: var(--yc-text);
}

.yc-toast-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
  background: var(--yc-accent);
}

.yc-toast-success .yc-toast-dot {
  background: var(--yc-success);
}

.yc-toast-warning .yc-toast-dot {
  background: var(--yc-warning);
}

.yc-toast-error .yc-toast-dot {
  background: var(--yc-danger);
}

.yc-toast-msg {
  flex: 1;
}

.yc-toast-close {
  border: none;
  background: transparent;
  color: var(--yc-text-muted);
  font-size: 18px;
  line-height: 1;
  padding: 0 2px;
}

.yc-toast-close:hover {
  color: var(--yc-text);
}

.yc-toast-fade-enter-active,
.yc-toast-fade-leave-active {
  transition: opacity 0.2s ease, transform 0.2s ease;
}

.yc-toast-fade-enter-from,
.yc-toast-fade-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}

/* Responsive */
.yc-sidebar-backdrop {
  display: none;
}

@media (max-width: 960px) {
  .yc-sidebar {
    position: fixed;
    left: 0;
    top: 0;
    bottom: 0;
    transform: translateX(-100%);
    transition: transform 0.22s ease;
  }

  .yc-sidebar.is-open {
    transform: translateX(0);
  }

  .yc-sidebar-backdrop {
    display: block;
    position: fixed;
    inset: 0;
    z-index: 25;
    background: rgba(15, 23, 42, 0.45);
  }

  .yc-menu-toggle {
    display: inline-flex;
  }

  .yc-topbar {
    padding: 0 16px;
  }

  .yc-content {
    padding: 16px;
  }
}

@media (max-width: 540px) {
  .yc-user-meta {
    display: none;
  }

  .yc-user-pill {
    padding: 4px;
  }
}
</style>
