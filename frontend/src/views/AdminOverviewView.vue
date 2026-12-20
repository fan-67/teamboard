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
      <button type="button" class="tb-btn-ghost !py-1.5 !px-3 text-xs self-start sm:self-center" :disabled="loading" @click="loadStats">
        <RefreshCw class="w-3.5 h-3.5" :class="loading ? 'animate-spin' : ''" />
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
    </template>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import {
  Users, Layers, FileCheck2, KanbanSquare, Zap, Webhook, ShieldCheck,
  RefreshCw, ArrowUpRight,
} from 'lucide-vue-next'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { showToast } = useAuth()
const loading = ref(false)
const loaded = ref(false)

const stats = reactive({
  total_users: 0,
  active_users: 0,
  total_projects: 0,
  total_templates: 0,
  total_automations: 0,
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

onMounted(loadStats)
</script>
