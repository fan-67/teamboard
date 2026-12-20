import router from '../router'
import { clearAuthState } from '../stores/auth'

const DEFAULT_TIMEOUT_MS = 12000
const RETRY_DELAY_MS = 600
const RETRYABLE_STATUSES = new Set([502, 503, 504])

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

function sleep(ms) {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

function isBrowserOffline() {
  return typeof navigator !== 'undefined' && navigator.onLine === false
}

export async function apiFetch(path, options = {}) {
  const url = normalizeApiPath(path)
  const method = (options.method || 'GET').toUpperCase()
  const timeoutMs = typeof options.timeout === 'number' ? options.timeout : DEFAULT_TIMEOUT_MS
  const maxRetries = method === 'GET' ? (typeof options.retries === 'number' ? options.retries : 1) : 0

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

  const externalSignal = options.signal

  for (let attempt = 0; attempt <= maxRetries; attempt++) {
    if (isBrowserOffline()) {
      const err = new Error('当前网络已断开')
      err.isOffline = true
      throw err
    }

    const controller = new AbortController()
    let timedOut = false
    let onExternalAbort = null

    if (externalSignal) {
      if (externalSignal.aborted) {
        controller.abort(externalSignal.reason)
      } else {
        onExternalAbort = () => controller.abort(externalSignal.reason)
        externalSignal.addEventListener('abort', onExternalAbort, { once: true })
      }
    }

    const timer = timeoutMs > 0
      ? setTimeout(() => {
          timedOut = true
          controller.abort()
        }, timeoutMs)
      : null

    let response
    try {
      const fetchOpts = { ...options }
      delete fetchOpts.timeout
      delete fetchOpts.retries
      response = await fetch(url, {
        ...fetchOpts,
        method,
        headers,
        body,
        credentials: 'same-origin',
        signal: controller.signal,
      })
    } catch (fetchErr) {
      if (timer) clearTimeout(timer)
      if (externalSignal && onExternalAbort) {
        externalSignal.removeEventListener('abort', onExternalAbort)
      }

      if (externalSignal?.aborted && !timedOut) {
        throw fetchErr
      }

      const canRetry = attempt < maxRetries
      if (canRetry && !isBrowserOffline()) {
        await sleep(RETRY_DELAY_MS)
        continue
      }

      if (isBrowserOffline()) {
        const err = new Error('当前网络已断开')
        err.isOffline = true
        throw err
      }
      if (timedOut || fetchErr?.name === 'AbortError') {
        const err = new Error('网络连接超时，请重试')
        err.isTimeout = true
        throw err
      }
      const err = new Error('网络连接异常，请重试')
      err.isNetworkError = true
      throw err
    }

    if (timer) clearTimeout(timer)
    if (externalSignal && onExternalAbort) {
      externalSignal.removeEventListener('abort', onExternalAbort)
    }

    if (RETRYABLE_STATUSES.has(response.status) && attempt < maxRetries) {
      await sleep(RETRY_DELAY_MS)
      continue
    }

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
      if (currentPath !== '/login' && currentPath !== '/setup') {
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
}
