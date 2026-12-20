<template>
  <div class="tasks-page">
    <header class="page-header">
      <div class="header-main">
        <div class="title-block">
          <span class="eyebrow">TASK MANAGEMENT</span>
          <h1>任务管理</h1>
          <p class="subtitle">统筹团队手动任务与流程联动事项，支持看板拖拽式流转与列表追踪</p>
        </div>
        <div class="header-actions">
          <div class="view-switch" role="group" aria-label="视图切换">
            <button
              type="button"
              class="switch-btn"
              :class="{ active: viewMode === 'kanban' }"
              @click="viewMode = 'kanban'"
            >
              看板视图
            </button>
            <button
              type="button"
              class="switch-btn"
              :class="{ active: viewMode === 'list' }"
              @click="viewMode = 'list'"
            >
              列表视图
            </button>
          </div>
          <button type="button" class="btn-primary" @click="openCreateModal">
            + 新建任务
          </button>
        </div>
      </div>

      <div class="stats-strip">
        <div class="stat-pill">
          <span class="stat-label">全部任务</span>
          <strong class="stat-value">{{ stats.total }}</strong>
        </div>
        <div class="stat-pill">
          <span class="stat-label">待处理</span>
          <strong class="stat-value">{{ stats.todo }}</strong>
        </div>
        <div class="stat-pill">
          <span class="stat-label">进行中</span>
          <strong class="stat-value accent">{{ stats.doing }}</strong>
        </div>
        <div class="stat-pill">
          <span class="stat-label">已完成</span>
          <strong class="stat-value success">{{ stats.done }}</strong>
        </div>
        <div class="stat-pill" :class="{ warn: stats.overdue > 0 }">
          <span class="stat-label">已逾期</span>
          <strong class="stat-value" :class="{ danger: stats.overdue > 0 }">
            {{ stats.overdue }}
          </strong>
        </div>
      </div>
    </header>

    <section class="toolbar-card">
      <div class="search-box">
        <input
          v-model.trim="searchQuery"
          type="search"
          class="input-control"
          placeholder="搜索任务标题或负责人姓名..."
          aria-label="搜索任务"
        />
      </div>
      <div class="filter-group" role="group" aria-label="优先级筛选">
        <span class="filter-label">优先级：</span>
        <button
          v-for="opt in priorityFilters"
          :key="opt.value"
          type="button"
          class="filter-chip"
          :class="{ active: priorityFilter === opt.value }"
          @click="priorityFilter = opt.value"
        >
          {{ opt.label }}
        </button>
      </div>
      <button
        type="button"
        class="btn-ghost btn-sm"
        :disabled="loading"
        @click="loadTasks"
      >
        {{ loading ? '刷新中...' : '刷新' }}
      </button>
    </section>

    <div v-if="loadError" class="error-banner">
      <span>{{ loadError }}</span>
      <button type="button" class="btn-ghost btn-sm" @click="loadTasks">重试</button>
    </div>

    <div v-if="loading && tasks.length === 0" class="state-card">
      <div class="spinner" aria-hidden="true"></div>
      <p>正在加载任务列表...</p>
    </div>

    <!-- 看板视图 -->
    <section v-else-if="viewMode === 'kanban'" class="kanban-board">
      <div v-for="col in statusColumns" :key="col.key" class="kanban-col">
        <header class="kanban-col-head">
          <div class="col-title-wrap">
            <span class="status-dot" :class="`dot-${col.key}`"></span>
            <h2>{{ col.label }}</h2>
          </div>
          <span class="col-count">{{ tasksByStatus[col.key].length }}</span>
        </header>

        <div class="kanban-col-body">
          <div v-if="tasksByStatus[col.key].length === 0" class="col-empty">
            暂无{{ col.label }}任务
          </div>

          <article
            v-for="task in tasksByStatus[col.key]"
            :key="task.id"
            class="task-card"
            :class="{
              'is-overdue': task.is_overdue,
              'is-flow': task.source === 'flow'
            }"
          >
            <div class="card-top">
              <span class="priority-badge" :class="`priority-${task.priority}`">
                {{ priorityLabel(task.priority) }}
              </span>
              <div class="badge-group">
                <span v-if="task.is_overdue" class="badge badge-overdue">已逾期</span>
                <router-link
                  v-if="task.source === 'flow'"
                  :to="flowLinkFor(task)"
                  class="badge badge-flow"
                  title="点击前往流程中心查看"
                >
                  流程联动
                </router-link>
              </div>
            </div>

            <h3 class="task-title">{{ task.title }}</h3>
            <p v-if="task.description" class="task-desc">{{ task.description }}</p>

            <div class="task-meta">
              <div class="meta-item">
                <span class="meta-k">负责人</span>
                <span class="meta-v">{{ task.assignee || '未分配' }}</span>
              </div>
              <div class="meta-item">
                <span class="meta-k">截止</span>
                <span class="meta-v" :class="{ 'text-danger': task.is_overdue }">
                  {{ task.due_date || '无期限' }}
                </span>
              </div>
            </div>

            <div class="progress-row">
              <div class="progress-track">
                <div
                  class="progress-fill"
                  :class="{ done: task.progress >= 100 }"
                  :style="{ width: `${clampProgress(task.progress)}%` }"
                ></div>
              </div>
              <span class="progress-text">{{ clampProgress(task.progress) }}%</span>
            </div>

            <footer class="card-actions">
              <template v-if="task.source === 'flow'">
                <router-link :to="flowLinkFor(task)" class="link-action">
                  前往流程中心处理 →
                </router-link>
              </template>
              <template v-else>
                <div v-if="canEditTask(task)" class="quick-moves">
                  <button
                    v-for="target in quickStatusTargets(task.status)"
                    :key="target.key"
                    type="button"
                    class="move-btn"
                    :disabled="busyTaskId === task.id"
                    @click="quickMoveStatus(task, target.key)"
                  >
                    {{ target.label }}
                  </button>
                </div>
                <div class="crud-btns">
                  <button
                    v-if="canEditTask(task)"
                    type="button"
                    class="btn-link"
                    @click="openEditModal(task)"
                  >
                    编辑
                  </button>
                  <button
                    v-if="canDeleteTask(task)"
                    type="button"
                    class="btn-link danger"
                    @click="askDeleteTask(task)"
                  >
                    删除
                  </button>
                  <span
                    v-if="!canEditTask(task) && !canDeleteTask(task)"
                    class="readonly-tip"
                  >
                    只读
                  </span>
                </div>
              </template>
            </footer>
          </article>
        </div>
      </div>
    </section>

    <!-- 列表视图 -->
    <section v-else class="table-card">
      <div v-if="filteredTasks.length === 0" class="state-card compact">
        <p>没有符合筛选条件的任务</p>
        <button
          v-if="searchQuery || priorityFilter !== 'all'"
          type="button"
          class="btn-ghost btn-sm"
          @click="resetFilters"
        >
          重置筛选条件
        </button>
      </div>

      <div v-else class="table-scroll">
        <table class="data-table">
          <thead>
            <tr>
              <th>任务名称</th>
              <th>状态</th>
              <th>优先级</th>
              <th>负责人</th>
              <th>进度</th>
              <th>截止日期</th>
              <th>来源</th>
              <th class="col-actions">操作</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="task in filteredTasks"
              :key="task.id"
              :class="{ 'row-overdue': task.is_overdue }"
            >
              <td>
                <div class="table-title-cell">
                  <span class="table-title">{{ task.title }}</span>
                  <span v-if="task.is_overdue" class="badge badge-overdue">已逾期</span>
                </div>
                <div v-if="task.description" class="table-sub">{{ task.description }}</div>
              </td>
              <td>
                <span class="status-pill" :class="`status-${task.status}`">
                  {{ statusLabel(task.status) }}
                </span>
              </td>
              <td>
                <span class="priority-badge" :class="`priority-${task.priority}`">
                  {{ priorityLabel(task.priority) }}
                </span>
              </td>
              <td>{{ task.assignee || '未分配' }}</td>
              <td>
                <div class="table-progress">
                  <div class="progress-track">
                    <div
                      class="progress-fill"
                      :class="{ done: task.progress >= 100 }"
                      :style="{ width: `${clampProgress(task.progress)}%` }"
                    ></div>
                  </div>
                  <span>{{ clampProgress(task.progress) }}%</span>
                </div>
              </td>
              <td :class="{ 'text-danger': task.is_overdue }">
                {{ task.due_date || '—' }}
              </td>
              <td>
                <router-link
                  v-if="task.source === 'flow'"
                  :to="flowLinkFor(task)"
                  class="badge badge-flow"
                >
                  流程联动
                </router-link>
                <span v-else class="badge badge-manual">手动任务</span>
              </td>
              <td class="col-actions">
                <template v-if="task.source === 'flow'">
                  <router-link :to="flowLinkFor(task)" class="link-action">
                    查看流程
                  </router-link>
                </template>
                <template v-else>
                  <div class="table-actions">
                    <button
                      v-if="canEditTask(task)"
                      type="button"
                      class="btn-link"
                      @click="openEditModal(task)"
                    >
                      编辑
                    </button>
                    <button
                      v-if="canDeleteTask(task)"
                      type="button"
                      class="btn-link danger"
                      @click="askDeleteTask(task)"
                    >
                      删除
                    </button>
                    <span
                      v-if="!canEditTask(task) && !canDeleteTask(task)"
                      class="readonly-tip"
                    >
                      无权操作
                    </span>
                  </div>
                </template>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </section>

    <!-- 新建 / 编辑任务弹窗 -->
    <div v-if="showTaskModal" class="modal-backdrop" @click.self="closeTaskModal">
      <div class="modal-card" role="dialog" aria-modal="true" :aria-label="editingTask ? '编辑任务' : '新建任务'">
        <header class="modal-head">
          <h2>{{ editingTask ? '编辑任务' : '新建任务' }}</h2>
          <button type="button" class="icon-close" aria-label="关闭" @click="closeTaskModal">×</button>
        </header>

        <form class="modal-body" @submit.prevent="submitTaskForm">
          <div v-if="formError" class="form-alert">{{ formError }}</div>

          <div class="field">
            <label for="task-title">任务标题 <span class="req">*</span></label>
            <input
              id="task-title"
              v-model.trim="taskForm.title"
              type="text"
              class="input-control"
              maxlength="80"
              placeholder="请输入任务名称（最多 80 字）"
              required
            />
          </div>

          <div class="field-grid">
            <div class="field">
              <label for="task-assignee">负责人</label>
              <select
                id="task-assignee"
                v-model="taskForm.assignee_id"
                class="input-control"
              >
                <option :value="null">未分配</option>
                <option v-for="m in members" :key="m.id" :value="m.id">
                  {{ m.name }}{{ m.team_role ? ` · ${m.team_role}` : '' }}
                </option>
              </select>
            </div>

            <div class="field">
              <label for="task-priority">优先级</label>
              <select
                id="task-priority"
                v-model="taskForm.priority"
                class="input-control"
              >
                <option value="high">高优先级</option>
                <option value="medium">中优先级</option>
                <option value="low">低优先级</option>
              </select>
            </div>
          </div>

          <div class="field-grid">
            <div class="field">
              <label for="task-status">任务状态</label>
              <select
                id="task-status"
                v-model="taskForm.status"
                class="input-control"
                @change="onFormStatusChange"
              >
                <option value="todo">待处理</option>
                <option value="doing">进行中</option>
                <option value="done">已完成</option>
              </select>
            </div>

            <div class="field">
              <label for="task-due-date">截止日期</label>
              <input
                id="task-due-date"
                v-model="taskForm.due_date"
                type="date"
                class="input-control"
                :min="editingTask ? undefined : todayIso"
              />
            </div>
          </div>

          <div class="field">
            <div class="field-label-row">
              <label for="task-progress">完成进度</label>
              <span class="range-val">{{ taskForm.progress }}%</span>
            </div>
            <input
              id="task-progress"
              v-model.number="taskForm.progress"
              type="range"
              min="0"
              max="100"
              step="5"
              class="range-control"
            />
          </div>

          <div class="field">
            <label for="task-desc">任务说明</label>
            <textarea
              id="task-desc"
              v-model.trim="taskForm.description"
              class="input-control textarea"
              rows="3"
              maxlength="300"
              placeholder="补充任务要求、交付标准或备注（最多 300 字）"
            ></textarea>
          </div>

          <footer class="modal-foot">
            <button type="button" class="btn-ghost" :disabled="submitting" @click="closeTaskModal">
              取消
            </button>
            <button type="submit" class="btn-primary" :disabled="submitting">
              {{ submitting ? '保存中...' : (editingTask ? '保存修改' : '创建任务') }}
            </button>
          </footer>
        </form>
      </div>
    </div>

    <!-- 删除确认弹窗 -->
    <div v-if="deletingTask" class="modal-backdrop" @click.self="deletingTask = null">
      <div class="modal-card modal-sm" role="dialog" aria-modal="true" aria-label="确认删除任务">
        <header class="modal-head">
          <h2>确认删除任务</h2>
          <button type="button" class="icon-close" aria-label="关闭" @click="deletingTask = null">×</button>
        </header>
        <div class="modal-body">
          <p class="confirm-text">
            确定要删除任务 <strong>“{{ deletingTask.title }}”</strong> 吗？删除后将无法恢复。
          </p>
          <footer class="modal-foot">
            <button type="button" class="btn-ghost" :disabled="deleting" @click="deletingTask = null">
              取消
            </button>
            <button type="button" class="btn-danger" :disabled="deleting" @click="confirmDeleteTask">
              {{ deleting ? '删除中...' : '确认删除' }}
            </button>
          </footer>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, unref } from 'vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { user, showToast } = useAuth()
const currentUser = computed(() => unref(user) || {})

const tasks = ref([])
const members = ref([])
const loading = ref(false)
const loadError = ref('')
const viewMode = ref('kanban')
const searchQuery = ref('')
const priorityFilter = ref('all')
const busyTaskId = ref(null)

const showTaskModal = ref(false)
const editingTask = ref(null)
const submitting = ref(false)
const formError = ref('')

const deletingTask = ref(null)
const deleting = ref(false)

const taskForm = reactive({
  title: '',
  assignee_id: null,
  priority: 'medium',
  status: 'todo',
  due_date: '',
  progress: 0,
  description: '',
})

const priorityFilters = [
  { value: 'all', label: '全部' },
  { value: 'high', label: '高' },
  { value: 'medium', label: '中' },
  { value: 'low', label: '低' },
]

const statusColumns = [
  { key: 'todo', label: '待处理' },
  { key: 'doing', label: '进行中' },
  { key: 'done', label: '已完成' },
]

const todayIso = computed(() => {
  const now = new Date()
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
})

const stats = computed(() => {
  const list = tasks.value
  return {
    total: list.length,
    todo: list.filter((t) => t.status === 'todo').length,
    doing: list.filter((t) => t.status === 'doing').length,
    done: list.filter((t) => t.status === 'done').length,
    overdue: list.filter((t) => t.is_overdue).length,
  }
})

const filteredTasks = computed(() => {
  const q = searchQuery.value.toLowerCase()
  return tasks.value.filter((task) => {
    if (priorityFilter.value !== 'all' && task.priority !== priorityFilter.value) {
      return false
    }
    if (!q) return true
    const titleMatch = (task.title || '').toLowerCase().includes(q)
    const assigneeMatch = (task.assignee || '').toLowerCase().includes(q)
    return titleMatch || assigneeMatch
  })
})

const tasksByStatus = computed(() => {
  const grouped = { todo: [], doing: [], done: [] }
  for (const task of filteredTasks.value) {
    const key = grouped[task.status] ? task.status : 'todo'
    grouped[key].push(task)
  }
  return grouped
})

function clampProgress(val) {
  const num = Number(val)
  if (!Number.isFinite(num)) return 0
  return Math.max(0, Math.min(100, Math.round(num)))
}

function statusLabel(status) {
  if (status === 'todo') return '待处理'
  if (status === 'doing') return '进行中'
  if (status === 'done') return '已完成'
  return status || '未知'
}

function priorityLabel(priority) {
  if (priority === 'high') return '高'
  if (priority === 'medium') return '中'
  if (priority === 'low') return '低'
  return '中'
}

function flowLinkFor(task) {
  if (task.flow_instance_id) {
    return { path: '/flows', query: { instance: String(task.flow_instance_id) } }
  }
  return '/flows'
}

function canEditTask(task) {
  if (!task || task.source !== 'manual') return false
  const u = currentUser.value
  return Boolean(u.is_admin || task.creator_id === u.id || task.assignee_id === u.id)
}

function canDeleteTask(task) {
  if (!task || task.source !== 'manual') return false
  const u = currentUser.value
  return Boolean(u.is_admin || task.creator_id === u.id)
}

function quickStatusTargets(status) {
  if (status === 'todo') {
    return [
      { key: 'doing', label: '开始处理' },
      { key: 'done', label: '标记完成' },
    ]
  }
  if (status === 'doing') {
    return [
      { key: 'todo', label: '退回待办' },
      { key: 'done', label: '标记完成' },
    ]
  }
  return [{ key: 'doing', label: '重新打开' }]
}

function resetFilters() {
  searchQuery.value = ''
  priorityFilter.value = 'all'
}

async function loadTasks() {
  loading.value = true
  loadError.value = ''
  try {
    const res = await apiFetch('/api/tasks')
    tasks.value = Array.isArray(res?.items) ? res.items : []
  } catch (err) {
    loadError.value = err?.message || '加载任务失败，请稍后重试'
  } finally {
    loading.value = false
  }
}

async function loadAssignees() {
  try {
    const res = await apiFetch('/api/users?purpose=assignee')
    members.value = Array.isArray(res?.members) ? res.members : []
  } catch (err) {
    showToast(err?.message || '加载成员列表失败', 'error')
  }
}

function openCreateModal() {
  editingTask.value = null
  formError.value = ''
  taskForm.title = ''
  taskForm.assignee_id = null
  taskForm.priority = 'medium'
  taskForm.status = 'todo'
  taskForm.due_date = ''
  taskForm.progress = 0
  taskForm.description = ''
  showTaskModal.value = true
}

function openEditModal(task) {
  editingTask.value = task
  formError.value = ''
  taskForm.title = task.title || ''
  taskForm.assignee_id = task.assignee_id ?? null
  taskForm.priority = task.priority || 'medium'
  taskForm.status = task.status || 'todo'
  taskForm.due_date = task.due_date || ''
  taskForm.progress = clampProgress(task.progress)
  taskForm.description = task.description || ''
  showTaskModal.value = true
}

function closeTaskModal() {
  if (submitting.value) return
  showTaskModal.value = false
  editingTask.value = null
}

function onFormStatusChange() {
  if (taskForm.status === 'done' && taskForm.progress < 100) {
    taskForm.progress = 100
  } else if (taskForm.status === 'todo' && taskForm.progress === 100) {
    taskForm.progress = 0
  }
}

async function submitTaskForm() {
  formError.value = ''
  if (!taskForm.title) {
    formError.value = '请输入任务标题'
    return
  }
  if (
    taskForm.due_date &&
    taskForm.due_date < todayIso.value &&
    (!editingTask.value || taskForm.due_date !== (editingTask.value.due_date || ''))
  ) {
    formError.value = '截止日期不能早于今天'
    return
  }

  const payload = {
    title: taskForm.title,
    assignee_id: taskForm.assignee_id ? Number(taskForm.assignee_id) : null,
    due_date: taskForm.due_date || '',
    status: taskForm.status,
    description: taskForm.description || '',
    progress: clampProgress(taskForm.progress),
    priority: taskForm.priority,
  }

  submitting.value = true
  try {
    if (editingTask.value) {
      const updated = await apiFetch(`/api/tasks/${editingTask.value.id}`, {
        method: 'PUT',
        body: payload,
      })
      const idx = tasks.value.findIndex((t) => t.id === editingTask.value.id)
      if (idx !== -1) {
        tasks.value.splice(idx, 1, updated)
      }
      showToast('任务已更新', 'success')
    } else {
      const created = await apiFetch('/api/tasks', {
        method: 'POST',
        body: payload,
      })
      tasks.value.unshift(created)
      showToast('任务创建成功', 'success')
    }
    showTaskModal.value = false
    editingTask.value = null
  } catch (err) {
    formError.value = err?.message || '保存任务失败'
  } finally {
    submitting.value = false
  }
}

async function quickMoveStatus(task, nextStatus) {
  if (!canEditTask(task) || busyTaskId.value === task.id) return
  busyTaskId.value = task.id
  const nextProgress =
    nextStatus === 'done'
      ? 100
      : task.status === 'done' && task.progress === 100
        ? 50
        : clampProgress(task.progress)
  try {
    const updated = await apiFetch(`/api/tasks/${task.id}`, {
      method: 'PUT',
      body: {
        title: task.title,
        assignee_id: task.assignee_id ?? null,
        due_date: task.due_date || '',
        status: nextStatus,
        description: task.description || '',
        progress: nextProgress,
        priority: task.priority || 'medium',
      },
    })
    const idx = tasks.value.findIndex((t) => t.id === task.id)
    if (idx !== -1) {
      tasks.value.splice(idx, 1, updated)
    }
    showToast(`已切换为「${statusLabel(nextStatus)}」`, 'success')
  } catch (err) {
    showToast(err?.message || '状态更新失败', 'error')
  } finally {
    busyTaskId.value = null
  }
}

function askDeleteTask(task) {
  deletingTask.value = task
}

async function confirmDeleteTask() {
  if (!deletingTask.value || deleting.value) return
  deleting.value = true
  const targetId = deletingTask.value.id
  try {
    await apiFetch(`/api/tasks/${targetId}`, { method: 'DELETE' })
    tasks.value = tasks.value.filter((t) => t.id !== targetId)
    deletingTask.value = null
    showToast('任务已删除', 'success')
  } catch (err) {
    showToast(err?.message || '删除失败', 'error')
  } finally {
    deleting.value = false
  }
}

onMounted(() => {
  loadTasks()
  loadAssignees()
})
</script>

<style scoped>
.tasks-page {
  max-width: 1280px;
  margin: 0 auto;
  color: #16243d;
}

.page-header {
  background: #ffffff;
  border: 1px solid #e2e8f2;
  border-radius: 16px;
  padding: 20px 24px;
  margin-bottom: 16px;
  box-shadow: 0 4px 16px rgba(11, 54, 110, 0.04);
}

.header-main {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 16px;
  flex-wrap: wrap;
}

.eyebrow {
  display: inline-block;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: #2f6fd0;
  margin-bottom: 4px;
}

.title-block h1 {
  margin: 0;
  font-size: 22px;
  font-weight: 700;
  color: #0b366e;
}

.subtitle {
  margin: 4px 0 0;
  font-size: 13.5px;
  color: #5c6c84;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.view-switch {
  display: inline-flex;
  background: #f1f5fb;
  border: 1px solid #dce5f2;
  border-radius: 10px;
  padding: 3px;
}

.switch-btn {
  border: none;
  background: transparent;
  color: #4f627e;
  font-size: 13px;
  font-weight: 600;
  padding: 6px 14px;
  border-radius: 7px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.switch-btn.active {
  background: #ffffff;
  color: #0b366e;
  box-shadow: 0 1px 4px rgba(11, 54, 110, 0.1);
}

.stats-strip {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 10px;
  margin-top: 18px;
  padding-top: 16px;
  border-top: 1px solid #edf1f7;
}

.stat-pill {
  background: #f7f9fc;
  border: 1px solid #e6ecf5;
  border-radius: 10px;
  padding: 10px 14px;
  display: flex;
  align-items: baseline;
  justify-content: space-between;
}

.stat-pill.warn {
  background: #fff6f6;
  border-color: #f7d6d6;
}

.stat-label {
  font-size: 12.5px;
  color: #5c6c84;
}

.stat-value {
  font-size: 18px;
  font-weight: 700;
  color: #0b366e;
}

.stat-value.accent { color: #2f6fd0; }
.stat-value.success { color: #15803d; }
.stat-value.danger { color: #c82333; }

.toolbar-card {
  background: #ffffff;
  border: 1px solid #e2e8f2;
  border-radius: 14px;
  padding: 12px 16px;
  margin-bottom: 16px;
  display: flex;
  align-items: center;
  gap: 14px;
  flex-wrap: wrap;
}

.search-box {
  flex: 1;
  min-width: 220px;
}

.filter-group {
  display: flex;
  align-items: center;
  gap: 6px;
  flex-wrap: wrap;
}

.filter-label {
  font-size: 13px;
  color: #5c6c84;
}

.filter-chip {
  border: 1px solid #dce5f2;
  background: #f8fafd;
  color: #465872;
  font-size: 12.5px;
  font-weight: 600;
  padding: 5px 12px;
  border-radius: 999px;
  cursor: pointer;
  transition: all 0.15s ease;
}

.filter-chip:hover {
  border-color: #2f6fd0;
  color: #2f6fd0;
}

.filter-chip.active {
  background: #0b366e;
  border-color: #0b366e;
  color: #ffffff;
}

.input-control {
  width: 100%;
  box-sizing: border-box;
  border: 1px solid #cfd9e8;
  border-radius: 9px;
  padding: 8px 12px;
  font-size: 13.5px;
  color: #16243d;
  background: #ffffff;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}

.input-control:focus {
  outline: none;
  border-color: #2f6fd0;
  box-shadow: 0 0 0 3px rgba(47, 111, 208, 0.12);
}

.textarea {
  resize: vertical;
  min-height: 76px;
}

.btn-primary {
  border: none;
  background: linear-gradient(135deg, #2f6fd0, #0b366e);
  color: #ffffff;
  font-size: 13.5px;
  font-weight: 600;
  padding: 9px 18px;
  border-radius: 10px;
  cursor: pointer;
  box-shadow: 0 4px 12px rgba(11, 54, 110, 0.18);
  transition: transform 0.12s ease, opacity 0.15s ease;
}

.btn-primary:hover:not(:disabled) {
  opacity: 0.94;
  transform: translateY(-1px);
}

.btn-primary:disabled,
.btn-ghost:disabled,
.btn-danger:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-ghost {
  border: 1px solid #d4dfee;
  background: #ffffff;
  color: #344763;
  font-size: 13.5px;
  font-weight: 600;
  padding: 8px 16px;
  border-radius: 10px;
  cursor: pointer;
}

.btn-ghost:hover:not(:disabled) {
  background: #f3f7fd;
  border-color: #b7c9e4;
}

.btn-danger {
  border: none;
  background: #c82333;
  color: #ffffff;
  font-size: 13.5px;
  font-weight: 600;
  padding: 9px 18px;
  border-radius: 10px;
  cursor: pointer;
}

.btn-sm {
  padding: 6px 12px;
  font-size: 12.5px;
}

.error-banner {
  background: #fff2f2;
  border: 1px solid #f4c7c7;
  color: #a91d2a;
  border-radius: 12px;
  padding: 12px 16px;
  margin-bottom: 16px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
}

.state-card {
  background: #ffffff;
  border: 1px solid #e2e8f2;
  border-radius: 16px;
  padding: 48px 20px;
  text-align: center;
  color: #5c6c84;
}

.state-card.compact {
  padding: 36px 20px;
}

.spinner {
  width: 28px;
  height: 28px;
  margin: 0 auto 12px;
  border: 3px solid #dce5f2;
  border-top-color: #2f6fd0;
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}

@keyframes spin {
  to { transform: rotate(360deg); }
}

/* Kanban */
.kanban-board {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
  align-items: start;
}

.kanban-col {
  background: #f5f8fc;
  border: 1px solid #e1e8f3;
  border-radius: 14px;
  padding: 12px;
  min-height: 420px;
}

.kanban-col-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 4px 6px 12px;
}

.col-title-wrap {
  display: flex;
  align-items: center;
  gap: 8px;
}

.col-title-wrap h2 {
  margin: 0;
  font-size: 14.5px;
  font-weight: 700;
  color: #0b366e;
}

.status-dot {
  width: 9px;
  height: 9px;
  border-radius: 50%;
}

.dot-todo { background: #64748b; }
.dot-doing { background: #2f6fd0; }
.dot-done { background: #16a34a; }

.col-count {
  background: #ffffff;
  border: 1px solid #dce5f2;
  color: #344763;
  font-size: 12px;
  font-weight: 700;
  padding: 2px 9px;
  border-radius: 999px;
}

.kanban-col-body {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.col-empty {
  text-align: center;
  padding: 28px 12px;
  font-size: 13px;
  color: #7c8ba1;
  border: 1px dashed #d3ddeb;
  border-radius: 10px;
}

.task-card {
  background: #ffffff;
  border: 1px solid #e2e8f2;
  border-radius: 12px;
  padding: 14px;
  box-shadow: 0 2px 8px rgba(11, 54, 110, 0.04);
  transition: box-shadow 0.15s ease, border-color 0.15s ease;
}

.task-card:hover {
  border-color: #c2d4ee;
  box-shadow: 0 6px 16px rgba(11, 54, 110, 0.08);
}

.task-card.is-overdue {
  border-left: 3px solid #dc2626;
}

.card-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  margin-bottom: 8px;
}

.badge-group {
  display: flex;
  align-items: center;
  gap: 6px;
}

.priority-badge {
  display: inline-block;
  font-size: 11.5px;
  font-weight: 700;
  padding: 2px 8px;
  border-radius: 6px;
}

.priority-high { background: #fee2e2; color: #b91c1c; }
.priority-medium { background: #e0ecff; color: #1d4ed8; }
.priority-low { background: #eef2f6; color: #475569; }

.badge {
  display: inline-block;
  font-size: 11.5px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 999px;
  text-decoration: none;
}

.badge-overdue {
  background: #fef2f2;
  border: 1px solid #fecaca;
  color: #dc2626;
}

.badge-flow {
  background: #eef4ff;
  border: 1px solid #c7dbff;
  color: #1f5bbf;
}

.badge-flow:hover {
  background: #dce9ff;
}

.badge-manual {
  background: #f3f6fa;
  color: #4f627e;
}

.task-title {
  margin: 0 0 6px;
  font-size: 15px;
  font-weight: 700;
  color: #0b366e;
  line-height: 1.4;
}

.task-desc {
  margin: 0 0 10px;
  font-size: 12.5px;
  color: #5c6c84;
  line-height: 1.45;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.task-meta {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  font-size: 12px;
  color: #5c6c84;
  margin-bottom: 10px;
}

.meta-item {
  display: flex;
  gap: 4px;
}

.meta-k { color: #8392a7; }
.meta-v { font-weight: 600; color: #2b3d57; }
.text-danger { color: #dc2626 !important; font-weight: 600; }

.progress-row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 10px;
}

.progress-track {
  flex: 1;
  height: 6px;
  background: #e8eef7;
  border-radius: 999px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #2f6fd0, #4d8be6);
  border-radius: 999px;
  transition: width 0.2s ease;
}

.progress-fill.done {
  background: #16a34a;
}

.progress-text {
  font-size: 12px;
  font-weight: 600;
  color: #465872;
  min-width: 34px;
  text-align: right;
}

.card-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
  padding-top: 10px;
  border-top: 1px solid #edf1f7;
  flex-wrap: wrap;
}

.quick-moves {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.move-btn {
  border: 1px solid #d4e1f5;
  background: #f5f9ff;
  color: #1f5bbf;
  font-size: 11.5px;
  font-weight: 600;
  padding: 3px 9px;
  border-radius: 6px;
  cursor: pointer;
}

.move-btn:hover:not(:disabled) {
  background: #e4effe;
}

.crud-btns {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-left: auto;
}

.btn-link {
  border: none;
  background: none;
  color: #2f6fd0;
  font-size: 12.5px;
  font-weight: 600;
  padding: 0;
  cursor: pointer;
}

.btn-link:hover { text-decoration: underline; }
.btn-link.danger { color: #c82333; }

.link-action {
  font-size: 12.5px;
  font-weight: 600;
  color: #2f6fd0;
  text-decoration: none;
}

.link-action:hover { text-decoration: underline; }

.readonly-tip {
  font-size: 12px;
  color: #8c9aad;
}

/* List table */
.table-card {
  background: #ffffff;
  border: 1px solid #e2e8f2;
  border-radius: 16px;
  overflow: hidden;
  box-shadow: 0 4px 16px rgba(11, 54, 110, 0.04);
}

.table-scroll {
  overflow-x: auto;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 13.5px;
}

.data-table th {
  background: #f7f9fc;
  color: #465872;
  font-weight: 700;
  text-align: left;
  padding: 12px 16px;
  border-bottom: 1px solid #e2e8f2;
  white-space: nowrap;
}

.data-table td {
  padding: 13px 16px;
  border-bottom: 1px solid #edf1f7;
  vertical-align: middle;
}

.data-table tbody tr:hover {
  background: #fafcff;
}

.data-table tbody tr.row-overdue {
  background: #fffafa;
}

.table-title-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}

.table-title {
  font-weight: 700;
  color: #0b366e;
}

.table-sub {
  margin-top: 3px;
  font-size: 12px;
  color: #6c7c93;
  max-width: 320px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.status-pill {
  display: inline-block;
  font-size: 12px;
  font-weight: 600;
  padding: 3px 10px;
  border-radius: 999px;
}

.status-todo { background: #eef2f6; color: #475569; }
.status-doing { background: #e0ecff; color: #1d4ed8; }
.status-done { background: #dcfce7; color: #15803d; }

.table-progress {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 110px;
}

.table-progress span {
  font-size: 12px;
  color: #465872;
  font-weight: 600;
}

.col-actions {
  text-align: right;
  white-space: nowrap;
}

.table-actions {
  display: inline-flex;
  gap: 12px;
}

/* Modal */
.modal-backdrop {
  position: fixed;
  inset: 0;
  background: rgba(11, 29, 58, 0.45);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  z-index: 1000;
}

.modal-card {
  width: 100%;
  max-width: 560px;
  max-height: 90vh;
  overflow-y: auto;
  background: #ffffff;
  border-radius: 16px;
  border: 1px solid #dce5f2;
  box-shadow: 0 20px 50px rgba(11, 54, 110, 0.22);
}

.modal-card.modal-sm {
  max-width: 420px;
}

.modal-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 22px;
  border-bottom: 1px solid #edf1f7;
}

.modal-head h2 {
  margin: 0;
  font-size: 17px;
  font-weight: 700;
  color: #0b366e;
}

.icon-close {
  border: none;
  background: #f1f5fb;
  color: #465872;
  width: 30px;
  height: 30px;
  border-radius: 8px;
  font-size: 20px;
  line-height: 1;
  cursor: pointer;
}

.modal-body {
  padding: 18px 22px 22px;
}

.form-alert {
  background: #fff2f2;
  border: 1px solid #f4c7c7;
  color: #a91d2a;
  font-size: 13px;
  padding: 9px 12px;
  border-radius: 9px;
  margin-bottom: 14px;
}

.field {
  margin-bottom: 14px;
}

.field label {
  display: block;
  font-size: 13px;
  font-weight: 600;
  color: #2b3d57;
  margin-bottom: 6px;
}

.req { color: #dc2626; }

.field-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.field-label-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.range-val {
  font-size: 13px;
  font-weight: 700;
  color: #2f6fd0;
}

.range-control {
  width: 100%;
  accent-color: #2f6fd0;
  cursor: pointer;
}

.confirm-text {
  margin: 0 0 18px;
  font-size: 14px;
  color: #344763;
  line-height: 1.6;
}

.modal-foot {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding-top: 8px;
}

@media (max-width: 960px) {
  .kanban-board {
    grid-template-columns: 1fr;
  }
  .stats-strip {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 540px) {
  .field-grid {
    grid-template-columns: 1fr;
  }
}
</style>
