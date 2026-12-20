import { ref } from 'vue'

const isOnline = ref(typeof navigator !== 'undefined' ? navigator.onLine : true)
const sseState = ref(isOnline.value ? 'connected' : 'offline') // 'connected' | 'reconnecting' | 'offline'

const listeners = new Set()
let source = null
let active = false
let reconnectTimer = null
let networkBound = false

function emitEvent(payload) {
  for (const fn of Array.from(listeners)) {
    try {
      fn(payload)
    } catch {
      // isolate subscriber errors
    }
  }
}

function clearReconnectTimer() {
  if (reconnectTimer) {
    clearTimeout(reconnectTimer)
    reconnectTimer = null
  }
}

function closeSource() {
  clearReconnectTimer()
  if (source) {
    source.onopen = null
    source.onerror = null
    source.close()
    source = null
  }
}

function openSource() {
  if (!active || typeof EventSource === 'undefined') return
  if (!isOnline.value) {
    sseState.value = 'offline'
    return
  }
  if (source && source.readyState !== EventSource.CLOSED) {
    return
  }
  closeSource()

  const es = new EventSource('/api/events', { withCredentials: true })
  source = es

  es.onopen = () => {
    clearReconnectTimer()
    sseState.value = 'connected'
  }

  es.addEventListener('teamboard', (e) => {
    if (!e?.data) return
    try {
      const parsed = JSON.parse(e.data)
      emitEvent(parsed)
    } catch {
      // ignore malformed frames
    }
  })

  es.onerror = () => {
    if (!active) return
    if (!isOnline.value) {
      sseState.value = 'offline'
      closeSource()
      return
    }
    sseState.value = 'reconnecting'
    if (es.readyState === EventSource.CLOSED) {
      closeSource()
      reconnectTimer = setTimeout(() => {
        if (active && isOnline.value) openSource()
      }, 3000)
    }
  }
}

function handleOnline() {
  isOnline.value = true
  if (active) {
    sseState.value = 'reconnecting'
    openSource()
  } else {
    sseState.value = 'connected'
  }
}

function handleOffline() {
  isOnline.value = false
  sseState.value = 'offline'
  closeSource()
}

function bindNetworkListeners() {
  if (networkBound || typeof window === 'undefined') return
  networkBound = true
  window.addEventListener('online', handleOnline)
  window.addEventListener('offline', handleOffline)
}

export function connectRealtime() {
  bindNetworkListeners()
  active = true
  isOnline.value = typeof navigator !== 'undefined' ? navigator.onLine : true
  if (!isOnline.value) {
    sseState.value = 'offline'
    return
  }
  openSource()
}

export function disconnectRealtime() {
  active = false
  closeSource()
  sseState.value = isOnline.value ? 'connected' : 'offline'
}

export function onRealtimeEvent(fn) {
  if (typeof fn !== 'function') return () => {}
  listeners.add(fn)
  return () => listeners.delete(fn)
}

export function useRealtime() {
  bindNetworkListeners()
  return {
    isOnline,
    sseState,
    connect: connectRealtime,
    disconnect: disconnectRealtime,
    onEvent: onRealtimeEvent,
  }
}
