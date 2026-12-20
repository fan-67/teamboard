<template>
  <div class="yc-dashboard">
    <!-- Welcome Banner -->
    <section class="yc-welcome yc-card">
      <div class="yc-welcome-info">
        <div class="yc-welcome-greeting">
          <h2>{{ greetingText }}，{{ user?.name || user?.username || '成员' }}</h2>
          <span class="yc-badge yc-badge-info">{{ user?.team_role || user?.role || '团队成员' }}</span>
        </div>
        <p class="yc-welcome-date">
          今天是 {{ formattedToday }} · 欢迎回到云创团队智慧调度系统
        </p>
      </div>
      <div class="yc-welcome-actions">
        <RouterLink to="/tasks" class="yc-btn yc-btn-secondary">查看任务看板</RouterLink>
        <RouterLink to="/flows" class="yc-btn yc-btn-primary">进入流程中心</RouterLink>
      </div>
    </section>

    <div v-if="loadError" class="yc-alert yc-alert-error">
      {{ loadError }}
    </div>

    <!-- 4 Summary Stat Cards -->
    <section class="yc-stats-grid" aria-label="核心数据概览">
      <div class="yc-stat-card yc-card">
        <div class="yc-stat-top">
          <span class="yc-stat-label">待我审批</span>
          <span class="yc-stat-pill yc-pill-amber">流程</span>
        </div>
        <div class="yc-stat-value">{{ loading ? '—' : todos.length }}</div>
        <div class="yc-stat-sub">需要当前账号处理的审批事项</div>
      </div>

      <div class="yc-stat-card yc-card">
        <div class="yc-stat-top">
          <span class="yc-stat-label">进行中任务</span>
          <span class="yc-stat-pill yc-pill-blue">执行</span>
        </div>
        <div class="yc-stat-value">{{ loading ? '—' : doingCount }}</div>
        <div class="yc-stat-sub">当前正在推进的团队任务</div>
      </div>

      <div class="yc-stat-card yc-card">
        <div class="yc-stat-top">
          <span class="yc-stat-label">全部任务</span>
          <span class="yc-stat-pill yc-pill-navy">总览</span>
        </div>
        <div class="yc-stat-value">{{ loading ? '—' : tasks.length }}</div>
        <div class="yc-stat-sub">含人工创建与流程流转任务</div>
      </div>

      <div class="yc-stat-card yc-card">
        <div class="yc-stat-top">
          <span class="yc-stat-label">已完成率</span>
          <span class="yc-stat-pill yc-pill-green">效率</span>
        </div>
        <div class="yc-stat-value">{{ loading ? '—' : `${completionRate}%` }}</div>
        <div class="yc-stat-sub">已完成 {{ doneCount }} / {{ tasks.length }} 项</div>
      </div>
    </section>

    <!-- Quick Launch Flow Templates -->
    <section class="yc-card">
      <div class="yc-card-header">
        <div>
          <h3 class="yc-card-title">快捷发起流程</h3>
          <p class="yc-section-desc">选择模板直接跳转流程中心填写并发起审批</p>
        </div>
        <RouterLink to="/flows" class="yc-link-more">全部流程 →</RouterLink>
      </div>
      <div class="yc-card-body">
        <div v-if="loading" class="yc-tpl-grid">
          <div v-for="n in 3" :key="n" class="yc-skeleton yc-tpl-skeleton" />
        </div>
        <div v-else-if="templates.length === 0" class="yc-empty">
          暂无可用的流程模板
        </div>
        <div v-else class="yc-tpl-grid">
          <button
            v-for="tpl in templates"
            :key="tpl.id"
            type="button"
            class="yc-tpl-card"
            @click="launchTemplate(tpl.id)"
          >
            <div class="yc-tpl-head">
              <span class="yc-tpl-badge" :class="`is-${tpl.color || 'blue'}`">
                {{ tpl.name?.slice(0, 1) || '流' }}
              </span>
              <span v-if="tpl.estimated_minutes" class="yc-tpl-time">
                约 {{ tpl.estimated_minutes }} 分钟
              </span>
            </div>
            <div class="yc-tpl-name">{{ tpl.name }}</div>
            <div class="yc-tpl-desc">{{ tpl.description || '点击快速发起该流程' }}</div>
            <div class="yc-tpl-action">立即发起 →</div>
          </button>
        </div>
      </div>
    </section>

    <!-- Pending Todos & Recent Tasks -->
    <section class="yc-preview-grid">
      <!-- Pending Todos -->
      <div class="yc-card">
        <div class="yc-card-header">
          <h3 class="yc-card-title">待我审批</h3>
          <RouterLink to="/flows" class="yc-link-more">处理待办 →</RouterLink>
        </div>
        <div class="yc-card-body yc-list-body">
          <div v-if="loading" class="yc-list-skeleton">
            <div v-for="n in 3" :key="n" class="yc-skeleton yc-row-skeleton" />
          </div>
          <div v-else-if="recentTodos.length === 0" class="yc-empty">
            暂无待您审批的流程，保持轻松节奏
          </div>
          <ul v-else class="yc-item-list">
            <li
              v-for="item in recentTodos"
              :key="item.id"
              class="yc-item-row yc-item-clickable"
              @click="router.push('/flows')"
            >
              <div class="yc-item-main">
                <div class="yc-item-title">{{ item.title || item.template_name }}</div>
                <div class="yc-item-meta">
                  <span>{{ item.template_name }}</span>
                  <span>·</span>
                  <span>申请人：{{ item.applicant_name || '未知' }}</span>
                  <template v-if="item.due_date">
                    <span>·</span>
                    <span>截止：{{ item.due_date }}</span>
                  </template>
                </div>
              </div>
              <div class="yc-item-side">
                <span class="yc-badge" :class="priorityClass(item.priority)">
                  {{ priorityLabel(item.priority) }}
                </span>
              </div>
            </li>
          </ul>
        </div>
      </div>

      <!-- Recent Tasks -->
      <div class="yc-card">
        <div class="yc-card-header">
          <h3 class="yc-card-title">最近任务</h3>
          <RouterLink to="/tasks" class="yc-link-more">管理任务 →</RouterLink>
        </div>
        <div class="yc-card-body yc-list-body">
          <div v-if="loading" class="yc-list-skeleton">
            <div v-for="n in 3" :key="n" class="yc-skeleton yc-row-skeleton" />
          </div>
          <div v-else-if="recentTasks.length === 0" class="yc-empty">
            当前还没有任务记录
          </div>
          <ul v-else class="yc-item-list">
            <li
              v-for="task in recentTasks"
              :key="task.id"
              class="yc-item-row yc-item-clickable"
              @click="router.push('/tasks')"
            >
              <div class="yc-item-main">
                <div class="yc-item-title-line">
                  <span class="yc-item-title">{{ task.title }}</span>
                  <span v-if="task.is_overdue" class="yc-badge yc-badge-danger">已逾期</span>
                </div>
                <div class="yc-item-meta">
                  <span>负责人：{{ task.assignee || '未指派' }}</span>
                  <template v-if="task.due_date">
                    <span>·</span>
                    <span>截止：{{ task.due_date }}</span>
                  </template>
                </div>
              </div>
              <div class="yc-item-side yc-task-side">
                <span class="yc-badge" :class="statusClass(task.status)">
                  {{ statusLabel(task.status) }}
                </span>
                <div class="yc-mini-progress" :title="`进度 ${task.progress || 0}%`">
                  <div class="yc-mini-progress-bar" :style="{ width: `${task.progress || 0}%` }" />
                </div>
              </div>
            </li>
          </ul>
        </div>
      </div>
    </section>
  </div>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const router = useRouter()
const { user, todoCount } = useAuth()

const loading = ref(false)
const loadError = ref('')
const todos = ref([])
const tasks = ref([])
const templates = ref([])

const greetingText = computed(() => {
  const hour = new Date().getHours()
  if (hour < 12) return '上午好'
  if (hour < 18) return '下午好'
  return '晚上好'
})

const formattedToday = computed(() => {
  const now = new Date()
  const weekdays = ['星期日', '星期一', '星期二', '星期三', '星期四', '星期五', '星期六']
  return `${now.getFullYear()}年${now.getMonth() + 1}月${now.getDate()}日 ${weekdays[now.getDay()]}`
})

const doingCount = computed(
  () => tasks.value.filter((task) => task.status === 'doing').length
)

const doneCount = computed(
  () => tasks.value.filter((task) => task.status === 'done').length
)

const completionRate = computed(() => {
  if (tasks.value.length === 0) return 0
  return Math.round((doneCount.value / tasks.value.length) * 100)
})

const recentTodos = computed(() => todos.value.slice(0, 5))
const recentTasks = computed(() => tasks.value.slice(0, 5))

function priorityLabel(priority) {
  if (priority === 'high') return '高优先级'
  if (priority === 'low') return '低优先级'
  return '普通'
}

function priorityClass(priority) {
  if (priority === 'high') return 'yc-badge-danger'
  if (priority === 'low') return 'yc-badge-neutral'
  return 'yc-badge-info'
}

function statusLabel(status) {
  if (status === 'doing') return '进行中'
  if (status === 'done') return '已完成'
  return '待办'
}

function statusClass(status) {
  if (status === 'doing') return 'yc-badge-info'
  if (status === 'done') return 'yc-badge-success'
  return 'yc-badge-warning'
}

function launchTemplate(templateId) {
  router.push({ path: '/flows', query: { template: templateId } })
}

async function fetchDashboardData() {
  if (!user.value || user.value.must_change_password) {
    return
  }
  loading.value = true
  loadError.value = ''
  try {
    const [todoRes, taskRes, tplRes] = await Promise.all([
      apiFetch('/flows/instances?type=todo'),
      apiFetch('/tasks'),
      apiFetch('/flows/templates'),
    ])
    todos.value = Array.isArray(todoRes?.items) ? todoRes.items : []
    tasks.value = Array.isArray(taskRes?.items) ? taskRes.items : []
    templates.value = Array.isArray(tplRes?.items) ? tplRes.items : []
    todoCount.value =
      typeof todoRes?.total === 'number' ? todoRes.total : todos.value.length
  } catch (err) {
    loadError.value = err?.message || '工作台数据加载失败，请稍后刷新'
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchDashboardData()
})

watch(
  () => user.value?.must_change_password,
  (mustChange, prevMustChange) => {
    if (prevMustChange === true && mustChange === false) {
      fetchDashboardData()
    }
  }
)
</script>

<style scoped>
.yc-dashboard {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.yc-welcome {
  padding: 22px 24px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
  background: linear-gradient(120deg, #ffffff 0%, #f5f9ff 100%);
}

.yc-welcome-greeting {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.yc-welcome-greeting h2 {
  font-size: 20px;
  font-weight: 700;
  color: var(--yc-primary);
}

.yc-welcome-date {
  margin-top: 6px;
  font-size: 13px;
  color: var(--yc-text-muted);
}

.yc-welcome-actions {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

/* Stat Cards */
.yc-stats-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 16px;
}

.yc-stat-card {
  padding: 18px 20px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.yc-stat-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.yc-stat-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--yc-text-secondary);
}

.yc-stat-pill {
  padding: 2px 8px;
  border-radius: 6px;
  font-size: 11px;
  font-weight: 600;
}

.yc-pill-amber {
  background: var(--yc-warning-bg);
  color: var(--yc-warning);
}

.yc-pill-blue {
  background: var(--yc-info-bg);
  color: var(--yc-info);
}

.yc-pill-navy {
  background: var(--yc-accent-soft);
  color: var(--yc-primary);
}

.yc-pill-green {
  background: var(--yc-success-bg);
  color: var(--yc-success);
}

.yc-stat-value {
  font-size: 28px;
  font-weight: 700;
  color: var(--yc-primary);
  line-height: 1.2;
}

.yc-stat-sub {
  font-size: 12px;
  color: var(--yc-text-muted);
}

/* Templates */
.yc-section-desc {
  margin-top: 2px;
  font-size: 12px;
  color: var(--yc-text-muted);
}

.yc-link-more {
  font-size: 13px;
  font-weight: 500;
  color: var(--yc-accent);
  white-space: nowrap;
}

.yc-link-more:hover {
  text-decoration: underline;
}

.yc-tpl-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(230px, 1fr));
  gap: 14px;
}

.yc-tpl-card {
  text-align: left;
  padding: 16px;
  border-radius: var(--yc-radius-md);
  border: 1px solid var(--yc-border);
  background: var(--yc-surface-subtle);
  display: flex;
  flex-direction: column;
  gap: 8px;
  transition: transform 0.16s ease, border-color 0.16s ease, box-shadow 0.16s ease, background-color 0.16s ease;
}

.yc-tpl-card:hover {
  transform: translateY(-2px);
  border-color: var(--yc-accent);
  background: var(--yc-surface);
  box-shadow: var(--yc-shadow-md);
}

.yc-tpl-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.yc-tpl-badge {
  width: 34px;
  height: 34px;
  border-radius: 9px;
  display: grid;
  place-items: center;
  font-size: 15px;
  font-weight: 700;
  color: #ffffff;
  background: var(--yc-accent);
}

.yc-tpl-badge.is-navy {
  background: var(--yc-primary);
}

.yc-tpl-badge.is-green {
  background: var(--yc-success);
}

.yc-tpl-badge.is-amber,
.yc-tpl-badge.is-orange {
  background: var(--yc-warning);
}

.yc-tpl-time {
  font-size: 12px;
  color: var(--yc-text-muted);
}

.yc-tpl-name {
  font-size: 15px;
  font-weight: 600;
  color: var(--yc-text);
}

.yc-tpl-desc {
  font-size: 12px;
  color: var(--yc-text-secondary);
  line-height: 1.45;
  flex: 1;
}

.yc-tpl-action {
  font-size: 12px;
  font-weight: 600;
  color: var(--yc-accent);
  margin-top: 2px;
}

/* Previews */
.yc-preview-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 20px;
}

.yc-list-body {
  padding: 8px 20px 16px;
}

.yc-item-list {
  list-style: none;
  margin: 0;
  padding: 0;
}

.yc-item-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 6px;
  border-bottom: 1px solid var(--yc-border);
  border-radius: 8px;
  transition: background-color 0.14s ease;
}

.yc-item-row:last-child {
  border-bottom: none;
}

.yc-item-clickable {
  cursor: pointer;
}

.yc-item-clickable:hover {
  background: var(--yc-surface-subtle);
}

.yc-item-main {
  min-width: 0;
  flex: 1;
}

.yc-item-title-line {
  display: flex;
  align-items: center;
  gap: 8px;
}

.yc-item-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--yc-text);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.yc-item-meta {
  margin-top: 4px;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  font-size: 12px;
  color: var(--yc-text-muted);
}

.yc-item-side {
  flex-shrink: 0;
}

.yc-task-side {
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  gap: 6px;
}

.yc-mini-progress {
  width: 68px;
  height: 5px;
  border-radius: 999px;
  background: #e2e8f0;
  overflow: hidden;
}

.yc-mini-progress-bar {
  height: 100%;
  background: var(--yc-accent);
  border-radius: 999px;
}

.yc-tpl-skeleton {
  height: 128px;
}

.yc-list-skeleton {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 10px 0;
}

.yc-row-skeleton {
  height: 52px;
}

@media (max-width: 1100px) {
  .yc-stats-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .yc-preview-grid {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 560px) {
  .yc-stats-grid {
    grid-template-columns: 1fr;
  }
}
</style>
