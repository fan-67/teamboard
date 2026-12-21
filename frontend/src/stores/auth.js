import { ref } from 'vue'
import { apiFetch } from '../api/http'

const user = ref(null)
const todoCount = ref(0)
const initialized = ref(false)
const appVersion = ref('')
const toast = ref({
  visible: false,
  message: '',
  type: 'info',
})

let toastTimer = null

export function clearAuthState() {
  user.value = null
  todoCount.value = 0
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

export async function fetchMe() {
  try {
    const data = await apiFetch('/users/me')
    user.value = data?.user || null
    initialized.value = true
    if (user.value && !user.value.must_change_password) {
      refreshTodoCount()
    } else {
      todoCount.value = 0
    }
    return user.value
  } catch {
    user.value = null
    todoCount.value = 0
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
    await refreshTodoCount()
  } else {
    todoCount.value = 0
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
    todoCount,
    toast,
    initialized,
    appVersion,
    fetchMe,
    refreshTodoCount,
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
