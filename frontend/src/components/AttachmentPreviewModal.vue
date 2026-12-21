<template>
  <Teleport to="body">
    <Transition name="tb-fade">
      <div
        v-if="open"
        class="fixed inset-0 z-[60] bg-black/40 backdrop-blur-[2px]"
        @click="emit('close')"
      />
    </Transition>
    <Transition name="tb-preview-panel">
      <aside
        v-if="open && attachment"
        class="fixed z-[70] flex flex-col shadow-2xl
               inset-2 sm:inset-y-2 sm:left-auto sm:right-2 sm:w-[min(880px,calc(100vw-1rem))]
               rounded-2xl border overflow-hidden"
        style="background: var(--tb-surface-elevated); border-color: var(--tb-border-strong); color: var(--tb-text);"
        role="dialog"
        aria-modal="true"
        :aria-label="t('attachments.previewDialogAria', { name: attachment.filename })"
      >
        <!-- Top Toolbar -->
        <div
          class="flex flex-wrap items-center justify-between gap-2.5 px-4 sm:px-5 py-3.5 border-b shrink-0"
          style="border-color: var(--tb-border); background: var(--tb-bg);"
        >
          <div class="flex items-center gap-2.5 min-w-0 flex-1">
            <div
              class="w-8 h-8 rounded-xl flex items-center justify-center shrink-0"
              style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
            >
              <component :is="fileIcon" class="w-4 h-4" />
            </div>
            <div class="min-w-0">
              <div class="text-sm font-semibold truncate">{{ attachment.filename }}</div>
              <div class="flex items-center gap-2 text-[11px] font-mono" style="color: var(--tb-text-muted);">
                <span>{{ formatBytes(attachment.size_bytes) }}</span>
                <span v-if="attachment.uploader_name">· {{ attachment.uploader_name }}</span>
              </div>
            </div>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <!-- Preview / Edit toggle for .md / .txt -->
            <div
              v-if="isEditableText"
              class="inline-flex p-0.5 rounded-lg border text-xs"
              style="background: var(--tb-surface); border-color: var(--tb-border);"
            >
              <button
                type="button"
                class="inline-flex items-center gap-1 px-2.5 py-1 rounded-md cursor-pointer transition-colors"
                :style="!editMode
                  ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;'
                  : 'color: var(--tb-text-muted);'"
                @click="editMode = false"
              >
                <Eye class="w-3.5 h-3.5" />
                <span>{{ t('attachments.modePreview') }}</span>
              </button>
              <button
                type="button"
                class="inline-flex items-center gap-1 px-2.5 py-1 rounded-md cursor-pointer transition-colors"
                :style="editMode
                  ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;'
                  : 'color: var(--tb-text-muted);'"
                @click="enterEditMode"
              >
                <Pencil class="w-3.5 h-3.5" />
                <span>{{ t('attachments.modeEdit') }}</span>
              </button>
            </div>

            <a
              :href="downloadUrl"
              :download="attachment.filename"
              class="tb-btn-ghost !py-1.5 !px-3 text-xs"
            >
              <Download class="w-3.5 h-3.5" />
              <span>{{ t('attachments.downloadBtn') }}</span>
            </a>

            <button
              type="button"
              class="p-2 rounded-lg cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
              style="color: var(--tb-text-muted);"
              :aria-label="t('attachments.closePreviewAria')"
              @click="emit('close')"
            >
              <X class="w-4 h-4" />
            </button>
          </div>
        </div>

        <!-- Body -->
        <div class="flex-1 overflow-auto p-4 sm:p-5 flex flex-col min-h-0" style="background: var(--tb-surface);">
          <!-- Loading State -->
          <div
            v-if="loading"
            class="flex-1 flex flex-col items-center justify-center gap-2.5 py-16 text-xs"
            style="color: var(--tb-text-muted);"
          >
            <Loader2 class="w-6 h-6 animate-spin" style="color: var(--tb-accent);" />
            <span>{{ t('attachments.loadingPreview') }}</span>
          </div>

          <!-- Error State -->
          <div
            v-else-if="errorMsg"
            class="flex-1 flex flex-col items-center justify-center gap-3 py-12 text-center"
          >
            <div
              class="px-4 py-3 rounded-xl border text-xs max-w-md"
              style="background: var(--tb-danger-soft); border-color: var(--tb-danger); color: var(--tb-danger);"
            >
              {{ errorMsg }}
            </div>
            <div class="flex items-center gap-2">
              <button type="button" class="tb-btn-ghost text-xs" @click="loadPreview">{{ t('attachments.retryBtn') }}</button>
              <a :href="downloadUrl" :download="attachment.filename" class="tb-btn-primary text-xs">
                <Download class="w-3.5 h-3.5" />
                <span>{{ t('attachments.downloadFileBtn') }}</span>
              </a>
            </div>
          </div>

          <!-- Markdown / Plain Text -->
          <template v-else-if="kind === 'markdown' || kind === 'text'">
            <div v-if="editMode" class="flex-1 flex flex-col gap-3 min-h-0">
              <textarea
                v-model="editDraft"
                class="tb-input flex-1 min-h-[320px] font-mono text-xs leading-relaxed resize-none"
                :placeholder="t('attachments.editorPlaceholder')"
              />
              <div class="flex items-center justify-between gap-2 shrink-0">
                <span class="text-[11px]" style="color: var(--tb-text-muted);">
                  {{ isDirty ? t('attachments.unsavedChanges') : t('attachments.syncedState') }}
                </span>
                <div class="flex items-center gap-2">
                  <button
                    type="button"
                    class="tb-btn-ghost text-xs"
                    :disabled="saving || !isDirty"
                    @click="editDraft = textContent"
                  >
                    {{ t('attachments.revertBtn') }}
                  </button>
                  <button
                    type="button"
                    class="tb-btn-primary text-xs"
                    :disabled="saving"
                    @click="saveTextContent"
                  >
                    <Save class="w-3.5 h-3.5" />
                    <span>{{ saving ? t('attachments.savingBtn') : t('attachments.saveChangesBtn') }}</span>
                  </button>
                </div>
              </div>
            </div>

            <div
              v-else-if="kind === 'markdown'"
              class="rounded-xl border p-4 sm:p-6 overflow-y-auto"
              style="background: var(--tb-bg); border-color: var(--tb-border);"
            >
              <MarkdownBlock :content="textContent" :empty-text="t('attachments.emptyMarkdown')" />
            </div>

            <pre
              v-else
              class="flex-1 rounded-xl border p-4 font-mono text-xs leading-relaxed whitespace-pre-wrap break-words overflow-auto"
              style="background: var(--tb-bg); border-color: var(--tb-border); color: var(--tb-text);"
            >{{ textContent || t('attachments.emptyTextFile') }}</pre>
          </template>

          <!-- Image -->
          <div
            v-else-if="kind === 'image'"
            class="flex-1 flex items-center justify-center rounded-xl border p-4 overflow-auto"
            style="background: var(--tb-bg); border-color: var(--tb-border);"
          >
            <img
              :src="inlineUrl"
              :alt="attachment.filename"
              class="max-w-full max-h-full object-contain rounded-lg shadow-sm"
              @error="onImageError"
            />
          </div>

          <!-- PDF -->
          <iframe
            v-else-if="kind === 'pdf'"
            :src="inlineUrl"
            :title="attachment.filename"
            class="w-full flex-1 min-h-[480px] rounded-lg border"
            style="border-color: var(--tb-border); background: #ffffff;"
          />

          <!-- DOCX (lazy-loaded) -->
          <div
            v-else-if="kind === 'docx'"
            class="flex-1 rounded-xl border overflow-auto p-3 sm:p-4"
            style="background: var(--tb-bg); border-color: var(--tb-border);"
          >
            <div ref="docxContainerRef" class="tb-docx-host min-h-full" />
          </div>

          <!-- XLSX / CSV (lazy-loaded) -->
          <div v-else-if="kind === 'spreadsheet'" class="flex-1 flex flex-col gap-3 min-h-0">
            <div v-if="sheetNames.length > 1" class="flex flex-wrap items-center gap-1.5 shrink-0">
              <button
                v-for="name in sheetNames"
                :key="name"
                type="button"
                class="px-2.5 py-1 rounded-lg border text-xs cursor-pointer transition-colors"
                :style="activeSheet === name
                  ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent); color: var(--tb-accent-text); font-weight: 500;'
                  : 'background: var(--tb-bg); border-color: var(--tb-border); color: var(--tb-text-secondary);'"
                @click="selectSheet(name)"
              >
                {{ name }}
              </button>
            </div>

            <div
              v-if="sheetTruncated"
              class="px-3 py-2 rounded-lg border text-xs shrink-0"
              style="background: var(--tb-warning-soft); border-color: var(--tb-warning); color: var(--tb-warning);"
            >
              {{ t('attachments.sheetTruncatedNotice', { max: MAX_SHEET_ROWS, total: sheetTotalRows }) }}
            </div>

            <div
              v-if="sheetRows.length === 0"
              class="flex-1 flex items-center justify-center rounded-xl border py-12 text-xs"
              style="background: var(--tb-bg); border-color: var(--tb-border); color: var(--tb-text-muted);"
            >
              {{ t('attachments.emptySheet') }}
            </div>

            <div
              v-else
              class="flex-1 overflow-auto rounded-xl border"
              style="border-color: var(--tb-border); background: var(--tb-bg);"
            >
              <table class="w-full border-collapse text-xs">
                <thead class="sticky top-0 z-10" style="background: var(--tb-subtle);">
                  <tr>
                    <th
                      class="px-2.5 py-2 border-b border-r text-center font-mono w-10"
                      style="border-color: var(--tb-border); color: var(--tb-text-muted);"
                    >
                      #
                    </th>
                    <th
                      v-for="(cell, ci) in sheetHeaderRow"
                      :key="ci"
                      class="px-3 py-2 border-b border-r text-left font-semibold whitespace-nowrap"
                      style="border-color: var(--tb-border); color: var(--tb-text-secondary);"
                    >
                      {{ cell === '' ? t('attachments.columnFallback', { index: ci + 1 }) : cell }}
                    </th>
                  </tr>
                </thead>
                <tbody>
                  <tr
                    v-for="(row, ri) in sheetBodyRows"
                    :key="ri"
                    class="hover:bg-[var(--tb-hover)]"
                  >
                    <td
                      class="px-2.5 py-1.5 border-b border-r text-center font-mono"
                      style="border-color: var(--tb-border); color: var(--tb-text-muted);"
                    >
                      {{ ri + 2 }}
                    </td>
                    <td
                      v-for="ci in sheetColCount"
                      :key="ci"
                      class="px-3 py-1.5 border-b border-r whitespace-pre-wrap break-words max-w-[280px]"
                      style="border-color: var(--tb-border); color: var(--tb-text);"
                    >
                      {{ row[ci - 1] ?? '' }}
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>

          <!-- Fallback Card for PPTX / ZIP / Other -->
          <div
            v-else
            class="flex-1 flex flex-col items-center justify-center gap-4 rounded-xl border p-8 text-center"
            style="background: var(--tb-bg); border-color: var(--tb-border);"
          >
            <div
              class="w-14 h-14 rounded-2xl flex items-center justify-center"
              style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
            >
              <component :is="fileIcon" class="w-7 h-7" />
            </div>
            <div class="space-y-1 max-w-md">
              <div class="text-sm font-semibold break-all">{{ attachment.filename }}</div>
              <div class="text-xs" style="color: var(--tb-text-muted);">
                {{ formatBytes(attachment.size_bytes) }}
                <span v-if="attachment.mime_type"> · {{ attachment.mime_type }}</span>
              </div>
              <p class="text-xs pt-2" style="color: var(--tb-text-secondary);">
                {{ t('attachments.unsupportedPreview') }}
              </p>
            </div>
            <a :href="downloadUrl" :download="attachment.filename" class="tb-btn-primary text-xs">
              <Download class="w-4 h-4" />
              <span>{{ t('attachments.downloadFileBtn') }}</span>
            </a>
          </div>
        </div>
      </aside>
    </Transition>
  </Teleport>
</template>

<script setup>
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  X,
  Download,
  Eye,
  Pencil,
  Save,
  Loader2,
  FileText,
  FileSpreadsheet,
  Image as ImageIcon,
  FileArchive,
  File,
} from 'lucide-vue-next'
import MarkdownBlock from './MarkdownBlock.vue'
import { apiFetch } from '../api/http'
import { clearAuthState, useAuth } from '../stores/auth'

const MAX_SHEET_ROWS = 500

const props = defineProps({
  open: { type: Boolean, default: false },
  attachment: { type: Object, default: null },
})

const emit = defineEmits(['close', 'updated'])

const { t } = useI18n()
const router = useRouter()
const { showToast } = useAuth()

const loading = ref(false)
const errorMsg = ref('')
const editMode = ref(false)
const textContent = ref('')
const editDraft = ref('')
const saving = ref(false)

const docxContainerRef = ref(null)

// Spreadsheet state
let cachedExcelBlob = null
let cachedExcelMod = null
const sheetNames = ref([])
const activeSheet = ref('')
const sheetRows = ref([])
const sheetTotalRows = ref(0)
const sheetTruncated = ref(false)

let activeReqId = 0

function getExtension(filename) {
  if (!filename || typeof filename !== 'string') return ''
  const idx = filename.lastIndexOf('.')
  return idx >= 0 ? filename.slice(idx + 1).toLowerCase() : ''
}

const ext = computed(() => getExtension(props.attachment?.filename))

const kind = computed(() => {
  const e = ext.value
  if (e === 'md' || e === 'markdown') return 'markdown'
  if (e === 'txt') return 'text'
  if (['png', 'jpg', 'jpeg', 'gif', 'webp'].includes(e)) return 'image'
  if (e === 'pdf') return 'pdf'
  if (e === 'docx') return 'docx'
  if (['xlsx', 'xls', 'csv'].includes(e)) return 'spreadsheet'
  return 'other'
})

const isEditableText = computed(() => kind.value === 'markdown' || kind.value === 'text')
const isDirty = computed(() => editDraft.value !== textContent.value)

const fileIcon = computed(() => {
  if (kind.value === 'image') return ImageIcon
  if (kind.value === 'spreadsheet') return FileSpreadsheet
  if (['zip', 'rar', '7z', 'tar', 'gz'].includes(ext.value)) return FileArchive
  if (['md', 'markdown', 'txt', 'pdf', 'docx', 'doc'].includes(ext.value)) return FileText
  return File
})

const downloadUrl = computed(() =>
  props.attachment?.id ? `/api/attachments/${props.attachment.id}/download` : '#',
)
const inlineUrl = computed(() =>
  props.attachment?.id ? `/api/attachments/${props.attachment.id}/download?inline=1` : '#',
)

const sheetColCount = computed(() => {
  if (sheetRows.value.length === 0) return 0
  return sheetRows.value.reduce((max, r) => Math.max(max, Array.isArray(r) ? r.length : 0), 0)
})

const sheetHeaderRow = computed(() => {
  const first = sheetRows.value[0] || []
  const count = sheetColCount.value
  const out = []
  for (let i = 0; i < count; i++) {
    out.push(first[i] ?? '')
  }
  return out
})

const sheetBodyRows = computed(() => sheetRows.value.slice(1))

function formatBytes(bytes) {
  const n = Number(bytes || 0)
  if (!Number.isFinite(n) || n <= 0) return '0 B'
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${(n / (1024 * 1024)).toFixed(2)} MB`
}

function handleUnauthorized() {
  clearAuthState()
  if (router.currentRoute.value?.path !== '/login') {
    router.replace('/login')
  }
}

async function fetchAttachmentResponse(url) {
  const res = await fetch(url, { credentials: 'same-origin' })
  if (res.status === 401) {
    handleUnauthorized()
    throw new Error(t('attachments.authExpired'))
  }
  if (!res.ok) {
    let msg = t('attachments.loadFailed')
    try {
      const text = await res.text()
      if (text) {
        const data = JSON.parse(text)
        msg = data?.detail || data?.message || msg
      }
    } catch {
      // ignore
    }
    throw new Error(msg)
  }
  return res
}

function parseCSVRows(text) {
  const clean = text.replace(/^\uFEFF/, '')
  const rows = []
  let row = []
  let cell = ''
  let inQuotes = false
  for (let i = 0; i < clean.length; i++) {
    const ch = clean[i]
    if (inQuotes) {
      if (ch === '"' && clean[i + 1] === '"') {
        cell += '"'
        i++
      } else if (ch === '"') {
        inQuotes = false
      } else {
        cell += ch
      }
    } else if (ch === '"') {
      inQuotes = true
    } else if (ch === ',') {
      row.push(cell)
      cell = ''
    } else if (ch === '\r') {
      if (clean[i + 1] === '\n') i++
      row.push(cell)
      rows.push(row)
      row = []
      cell = ''
    } else if (ch === '\n') {
      row.push(cell)
      rows.push(row)
      row = []
      cell = ''
    } else {
      cell += ch
    }
  }
  if (cell !== '' || row.length > 0) {
    row.push(cell)
    rows.push(row)
  }
  return rows
}

function formatCellValue(v) {
  if (v === null || v === undefined) return ''
  if (v instanceof Date) return Number.isNaN(v.getTime()) ? '' : v.toISOString().slice(0, 10)
  return String(v)
}

function setSheetRows(allRows) {
  sheetTotalRows.value = allRows.length
  if (allRows.length > MAX_SHEET_ROWS) {
    sheetRows.value = allRows.slice(0, MAX_SHEET_ROWS)
    sheetTruncated.value = true
  } else {
    sheetRows.value = allRows
    sheetTruncated.value = false
  }
}

async function applySheet(name) {
  if (!cachedExcelBlob || !cachedExcelMod) return
  activeSheet.value = name
  const readXlsxFile = cachedExcelMod.default || cachedExcelMod
  const rawRows = await readXlsxFile(cachedExcelBlob, { sheet: name })
  setSheetRows((rawRows || []).map((r) => (Array.isArray(r) ? r.map(formatCellValue) : [])))
}

async function selectSheet(name) {
  try {
    loading.value = true
    await applySheet(name)
  } catch (err) {
    errorMsg.value = err?.message || t('attachments.sheetLoadError')
  } finally {
    loading.value = false
  }
}

async function loadPreview() {
  if (!props.open || !props.attachment?.id) return
  const reqId = ++activeReqId
  errorMsg.value = ''
  editMode.value = false
  cachedExcelBlob = null
  sheetNames.value = []
  activeSheet.value = ''
  sheetRows.value = []
  sheetTotalRows.value = 0
  sheetTruncated.value = false

  if (kind.value === 'image' || kind.value === 'pdf' || kind.value === 'other') {
    loading.value = false
    return
  }

  loading.value = true
  try {
    if (kind.value === 'markdown' || kind.value === 'text') {
      const res = await fetchAttachmentResponse(inlineUrl.value)
      const text = await res.text()
      if (reqId !== activeReqId) return
      textContent.value = text
      editDraft.value = text
      return
    }

    if (kind.value === 'docx') {
      const [res, docxMod] = await Promise.all([
        fetchAttachmentResponse(inlineUrl.value),
        import('docx-preview'),
      ])
      const buffer = await res.arrayBuffer()
      if (reqId !== activeReqId) return
      loading.value = false
      await nextTick()
      if (reqId !== activeReqId || !docxContainerRef.value) return
      docxContainerRef.value.innerHTML = ''
      await docxMod.renderAsync(buffer, docxContainerRef.value, null, {
        className: 'tb-docx',
        inWrapper: true,
        ignoreWidth: false,
      })
      return
    }

    if (kind.value === 'spreadsheet') {
      if (ext.value === 'csv') {
        const res = await fetchAttachmentResponse(inlineUrl.value)
        const buffer = await res.arrayBuffer()
        if (reqId !== activeReqId) return
        const csvText = new TextDecoder('utf-8').decode(buffer)
        sheetNames.value = ['CSV']
        activeSheet.value = 'CSV'
        setSheetRows(parseCSVRows(csvText))
        return
      }
      const [res, excelMod] = await Promise.all([
        fetchAttachmentResponse(inlineUrl.value),
        import('read-excel-file/browser'),
      ])
      const blob = await res.blob()
      if (reqId !== activeReqId) return
      cachedExcelBlob = blob
      cachedExcelMod = excelMod
      const readSheetNames = excelMod.readSheetNames
      const names = typeof readSheetNames === 'function' ? await readSheetNames(blob) : ['Sheet1']
      if (reqId !== activeReqId) return
      sheetNames.value = Array.isArray(names) && names.length > 0 ? names : ['Sheet1']
      await applySheet(sheetNames.value[0])
      return
    }
  } catch (err) {
    if (reqId === activeReqId) {
      errorMsg.value = err?.message || t('attachments.previewFailed')
    }
  } finally {
    if (reqId === activeReqId) {
      loading.value = false
    }
  }
}

function enterEditMode() {
  editDraft.value = textContent.value
  editMode.value = true
}

async function saveTextContent() {
  if (!props.attachment?.id || saving.value) return
  saving.value = true
  try {
    const data = await apiFetch(`/attachments/${props.attachment.id}/content`, {
      method: 'PUT',
      body: { content: editDraft.value },
    })
    textContent.value = editDraft.value
    const updatedAtt = data?.attachment || {
      ...props.attachment,
      size_bytes: new Blob([editDraft.value]).size,
    }
    emit('updated', updatedAtt)
    showToast(t('attachments.saveContentSuccess'), 'success')
    editMode.value = false
  } catch (err) {
    showToast(err?.message || t('attachments.saveContentError'), 'error')
  } finally {
    saving.value = false
  }
}

function onImageError() {
  errorMsg.value = t('attachments.imageLoadError')
}

watch(
  () => [props.open, props.attachment?.id],
  ([isOpen]) => {
    if (isOpen) {
      loadPreview()
    } else {
      activeReqId++
      cachedWorkbook = null
      editMode.value = false
      errorMsg.value = ''
    }
  },
  { immediate: true },
)

function onKey(e) {
  if (e.key === 'Escape' && props.open) {
    e.stopImmediatePropagation()
    emit('close')
  }
}

onMounted(() => window.addEventListener('keydown', onKey, true))
onUnmounted(() => window.removeEventListener('keydown', onKey, true))
</script>

<style scoped>
.tb-fade-enter-active, .tb-fade-leave-active { transition: opacity 180ms ease; }
.tb-fade-enter-from, .tb-fade-leave-to { opacity: 0; }

.tb-preview-panel-enter-active,
.tb-preview-panel-leave-active {
  transition: transform 220ms cubic-bezier(0.22, 1, 0.36, 1), opacity 180ms ease;
}
.tb-preview-panel-enter-from,
.tb-preview-panel-leave-to {
  transform: translateX(28px);
  opacity: 0;
}

.tb-docx-host :deep(.tb-docx-wrapper) {
  background: transparent;
  padding: 0;
}

.tb-docx-host :deep(section.tb-docx) {
  margin: 0 auto 1rem auto;
  box-shadow: 0 2px 10px rgba(15, 23, 42, 0.08);
  border-radius: 0.375rem;
}
</style>
