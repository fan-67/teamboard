<template>
  <div class="space-y-6">
    <!-- Hero Header Row -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-4">
      <div class="space-y-1">
        <h2 class="text-xl sm:text-2xl font-semibold tracking-tight">{{ greetingLine }}</h2>
        <p class="text-[13.5px]" style="color: var(--tb-text-muted);">{{ todayLabel }} · {{ t('dashboard.subtitleSuffix') }}</p>
      </div>
      <div class="flex flex-wrap items-center gap-2.5">
        <button type="button" class="tb-btn-ghost" @click="exportOpen = true">
          <Download class="w-4 h-4" />{{ t('dashboard.exportReport') }}
        </button>
        <router-link to="/flows" class="tb-btn-ghost">
          <GitPullRequestArrow class="w-4 h-4" />{{ t('dashboard.launchFlow') }}
        </router-link>
        <router-link to="/tasks?create=1" class="tb-btn-primary">
          <Plus class="w-4 h-4" />{{ t('dashboard.newTask') }}
        </router-link>
      </div>
    </div>

    <!-- Compact Inline Metric Strip -->
    <section class="flex flex-wrap items-center gap-2.5">
      <router-link
        v-for="pill in metricPills"
        :key="pill.key"
        :to="pill.to"
        class="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full border text-xs transition-colors hover:border-[var(--tb-accent)]"
        :style="pill.style"
      >
        <component :is="pill.icon" class="w-3.5 h-3.5 shrink-0" />
        <span class="font-medium">{{ pill.label }}</span>
        <span class="font-mono font-semibold tabular-nums">{{ pill.value }}</span>
      </router-link>
    </section>

    <!-- Main Action Area -->
    <section class="grid grid-cols-1 lg:grid-cols-12 gap-4 sm:gap-5">
      <!-- Reviewer Inbox: Pending Task Reviews (Leads / Reviewers only) -->
      <div
        v-if="isReviewer"
        class="tb-card p-5 sm:p-6 flex flex-col gap-3.5 lg:col-span-12"
        :style="pendingReviewTasks.length > 0 ? 'border-color: color-mix(in srgb, var(--tb-warning) 35%, var(--tb-border));' : ''"
      >
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <ClipboardCheck class="w-4 h-4" style="color: var(--tb-warning);" />
            <h3 class="text-[15px] font-semibold">{{ t('dashboard.pendingReviewCardTitle') }}</h3>
            <span
              v-if="pendingReviewTasks.length > 0"
              class="text-[11px] font-mono font-medium px-2 py-0.5 rounded-full"
              style="background: var(--tb-warning-soft); color: var(--tb-warning);"
            >{{ pendingReviewTasks.length }}</span>
          </div>
          <router-link to="/progress" class="text-[13px] font-medium flex items-center gap-1 hover:opacity-80" style="color: var(--tb-accent-text);">
            {{ t('dashboard.viewAll') }} <ArrowRight class="w-3.5 h-3.5" />
          </router-link>
        </div>

        <div v-if="loading" class="py-6 text-center text-[13px]" style="color: var(--tb-text-muted);">{{ t('dashboard.loading') }}</div>
        <div v-else-if="pendingReviewTasks.length === 0" class="py-4 text-xs" style="color: var(--tb-text-muted);">
          {{ t('dashboard.pendingReviewEmpty') }}
        </div>
        <div v-else class="divide-y" style="border-color: var(--tb-border);">
          <div
            v-for="task in pendingReviewTasks.slice(0, 6)"
            :key="task.id"
            class="py-2.5 first:pt-0.5 last:pb-0.5 space-y-2"
          >
            <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-2.5">
              <router-link :to="`/tasks?task=${task.id}`" class="min-w-0 flex-1 block hover:opacity-85">
                <div class="flex flex-wrap items-center gap-2">
                  <span class="text-[11px] font-mono" style="color: var(--tb-text-muted);">TB-{{ task.id }}</span>
                  <span class="text-[13.5px] font-medium truncate">{{ task.title }}</span>
                  <span
                    v-if="task.milestone_title"
                    class="text-[10px] px-1.5 py-0.5 rounded border"
                    style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-secondary);"
                  >{{ task.milestone_title }}</span>
                </div>
                <div class="text-xs mt-0.5 truncate" style="color: var(--tb-text-muted);">
                  {{ task.assignee || t('tasks.unassigned') }}
                  <span v-if="task.review_note" style="color: var(--tb-text-secondary);"> · {{ task.review_note }}</span>
                </div>
              </router-link>

              <div class="flex items-center gap-1.5 shrink-0">
                <button
                  type="button"
                  class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-medium cursor-pointer transition-opacity hover:opacity-85 disabled:opacity-50"
                  style="background: var(--tb-danger-soft); color: var(--tb-danger);"
                  :disabled="reviewingTaskId === task.id"
                  @click.stop.prevent="openReviewReject(task)"
                >
                  <RotateCcw class="w-3.5 h-3.5" />
                  <span>{{ t('dashboard.reviewRejectBtn') }}</span>
                </button>
                <button
                  type="button"
                  class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-medium cursor-pointer transition-opacity hover:opacity-85 disabled:opacity-50"
                  style="background: var(--tb-success-soft); color: var(--tb-success);"
                  :disabled="reviewingTaskId === task.id"
                  @click.stop.prevent="decideTaskReview(task, 'approve')"
                >
                  <Check class="w-3.5 h-3.5" />
                  <span>{{ t('dashboard.reviewApproveBtn') }}</span>
                </button>
              </div>
            </div>

            <div v-if="rejectingReviewId === task.id" class="flex flex-wrap items-center gap-2 pl-2">
              <input
                v-model="rejectReviewNote"
                type="text"
                class="tb-input !py-1.5 text-xs flex-1 min-w-[200px]"
                :placeholder="t('dashboard.reviewRejectPlaceholder')"
                maxlength="300"
                @keydown.enter.prevent="decideTaskReview(task, 'reject')"
              />
              <button
                type="button"
                class="tb-btn-danger !py-1.5 !px-3 text-xs"
                :disabled="reviewingTaskId === task.id"
                @click="decideTaskReview(task, 'reject')"
              >{{ t('dashboard.confirmRejectBtn') }}</button>
              <button
                type="button"
                class="tb-btn-ghost !py-1.5 !px-2.5 text-xs"
                @click="rejectingReviewId = null"
              >{{ t('tasks.cancelBtn') }}</button>
            </div>
          </div>
        </div>
      </div>

      <!-- Card 1: Pending Approvals Inbox -->
      <div class="tb-card p-5 sm:p-6 flex flex-col gap-4 lg:col-span-6">
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <h3 class="text-[15px] font-semibold">{{ t('dashboard.pendingInboxTitle') }}</h3>
            <span
              v-if="todos.length > 0"
              class="text-[11px] font-mono font-medium px-2 py-0.5 rounded-full"
              style="background: var(--tb-warning-soft); color: var(--tb-warning);"
            >{{ todos.length }}</span>
          </div>
          <router-link to="/flows" class="text-[13px] font-medium flex items-center gap-1 hover:opacity-80" style="color: var(--tb-accent-text);">
            {{ t('dashboard.viewAll') }} <ArrowRight class="w-3.5 h-3.5" />
          </router-link>
        </div>

        <div v-if="loading" class="py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">{{ t('dashboard.loading') }}</div>
        <div v-else-if="todos.length === 0" class="flex-1 flex flex-col items-center justify-center py-10 text-center gap-3">
          <div class="w-12 h-12 rounded-2xl flex items-center justify-center" style="background: var(--tb-success-soft); color: var(--tb-success);">
            <CheckCircle2 class="w-6 h-6" />
          </div>
          <div class="space-y-1">
            <div class="text-sm font-medium">{{ t('dashboard.inboxClearedTitle') }}</div>
            <p class="text-xs max-w-xs" style="color: var(--tb-text-muted);">{{ t('dashboard.inboxClearedDesc') }}</p>
          </div>
          <router-link to="/tasks" class="tb-btn-ghost mt-1 text-xs">{{ t('dashboard.openTaskBoard') }}</router-link>
        </div>
        <div v-else class="divide-y" style="border-color: var(--tb-border);">
          <router-link
            v-for="item in todos.slice(0, 6)"
            :key="item.id"
            :to="`/flows?instance=${item.id}`"
            class="flex items-center justify-between gap-3 py-3 hover:bg-[var(--tb-subtle)] -mx-2 px-2.5 rounded-xl transition-colors"
          >
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-2 min-w-0">
                <span class="text-[11px] font-mono shrink-0" style="color: var(--tb-text-muted);">FL-{{ item.id }}</span>
                <span class="text-[13.5px] font-medium truncate">{{ item.title }}</span>
                <span
                  v-if="item.total_steps > 1"
                  class="text-[10px] font-mono px-1.5 py-0.5 rounded-full shrink-0"
                  style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
                >{{ t('flows.stepProgress', { current: item.current_step, total: item.total_steps }) }}</span>
              </div>
              <div class="text-xs mt-1 truncate" style="color: var(--tb-text-muted);">
                {{ item.template_name }} · {{ t('dashboard.applicantLabel', { name: item.applicant_name || '-' }) }}
              </div>
            </div>

            <div class="flex items-center gap-1.5 shrink-0">
              <button
                type="button"
                class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-medium cursor-pointer transition-opacity hover:opacity-85 disabled:opacity-50"
                style="background: var(--tb-danger-soft); color: var(--tb-danger);"
                :disabled="actingFlowId === item.id"
                @click.stop.prevent="actOnFlow(item, 'reject')"
              >
                <X class="w-3.5 h-3.5" />
                <span>{{ t('dashboard.rejectBtn') }}</span>
              </button>
              <button
                type="button"
                class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-xs font-medium cursor-pointer transition-opacity hover:opacity-85 disabled:opacity-50"
                style="background: var(--tb-success-soft); color: var(--tb-success);"
                :disabled="actingFlowId === item.id"
                @click.stop.prevent="actOnFlow(item, 'approve')"
              >
                <Check class="w-3.5 h-3.5" />
                <span>{{ t('dashboard.approveBtn') }}</span>
              </button>
            </div>
          </router-link>
        </div>
      </div>

      <!-- Card 2: My Active Tasks -->
      <div class="tb-card p-5 sm:p-6 flex flex-col gap-4 lg:col-span-6">
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2">
            <h3 class="text-[15px] font-semibold">{{ t('dashboard.myTasksTitle') }}</h3>
            <span
              v-if="myActiveTasks.length > 0"
              class="text-[11px] font-mono font-medium px-2 py-0.5 rounded-full"
              style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
            >{{ myActiveTasks.length }}</span>
          </div>
          <router-link to="/tasks" class="text-[13px] font-medium flex items-center gap-1 hover:opacity-80" style="color: var(--tb-accent-text);">
            {{ t('dashboard.viewAll') }} <ArrowRight class="w-3.5 h-3.5" />
          </router-link>
        </div>

        <div v-if="loading" class="py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">{{ t('dashboard.loading') }}</div>
        <div v-else-if="visibleActiveTasks.length === 0" class="flex-1 flex flex-col items-center justify-center py-10 text-center gap-3">
          <div class="w-12 h-12 rounded-2xl flex items-center justify-center" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">
            <KanbanSquare class="w-6 h-6" />
          </div>
          <div class="space-y-1">
            <div class="text-sm font-medium">{{ t('dashboard.myTasksEmptyTitle') }}</div>
            <p class="text-xs max-w-xs" style="color: var(--tb-text-muted);">{{ t('dashboard.myTasksEmptyDesc') }}</p>
          </div>
          <router-link to="/tasks?create=1" class="tb-btn-primary mt-1 text-xs">
            <Plus class="w-3.5 h-3.5" />{{ t('dashboard.newTask') }}
          </router-link>
        </div>
        <div v-else class="divide-y" style="border-color: var(--tb-border);">
          <div
            v-for="task in visibleActiveTasks"
            :key="task.id"
            class="flex items-center justify-between gap-3 py-3 hover:bg-[var(--tb-subtle)] -mx-2 px-2.5 rounded-xl transition-colors"
          >
            <div class="flex items-center gap-2.5 min-w-0 flex-1">
              <!-- Direct complete circle when review not required or user is reviewer -->
              <button
                v-if="!taskReviewRequired || isReviewer"
                type="button"
                class="shrink-0 rounded-full p-0.5 transition-colors"
                :class="canCompleteTask(task) ? 'cursor-pointer hover:text-[var(--tb-success)]' : 'cursor-not-allowed opacity-45'"
                style="color: var(--tb-text-muted);"
                :title="t('dashboard.markDoneTitle')"
                :disabled="!canCompleteTask(task) || completingTaskId === task.id"
                @click.stop.prevent="completeTask(task)"
              >
                <Circle class="w-4 h-4" />
              </button>

              <router-link :to="`/tasks?task=${task.id}`" class="min-w-0 flex-1 block">
                <div class="flex items-center gap-2 min-w-0">
                  <span class="text-[13.5px] font-medium truncate">{{ task.title }}</span>
                  <span
                    v-if="task.status === 'doing'"
                    class="text-[10px] px-1.5 py-0.5 rounded font-medium shrink-0"
                    style="background: var(--tb-warning-soft); color: var(--tb-warning);"
                  >{{ t('dashboard.statusDoingBadge') }}</span>
                  <span
                    v-if="task.is_overdue"
                    class="text-[10px] px-1.5 py-0.5 rounded font-medium shrink-0"
                    style="background: var(--tb-danger-soft); color: var(--tb-danger);"
                  >{{ t('tasks.overdue') }}</span>
                </div>
                <div class="text-xs mt-0.5 flex items-center gap-2" style="color: var(--tb-text-muted);">
                  <span class="font-mono">TB-{{ task.id }}</span>
                  <span v-if="task.due_date" class="font-mono tabular-nums">· {{ task.due_date.slice(5) }}</span>
                  <span v-if="task.milestone_title" class="truncate">· {{ task.milestone_title }}</span>
                </div>
              </router-link>
            </div>

            <div class="flex items-center gap-2 shrink-0">
              <!-- Review mode actions for members -->
              <template v-if="taskReviewRequired && !isReviewer">
                <span
                  v-if="task.status === 'review'"
                  class="text-[11px] px-2 py-0.5 rounded-full font-medium"
                  style="background: var(--tb-warning-soft); color: var(--tb-warning);"
                >{{ t('dashboard.reviewPendingChip') }}</span>
                <button
                  v-else-if="canCompleteTask(task)"
                  type="button"
                  class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-[11px] font-medium cursor-pointer transition-opacity hover:opacity-85 disabled:opacity-50"
                  style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
                  :disabled="submittingReviewId === task.id"
                  @click.stop.prevent="submitTaskReview(task)"
                >
                  <Send class="w-3 h-3" />
                  <span>{{ t('dashboard.submitReviewBtn') }}</span>
                </button>
              </template>

              <span class="text-[11px] px-2 py-0.5 rounded font-medium" :style="prioStyle(task.priority)">
                {{ prioLabel(task.priority) }}
              </span>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- Compact Quick Launch Flows -->
    <section v-if="templates.length > 0" class="space-y-2.5">
      <div class="flex items-center justify-between">
        <h3 class="text-xs font-semibold uppercase tracking-wide" style="color: var(--tb-text-secondary);">{{ t('dashboard.quickLaunchTitle') }}</h3>
        <span class="text-xs" style="color: var(--tb-text-muted);">{{ t('dashboard.quickLaunchHint') }}</span>
      </div>
      <div class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-6 gap-2.5">
        <router-link
          v-for="(tpl, idx) in templates"
          :key="tpl.id"
          :to="`/flows?template=${tpl.id}`"
          class="tb-card !rounded-xl px-3 py-2.5 flex items-center gap-2.5 hover:border-[var(--tb-accent)] transition-colors min-w-0"
        >
          <div
            class="w-7 h-7 rounded-lg flex items-center justify-center shrink-0"
            :style="tplPalette(idx)"
          >
            <component :is="tplIcon(tpl.name)" class="w-3.5 h-3.5" />
          </div>
          <span class="text-xs font-medium truncate">{{ tpl.name }}</span>
        </router-link>
      </div>
    </section>

    <ExportReportModal :open="exportOpen" @close="exportOpen = false" />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  Plus, ArrowRight, Clock, KanbanSquare, CheckCircle2, AlertTriangle,
  GitPullRequestArrow, Calendar, Wallet, FileText, Package, ClipboardList, Download,
  Check, X, Circle, ClipboardCheck, RotateCcw, Send,
} from 'lucide-vue-next'
import ExportReportModal from '../components/ExportReportModal.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'
import { useProjects } from '../stores/projects'
import { useRealtime } from '../stores/realtime'

const { t, locale } = useI18n()
const {
  user,
  isReviewer: authIsReviewer,
  workspaceSettings: authWorkspaceSettings,
  showToast,
  refreshTodoCount,
  refreshReviewCount,
} = useAuth()
const { activeProjectId, projects } = useProjects()
const { onEvent } = useRealtime()
let stopListen = null

const isReviewer = computed(() => Boolean(authIsReviewer?.value))
const taskReviewRequired = computed(() => authWorkspaceSettings?.value?.task_review_required !== false)

const loading = ref(true)
const stats = ref({
  todo_flows: 0, total_tasks: 0, todo_tasks: 0, doing_tasks: 0, review_tasks: 0,
  done_tasks: 0, overdue_tasks: 0, total_members: 0, pending_flows: 0,
})
const todos = ref([])
const allTasks = ref([])
const templates = ref([])
const exportOpen = ref(false)
const actingFlowId = ref(null)
const completingTaskId = ref(null)
const submittingReviewId = ref(null)
const reviewingTaskId = ref(null)
const rejectingReviewId = ref(null)
const rejectReviewNote = ref('')

const greeting = computed(() => {
  const h = new Date().getHours()
  if (h < 12) return t('dashboard.greetingMorning')
  if (h < 18) return t('dashboard.greetingAfternoon')
  return t('dashboard.greetingEvening')
})
const greetingLine = computed(() => {
  const name = user.value?.name || t('dashboard.memberFallback')
  return locale.value === 'en-US' ? `${greeting.value}, ${name}` : `${greeting.value}，${name}`
})
const todayLabel = computed(() => {
  const d = new Date()
  if (locale.value === 'en-US') {
    return new Intl.DateTimeFormat('en-US', { weekday: 'short', month: 'short', day: 'numeric' }).format(d)
  }
  const days = ['周日', '周一', '周二', '周三', '周四', '周五', '周六']
  return `${d.getMonth() + 1} 月 ${d.getDate()} 日 ${days[d.getDay()]}`
})

const completionRate = computed(() => {
  if (!stats.value.total_tasks) return 0
  return Math.round((stats.value.done_tasks / stats.value.total_tasks) * 100)
})

const pendingReviewTasks = computed(() =>
  allTasks.value.filter((task) => task.status === 'review'),
)

const reviewMetricCount = computed(() => {
  if (typeof stats.value.review_tasks === 'number' && stats.value.review_tasks >= 0) {
    return stats.value.review_tasks
  }
  return pendingReviewTasks.value.length
})

const metricPills = computed(() => [
  {
    key: 'pending',
    to: '/flows',
    icon: Clock,
    label: t('dashboard.metricPending'),
    value: stats.value.todo_flows,
    style: stats.value.todo_flows > 0
      ? 'background: var(--tb-warning-soft); border-color: transparent; color: var(--tb-warning);'
      : 'background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-secondary);',
  },
  {
    key: 'review',
    to: isReviewer.value ? '/progress' : '/tasks',
    icon: ClipboardCheck,
    label: t('dashboard.metricPendingReview'),
    value: reviewMetricCount.value,
    style: reviewMetricCount.value > 0
      ? 'background: var(--tb-warning-soft); border-color: transparent; color: var(--tb-warning);'
      : 'background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-secondary);',
  },
  {
    key: 'doing',
    to: '/tasks',
    icon: KanbanSquare,
    label: t('dashboard.metricDoing'),
    value: stats.value.doing_tasks,
    style: 'background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-secondary);',
  },
  {
    key: 'doneRate',
    to: '/tasks',
    icon: CheckCircle2,
    label: t('dashboard.metricDoneRate'),
    value: `${completionRate.value}%`,
    style: 'background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-secondary);',
  },
  {
    key: 'overdue',
    to: '/tasks',
    icon: AlertTriangle,
    label: t('dashboard.metricOverdue'),
    value: stats.value.overdue_tasks,
    style: stats.value.overdue_tasks > 0
      ? 'background: var(--tb-danger-soft); border-color: transparent; color: var(--tb-danger);'
      : 'background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-muted);',
  },
])

const priorityOrder = { high: 0, medium: 1, low: 2 }
const activeStatusOrder = { doing: 0, todo: 1, review: 2 }

const myActiveTasks = computed(() => {
  const uid = user.value?.id
  if (!uid) return []
  return allTasks.value
    .filter((task) => task.assignee_id === uid && task.status !== 'done')
    .sort((a, b) => {
      const aOrd = activeStatusOrder[a.status] ?? 3
      const bOrd = activeStatusOrder[b.status] ?? 3
      if (aOrd !== bOrd) return aOrd - bOrd

      const aDue = a.due_date || ''
      const bDue = b.due_date || ''
      if (aDue && bDue && aDue !== bDue) return aDue.localeCompare(bDue)
      if (aDue && !bDue) return -1
      if (!aDue && bDue) return 1

      const aPrio = priorityOrder[a.priority] ?? 3
      const bPrio = priorityOrder[b.priority] ?? 3
      if (aPrio !== bPrio) return aPrio - bPrio

      return b.id - a.id
    })
})

const visibleActiveTasks = computed(() => myActiveTasks.value.slice(0, 8))

function canCompleteTask(task) {
  if (!task) return false
  const u = user.value
  if (!u) return false
  return Boolean(u.is_admin || task.creator_id === u.id || task.assignee_id === u.id)
}

function prioLabel(p) {
  return { high: t('tasks.priorityHigh'), medium: t('tasks.priorityMedium'), low: t('tasks.priorityLow') }[p] || p
}

function prioStyle(p) {
  if (p === 'high') return 'background: var(--tb-danger-soft); color: var(--tb-danger);'
  if (p === 'medium') return 'background: var(--tb-warning-soft); color: var(--tb-warning);'
  return 'background: var(--tb-accent-soft); color: var(--tb-accent-text);'
}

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

async function actOnFlow(item, action) {
  if (!item?.id || actingFlowId.value === item.id) return
  actingFlowId.value = item.id
  try {
    await apiFetch(`/flows/instances/${item.id}/${action}`, {
      method: 'POST',
      body: { comment: '' },
    })
    showToast(
      action === 'approve' ? t('dashboard.flowApprovedToast') : t('dashboard.flowRejectedToast'),
      'success',
    )
    await Promise.all([refreshTodoCount(), load(true)])
  } catch (err) {
    showToast(err?.message || t('dashboard.flowActionError'), 'error')
  } finally {
    actingFlowId.value = null
  }
}

async function submitTaskReview(task) {
  if (!canCompleteTask(task) || submittingReviewId.value === task.id) return
  submittingReviewId.value = task.id
  try {
    const updated = await apiFetch(`/tasks/${task.id}/submit-review`, {
      method: 'POST',
      body: { note: '' },
    })
    allTasks.value = allTasks.value.map((item) => (item.id === task.id ? { ...item, ...updated } : item))
    showToast(t('dashboard.submittedReviewToast'), 'success')
    await Promise.all([load(true), refreshReviewCount?.()])
  } catch (err) {
    showToast(err?.message || t('dashboard.submitReviewError'), 'error')
  } finally {
    submittingReviewId.value = null
  }
}

function openReviewReject(task) {
  rejectingReviewId.value = task.id
  rejectReviewNote.value = ''
}

async function decideTaskReview(task, decision) {
  if (!task?.id || reviewingTaskId.value === task.id) return
  reviewingTaskId.value = task.id
  const note = decision === 'reject' ? rejectReviewNote.value.trim() : ''
  try {
    const updated = await apiFetch(`/tasks/${task.id}/review`, {
      method: 'POST',
      body: { decision, note },
    })
    rejectingReviewId.value = null
    rejectReviewNote.value = ''
    allTasks.value = allTasks.value.map((item) => (item.id === task.id ? { ...item, ...updated } : item))
    showToast(
      decision === 'approve' ? t('dashboard.reviewApprovedToast') : t('dashboard.reviewRejectedToast'),
      'success',
    )
    await Promise.all([load(true), refreshReviewCount?.()])
  } catch (err) {
    showToast(err?.message || t('dashboard.reviewActionError'), 'error')
  } finally {
    reviewingTaskId.value = null
  }
}

async function completeTask(task) {
  if (!canCompleteTask(task) || completingTaskId.value === task.id) return
  completingTaskId.value = task.id
  const prevTasks = allTasks.value
  const prevStats = { ...stats.value }

  allTasks.value = allTasks.value.map((item) =>
    item.id === task.id ? { ...item, status: 'done', progress: 100 } : item,
  )
  stats.value = {
    ...stats.value,
    done_tasks: stats.value.done_tasks + 1,
    doing_tasks: task.status === 'doing' ? Math.max(0, stats.value.doing_tasks - 1) : stats.value.doing_tasks,
    todo_tasks: task.status === 'todo' ? Math.max(0, stats.value.todo_tasks - 1) : stats.value.todo_tasks,
  }

  try {
    await apiFetch(`/tasks/${task.id}`, {
      method: 'PUT',
      body: {
        project_id: task.project_id || activeProjectId.value || projects.value[0]?.id || 1,
        title: task.title,
        assignee_id: task.assignee_id ?? null,
        due_date: task.due_date || '',
        status: 'done',
        description: task.description || '',
        progress: 100,
        priority: task.priority || 'medium',
        tags: Array.isArray(task.tags) ? task.tags : [],
        milestone_id: task.milestone_id ?? null,
      },
    })
    showToast(t('dashboard.taskCompletedToast'), 'success')
    load(true)
  } catch (err) {
    allTasks.value = prevTasks
    stats.value = prevStats
    showToast(err?.message || t('dashboard.taskCompleteError'), 'error')
  } finally {
    completingTaskId.value = null
  }
}

async function load(silent = false) {
  if (!user.value || user.value.must_change_password) {
    loading.value = false
    return
  }
  if (!silent) loading.value = true
  try {
    const taskPath = activeProjectId.value > 0 ? `/tasks?project_id=${activeProjectId.value}` : '/tasks'
    const [st, flowRes, tplRes, taskRes] = await Promise.all([
      apiFetch('/stats/dashboard'),
      apiFetch('/flows/instances?type=todo'),
      apiFetch('/flows/templates'),
      apiFetch(taskPath),
    ])
    stats.value = st
    todos.value = flowRes.items || []
    templates.value = tplRes.items || []
    allTasks.value = taskRes.items || []
  } catch {
    // ignore transient error
  } finally {
    loading.value = false
  }
}

watch(() => user.value?.must_change_password, (val, old) => {
  if (old && !val) load()
})
watch(activeProjectId, () => {
  load(true)
})
onMounted(() => {
  load()
  stopListen = onEvent((ev) => {
    const evType = ev?.type || ''
    if (evType.startsWith('task.') || evType.startsWith('flow.') || evType.startsWith('project.') || evType === 'settings.updated') {
      load(true)
    }
  })
})
onUnmounted(() => {
  if (stopListen) stopListen()
})
</script>
