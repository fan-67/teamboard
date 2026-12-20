<template>
  <div class="space-y-7 sm:space-y-8">
    <!-- Hero Greeting Row -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div class="space-y-1">
        <h2 class="text-xl sm:text-2xl font-semibold tracking-tight">{{ greeting }}，{{ user?.name || '成员' }}</h2>
        <p class="text-[13.5px]" style="color: var(--tb-text-muted);">{{ todayLabel }} · 掌握团队待办审批与任务进展</p>
      </div>
      <div class="flex flex-wrap items-center gap-2.5">
        <button type="button" class="tb-btn-ghost" @click="exportOpen = true">
          <Download class="w-4 h-4" />导出周报
        </button>
        <router-link to="/flows" class="tb-btn-ghost">
          <GitPullRequestArrow class="w-4 h-4" />发起流程
        </router-link>
        <router-link to="/tasks?create=1" class="tb-btn-primary">
          <Plus class="w-4 h-4" />新建任务
        </router-link>
      </div>
    </div>

    <!-- KPI Grid (soft tinted icon chips, generous spacing) -->
    <section class="grid grid-cols-2 lg:grid-cols-4 gap-3.5 sm:gap-5">
      <div
        v-for="card in kpiCards"
        :key="card.label"
        class="tb-card p-4 sm:p-5 flex flex-col justify-between gap-4 transition-transform hover:-translate-y-[1px]"
      >
        <div class="flex items-center justify-between gap-2">
          <span class="text-[13px] font-medium" style="color: var(--tb-text-secondary);">{{ card.label }}</span>
          <div class="w-9 h-9 rounded-xl flex items-center justify-center shrink-0" :style="`background: ${card.softBg}; color: ${card.color};`">
            <component :is="card.icon" class="w-[18px] h-[18px]" />
          </div>
        </div>
        <div class="space-y-1">
          <div class="text-2xl sm:text-3xl font-semibold tabular-nums tracking-tight leading-none">{{ card.value }}</div>
          <div class="text-xs" style="color: var(--tb-text-muted);">{{ card.hint }}</div>
        </div>
      </div>
    </section>

    <!-- Bento Main Grid -->
    <section class="grid grid-cols-1 lg:grid-cols-12 gap-4 sm:gap-5">
      <!-- Pending Approvals Inbox -->
      <div class="tb-card p-5 sm:p-6 flex flex-col gap-4 lg:col-span-7">
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <h3 class="text-[15px] font-semibold">待我审批</h3>
            <span
              v-if="todos.length > 0"
              class="text-[11px] font-mono font-medium px-2 py-0.5 rounded-full"
              style="background: var(--tb-warning-soft); color: var(--tb-warning);"
            >{{ todos.length }}</span>
          </div>
          <router-link to="/flows" class="text-[13px] font-medium flex items-center gap-1 hover:opacity-80" style="color: var(--tb-accent-text);">
            查看全部 <ArrowRight class="w-3.5 h-3.5" />
          </router-link>
        </div>

        <div v-if="loading" class="py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">加载中…</div>
        <div v-else-if="todos.length === 0" class="flex-1 flex flex-col items-center justify-center py-10 text-center gap-3">
          <div class="w-12 h-12 rounded-2xl flex items-center justify-center" style="background: var(--tb-success-soft); color: var(--tb-success);">
            <CheckCircle2 class="w-6 h-6" />
          </div>
          <div class="space-y-1">
            <div class="text-sm font-medium">所有审批已清空</div>
            <p class="text-xs" style="color: var(--tb-text-muted);">当前没有需要你处理的流程申请，可以去看板推进新任务。</p>
          </div>
          <router-link to="/tasks" class="tb-btn-ghost mt-1">打开任务看板</router-link>
        </div>
        <div v-else class="divide-y" style="border-color: var(--tb-border);">
          <router-link
            v-for="item in todos.slice(0, 5)"
            :key="item.id"
            :to="`/flows?instance=${item.id}`"
            class="flex items-center justify-between gap-4 py-3.5 hover:bg-[var(--tb-subtle)] -mx-2 px-2.5 rounded-xl transition-colors"
          >
            <div class="min-w-0">
              <div class="text-[14px] font-medium truncate">{{ item.title }}</div>
              <div class="text-xs mt-1 truncate" style="color: var(--tb-text-muted);">
                {{ item.template_name }} · 发起人：{{ item.applicant_name || '-' }}
              </div>
            </div>
            <span class="text-xs font-medium px-2.5 py-1 rounded-full shrink-0" style="background: var(--tb-warning-soft); color: var(--tb-warning);">
              待处理
            </span>
          </router-link>
        </div>
      </div>

      <!-- Task Distribution -->
      <div class="tb-card p-5 sm:p-6 flex flex-col gap-5 lg:col-span-5">
        <div class="flex items-center justify-between">
          <h3 class="text-[15px] font-semibold">任务分布</h3>
          <span class="text-xs font-mono" style="color: var(--tb-text-muted);">共 {{ stats.total_tasks }} 项</span>
        </div>

        <!-- Combined Segmented Bar -->
        <div class="h-3 rounded-full overflow-hidden flex gap-0.5" style="background: var(--tb-subtle);">
          <div
            v-for="bar in bars"
            :key="bar.label"
            class="h-full transition-all duration-300"
            :style="bar.count > 0 ? `width: ${bar.pct}%; background: ${bar.color};` : 'width: 0;'"
          />
        </div>

        <div class="space-y-3 text-[13px]">
          <div v-for="bar in bars" :key="bar.label" class="flex items-center justify-between gap-3 py-1">
            <div class="flex items-center gap-2.5">
              <span class="w-2.5 h-2.5 rounded-full shrink-0" :style="`background: ${bar.color};`" />
              <span style="color: var(--tb-text-secondary);">{{ bar.label }}</span>
            </div>
            <div class="font-mono tabular-nums text-[13px]">
              <span class="font-semibold">{{ bar.count }}</span>
              <span class="ml-1.5 text-xs" style="color: var(--tb-text-muted);">{{ bar.pct }}%</span>
            </div>
          </div>
        </div>

        <div class="mt-auto pt-4 border-t flex items-center justify-between text-[13px]" style="border-color: var(--tb-border);">
          <div class="flex items-center gap-2" style="color: var(--tb-text-muted);">
            <Users class="w-4 h-4" />
            <span>团队成员</span>
          </div>
          <span class="font-mono font-semibold tabular-nums">{{ stats.total_members }} 人</span>
        </div>
      </div>
    </section>

    <!-- Quick Launch Flow Grid (comfortable 2x3 / 3x2 cards with tinted icons) -->
    <section class="space-y-3.5">
      <div class="flex items-center justify-between">
        <h3 class="text-[15px] font-semibold">快捷发起流程</h3>
        <span class="text-xs" style="color: var(--tb-text-muted);">选择模板一键发起申请</span>
      </div>
      <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3.5 sm:gap-4">
        <router-link
          v-for="(tpl, idx) in templates"
          :key="tpl.id"
          :to="`/flows?template=${tpl.id}`"
          class="tb-card p-4 sm:p-5 flex items-start gap-3.5 hover:-translate-y-[1px] hover:border-[var(--tb-accent)] transition-all"
        >
          <div
            class="w-10 h-10 rounded-xl flex items-center justify-center shrink-0"
            :style="tplPalette(idx)"
          >
            <component :is="tplIcon(tpl.name)" class="w-[18px] h-[18px]" />
          </div>
          <div class="min-w-0 space-y-1">
            <div class="text-[14px] font-semibold truncate">{{ tpl.name }}</div>
            <div class="text-xs leading-relaxed line-clamp-2" style="color: var(--tb-text-muted);">{{ tpl.description }}</div>
          </div>
        </router-link>
      </div>
    </section>

    <ExportReportModal :open="exportOpen" @close="exportOpen = false" />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import {
  Plus, ArrowRight, Clock, KanbanSquare, CheckCircle2, AlertTriangle,
  GitPullRequestArrow, Users, Calendar, Wallet, FileText, Package, ClipboardList, Download,
} from 'lucide-vue-next'
import ExportReportModal from '../components/ExportReportModal.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'
import { useRealtime } from '../stores/realtime'

const { user } = useAuth()
const { onEvent } = useRealtime()
let stopListen = null
const loading = ref(true)
const stats = ref({
  todo_flows: 0, total_tasks: 0, todo_tasks: 0, doing_tasks: 0,
  done_tasks: 0, overdue_tasks: 0, total_members: 0, pending_flows: 0,
})
const todos = ref([])
const templates = ref([])
const exportOpen = ref(false)

const greeting = computed(() => {
  const h = new Date().getHours()
  if (h < 12) return '早上好'
  if (h < 18) return '下午好'
  return '晚上好'
})
const todayLabel = computed(() => {
  const d = new Date()
  const days = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']
  return `${d.getMonth() + 1} 月 ${d.getDate()} 日 ${days[d.getDay()]}`
})

const completionRate = computed(() => {
  if (!stats.value.total_tasks) return 0
  return Math.round((stats.value.done_tasks / stats.value.total_tasks) * 100)
})

const kpiCards = computed(() => [
  { label: '待我审批', value: stats.value.todo_flows, hint: `全站待审 ${stats.value.pending_flows} 项`, icon: Clock, softBg: 'var(--tb-warning-soft)', color: 'var(--tb-warning)' },
  { label: '进行中任务', value: stats.value.doing_tasks, hint: `全部任务 ${stats.value.total_tasks} 项`, icon: KanbanSquare, softBg: 'var(--tb-info-soft)', color: 'var(--tb-info)' },
  { label: '已完成率', value: `${completionRate.value}%`, hint: `已完成 ${stats.value.done_tasks} 项`, icon: CheckCircle2, softBg: 'var(--tb-success-soft)', color: 'var(--tb-success)' },
  { label: '已逾期', value: stats.value.overdue_tasks, hint: stats.value.overdue_tasks ? '建议优先处理' : '当前节奏良好', icon: AlertTriangle, softBg: stats.value.overdue_tasks ? 'var(--tb-danger-soft)' : 'var(--tb-subtle)', color: stats.value.overdue_tasks ? 'var(--tb-danger)' : 'var(--tb-text-muted)' },
])

const bars = computed(() => {
  const total = Math.max(stats.value.total_tasks, 1)
  return [
    { label: '待处理', count: stats.value.todo_tasks, pct: Math.round((stats.value.todo_tasks / total) * 100), color: '#94a3b8' },
    { label: '进行中', count: stats.value.doing_tasks, pct: Math.round((stats.value.doing_tasks / total) * 100), color: 'var(--tb-warning)' },
    { label: '已完成', count: stats.value.done_tasks, pct: Math.round((stats.value.done_tasks / total) * 100), color: 'var(--tb-success)' },
  ]
})

function tplIcon(name) {
  if (name.includes('任务')) return ClipboardList
  if (name.includes('活动')) return Calendar
  if (name.includes('预算')) return Wallet
  if (name.includes('请假')) return Clock
  if (name.includes('周报')) return FileText
  if (name.includes('物资')) return Package
  return GitPullRequestArrow
}

function tplPalette(idx) {
  const palettes = [
    'background: var(--tb-accent-soft); color: var(--tb-accent-text);',
    'background: var(--tb-info-soft); color: var(--tb-info);',
    'background: var(--tb-warning-soft); color: var(--tb-warning);',
    'background: var(--tb-success-soft); color: var(--tb-success);',
    'background: var(--tb-danger-soft); color: var(--tb-danger);',
    'background: var(--tb-subtle); color: var(--tb-text-secondary);',
  ]
  return palettes[idx % palettes.length]
}

async function load(silent = false) {
  if (!user.value || user.value.must_change_password) {
    loading.value = false
    return
  }
  if (!silent) loading.value = true
  try {
    const [st, flowRes, tplRes] = await Promise.all([
      apiFetch('/stats/dashboard'),
      apiFetch('/flows/instances?type=todo'),
      apiFetch('/flows/templates'),
    ])
    stats.value = st
    todos.value = flowRes.items || []
    templates.value = tplRes.items || []
  } catch {
    // ignore transient error
  } finally {
    loading.value = false
  }
}

watch(() => user.value?.must_change_password, (val, old) => {
  if (old && !val) load()
})
onMounted(() => {
  load()
  stopListen = onEvent((ev) => {
    const t = ev?.type || ''
    if (t.startsWith('task.') || t.startsWith('flow.') || t.startsWith('project.')) {
      load(true)
    }
  })
})
onUnmounted(() => {
  if (stopListen) stopListen()
})
</script>
