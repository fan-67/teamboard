<template>
  <div class="space-y-6">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <div>
        <h2 class="text-base font-semibold tracking-tight">系统后台概览</h2>
        <p class="text-xs mt-0.5" style="color: var(--tb-text-muted);">
          查看团队成员、项目空间、审批流程与集成自动化运行状态。
        </p>
      </div>
      <button type="button" class="tb-btn-ghost !py-1.5 !px-3 text-xs self-start sm:self-center" :disabled="loading || backupLoading" @click="refreshAll">
        <RefreshCw class="w-3.5 h-3.5" :class="loading || backupLoading ? 'animate-spin' : ''" />
        <span>刷新数据</span>
      </button>
    </div>

    <div v-if="loading && !loaded" class="tb-card py-14 text-center text-[13px]" style="color: var(--tb-text-muted);">
      加载管理概览数据中…
    </div>

    <template v-else>
      <!-- Bento Stat Cards -->
      <div class="grid grid-cols-2 lg:grid-cols-4 gap-3.5">
        <div
          v-for="card in statCards"
          :key="card.key"
          class="tb-card p-4 sm:p-5 flex flex-col justify-between gap-3"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ card.label }}</span>
            <span
              class="w-8 h-8 rounded-xl flex items-center justify-center shrink-0"
              :style="card.iconBg"
            >
              <component :is="card.icon" class="w-4 h-4" :style="card.iconColor" />
            </span>
          </div>
          <div class="space-y-1">
            <div class="text-2xl sm:text-[28px] font-semibold tracking-tight font-mono tabular-nums">
              {{ card.value }}
            </div>
            <div class="text-[11px]" style="color: var(--tb-text-muted);">{{ card.sub }}</div>
          </div>
        </div>
      </div>

      <!-- Quick Management Entry Cards -->
      <div class="space-y-3">
        <div class="text-xs font-semibold uppercase tracking-wider px-0.5" style="color: var(--tb-text-muted);">
          管理模块快捷入口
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
              <h3 class="text-[14px] font-semibold tracking-tight">数据备份与自动轮转</h3>
              <p class="text-xs mt-0.5 truncate" style="color: var(--tb-text-muted);">
                <template v-if="backupLoaded && backupState.supported && backupState.dir">
                  备份目录：<span class="font-mono">{{ backupState.dir }}</span>
                </template>
                <template v-else>
                  支持 SQLite 在线热备份、快照下载与按保留天数自动清理。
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
              <span>{{ creatingBackup ? '备份中…' : '立即热备份' }}</span>
            </button>
          </div>
        </div>

        <div v-if="backupLoading && !backupLoaded" class="py-10 text-center text-xs" style="color: var(--tb-text-muted);">
          正在读取备份状态…
        </div>

        <div v-else-if="!backupState.supported" class="px-4 py-6 sm:px-5 text-xs" style="color: var(--tb-text-muted);">
          当前为 {{ backupState.driver || 'PostgreSQL' }} 模式，内置热备份与自动轮转仅适用于 SQLite，请使用 <span class="font-mono">pg_dump</span> 执行数据库备份。
        </div>

        <div v-else-if="backupState.items.length === 0" class="px-4 py-8 sm:px-5 text-center text-xs" style="color: var(--tb-text-muted);">
          暂无备份文件，点击「立即热备份」创建第一份快照，系统也会按计划自动备份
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
                <span>下载</span>
              </a>
              <button
                type="button"
                class="tb-btn-danger !py-1 !px-2.5 text-xs"
                :disabled="deletingName === item.name"
                @click="deleteBackup(item)"
              >
                <Trash2 class="w-3.5 h-3.5" />
                <span>{{ deletingName === item.name ? '删除中…' : '删除' }}</span>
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
import {
  Users, Layers, FileCheck2, KanbanSquare, Zap, BellRing, Webhook, ShieldCheck,
  RefreshCw, ArrowUpRight, Database, HardDrive, Download, Trash2,
} from 'lucide-vue-next'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { showToast } = useAuth()
const loading = ref(false)
const loaded = ref(false)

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
    label: '成员人数',
    value: stats.total_users,
    sub: `其中 ${stats.active_users} 人账号正常启用`,
    icon: Users,
    iconBg: 'background: var(--tb-accent-soft);',
    iconColor: 'color: var(--tb-accent-text);',
  },
  {
    key: 'projects',
    label: '项目空间',
    value: stats.total_projects,
    sub: `共配置 ${stats.total_templates} 个审批模板`,
    icon: Layers,
    iconBg: 'background: var(--tb-info-soft);',
    iconColor: 'color: var(--tb-info);',
  },
  {
    key: 'tasks',
    label: '团队任务总计',
    value: stats.total_tasks,
    sub: `当前 ${stats.pending_flows} 条待处理审批`,
    icon: KanbanSquare,
    iconBg: 'background: var(--tb-warning-soft);',
    iconColor: 'color: var(--tb-warning);',
  },
  {
    key: 'integrations',
    label: '自动化与 Webhook',
    value: stats.total_automations + stats.total_webhooks,
    sub: `${stats.total_automations} 条规则 · ${stats.total_webhooks} 个端点`,
    icon: Zap,
    iconBg: 'background: var(--tb-success-soft);',
    iconColor: 'color: var(--tb-success);',
  },
])

const quickEntries = computed(() => [
  {
    to: '/admin/members',
    title: '成员与权限',
    badge: stats.total_users,
    desc: '创建账号、分配身份与管理后台权限、重置密码与账号启停。',
    icon: Users,
  },
  {
    to: '/admin/templates',
    title: '审批模板',
    badge: stats.total_templates,
    desc: '配置固定多级审批链、发起人自选与强制默认抄送人。',
    icon: FileCheck2,
  },
  {
    to: '/admin/projects',
    title: '空间管理',
    badge: stats.total_projects,
    desc: '新建与编辑项目协作空间，设置标识 Key、主题色与归档状态。',
    icon: Layers,
  },
  {
    to: '/admin/automations',
    title: '自动化规则',
    badge: stats.total_automations,
    desc: '编排「触发器 → 条件 → 动作」流转规则并查看执行日志。',
    icon: Zap,
  },
  {
    to: '/admin/channels',
    title: '通知渠道',
    badge: stats.total_channels,
    desc: '配置 SMTP 邮件、QQ 机器人、飞书、钉钉与企业微信多渠道推送。',
    icon: BellRing,
  },
  {
    to: '/admin/webhooks',
    title: 'Webhook 集成',
    badge: stats.total_webhooks,
    desc: '配置外部事件推送地址与 HMAC-SHA256 签名密钥。',
    icon: Webhook,
  },
  {
    to: '/admin/audit',
    title: '审计日志',
    desc: '追溯登录、改密、成员变更、任务与审批流等关键操作记录。',
    icon: ShieldCheck,
  },
])

const backupStatusText = computed(() => {
  if (!backupState.supported) {
    return '当前为 PostgreSQL 模式，请使用 pg_dump 备份'
  }
  if (backupState.enabled) {
    return `自动备份已开启 · 每 ${backupState.interval_hours} 小时 · 保留 ${backupState.retain_days} 天`
  }
  return `自动备份未开启 · 保留 ${backupState.retain_days} 天`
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
    showToast(err.message || '加载备份列表失败', 'error')
  } finally {
    backupLoading.value = false
  }
}

async function triggerBackup() {
  if (creatingBackup.value || !backupState.supported) return
  creatingBackup.value = true
  try {
    const created = await apiFetch('/admin/backups', { method: 'POST' })
    showToast(`备份已创建：${created?.name || '快照'}`, 'success')
    await loadBackups()
  } catch (err) {
    showToast(err.message || '创建热备份失败', 'error')
  } finally {
    creatingBackup.value = false
  }
}

async function deleteBackup(item) {
  if (!item?.name || deletingName.value) return
  if (!confirm(`确定删除备份文件「${item.name}」吗？该操作不可撤销。`)) return
  deletingName.value = item.name
  try {
    await apiFetch(`/admin/backups/${encodeURIComponent(item.name)}`, { method: 'DELETE' })
    backupState.items = backupState.items.filter((entry) => entry.name !== item.name)
    showToast('备份文件已删除', 'success')
  } catch (err) {
    showToast(err.message || '删除备份失败', 'error')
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
    showToast(err.message || '加载管理概览失败', 'error')
  } finally {
    loading.value = false
  }
}

function refreshAll() {
  return Promise.all([loadStats(), loadBackups()])
}

onMounted(refreshAll)
</script>
