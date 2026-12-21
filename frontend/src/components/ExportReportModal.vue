<template>
  <Teleport to="body">
    <Transition name="tb-fade">
      <div
        v-if="open"
        class="fixed inset-0 z-50 flex items-end sm:items-center justify-center sm:p-4 bg-black/35 backdrop-blur-[2px]"
        @mousedown.self="$emit('close')"
      >
        <div
          class="w-full sm:max-w-2xl max-h-[92vh] flex flex-col rounded-t-2xl sm:rounded-2xl border shadow-2xl overflow-hidden"
          style="background: var(--tb-surface-elevated); border-color: var(--tb-border-strong); color: var(--tb-text);"
          role="dialog"
          aria-modal="true"
          :aria-label="t('exportReport.dialogLabel')"
        >
          <!-- Header -->
          <div
            class="flex items-center justify-between gap-3 px-5 sm:px-6 py-4 border-b shrink-0"
            style="border-color: var(--tb-border);"
          >
            <div class="flex items-center gap-2.5 min-w-0">
              <div
                class="w-8 h-8 rounded-xl flex items-center justify-center shrink-0"
                style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
              >
                <FileText class="w-4 h-4" />
              </div>
              <div class="min-w-0">
                <h2 class="text-[15px] font-semibold truncate">{{ t('exportReport.title') }}</h2>
                <p class="text-xs truncate" style="color: var(--tb-text-muted);">{{ t('exportReport.subtitle') }}</p>
              </div>
            </div>
            <button
              type="button"
              class="p-2 rounded-lg cursor-pointer transition-colors hover:bg-[var(--tb-subtle)] shrink-0"
              style="color: var(--tb-text-muted);"
              :aria-label="t('exportReport.closeAria')"
              @click="$emit('close')"
            >
              <X class="w-4 h-4" />
            </button>
          </div>

          <!-- Filters -->
          <div
            class="px-5 sm:px-6 py-3.5 border-b flex flex-col sm:flex-row sm:items-center justify-between gap-3 shrink-0"
            style="background: var(--tb-bg); border-color: var(--tb-border);"
          >
            <div class="flex items-center gap-2 min-w-0">
              <label class="text-xs font-medium shrink-0" style="color: var(--tb-text-secondary);">{{ t('exportReport.scopeLabel') }}</label>
              <select v-model.number="scopeProjectId" class="tb-input !py-1.5 !px-2.5 text-xs sm:!w-52">
                <option :value="0">{{ t('exportReport.allProjects') }}</option>
                <option v-for="p in scopeOptions" :key="p.id" :value="p.id">
                  {{ p.name }}（{{ p.key_code }}）
                </option>
              </select>
            </div>

            <div class="flex items-center justify-between sm:justify-end gap-2">
              <span class="text-xs font-medium shrink-0" style="color: var(--tb-text-secondary);">{{ t('exportReport.periodLabel') }}</span>
              <div
                class="inline-flex p-0.5 rounded-lg border text-xs"
                style="background: var(--tb-surface); border-color: var(--tb-border);"
              >
                <button
                  v-for="opt in dayOptions"
                  :key="opt.value"
                  type="button"
                  class="px-2.5 py-1 rounded-md cursor-pointer transition-colors whitespace-nowrap"
                  :style="days === opt.value
                    ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;'
                    : 'color: var(--tb-text-muted);'"
                  @click="days = opt.value"
                >
                  {{ opt.label }}
                </button>
              </div>
            </div>
          </div>

          <!-- Preview Body -->
          <div class="flex-1 overflow-y-auto p-5 sm:p-6 space-y-3 min-h-[240px]">
            <div class="flex items-center justify-between text-xs">
              <span class="font-medium" style="color: var(--tb-text-secondary);">{{ t('exportReport.previewTitle') }}</span>
              <button
                type="button"
                class="inline-flex items-center gap-1 cursor-pointer hover:opacity-80 transition-opacity disabled:opacity-40"
                style="color: var(--tb-text-muted);"
                :disabled="loading"
                @click="loadPreview"
              >
                <RefreshCw class="w-3 h-3" :class="loading ? 'animate-spin' : ''" />
                <span>{{ t('exportReport.refreshBtn') }}</span>
              </button>
            </div>

            <div
              v-if="loading && !markdownText"
              class="rounded-xl border py-14 text-center text-xs"
              style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-muted);"
            >
              {{ t('exportReport.generatingPreview') }}
            </div>

            <div
              v-else-if="errorMsg"
              class="rounded-xl border p-4 text-xs flex items-center justify-between gap-3"
              style="background: var(--tb-danger-soft); border-color: var(--tb-danger); color: var(--tb-danger);"
            >
              <span>{{ errorMsg }}</span>
              <button type="button" class="underline cursor-pointer shrink-0" @click="loadPreview">{{ t('exportReport.retryBtn') }}</button>
            </div>

            <pre
              v-else
              class="rounded-xl border p-4 font-mono text-[12px] leading-relaxed whitespace-pre-wrap break-words max-h-[44vh] overflow-y-auto select-all"
              style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text);"
            >{{ markdownText }}</pre>
          </div>

          <!-- Footer Actions -->
          <div
            class="px-5 sm:px-6 py-4 border-t shrink-0 flex flex-wrap items-center justify-between gap-2.5 safe-bottom"
            style="background: var(--tb-bg); border-color: var(--tb-border);"
          >
            <div class="flex flex-wrap items-center gap-2">
              <button
                type="button"
                class="tb-btn-ghost text-xs"
                :disabled="downloading === 'md'"
                @click="downloadFile('md')"
              >
                <Download class="w-3.5 h-3.5" />
                <span>{{ downloading === 'md' ? t('exportReport.exportingBtn') : t('exportReport.downloadMdBtn') }}</span>
              </button>
              <button
                type="button"
                class="tb-btn-ghost text-xs"
                :disabled="downloading === 'csv'"
                @click="downloadFile('csv')"
              >
                <FileSpreadsheet class="w-3.5 h-3.5" />
                <span>{{ downloading === 'csv' ? t('exportReport.exportingBtn') : t('exportReport.downloadCsvBtn') }}</span>
              </button>
            </div>

            <button
              type="button"
              class="tb-btn-primary text-xs ml-auto"
              :disabled="loading || !markdownText"
              @click="copyMarkdown"
            >
              <Check v-if="copied" class="w-3.5 h-3.5" />
              <Copy v-else class="w-3.5 h-3.5" />
              <span>{{ copied ? t('exportReport.copiedBtn') : t('exportReport.copyMdBtn') }}</span>
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { X, Copy, Check, Download, FileText, FileSpreadsheet, RefreshCw } from 'lucide-vue-next'
import { clearAuthState, useAuth } from '../stores/auth'
import { useProjects } from '../stores/projects'

const props = defineProps({
  open: { type: Boolean, default: false },
})
const emit = defineEmits(['close'])

const { t } = useI18n()
const router = useRouter()
const { showToast } = useAuth()
const { projects, visibleProjects, activeProjectId, fetchProjects } = useProjects()

const dayOptions = computed(() => [
  { value: 7, label: t('exportReport.last7Days') },
  { value: 14, label: t('exportReport.last14Days') },
  { value: 30, label: t('exportReport.last30Days') },
])

const scopeProjectId = ref(0)
const days = ref(7)
const markdownText = ref('')
const loading = ref(false)
const errorMsg = ref('')
const copied = ref(false)
const downloading = ref('')

let copyTimer = null
let previewReqId = 0

const scopeOptions = computed(() => {
  const list = visibleProjects.value
  if (
    scopeProjectId.value > 0 &&
    !list.some((p) => p.id === scopeProjectId.value)
  ) {
    const fallback = projects.value.find((p) => p.id === scopeProjectId.value)
    if (fallback) return [fallback, ...list]
  }
  return list
})

async function extractFetchError(response) {
  try {
    const text = await response.text()
    if (text) {
      const data = JSON.parse(text)
      if (typeof data?.detail === 'string' && data.detail.trim()) return data.detail.trim()
      if (typeof data?.message === 'string' && data.message.trim()) return data.message.trim()
    }
  } catch {
    // ignore parse error
  }
  return t('exportReport.exportFailed')
}

function handleUnauthorized() {
  clearAuthState()
  if (router.currentRoute.value?.path !== '/login') {
    router.replace('/login')
  }
}

async function loadPreview() {
  if (!props.open) return
  const reqId = ++previewReqId
  loading.value = true
  errorMsg.value = ''
  try {
    const url = `/api/export/markdown?project_id=${encodeURIComponent(scopeProjectId.value)}&days=${encodeURIComponent(days.value)}&preview=1`
    const res = await fetch(url, { credentials: 'same-origin' })
    if (reqId !== previewReqId) return
    if (res.status === 401) {
      handleUnauthorized()
      return
    }
    if (!res.ok) {
      errorMsg.value = await extractFetchError(res)
      return
    }
    markdownText.value = await res.text()
  } catch {
    if (reqId === previewReqId) {
      errorMsg.value = t('exportReport.previewLoadError')
    }
  } finally {
    if (reqId === previewReqId) {
      loading.value = false
    }
  }
}

async function copyMarkdown() {
  if (!markdownText.value) return
  try {
    if (navigator.clipboard?.writeText) {
      await navigator.clipboard.writeText(markdownText.value)
    } else {
      const ta = document.createElement('textarea')
      ta.value = markdownText.value
      ta.setAttribute('readonly', '')
      ta.style.position = 'fixed'
      ta.style.opacity = '0'
      document.body.appendChild(ta)
      ta.select()
      document.execCommand('copy')
      document.body.removeChild(ta)
    }
    copied.value = true
    if (copyTimer) clearTimeout(copyTimer)
    copyTimer = setTimeout(() => {
      copied.value = false
      copyTimer = null
    }, 2000)
    showToast(t('exportReport.copySuccess'), 'success')
  } catch {
    showToast(t('exportReport.copyError'), 'error')
  }
}

function parseDownloadFilename(header, fallback) {
  if (!header) return fallback
  const match = header.match(/filename="?([^";]+)"?/i)
  return match?.[1] ? match[1].trim() : fallback
}

async function downloadFile(kind) {
  downloading.value = kind
  const today = new Date().toISOString().slice(0, 10)
  const isCsv = kind === 'csv'
  const url = isCsv
    ? `/api/export/csv?project_id=${encodeURIComponent(scopeProjectId.value)}`
    : `/api/export/markdown?project_id=${encodeURIComponent(scopeProjectId.value)}&days=${encodeURIComponent(days.value)}`
  const fallbackName = isCsv
    ? `teamboard-tasks-${today}.csv`
    : `teamboard-report-${today}.md`

  try {
    const res = await fetch(url, { credentials: 'same-origin' })
    if (res.status === 401) {
      handleUnauthorized()
      return
    }
    if (!res.ok) {
      showToast(await extractFetchError(res), 'error')
      return
    }
    const blob = await res.blob()
    const filename = parseDownloadFilename(res.headers.get('Content-Disposition'), fallbackName)
    const objectUrl = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = objectUrl
    a.download = filename
    document.body.appendChild(a)
    a.click()
    document.body.removeChild(a)
    URL.revokeObjectURL(objectUrl)
    showToast(isCsv ? t('exportReport.csvStarted') : t('exportReport.mdStarted'), 'success')
  } catch {
    showToast(t('exportReport.downloadError'), 'error')
  } finally {
    downloading.value = ''
  }
}

watch(
  () => props.open,
  async (isOpen) => {
    if (!isOpen) return
    copied.value = false
    scopeProjectId.value = activeProjectId.value || 0
    if (projects.value.length === 0) {
      fetchProjects()
    }
    await loadPreview()
  },
)

watch([scopeProjectId, days], () => {
  if (props.open) {
    loadPreview()
  }
})

function onKey(e) {
  if (e.key === 'Escape' && props.open) {
    emit('close')
  }
}

onMounted(() => window.addEventListener('keydown', onKey))
onUnmounted(() => {
  window.removeEventListener('keydown', onKey)
  if (copyTimer) clearTimeout(copyTimer)
})
</script>

<style scoped>
.tb-fade-enter-active, .tb-fade-leave-active { transition: opacity 180ms ease; }
.tb-fade-enter-from, .tb-fade-leave-to { opacity: 0; }
</style>
