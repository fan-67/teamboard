<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <div>
        <h2 class="text-base font-semibold tracking-tight">{{ t('adminOverview.title') }}</h2>
        <p class="text-xs mt-0.5" style="color: var(--tb-text-muted);">
          {{ t('adminOverview.subtitle') }}
        </p>
      </div>
      <button type="button" class="tb-btn-ghost !py-1.5 !px-3 text-xs self-start sm:self-center" :disabled="loading || backupLoading || settingsLoading" @click="refreshAll">
        <RefreshCw class="w-3.5 h-3.5" :class="loading || backupLoading || settingsLoading ? 'animate-spin' : ''" />
        <span>{{ t('adminOverview.refresh') }}</span>
      </button>
    </div>

    <!-- Task Completion Review Governance Toggle -->
    <section class="tb-card p-4 sm:px-5 sm:py-4 flex flex-col sm:flex-row sm:items-center justify-between gap-3.5">
      <div class="flex items-start gap-3 min-w-0">
        <span
          class="w-9 h-9 rounded-xl flex items-center justify-center shrink-0 mt-0.5"
          :style="taskReviewRequired
            ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text);'
            : 'background: var(--tb-subtle); color: var(--tb-text-muted);'"
        >
          <ClipboardCheck class="w-4 h-4" />
        </span>
        <div class="min-w-0 space-y-1">
          <div class="flex flex-wrap items-center gap-2">
            <h3 class="text-[14px] font-semibold tracking-tight">{{ t('adminOverview.reviewPolicy.title') }}</h3>
            <span
              class="text-[11px] font-medium px-2 py-0.5 rounded-full"
              :style="taskReviewRequired
                ? 'background: var(--tb-success-soft); color: var(--tb-success);'
                : 'background: var(--tb-subtle); color: var(--tb-text-muted);'"
            >
              {{ taskReviewRequired ? t('adminOverview.reviewPolicy.enabledLabel') : t('adminOverview.reviewPolicy.disabledLabel') }}
            </span>
          </div>
          <p class="text-xs leading-relaxed" style="color: var(--tb-text-muted);">
            {{ taskReviewRequired ? t('adminOverview.reviewPolicy.descEnabled') : t('adminOverview.reviewPolicy.descDisabled') }}
          </p>
        </div>
      </div>

      <div class="flex items-center gap-2.5 shrink-0 self-end sm:self-center">
        <span class="text-xs font-medium" style="color: var(--tb-text-secondary);">
          {{ taskReviewRequired ? t('adminOverview.reviewPolicy.enabledLabel') : t('adminOverview.reviewPolicy.disabledLabel') }}
        </span>
        <button
          type="button"
          role="switch"
          :aria-checked="taskReviewRequired"
          :aria-label="t('adminOverview.reviewPolicy.title')"
          :disabled="settingsLoading || settingsSaving"
          class="relative inline-flex h-6 w-11 shrink-0 items-center rounded-full transition-colors cursor-pointer disabled:opacity-55 disabled:cursor-not-allowed"
          :style="taskReviewRequired ? 'background: var(--tb-accent);' : 'background: var(--tb-border-strong);'"
          @click="toggleReviewPolicy"
        >
          <span
            class="inline-block h-4.5 w-4.5 rounded-full bg-white shadow transition-transform"
            :class="taskReviewRequired ? 'translate-x-5.5' : 'translate-x-0.5'"
          />
        </button>
      </div>
    </section>

    <!-- Global Progress Overview & Pending Review Queue -->
    <ProgressOverviewPanel :project-id="0" :admin-mode="true" />

    <div v-if="loading && !loaded" class="tb-card py-14 text-center text-[13px]" style="color: var(--tb-text-muted);">
      {{ t('adminOverview.loading') }}
    </div>

    <template v-else>
      <!-- Bento Stat Cards -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-3.5">
        <div
          v-for="card in statCards"
          :key="card.key"
          class="tb-card p-3.5 sm:p-4 flex flex-col justify-between gap-2.5"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ card.label }}</span>
            <span
              class="w-7 h-7 rounded-lg flex items-center justify-center shrink-0"
              :style="card.iconBg"
            >
              <component :is="card.icon" class="w-3.5 h-3.5" :style="card.iconColor" />
            </span>
          </div>
          <div class="space-y-0.5">
            <div class="text-xl sm:text-2xl font-semibold tracking-tight font-mono tabular-nums">
              {{ card.value }}
            </div>
            <div class="text-[11px]" style="color: var(--tb-text-muted);">{{ card.sub }}</div>
          </div>
        </div>
      </div>

      <!-- Quick Management Entry Cards -->
      <div class="space-y-3">
        <div class="text-xs font-semibold uppercase tracking-wider px-0.5" style="color: var(--tb-text-muted);">
          {{ t('adminOverview.quickAccessTitle') }}
        </div>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3.5">
          <router-link
            v-for="entry in quickEntries"
            :key="entry.to"
            :to="entry.to"
            class="tb-card p-4 sm:p-5 flex items-start justify-between gap-3 transition-all hover:border-[var(--tb-accent)] group"
          >
            <div class="flex items-start gap-3.5 min-w-0">
              <div
                class="w-9 h-9 rounded-xl flex items-center justify-center shrink-0 mt-0.5"
                style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
              >
                <component :is="entry.icon" class="w-4 h-4" />
              </div>
              <div class="min-w-0 space-y-1">
                <div class="flex items-center gap-2">
                  <span class="text-[14px] font-semibold">{{ entry.title }}</span>
                  <span
                    v-if="entry.badge !== undefined"
                    class="text-[10px] font-mono px-1.5 py-0.2 rounded-full"
                    style="background: var(--tb-subtle); color: var(--tb-text-secondary);"
                  >{{ entry.badge }}</span>
                </div>
                <p class="text-xs leading-relaxed" style="color: var(--tb-text-muted);">{{ entry.desc }}</p>
              </div>
            </div>
            <ArrowUpRight class="w-4 h-4 shrink-0 opacity-45 group-hover:opacity-100 transition-opacity mt-1" style="color: var(--tb-accent-text);" />
          </router-link>
        </div>
      </div>

      <!-- Data Backup & Auto-Rotation -->
      <section class="tb-card overflow-hidden">
        <div
          class="px-4 py-3.5 sm:px-5 sm:py-4 border-b flex flex-col lg:flex-row lg:items-center justify-between gap-3"
          style="border-color: var(--tb-border);"
        >
          <div class="flex items-start sm:items-center gap-3 min-w-0">
            <span
              class="w-9 h-9 rounded-xl flex items-center justify-center shrink-0"
              style="background: var(--tb-info-soft); color: var(--tb-info);"
            >
              <Database class="w-4 h-4" />
            </span>
            <div class="min-w-0">
              <h3 class="text-[14px] font-semibold tracking-tight">{{ t('adminOverview.backup.title') }}</h3>
              <p class="text-xs mt-0.5 truncate" style="color: var(--tb-text-muted);">
                <template v-if="backupLoaded && backupState.supported && backupState.dir">
                  {{ t('adminOverview.backup.dirPrefix') }}<span class="font-mono">{{ backupState.dir }}</span>
                </template>
                <template v-else>
                  {{ t('adminOverview.backup.subtitleFallback') }}
                </template>
              </p>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2.5 self-start lg:self-center">
            <span
              v-if="backupLoaded"
              class="inline-flex items-center gap-1.5 text-[11px] font-medium px-2.5 py-1 rounded-full"
              :style="backupStatusStyle"
            >
              <span
                class="w-1.5 h-1.5 rounded-full shrink-0"
                :style="{ backgroundColor: backupStatusDot }"
              />
              <span>{{ backupStatusText }}</span>
            </span>

            <button
              v-if="!backupLoaded || backupState.supported"
              type="button"
              class="tb-btn-primary !py-1.5 !px-3 text-xs"
              :disabled="backupLoading || creatingBackup || !backupState.supported"
              @click="triggerBackup"
            >
              <RefreshCw v-if="creatingBackup" class="w-3.5 h-3.5 animate-spin" />
              <HardDrive v-else class="w-3.5 h-3.5" />
              <span>{{ creatingBackup ? t('adminOverview.backup.backingUp') : t('adminOverview.backup.backupNow') }}</span>
            </button>
          </div>
        </div>

        <div v-if="backupLoading && !backupLoaded" class="py-10 text-center text-xs" style="color: var(--tb-text-muted);">
          {{ t('adminOverview.backup.loading') }}
        </div>

        <div v-else-if="!backupState.supported" class="px-4 py-6 sm:px-5 text-xs" style="color: var(--tb-text-muted);">
          {{ t('adminOverview.backup.unsupportedPrefix', { driver: backupState.driver || 'PostgreSQL' }) }} <span class="font-mono">pg_dump</span> {{ t('adminOverview.backup.unsupportedSuffix') }}
        </div>

        <div v-else-if="backupState.items.length === 0" class="px-4 py-8 sm:px-5 text-center text-xs" style="color: var(--tb-text-muted);">
          {{ t('adminOverview.backup.empty') }}
        </div>

        <div v-else class="divide-y" style="border-color: var(--tb-border);">
          <div
            v-for="item in backupState.items"
            :key="item.name"
            class="px-4 py-3 sm:px-5 flex flex-col sm:flex-row sm:items-center justify-between gap-2.5 hover:bg-[var(--tb-subtle)] transition-colors"
          >
            <div class="min-w-0 space-y-1">
              <div class="font-mono text-xs font-medium truncate" style="color: var(--tb-text);">
                {{ item.name }}
              </div>
              <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-[11px] font-mono tabular-nums" style="color: var(--tb-text-muted);">
                <span>{{ formatSize(item.size) }}</span>
                <span>{{ formatTime(item.created_at) }}</span>
              </div>
            </div>

            <div class="flex items-center gap-2 shrink-0 self-end sm:self-center">
              <a
                :href="`/api/admin/backups/${encodeURIComponent(item.name)}/download`"
                download
                class="tb-btn-ghost !py-1 !px-2.5 text-xs"
              >
                <Download class="w-3.5 h-3.5" />
                <span>{{ t('adminOverview.backup.download') }}</span>
              </a>
              <button
                type="button"
                class="tb-btn-danger !py-1 !px-2.5 text-xs"
                :disabled="deletingName === item.name"
                @click="deleteBackup(item)"
              >
                <Trash2 class="w-3.5 h-3.5" />
                <span>{{ deletingName === item.name ? t('adminOverview.backup.deleting') : t('adminOverview.backup.delete') }}</span>
              </button>
            </div>
          </div>
        </div>
      </section>
    </template>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  Users, Layers, FileCheck2, KanbanSquare, Zap, BellRing, Webhook, ShieldCheck,
  RefreshCw, ArrowUpRight, Database, HardDrive, Download, Trash2, ClipboardCheck,
} from 'lucide-vue-next'
import ProgressOverviewPanel from '../components/ProgressOverviewPanel.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { t } = useI18n()
const { workspaceSettings, setWorkspaceSettings, showToast } = useAuth()
const loading = ref(false)
const loaded = ref(false)

const taskReviewRequired = ref(Boolean(workspaceSettings?.value?.task_review_required))
const settingsLoading = ref(false)
const settingsSaving = ref(false)

const backupLoading = ref(false)
const backupLoaded = ref(false)
const creatingBackup = ref(false)
const deletingName = ref('')
const backupState = reactive({
  supported: true,
  driver: 'sqlite',
  enabled: false,
  interval_hours: 24,
  retain_days: 14,
  dir: '',
  items: [],
})

const stats = reactive({
  total_users: 0,
  active_users: 0,
  total_projects: 0,
  total_templates: 0,
  total_automations: 0,
  total_channels: undefined,
  total_webhooks: 0,
  total_tasks: 0,
  pending_flows: 0,
})

const statCards = computed(() => [
  {
    key: 'users',
    label: t('adminOverview.stats.usersLabel'),
    value: stats.total_users,
    sub: t('adminOverview.stats.usersSub', { active: stats.active_users }),
    icon: Users,
    iconBg: 'background: var(--tb-accent-soft);',
    iconColor: 'color: var(--tb-accent-text);',
  },
  {
    key: 'projects',
    label: t('adminOverview.stats.projectsLabel'),
    value: stats.total_projects,
    sub: t('adminOverview.stats.projectsSub', { count: stats.total_templates }),
    icon: Layers,
    iconBg: 'background: var(--tb-info-soft);',
    iconColor: 'color: var(--tb-info);',
  },
  {
    key: 'tasks',
    label: t('adminOverview.stats.tasksLabel'),
    value: stats.total_tasks,
    sub: t('adminOverview.stats.tasksSub', { count: stats.pending_flows }),
    icon: KanbanSquare,
    iconBg: 'background: var(--tb-warning-soft);',
    iconColor: 'color: var(--tb-warning);',
  },
  {
    key: 'integrations',
    label: t('adminOverview.stats.integrationsLabel'),
    value: stats.total_automations + stats.total_webhooks,
    sub: t('adminOverview.stats.integrationsSub', { automations: stats.total_automations, webhooks: stats.total_webhooks }),
    icon: Zap,
    iconBg: 'background: var(--tb-success-soft);',
    iconColor: 'color: var(--tb-success);',
  },
])

const quickEntries = computed(() => [
  {
    to: '/admin/members',
    title: t('adminOverview.entries.membersTitle'),
    badge: stats.total_users,
    desc: t('adminOverview.entries.membersDesc'),
    icon: Users,
  },
  {
    to: '/admin/templates',
    title: t('adminOverview.entries.templatesTitle'),
    badge: stats.total_templates,
    desc: t('adminOverview.entries.templatesDesc'),
    icon: FileCheck2,
  },
  {
    to: '/admin/projects',
    title: t('adminOverview.entries.projectsTitle'),
    badge: stats.total_projects,
    desc: t('adminOverview.entries.projectsDesc'),
    icon: Layers,
  },
  {
    to: '/admin/automations',
    title: t('adminOverview.entries.automationsTitle'),
    badge: stats.total_automations,
    desc: t('adminOverview.entries.automationsDesc'),
    icon: Zap,
  },
  {
    to: '/admin/channels',
    title: t('adminOverview.entries.channelsTitle'),
    badge: stats.total_channels,
    desc: t('adminOverview.entries.channelsDesc'),
    icon: BellRing,
  },
  {
    to: '/admin/webhooks',
    title: t('adminOverview.entries.webhooksTitle'),
    badge: stats.total_webhooks,
    desc: t('adminOverview.entries.webhooksDesc'),
    icon: Webhook,
  },
  {
    to: '/admin/audit',
    title: t('adminOverview.entries.auditTitle'),
    desc: t('adminOverview.entries.auditDesc'),
    icon: ShieldCheck,
  },
])

const backupStatusText = computed(() => {
  if (!backupState.supported) {
    return t('adminOverview.backup.statusUnsupported')
  }
  if (backupState.enabled) {
    return t('adminOverview.backup.statusEnabled', { hours: backupState.interval_hours, days: backupState.retain_days })
  }
  return t('adminOverview.backup.statusDisabled', { days: backupState.retain_days })
})

const backupStatusStyle = computed(() => {
  if (!backupState.supported) {
    return { background: 'var(--tb-warning-soft)', color: 'var(--tb-warning)' }
  }
  if (backupState.enabled) {
    return { background: 'var(--tb-success-soft)', color: 'var(--tb-success)' }
  }
  return { background: 'var(--tb-subtle)', color: 'var(--tb-text-secondary)' }
})

const backupStatusDot = computed(() => {
  if (!backupState.supported) return 'var(--tb-warning)'
  if (backupState.enabled) return 'var(--tb-success)'
  return 'var(--tb-text-muted)'
})

function formatSize(bytes) {
  const value = Number(bytes) || 0
  if (value >= 1024 * 1024) {
    return `${(value / (1024 * 1024)).toFixed(2)} MB`
  }
  return `${(value / 1024).toFixed(1)} KB`
}

function formatTime(iso) {
  if (!iso) return '-'
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) {
    return String(iso).replace('T', ' ').replace('Z', '')
  }
  const pad = (n) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`
}

async function loadBackups() {
  backupLoading.value = true
  try {
    const res = await apiFetch('/admin/backups')
    Object.assign(backupState, {
      supported: Boolean(res?.supported),
      driver: res?.driver || '',
      enabled: Boolean(res?.enabled),
      interval_hours: Number(res?.interval_hours ?? 24),
      retain_days: Number(res?.retain_days ?? 14),
      dir: res?.dir || '',
      items: Array.isArray(res?.items) ? res.items : [],
    })
    backupLoaded.value = true
  } catch (err) {
    showToast(err.message || t('adminOverview.backup.loadError'), 'error')
  } finally {
    backupLoading.value = false
  }
}

async function triggerBackup() {
  if (creatingBackup.value || !backupState.supported) return
  creatingBackup.value = true
  try {
    const created = await apiFetch('/admin/backups', { method: 'POST' })
    showToast(t('adminOverview.backup.createdToast', { name: created?.name || t('adminOverview.backup.snapshotFallback') }), 'success')
    await loadBackups()
  } catch (err) {
    showToast(err.message || t('adminOverview.backup.createError'), 'error')
  } finally {
    creatingBackup.value = false
  }
}

async function deleteBackup(item) {
  if (!item?.name || deletingName.value) return
  if (!confirm(t('adminOverview.backup.deleteConfirm', { name: item.name }))) return
  deletingName.value = item.name
  try {
    await apiFetch(`/admin/backups/${encodeURIComponent(item.name)}`, { method: 'DELETE' })
    backupState.items = backupState.items.filter((entry) => entry.name !== item.name)
    showToast(t('adminOverview.backup.deletedToast'), 'success')
  } catch (err) {
    showToast(err.message || t('adminOverview.backup.deleteError'), 'error')
  } finally {
    deletingName.value = ''
  }
}

async function loadStats() {
  loading.value = true
  try {
    const res = await apiFetch('/admin/stats')
    Object.assign(stats, {
      total_users: res?.total_users ?? 0,
      active_users: res?.active_users ?? 0,
      total_projects: res?.total_projects ?? 0,
      total_templates: res?.total_templates ?? 0,
      total_automations: res?.total_automations ?? 0,
      total_channels: res?.total_channels,
      total_webhooks: res?.total_webhooks ?? 0,
      total_tasks: res?.total_tasks ?? 0,
      pending_flows: res?.pending_flows ?? 0,
    })
    loaded.value = true
  } catch (err) {
    showToast(err.message || t('adminOverview.loadStatsError'), 'error')
  } finally {
    loading.value = false
  }
}

async function loadSettings() {
  settingsLoading.value = true
  try {
    const res = await apiFetch('/settings')
    const enabled = Boolean(res?.task_review_required)
    taskReviewRequired.value = enabled
    if (typeof setWorkspaceSettings === 'function') {
      setWorkspaceSettings({ ...(workspaceSettings?.value || {}), task_review_required: enabled })
    }
  } catch {
    // retain existing setting state on error
  } finally {
    settingsLoading.value = false
  }
}

async function toggleReviewPolicy() {
  if (settingsSaving.value) return
  const nextVal = !taskReviewRequired.value
  settingsSaving.value = true
  try {
    const res = await apiFetch('/admin/settings', {
      method: 'PUT',
      body: { task_review_required: nextVal },
    })
    const savedVal = res?.task_review_required !== undefined ? Boolean(res.task_review_required) : nextVal
    taskReviewRequired.value = savedVal
    if (typeof setWorkspaceSettings === 'function') {
      setWorkspaceSettings({ ...(workspaceSettings?.value || {}), task_review_required: savedVal })
    }
    showToast(t('adminOverview.reviewPolicy.updatedToast'), 'success')
  } catch (err) {
    showToast(err.message || t('adminOverview.reviewPolicy.updateFailed'), 'error')
  } finally {
    settingsSaving.value = false
  }
}

function refreshAll() {
  return Promise.all([loadStats(), loadBackups(), loadSettings()])
}

onMounted(refreshAll)
</script>
