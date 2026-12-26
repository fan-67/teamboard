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

      <!-- System Health, Update Check & Runtime Logs -->
      <section class="tb-card p-5 space-y-4">
        <!-- Version & Update Row -->
        <div class="flex flex-col lg:flex-row lg:items-center justify-between gap-3">
          <div class="flex items-start sm:items-center gap-3 min-w-0">
            <span
              class="w-9 h-9 rounded-xl flex items-center justify-center shrink-0"
              style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
            >
              <Activity class="w-4 h-4" />
            </span>
            <div class="min-w-0 space-y-1">
              <div class="flex flex-wrap items-center gap-2">
                <h3 class="text-[14px] font-semibold tracking-tight">{{ t('adminOverview.system.title') }}</h3>
                <span
                  v-if="systemInfo.diagnostics.version"
                  class="text-[11px] font-mono px-2 py-0.5 rounded-md font-medium"
                  style="background: var(--tb-subtle); color: var(--tb-text-secondary);"
                >v{{ String(systemInfo.diagnostics.version).replace(/^v/i, '') }}</span>
                <span
                  v-if="systemInfo.diagnostics.os || systemInfo.diagnostics.db_driver"
                  class="text-[11px] font-mono px-2 py-0.5 rounded-md"
                  style="background: var(--tb-subtle); color: var(--tb-text-muted);"
                >{{ [systemInfo.diagnostics.os && systemInfo.diagnostics.arch ? `${systemInfo.diagnostics.os}/${systemInfo.diagnostics.arch}` : '', systemInfo.diagnostics.db_driver].filter(Boolean).join(' · ') }}</span>
              </div>
              <p class="text-xs" style="color: var(--tb-text-muted);">
                {{ t('adminOverview.system.subtitle') }}
              </p>
            </div>
          </div>

          <div class="flex flex-wrap items-center gap-2 shrink-0 self-start lg:self-center">
            <template v-if="systemLoaded">
              <span
                v-if="!systemInfo.update.enabled"
                class="text-[11px] font-medium px-2.5 py-1 rounded-full"
                style="background: var(--tb-subtle); color: var(--tb-text-muted);"
              >{{ t('adminOverview.system.updateDisabled') }}</span>

              <template v-else-if="systemInfo.update.update_available">
                <span
                  class="inline-flex items-center gap-1.5 text-[11px] font-medium px-2.5 py-1 rounded-full"
                  style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
                >
                  <span class="w-1.5 h-1.5 rounded-full shrink-0" style="background: var(--tb-accent);" />
                  <span>{{ t('adminOverview.system.updateAvailable', { version: systemInfo.update.latest_version }) }}</span>
                </span>
                <a
                  v-if="systemInfo.update.release_url"
                  :href="systemInfo.update.release_url"
                  target="_blank"
                  rel="noopener noreferrer"
                  class="tb-btn-ghost !py-1 !px-2.5 text-xs"
                >
                  <ExternalLink class="w-3.5 h-3.5" />
                  <span>{{ t('adminOverview.system.viewRelease') }}</span>
                </a>
                <button
                  type="button"
                  class="tb-btn-ghost !py-1 !px-2.5 text-xs font-mono"
                  :title="t('adminOverview.system.copyUpgrade')"
                  @click="copyUpgradeCommand"
                >
                  <Copy class="w-3.5 h-3.5" />
                  <span>teamboard upgrade</span>
                </button>
              </template>

              <span
                v-else-if="systemInfo.update.error"
                class="inline-flex items-center gap-1.5 text-[11px] font-medium px-2.5 py-1 rounded-full"
                style="background: var(--tb-warning-soft); color: var(--tb-warning);"
                :title="systemInfo.update.error"
              >
                <span class="w-1.5 h-1.5 rounded-full shrink-0" style="background: var(--tb-warning);" />
                <span>{{ t('adminOverview.system.updateError') }}</span>
              </span>

              <span
                v-else
                class="inline-flex items-center gap-1.5 text-[11px] font-medium px-2.5 py-1 rounded-full"
                style="background: var(--tb-success-soft); color: var(--tb-success);"
              >
                <span class="w-1.5 h-1.5 rounded-full shrink-0" style="background: var(--tb-success);" />
                <span>{{ t('adminOverview.system.upToDate') }}</span>
              </span>
            </template>

            <button
              type="button"
              class="tb-btn-ghost !py-1.5 !px-3 text-xs"
              :disabled="systemLoading || checkingUpdate"
              @click="checkForUpdates"
            >
              <RefreshCw class="w-3.5 h-3.5" :class="checkingUpdate ? 'animate-spin' : ''" />
              <span>{{ checkingUpdate ? t('adminOverview.system.checkingUpdate') : t('adminOverview.system.checkUpdate') }}</span>
            </button>
          </div>
        </div>

        <div v-if="systemLoading && !systemLoaded" class="py-6 text-center text-xs" style="color: var(--tb-text-muted);">
          {{ t('adminOverview.system.loading') }}
        </div>

        <div v-else-if="systemUnavailable && !systemLoaded" class="py-4 text-center text-xs" style="color: var(--tb-text-muted);">
          {{ t('adminOverview.system.unavailable') }}
        </div>

        <template v-else>
          <!-- Runtime & Storage Mini-Grid -->
          <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
            <div class="p-3 rounded-xl border space-y-1" style="background: var(--tb-subtle); border-color: var(--tb-border);">
              <div class="text-[11px] font-medium" style="color: var(--tb-text-muted);">{{ t('adminOverview.system.uptimeLabel') }}</div>
              <div class="text-sm font-semibold font-mono tabular-nums">{{ formatUptime(systemInfo.diagnostics.uptime_seconds) }}</div>
              <div class="text-[11px] font-mono truncate" style="color: var(--tb-text-muted);">
                {{ t('adminOverview.system.goroutinesSub', { count: systemInfo.diagnostics.goroutines ?? 0 }) }}
              </div>
            </div>

            <div class="p-3 rounded-xl border space-y-1" style="background: var(--tb-subtle); border-color: var(--tb-border);">
              <div class="text-[11px] font-medium" style="color: var(--tb-text-muted);">{{ t('adminOverview.system.memoryLabel') }}</div>
              <div class="text-sm font-semibold font-mono tabular-nums truncate">
                {{ formatSize(systemInfo.diagnostics.mem_alloc_bytes) }}
                <span class="text-[11px] font-normal" style="color: var(--tb-text-muted);">/ {{ formatSize(systemInfo.diagnostics.mem_sys_bytes) }}</span>
              </div>
              <div class="text-[11px] font-mono truncate" style="color: var(--tb-text-muted);">
                {{ t('adminOverview.system.sseSub', { count: systemInfo.diagnostics.sse_clients ?? 0 }) }}
              </div>
            </div>

            <div class="p-3 rounded-xl border space-y-1" style="background: var(--tb-subtle); border-color: var(--tb-border);">
              <div class="text-[11px] font-medium" style="color: var(--tb-text-muted);">{{ t('adminOverview.system.dbLabel') }}</div>
              <div class="text-sm font-semibold font-mono tabular-nums truncate">
                {{ systemInfo.diagnostics.db_size_bytes > 0 ? formatSize(systemInfo.diagnostics.db_size_bytes) : (systemInfo.diagnostics.db_driver || '-') }}
              </div>
              <div class="text-[11px] font-mono truncate" style="color: var(--tb-text-muted);">
                {{ [systemInfo.diagnostics.db_driver, systemInfo.diagnostics.app_env].filter(Boolean).join(' · ') || '-' }}
              </div>
            </div>

            <div class="p-3 rounded-xl border space-y-1" style="background: var(--tb-subtle); border-color: var(--tb-border);">
              <div class="text-[11px] font-medium" style="color: var(--tb-text-muted);">{{ t('adminOverview.system.storageLabel') }}</div>
              <div class="text-sm font-semibold font-mono tabular-nums truncate">
                {{ formatSize(systemInfo.diagnostics.uploads_size_bytes) }}
              </div>
              <div class="text-[11px] font-mono truncate" style="color: var(--tb-text-muted);">
                {{ t('adminOverview.system.storageSub', { files: systemInfo.diagnostics.uploads_count ?? 0, backups: formatSize(systemInfo.diagnostics.backups_size_bytes) }) }}
              </div>
            </div>
          </div>

          <!-- Security & Ops Baseline Pills -->
          <div v-if="systemInfo.diagnostics.checks?.length" class="space-y-1.5">
            <div class="text-[11px] font-medium" style="color: var(--tb-text-muted);">{{ t('adminOverview.system.baselineTitle') }}</div>
            <div class="flex flex-wrap items-center gap-2">
              <div
                v-for="chk in systemInfo.diagnostics.checks"
                :key="chk.key"
                class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg border text-xs"
                style="background: var(--tb-surface); border-color: var(--tb-border);"
                :title="chk.detail || ''"
              >
                <span class="w-2 h-2 rounded-full shrink-0" :style="{ backgroundColor: checkDotColor(chk.status) }" />
                <span class="font-medium" style="color: var(--tb-text-secondary);">{{ checkLabel(chk.key) }}</span>
                <span v-if="chk.detail" class="text-[11px] truncate max-w-[180px]" style="color: var(--tb-text-muted);">
                  {{ chk.detail }}
                </span>
              </div>
            </div>
          </div>

          <!-- Collapsible Recent Warning/Error Logs -->
          <div class="pt-1 border-t" style="border-color: var(--tb-border);">
            <button
              type="button"
              class="w-full flex items-center justify-between py-1.5 text-xs font-medium cursor-pointer transition-colors hover:opacity-80"
              style="color: var(--tb-text-secondary);"
              @click="logsExpanded = !logsExpanded"
            >
              <span>{{ t('adminOverview.system.logsTitle', { count: systemInfo.logs.length }) }}</span>
              <ChevronUp v-if="logsExpanded" class="w-4 h-4" />
              <ChevronDown v-else class="w-4 h-4" />
            </button>

            <div v-if="logsExpanded" class="mt-2 rounded-xl border overflow-hidden" style="border-color: var(--tb-border); background: var(--tb-subtle);">
              <div v-if="systemInfo.logs.length === 0" class="py-5 text-center text-xs" style="color: var(--tb-text-muted);">
                {{ t('adminOverview.system.logsEmpty') }}
              </div>
              <div v-else class="max-h-64 overflow-y-auto divide-y font-mono text-[11px]" style="border-color: var(--tb-border);">
                <div
                  v-for="(entry, idx) in systemInfo.logs"
                  :key="idx"
                  class="px-3 py-2 flex flex-col sm:flex-row sm:items-baseline gap-1.5 sm:gap-2.5"
                >
                  <div class="flex items-center gap-2 shrink-0">
                    <span class="tabular-nums" style="color: var(--tb-text-muted);">{{ formatTime(entry.time) }}</span>
                    <span
                      class="px-1.5 py-0.5 rounded text-[10px] font-semibold uppercase"
                      :style="logLevelStyle(entry.level)"
                    >{{ entry.level || 'INFO' }}</span>
                  </div>
                  <div class="min-w-0 flex-1 break-all" style="color: var(--tb-text);">
                    <span>{{ entry.msg }}</span>
                    <span
                      v-if="entry.attrs && Object.keys(entry.attrs).length"
                      class="ml-2 text-[10px]"
                      style="color: var(--tb-text-muted);"
                    >{{ JSON.stringify(entry.attrs) }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </template>
      </section>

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
  Activity, Copy, ExternalLink, ChevronDown, ChevronUp,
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

const systemLoading = ref(false)
const systemLoaded = ref(false)
const systemUnavailable = ref(false)
const checkingUpdate = ref(false)
const logsExpanded = ref(false)
const systemInfo = reactive({
  diagnostics: {
    version: '',
    go_version: '',
    os: '',
    arch: '',
    app_env: '',
    db_driver: '',
    started_at: '',
    uptime_seconds: 0,
    goroutines: 0,
    mem_alloc_bytes: 0,
    mem_sys_bytes: 0,
    sse_clients: 0,
    db_size_bytes: 0,
    uploads_size_bytes: 0,
    uploads_count: 0,
    backups_size_bytes: 0,
    backups_count: 0,
    checks: [],
  },
  update: {
    current_version: '',
    latest_version: '',
    update_available: false,
    release_url: '',
    published_at: '',
    checked_at: '',
    enabled: true,
    error: '',
  },
  logs: [],
})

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

function formatUptime(sec) {
  const total = Math.max(0, Math.floor(Number(sec) || 0))
  const days = Math.floor(total / 86400)
  const hours = Math.floor((total % 86400) / 3600)
  const mins = Math.floor((total % 3600) / 60)
  if (days > 0) return `${days}d ${hours}h`
  if (hours > 0) return `${hours}h ${mins}m`
  if (mins > 0) return `${mins}m`
  return '<1m'
}

function checkDotColor(status) {
  const s = String(status || '').toLowerCase()
  if (s === 'ok' || s === 'pass' || s === 'success') return 'var(--tb-success)'
  if (s === 'warn' || s === 'warning') return 'var(--tb-warning)'
  return 'var(--tb-danger)'
}

function checkLabel(key) {
  const known = ['db_ping', 'app_env', 'secret_key', 'cookie_secure', 'backup_enabled', 'upload_dir']
  if (known.includes(key)) {
    return t(`adminOverview.system.checks.${key}`)
  }
  return key
}

function logLevelStyle(level) {
  const l = String(level || '').toUpperCase()
  if (l === 'ERROR' || l === 'FATAL') {
    return 'background: var(--tb-danger-soft); color: var(--tb-danger);'
  }
  if (l === 'WARN' || l === 'WARNING') {
    return 'background: var(--tb-warning-soft); color: var(--tb-warning);'
  }
  return 'background: var(--tb-surface); color: var(--tb-text-secondary);'
}

async function copyUpgradeCommand() {
  try {
    await navigator.clipboard.writeText('teamboard upgrade')
    showToast(t('adminOverview.system.upgradeCopied'), 'success')
  } catch {
    showToast(t('adminOverview.system.copyFailed'), 'error')
  }
}

async function loadSystemInfo() {
  systemLoading.value = true
  systemUnavailable.value = false
  try {
    const res = await apiFetch('/admin/system')
    if (res?.diagnostics) {
      Object.assign(systemInfo.diagnostics, res.diagnostics)
      systemInfo.diagnostics.checks = Array.isArray(res.diagnostics.checks) ? res.diagnostics.checks : []
    }
    if (res?.update) {
      Object.assign(systemInfo.update, res.update)
    }
    systemInfo.logs = Array.isArray(res?.logs) ? res.logs : []
    systemLoaded.value = true
  } catch {
    systemUnavailable.value = true
  } finally {
    systemLoading.value = false
  }
}

async function checkForUpdates() {
  if (checkingUpdate.value) return
  checkingUpdate.value = true
  try {
    const res = await apiFetch('/admin/system/check-update', { method: 'POST' })
    const upd = res?.update || res
    if (upd && typeof upd === 'object') {
      Object.assign(systemInfo.update, upd)
      systemLoaded.value = true
    }
    if (systemInfo.update.error) {
      showToast(t('adminOverview.system.checkFailedToast', { error: systemInfo.update.error }), 'error')
    } else if (systemInfo.update.update_available) {
      showToast(t('adminOverview.system.checkAvailableToast', { version: systemInfo.update.latest_version }), 'info')
    } else {
      showToast(t('adminOverview.system.checkUpToDateToast'), 'success')
    }
  } catch (err) {
    showToast(t('adminOverview.system.checkFailedToast', { error: err.message || t('adminOverview.system.updateError') }), 'error')
  } finally {
    checkingUpdate.value = false
  }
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
  return Promise.all([loadStats(), loadBackups(), loadSettings(), loadSystemInfo()])
}

onMounted(refreshAll)
</script>
