<template>
  <div class="pt-4 border-t space-y-3" style="border-color: var(--tb-border);">
    <!-- Header -->
    <div class="flex items-center justify-between text-xs">
      <div class="flex items-center gap-1.5 font-semibold" style="color: var(--tb-text-secondary);">
        <Paperclip class="w-3.5 h-3.5" />
        <span>附件资料</span>
      </div>
      <span class="font-mono tabular-nums" style="color: var(--tb-text-muted);">{{ attachments.length }}</span>
    </div>

    <!-- Dropzone / Click-to-upload -->
    <div
      class="rounded-xl border border-dashed px-3.5 py-3 text-center transition-colors cursor-pointer select-none"
      :style="dragOver
        ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent);'
        : 'background: var(--tb-subtle); border-color: var(--tb-border-strong);'"
      @click="triggerFilePicker"
      @dragover.prevent="dragOver = true"
      @dragleave.prevent="dragOver = false"
      @drop.prevent="onDropFiles"
    >
      <input
        ref="fileInputRef"
        type="file"
        multiple
        accept=".md,.txt,.pdf,.png,.jpg,.jpeg,.gif,.webp,.docx,.xlsx,.csv,.pptx,.zip"
        class="hidden"
        @change="onFileSelected"
      />
      <div class="flex flex-col items-center gap-1">
        <div class="flex items-center gap-1.5 text-xs font-medium" style="color: var(--tb-text-secondary);">
          <UploadCloud class="w-4 h-4" style="color: var(--tb-accent);" />
          <span>{{ uploading ? uploadStatusText : '点击或拖拽文件到此处上传' }}</span>
        </div>
        <div class="text-[11px]" style="color: var(--tb-text-muted);">
          支持图片、PDF、Word/Excel/PPT、Markdown、TXT、压缩包 · 单文件最大 {{ maxUploadMb }} MB
        </div>
      </div>

      <!-- Upload Progress Bar -->
      <div v-if="uploading" class="mt-2.5 space-y-1">
        <div class="h-1.5 w-full rounded-full overflow-hidden" style="background: var(--tb-surface);">
          <div
            class="h-full rounded-full transition-all duration-300"
            :style="`width: ${uploadPercent}%; background: var(--tb-accent);`"
          />
        </div>
      </div>
    </div>

    <!-- Error Notice -->
    <p
      v-if="errorMsg"
      class="text-xs px-2.5 py-1.5 rounded-lg"
      style="background: var(--tb-danger-soft); color: var(--tb-danger);"
    >
      {{ errorMsg }}
    </p>

    <!-- Attachment List -->
    <div v-if="loading && attachments.length === 0" class="text-xs py-1.5" style="color: var(--tb-text-muted);">
      加载附件列表…
    </div>
    <div v-else-if="attachments.length === 0" class="text-xs py-1.5" style="color: var(--tb-text-muted);">
      暂无附件，可上传文档、表格或截图协作。
    </div>
    <div v-else class="space-y-1.5">
      <div
        v-for="item in attachments"
        :key="item.id"
        class="flex items-center justify-between gap-2 px-2.5 py-2 rounded-xl border text-xs transition-colors"
        style="background: var(--tb-surface); border-color: var(--tb-border);"
      >
        <div class="flex items-center gap-2.5 min-w-0 flex-1">
          <div
            class="w-7 h-7 rounded-lg flex items-center justify-center shrink-0"
            style="background: var(--tb-subtle); color: var(--tb-accent-text);"
          >
            <component :is="iconForFile(item.filename)" class="w-3.5 h-3.5" />
          </div>
          <div class="min-w-0 flex-1">
            <button
              v-if="isPreviewable(item.filename)"
              type="button"
              class="font-medium truncate block max-w-full text-left cursor-pointer hover:underline"
              style="color: var(--tb-text);"
              :title="item.filename"
              @click="openPreview(item)"
            >
              {{ item.filename }}
            </button>
            <div v-else class="font-medium truncate" :title="item.filename">
              {{ item.filename }}
            </div>
            <div class="flex items-center gap-1.5 text-[11px] truncate" style="color: var(--tb-text-muted);">
              <span class="font-mono">{{ formatBytes(item.size_bytes) }}</span>
              <span v-if="item.uploader_name">· {{ item.uploader_name }}</span>
            </div>
          </div>
        </div>

        <div class="flex items-center gap-1 shrink-0">
          <button
            v-if="isPreviewable(item.filename)"
            type="button"
            class="inline-flex items-center gap-1 px-2 py-1 rounded-md cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
            style="color: var(--tb-accent-text);"
            title="在线预览"
            @click="openPreview(item)"
          >
            <Eye class="w-3.5 h-3.5" />
            <span>预览</span>
          </button>

          <a
            :href="`/api/attachments/${item.id}/download`"
            :download="item.filename"
            class="inline-flex items-center gap-1 px-2 py-1 rounded-md transition-colors hover:bg-[var(--tb-subtle)]"
            style="color: var(--tb-text-secondary);"
            title="下载附件"
          >
            <Download class="w-3.5 h-3.5" />
            <span>下载</span>
          </a>

          <button
            v-if="canDelete(item)"
            type="button"
            class="p-1.5 rounded-md cursor-pointer transition-colors hover:bg-[var(--tb-danger-soft)]"
            style="color: var(--tb-text-muted);"
            title="删除附件"
            @click="deleteAttachment(item)"
          >
            <Trash2 class="w-3.5 h-3.5" />
          </button>
        </div>
      </div>
    </div>

    <AttachmentPreviewModal
      :open="previewOpen"
      :attachment="previewItem"
      @close="previewOpen = false"
      @updated="onAttachmentUpdated"
    />
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import {
  Paperclip,
  UploadCloud,
  Eye,
  Download,
  Trash2,
  FileText,
  FileSpreadsheet,
  Image as ImageIcon,
  FileArchive,
  FileCode,
  File,
} from 'lucide-vue-next'
import AttachmentPreviewModal from './AttachmentPreviewModal.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const PREVIEWABLE_EXTS = new Set([
  'md',
  'markdown',
  'txt',
  'png',
  'jpg',
  'jpeg',
  'gif',
  'webp',
  'pdf',
  'docx',
  'xlsx',
  'xls',
  'csv',
])

const props = defineProps({
  targetType: {
    type: String,
    required: true,
    validator: (v) => v === 'task' || v === 'flow',
  },
  targetId: {
    type: Number,
    required: true,
  },
})

const { user, showToast } = useAuth()

const fileInputRef = ref(null)
const attachments = ref([])
const maxUploadMb = ref(20)
const loading = ref(false)
const uploading = ref(false)
const uploadStatusText = ref('')
const uploadPercent = ref(0)
const dragOver = ref(false)
const errorMsg = ref('')

const previewOpen = ref(false)
const previewItem = ref(null)

let loadSeq = 0

function getExt(filename) {
  if (!filename || typeof filename !== 'string') return ''
  const idx = filename.lastIndexOf('.')
  return idx >= 0 ? filename.slice(idx + 1).toLowerCase() : ''
}

function isPreviewable(filename) {
  return PREVIEWABLE_EXTS.has(getExt(filename))
}

function iconForFile(filename) {
  const e = getExt(filename)
  if (['png', 'jpg', 'jpeg', 'gif', 'webp', 'svg'].includes(e)) return ImageIcon
  if (['xlsx', 'xls', 'csv'].includes(e)) return FileSpreadsheet
  if (['zip', 'rar', '7z', 'tar', 'gz'].includes(e)) return FileArchive
  if (['md', 'markdown'].includes(e)) return FileCode
  if (['txt', 'pdf', 'doc', 'docx', 'ppt', 'pptx'].includes(e)) return FileText
  return File
}

function formatBytes(bytes) {
  const n = Number(bytes || 0)
  if (!Number.isFinite(n) || n <= 0) return '0 B'
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  return `${(n / (1024 * 1024)).toFixed(2)} MB`
}

function canDelete(item) {
  const u = user.value
  if (!u || !item) return false
  return Boolean(u.is_admin || item.uploader_id === u.id)
}

async function loadAttachments() {
  if (!props.targetId) {
    attachments.value = []
    return
  }
  const seq = ++loadSeq
  loading.value = true
  errorMsg.value = ''
  try {
    const data = await apiFetch(
      `/attachments?target_type=${encodeURIComponent(props.targetType)}&target_id=${encodeURIComponent(props.targetId)}`,
    )
    if (seq !== loadSeq) return
    attachments.value = Array.isArray(data?.items) ? data.items : []
    if (typeof data?.max_upload_mb === 'number' && data.max_upload_mb > 0) {
      maxUploadMb.value = data.max_upload_mb
    }
  } catch (err) {
    if (seq === loadSeq) {
      errorMsg.value = err?.message || '加载附件列表失败'
    }
  } finally {
    if (seq === loadSeq) {
      loading.value = false
    }
  }
}

function triggerFilePicker() {
  if (uploading.value) return
  fileInputRef.value?.click()
}

function onFileSelected(e) {
  const files = Array.from(e.target?.files || [])
  if (e.target) e.target.value = ''
  if (files.length > 0) {
    uploadFiles(files)
  }
}

function onDropFiles(e) {
  dragOver.value = false
  if (uploading.value) return
  const files = Array.from(e.dataTransfer?.files || [])
  if (files.length > 0) {
    uploadFiles(files)
  }
}

async function uploadFiles(files) {
  if (!props.targetId || files.length === 0) return
  errorMsg.value = ''
  uploading.value = true
  const total = files.length
  let uploadedCount = 0

  try {
    for (let i = 0; i < total; i++) {
      const file = files[i]
      const limitBytes = maxUploadMb.value * 1024 * 1024
      if (maxUploadMb.value > 0 && file.size > limitBytes) {
        const msg = `${file.name} 超过单文件大小限制（${maxUploadMb.value} MB）`
        errorMsg.value = msg
        showToast(msg, 'error')
        continue
      }

      uploadStatusText.value = `正在上传 (${i + 1}/${total})：${file.name}`
      uploadPercent.value = Math.max(15, Math.round(((i + 0.5) / total) * 100))

      const fd = new FormData()
      fd.append('target_type', props.targetType)
      fd.append('target_id', String(props.targetId))
      fd.append('file', file)

      const data = await apiFetch('/attachments', {
        method: 'POST',
        body: fd,
        timeout: 120000,
      })

      if (data?.attachment) {
        attachments.value = [data.attachment, ...attachments.value]
      }
      uploadedCount++
      uploadPercent.value = Math.round(((i + 1) / total) * 100)
    }

    if (uploadedCount > 0) {
      showToast(uploadedCount === 1 ? '附件上传成功' : `已上传 ${uploadedCount} 个附件`, 'success')
    }
  } catch (err) {
    const msg = err?.message || '附件上传失败'
    errorMsg.value = msg
    showToast(msg, 'error')
  } finally {
    uploading.value = false
    uploadStatusText.value = ''
    uploadPercent.value = 0
  }
}

function openPreview(item) {
  previewItem.value = item
  previewOpen.value = true
}

function onAttachmentUpdated(updated) {
  if (!updated?.id) return
  attachments.value = attachments.value.map((a) => (a.id === updated.id ? { ...a, ...updated } : a))
  if (previewItem.value?.id === updated.id) {
    previewItem.value = { ...previewItem.value, ...updated }
  }
}

async function deleteAttachment(item) {
  if (!item?.id) return
  try {
    await apiFetch(`/attachments/${item.id}`, { method: 'DELETE' })
    attachments.value = attachments.value.filter((a) => a.id !== item.id)
    if (previewItem.value?.id === item.id) {
      previewOpen.value = false
      previewItem.value = null
    }
    showToast('附件已删除', 'success')
  } catch (err) {
    showToast(err?.message || '删除附件失败', 'error')
  }
}

watch(
  () => [props.targetType, props.targetId],
  () => {
    previewOpen.value = false
    previewItem.value = null
    loadAttachments()
  },
  { immediate: true },
)
</script>
