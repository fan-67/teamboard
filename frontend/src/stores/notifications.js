import { ref } from 'vue'
import { apiFetch } from '../api/http'

const items = ref([])
const unreadCount = ref(0)
const loading = ref(false)

export async function fetchNotifications(limit = 30) {
  loading.value = true
  try {
    const res = await apiFetch(`/notifications?limit=${limit}`)
    items.value = res.items || []
    unreadCount.value = typeof res.unread_count === 'number' ? res.unread_count : 0
    return items.value
  } catch {
    return items.value
  } finally {
    loading.value = false
  }
}

export async function markNotificationsRead(ids = []) {
  const body = Array.isArray(ids) && ids.length > 0 ? { ids } : {}
  const res = await apiFetch('/notifications/read', { method: 'POST', body })
  if (typeof res?.unread_count === 'number') {
    unreadCount.value = res.unread_count
  } else if (!Array.isArray(ids) || ids.length === 0) {
    unreadCount.value = 0
  }
  const idSet = new Set(ids)
  items.value = items.value.map((n) => {
    if (idSet.size === 0 || idSet.has(n.id)) {
      return { ...n, is_read: true }
    }
    return n
  })
  return res
}

export function resetNotifications() {
  items.value = []
  unreadCount.value = 0
}

export function useNotifications() {
  return {
    items,
    unreadCount,
    loading,
    fetchNotifications,
    markNotificationsRead,
    resetNotifications,
  }
}
