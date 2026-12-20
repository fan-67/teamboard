import router from '../router'
import { clearAuthState } from '../stores/auth'

function normalizeApiPath(path) {
  if (!path) return '/api'
  if (path.startsWith('/api')) return path
  return path.startsWith('/') ? `/api${path}` : `/api/${path}`
}

function isPlainObject(value) {
  return (
    typeof value === 'object' &&
    value !== null &&
    !(value instanceof FormData) &&
    !(value instanceof Blob) &&
    !(value instanceof URLSearchParams) &&
    !(value instanceof ArrayBuffer)
  )
}

function extractErrorMessage(data) {
  if (!data) return '请求失败'
  if (typeof data.detail === 'string' && data.detail.trim()) {
    return data.detail.trim()
  }
  if (Array.isArray(data.detail) && data.detail.length > 0) {
    const messages = data.detail
      .map((item) => (typeof item === 'string' ? item : item?.msg || ''))
      .filter(Boolean)
    if (messages.length > 0) {
      return messages.join('；')
    }
  }
  if (typeof data.message === 'string' && data.message.trim()) {
    return data.message.trim()
  }
  return '请求失败'
}

export async function apiFetch(path, options = {}) {
  const url = normalizeApiPath(path)
  const headers = {
    Accept: 'application/json',
    ...(options.headers || {}),
  }

  let body = options.body
  if (body !== undefined && body !== null) {
    if (isPlainObject(body)) {
      body = JSON.stringify(body)
    }
    const isFormLike =
      body instanceof FormData ||
      body instanceof URLSearchParams ||
      body instanceof Blob
    if (!isFormLike && !headers['Content-Type'] && !headers['content-type']) {
      headers['Content-Type'] = 'application/json'
    }
  }

  const response = await fetch(url, {
    ...options,
    headers,
    body,
    credentials: 'same-origin',
  })

  let data = null
  const text = await response.text()
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      data = null
    }
  }

  if (response.status === 401) {
    clearAuthState()
    const currentPath =
      typeof window !== 'undefined'
        ? window.location.pathname
        : router.currentRoute.value?.path
    if (currentPath !== '/login') {
      router.replace('/login')
    }
    const err = new Error(extractErrorMessage(data))
    err.status = 401
    err.data = data
    throw err
  }

  if (!response.ok) {
    const err = new Error(extractErrorMessage(data))
    err.status = response.status
    err.data = data
    const retryAfter = response.headers.get('Retry-After')
    if (retryAfter) {
      err.retryAfter = Number(retryAfter) || retryAfter
    }
    throw err
  }

  return data
}
