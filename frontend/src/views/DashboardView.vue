<template>
  <div class="space-y-6">
    <!-- Welcome Row -->
    <div class="flex flex-col sm:flex-row sm:items-end justify-between gap-3">
      <div>
        <h2 class="text-lg font-semibold tracking-tight">你好，{{ user?.name || '成员' }}</h2>
        <p class="text-xs mt-1" style="color: var(--tb-text-muted);">这里汇总了你的待办审批、团队任务进度与快捷入口。</p>
      </div>
      <div class="flex items-center gap-2">
        <router-link to="/tasks?create=1" class="tb-btn-primary">
          <Plus class="w-3.5 h-3.5" />新建任务
        </router-link>
        <router-link to="/flows" class="tb-btn-ghost">发起流程</router-link>
      </div>
    </div>

    <!-- KPI Grid -->
    <section class="grid grid-cols-2 lg:grid-cols-4 gap-3.5">
      <div v-for="card in kpiCards" :key="card.label" class="tb-card p-4 space-y-2">
        <div class="flex items-center justify-between text-xs" style="color: var(--tb-text-muted);">
          <span>{{ card.label }}</span>
          <component :is="card.icon" class="w-4 h-4 opacity-70" />
        </div>
        <div class="text-2xl font-semibold tabular-nums tracking-tight">{{ card.value }}</div>
        <div class="text-[11px]" :style="card.accent ? `color: ${card.accent};` : 'color: var(--tb-text-muted);'">{{ card.hint }}</div>
      </div>
    </section>

    <!-- Main 2-Column Content -->
    <section class="grid grid-cols-1 lg:grid-cols-3 gap-4">
      <!-- Pending Approvals -->
      <div class="tb-card p-4 space-y-3 lg:col-span-2">
        <div class="flex items-center justify-between">
          <h3 class="text-sm font-semibold">待我审批</h3>
          <router-link to="/flows" class="text-xs flex items-center gap-0.5 hover:underline" style="color: var(--tb-accent-text);">
            查看全部 <ArrowRight class="w-3 h-3" />
          </router-link>
        </div>
        <div v-if="loading" class="py-8 text-center text-xs" style="color: var(--tb-text-muted);">加载中…</div>
        <div v-else-if="todos.length === 0" class="py-8 text-center text-xs" style="color: var(--tb-text-muted);">
          当前没有待处理审批，干得漂亮。
        </div>
        <div v-else class="divide-y" style="border-color: var(--tb-border);">
          <router-link
            v-for="item in todos.slice(0, 5)"
            :key="item.id"
            :to="`/flows?instance=${item.id}`"
            class="flex items-center justify-between gap-3 py-2.5 hover:bg-[var(--tb-subtle)] -mx-2 px-2 rounded-lg transition-colors"
          >
            <div class="min-w-0">
              <div class="text-sm font-medium truncate">{{ item.title }}</div>
              <div class="text-xs mt-0.5 truncate" style="color: var(--tb-text-muted);">
                {{ item.template_name }} · 发起人：{{ item.applicant_name || '-' }}
              </div>
            </div>
            <span class="text-[11px] font-medium px-2 py-0.5 rounded-full shrink-0" style="background: var(--tb-warning-soft); color: var(--tb-warning);">
              待处理
            </span>
          </router-link>
        </div>
      </div>

      <!-- Task Distribution -->
      <div class="tb-card p-4 space-y-4">
        <h3 class="text-sm font-semibold">任务分布</h3>
        <div class="space-y-3 text-xs">
          <div v-for="bar in bars" :key="bar.label" class="space-y-1.5">
            <div class="flex items-center justify-between">
              <span style="color: var(--tb-text-secondary);">{{ bar.label }}</span>
              <span class="font-mono tabular-nums">{{ bar.count }} ({{ bar.pct }}%)</span>
            </div>
            <div class="h-2 rounded-full overflow-hidden" style="background: var(--tb-subtle);">
              <div class="h-full rounded-full transition-all duration-300" :style="`width: ${bar.pct}%; background: ${bar.color};`" />
            </div>
          </div>
        </div>
        <div class="pt-3 border-t flex items-center justify-between text-xs" style="border-color: var(--tb-border); color: var(--tb-text-muted);">
          <span>团队成员</span>
          <span class="font-mono tabular-nums" style="color: var(--tb-text);">{{ stats.total_members }} 人</span>
        </div>
      </div>
    </section>

    <!-- Quick Launch Templates -->
    <section class="space-y-2.5">
      <h3 class="text-sm font-semibold">快捷发起流程</h3>
      <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-2.5">
        <router-link
          v-for="tpl in templates"
          :key="tpl.id"
          :to="`/flows?template=${tpl.id}`"
          class="tb-card p-3 hover:border-[var(--tb-accent)] transition-colors space-y-1"
        >
          <div class="text-xs font-medium truncate">{{ tpl.name }}</div>
          <div class="text-[11px] line-clamp-1" style="color: var(--tb-text-muted);">{{ tpl.description }}</div>
        </router-link>
      </div>
    </section>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { Plus, ArrowRight, Clock, KanbanSquare, CheckCircle2, AlertTriangle } from 'lucide-vue-next'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { user } = useAuth()
const loading = ref(true)
const stats = ref({
  todo_flows: 0, total_tasks: 0, todo_tasks: 0, doing_tasks: 0,
  done_tasks: 0, overdue_tasks: 0, total_members: 0, pending_flows: 0,
})
const todos = ref([])
const templates = ref([])

const completionRate = computed(() => {
  if (!stats.value.total_tasks) return 0
  return Math.round((stats.value.done_tasks / stats.value.total_tasks) * 100)
})

const kpiCards = computed(() => [
  { label: '待我审批', value: stats.value.todo_flows, hint: `全站待审 ${stats.value.pending_flows} 项`, icon: Clock, accent: stats.value.todo_flows ? 'var(--tb-warning)' : '' },
  { label: '进行中任务', value: stats.value.doing_tasks, hint: `全部任务 ${stats.value.total_tasks} 项`, icon: KanbanSquare },
  { label: '已完成率', value: `${completionRate.value}%`, hint: `已完成 ${stats.value.done_tasks} 项`, icon: CheckCircle2, accent: 'var(--tb-success)' },
  { label: '已逾期', value: stats.value.overdue_tasks, hint: stats.value.overdue_tasks ? '建议优先推进' : '节奏良好', icon: AlertTriangle, accent: stats.value.overdue_tasks ? 'var(--tb-danger)' : '' },
])

const bars = computed(() => {
  const total = Math.max(stats.value.total_tasks, 1)
  return [
    { label: '待处理', count: stats.value.todo_tasks, pct: Math.round((stats.value.todo_tasks / total) * 100), color: '#94a3b8' },
    { label: '进行中', count: stats.value.doing_tasks, pct: Math.round((stats.value.doing_tasks / total) * 100), color: 'var(--tb-warning)' },
    { label: '已完成', count: stats.value.done_tasks, pct: Math.round((stats.value.done_tasks / total) * 100), color: 'var(--tb-success)' },
  ]
})

async function load() {
  if (!user.value || user.value.must_change_password) {
    loading.value = false
    return
  }
  loading.value = true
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
onMounted(load)
</script>
