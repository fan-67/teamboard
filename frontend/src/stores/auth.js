import { ref, computed } from 'vue'
import { apiFetch } from '../api/http'

const REVIEWER_ROLES = ['负责人', '指导老师', '系统管理员', '管理员']

const user = ref(null)
const todoCount = ref(0)
const reviewCount = ref(0)
const workspaceSettings = ref({ task_review_required: true })
const initialized = ref(false)
const appVersion = ref('')
const toast = ref({
  visible: false,
  message: '',
  type: 'info',
})

const isReviewer = computed(() =>
  Boolean(user.value && (user.value.is_admin || REVIEWER_ROLES.includes(user.value.role))),
)
const isLead = computed(() =>
  Boolean(user.value && !user.value.is_admin && user.value.role === '负责人'),
)

let toastTimer = null

export function clearAuthState() {
  user.value = null
  todoCount.value = 0
  reviewCount.value = 0
  workspaceSettings.value = { task_review_required: true }
  initialized.value = true
}

export function showToast(message, type = 'info', duration = 3200) {
  if (toastTimer) {
    clearTimeout(toastTimer)
    toastTimer = null
  }
  toast.value = {
    visible: true,
    message,
    type,
  }
  if (duration > 0) {
    toastTimer = setTimeout(() => {
      toast.value = {
        ...toast.value,
        visible: false,
      }
      toastTimer = null
    }, duration)
  }
}

export async function refreshTodoCount() {
  if (!user.value || user.value.must_change_password) {
    todoCount.value = 0
    return 0
  }
  try {
    const data = await apiFetch('/flows/instances?type=todo')
    const count =
      typeof data?.total === 'number'
        ? data.total
        : Array.isArray(data?.items)
          ? data.items.length
          : 0
    todoCount.value = count
    return count
  } catch {
    return todoCount.value
  }
}

export async function fetchWorkspaceSettings() {
  if (!user.value || user.value.must_change_password) {
    return workspaceSettings.value
  }
  try {
    const data = await apiFetch('/settings')
    if (data && typeof data === 'object') {
      workspaceSettings.value = { ...workspaceSettings.value, ...data }
    }
  } catch {
    // keep current settings on failure
  }
  return workspaceSettings.value
}

export function setWorkspaceSettings(patch) {
  if (!patch || typeof patch !== 'object') return
  workspaceSettings.value = { ...workspaceSettings.value, ...patch }
}

export async function refreshReviewCount() {
  if (!user.value || user.value.must_change_password || !isReviewer.value) {
    reviewCount.value = 0
    return 0
  }
  try {
    const st = await apiFetch('/stats/dashboard')
    const count = Number(st?.review_tasks || 0)
    reviewCount.value = Number.isFinite(count) ? count : 0
    return reviewCount.value
  } catch {
    return reviewCount.value
  }
}

export async function fetchMe() {
  try {
    const data = await apiFetch('/users/me')
    user.value = data?.user || null
    initialized.value = true
    if (user.value && !user.value.must_change_password) {
      refreshTodoCount()
      fetchWorkspaceSettings()
      refreshReviewCount()
    } else {
      todoCount.value = 0
      reviewCount.value = 0
      workspaceSettings.value = { task_review_required: true }
    }
    return user.value
  } catch {
    user.value = null
    todoCount.value = 0
    reviewCount.value = 0
    workspaceSettings.value = { task_review_required: true }
    initialized.value = true
    return null
  }
}

export async function login(username, password) {
  const data = await apiFetch('/auth/login', {
    method: 'POST',
    body: { username, password },
  })
  user.value = data?.user || null
  initialized.value = true
  if (user.value && !user.value.must_change_password) {
    fetchWorkspaceSettings()
    await refreshTodoCount()
    refreshReviewCount()
  } else {
    todoCount.value = 0
    reviewCount.value = 0
  }
  return user.value
}

export async function logout() {
  try {
    await apiFetch('/auth/logout', { method: 'POST' })
  } finally {
    clearAuthState()
  }
}

export async function changePassword(oldPassword, newPassword) {
  const data = await apiFetch('/users/change-password', {
    method: 'POST',
    body: {
      old_password: oldPassword,
      new_password: newPassword,
    },
  })
  if (data?.user) {
    user.value = data.user
  } else if (user.value) {
    user.value = { ...user.value, must_change_password: false }
  }
  if (user.value && !user.value.must_change_password) {
    refreshTodoCount()
    fetchWorkspaceSettings()
    refreshReviewCount()
  }
  return data
}

export function setAppVersion(v) {
  if (typeof v === 'string' && v.trim()) {
    appVersion.value = v.trim().replace(/^v/i, '')
  }
}

export function setUser(nextUser) {
  user.value = nextUser || null
}

export function hasPermission(perm) {
  if (!user.value || !perm) return false
  if (user.value.is_admin === true) return true
  const perms = user.value.permissions
  return Array.isArray(perms) && perms.includes(perm)
}

export function useAuth() {
  return {
    user,
    isReviewer,
    isLead,
    workspaceSettings,
    todoCount,
    reviewCount,
    toast,
    initialized,
    appVersion,
    fetchMe,
    fetchWorkspaceSettings,
    setWorkspaceSettings,
    refreshTodoCount,
    refreshReviewCount,
    login,
    logout,
    changePassword,
    hasPermission,
    showToast,
    clearAuthState,
    setUser,
    setAppVersion,
  }
}
