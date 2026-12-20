<template>
  <div class="space-y-4">
    <!-- Toolbar -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2.5 flex-1">
        <div class="relative flex-1 sm:flex-none">
          <Search class="w-4 h-4 absolute left-3 top-1/2 -translate-y-1/2" style="color: var(--tb-text-muted);" />
          <input v-model="keyword" type="text" placeholder="搜索任务或负责人…" class="tb-input !pl-9 !py-2 sm:!w-60" />
        </div>
        <select v-model="priorityFilter" class="tb-input !py-2 !w-auto text-[13px]">
          <option value="all">全部优先级</option>
          <option value="high">高优先级</option>
          <option value="medium">中优先级</option>
          <option value="low">低优先级</option>
        </select>
      </div>
      <div class="flex items-center justify-between sm:justify-end gap-2.5">
        <div class="inline-flex p-1 rounded-xl border text-[13px]" style="background: var(--tb-surface); border-color: var(--tb-border);">
          <button
            type="button"
            class="px-3 py-1 rounded-lg cursor-pointer transition-colors"
            :style="viewMode === 'kanban' ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;' : 'color: var(--tb-text-muted);'"
            @click="viewMode = 'kanban'"
          >看板</button>
          <button
            type="button"
            class="px-3 py-1 rounded-lg cursor-pointer transition-colors"
            :style="viewMode === 'list' ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;' : 'color: var(--tb-text-muted);'"
            @click="viewMode = 'list'"
          >列表</button>
        </div>
        <button type="button" class="tb-btn-primary" @click="openCreate('todo')">
          <Plus class="w-4 h-4" />新建任务
        </button>
      </div>
    </div>

    <!-- Loading -->
    <div v-if="loading" class="py-14 text-center text-[13px]" style="color: var(--tb-text-muted);">加载任务中…</div>

    <!-- Drag-and-Drop Kanban View (horizontal snap-swipe on mobile!) -->
    <div v-else-if="viewMode === 'kanban'" class="flex md:grid md:grid-cols-3 gap-4 overflow-x-auto md:overflow-visible snap-x snap-mandatory -mx-4 px-4 md:mx-0 md:px-0 pb-2 items-start">
      <section
        v-for="col in columns"
        :key="col.key"
        class="min-w-[84vw] sm:min-w-[300px] md:min-w-0 snap-center rounded-2xl p-4 space-y-3 min-h-[300px] transition-colors border"
        :style="dragOverCol === col.key
          ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent);'
          : 'background: var(--tb-subtle); border-color: var(--tb-border);'"
        @dragover.prevent="onDragOver(col.key)"
        @dragleave="onDragLeave(col.key)"
        @drop.prevent="onDrop(col.key)"
      >
        <div class="flex items-center justify-between px-1">
          <div class="flex items-center gap-2 text-xs font-medium">
            <span class="w-2 h-2 rounded-full" :style="`background: ${col.dot};`" />
            <span>{{ col.label }}</span>
            <span class="font-mono tabular-nums" style="color: var(--tb-text-muted);">{{ tasksByCol(col.key).length }}</span>
          </div>
          <button
            type="button"
            class="p-1 rounded hover:bg-[var(--tb-subtle)] cursor-pointer"
            style="color: var(--tb-text-muted);"
            :title="`新建到${col.label}`"
            @click="openCreate(col.key)"
          >
            <Plus class="w-3.5 h-3.5" />
          </button>
        </div>

        <!-- Inline Quick Create -->
        <form class="flex gap-1.5" @submit.prevent="quickAdd(col.key)">
          <input
            v-model="quickDrafts[col.key]"
            type="text"
            placeholder="+ 回车快速添加…"
            class="tb-input !py-1.5 !text-xs"
          />
        </form>

        <!-- Cards -->
        <div class="space-y-2">
          <article
            v-for="task in tasksByCol(col.key)"
            :key="task.id"
            :draggable="canEdit(task)"
            class="tb-card !rounded-xl p-4 space-y-2.5 cursor-pointer transition-all hover:-translate-y-[1px]"
            :class="draggingId === task.id ? 'opacity-45' : ''"
            @dragstart="onDragStart(task, $event)"
            @dragend="onDragEnd"
            @click="openDetail(task)"
          >
            <div class="flex items-center justify-between gap-2 text-[11px]">
              <span class="font-mono" style="color: var(--tb-text-muted);">TB-{{ task.id }}</span>
              <div class="flex items-center gap-1">
                <span v-if="task.is_overdue" class="px-1.5 py-0.5 rounded font-medium" style="background: var(--tb-danger-soft); color: var(--tb-danger);">逾期</span>
                <span class="px-1.5 py-0.5 rounded font-medium" :style="prioStyle(task.priority)">{{ prioLabel(task.priority) }}</span>
              </div>
            </div>
            <div class="text-[13px] font-medium leading-snug">{{ task.title }}</div>
            <div class="flex items-center justify-between gap-2 text-[11px]" style="color: var(--tb-text-muted);">
              <div class="flex items-center gap-1.5 min-w-0">
                <span v-if="task.source === 'flow'" class="px-1.5 py-0.5 rounded font-medium" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">审批联动</span>
                <span v-else class="truncate">{{ task.progress }}%</span>
              </div>
              <span class="shrink-0 truncate max-w-[140px]">{{ task.assignee || '未指派' }}<template v-if="task.due_date"> · {{ task.due_date.slice(5) }}</template></span>
            </div>
          </article>
          <div v-if="tasksByCol(col.key).length === 0" class="py-6 text-center text-xs" style="color: var(--tb-text-muted);">
            拖拽卡片至此
          </div>
        </div>
      </section>
    </div>

    <!-- List View -->
    <div v-else class="tb-card overflow-hidden">
      <div class="overflow-x-auto">
        <table class="w-full text-xs text-left">
          <thead class="border-b" style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-muted);">
            <tr>
              <th class="px-4 py-2.5 font-medium">编号</th>
              <th class="px-4 py-2.5 font-medium">标题</th>
              <th class="px-4 py-2.5 font-medium">状态</th>
              <th class="px-4 py-2.5 font-medium">优先级</th>
              <th class="px-4 py-2.5 font-medium">负责人</th>
              <th class="px-4 py-2.5 font-medium">截止日期</th>
              <th class="px-4 py-2.5 font-medium">进度</th>
            </tr>
          </thead>
          <tbody class="divide-y" style="border-color: var(--tb-border);">
            <tr v-if="filtered.length === 0">
              <td colspan="7" class="px-4 py-10 text-center" style="color: var(--tb-text-muted);">暂无匹配任务</td>
            </tr>
            <tr
              v-for="task in filtered"
              :key="task.id"
              class="cursor-pointer hover:bg-[var(--tb-subtle)] transition-colors"
              @click="openDetail(task)"
            >
              <td class="px-4 py-2.5 font-mono" style="color: var(--tb-text-muted);">TB-{{ task.id }}</td>
              <td class="px-4 py-2.5 font-medium">
                <span>{{ task.title }}</span>
                <span v-if="task.source === 'flow'" class="ml-1.5 text-[10px] px-1.5 py-0.5 rounded" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">审批</span>
                <span v-if="task.is_overdue" class="ml-1.5 text-[10px] px-1.5 py-0.5 rounded" style="background: var(--tb-danger-soft); color: var(--tb-danger);">逾期</span>
              </td>
              <td class="px-4 py-2.5">{{ statusLabel(task.status) }}</td>
              <td class="px-4 py-2.5"><span class="px-1.5 py-0.5 rounded font-medium" :style="prioStyle(task.priority)">{{ prioLabel(task.priority) }}</span></td>
              <td class="px-4 py-2.5">{{ task.assignee || '未指派' }}</td>
              <td class="px-4 py-2.5 font-mono tabular-nums" style="color: var(--tb-text-muted);">{{ task.due_date || '-' }}</td>
              <td class="px-4 py-2.5 font-mono tabular-nums">{{ task.progress }}%</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Slide-over Detail / Create / Edit Drawer -->
    <SlideDrawer
      :open="drawerOpen"
      :subtitle="editingId ? `TB-${editingId}` : '新建任务'"
      :title="editingId ? (form.source === 'flow' ? '流程联动任务' : '任务详情与编辑') : '创建新任务'"
      @close="drawerOpen = false"
    >
      <div class="space-y-4">
        <div
          v-if="editingId && form.source === 'flow'"
          class="p-3 rounded-lg text-xs flex items-center justify-between gap-2"
          style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
        >
          <span>该任务由审批流程生成，请在审批中心更新状态。</span>
          <router-link :to="`/flows?instance=${form.flow_instance_id}`" class="font-semibold underline shrink-0">去处理</router-link>
        </div>

        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">任务标题</label>
          <input v-model="form.title" type="text" class="tb-input" :disabled="!isFormEditable" placeholder="输入清晰的任务目标" maxlength="80" />
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">状态</label>
            <select v-model="form.status" class="tb-input" :disabled="!isFormEditable">
              <option value="todo">待处理</option>
              <option value="doing">进行中</option>
              <option value="done">已完成</option>
            </select>
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">优先级</label>
            <select v-model="form.priority" class="tb-input" :disabled="!isFormEditable">
              <option value="high">高</option>
              <option value="medium">中</option>
              <option value="low">低</option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-2 gap-3">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">负责人</label>
            <select v-model="form.assignee_id" class="tb-input" :disabled="!isFormEditable">
              <option :value="null">未指派</option>
              <option v-for="m in members" :key="m.id" :value="m.id">{{ m.name }}（{{ m.role }}）</option>
            </select>
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">截止日期</label>
            <input v-model="form.due_date" type="date" class="tb-input" :disabled="!isFormEditable" />
          </div>
        </div>

        <div class="space-y-1.5">
          <div class="flex items-center justify-between text-xs">
            <label class="font-medium" style="color: var(--tb-text-secondary);">完成进度</label>
            <span class="font-mono tabular-nums">{{ form.progress }}%</span>
          </div>
          <input v-model.number="form.progress" type="range" min="0" max="100" step="5" class="w-full accent-indigo-500" :disabled="!isFormEditable" />
        </div>

        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">任务说明</label>
          <textarea v-model="form.description" rows="4" class="tb-input resize-none" :disabled="!isFormEditable" placeholder="补充验收标准或背景信息…" maxlength="300" />
        </div>

        <p v-if="formErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ formErr }}</p>
      </div>

      <template #footer>
        <button
          v-if="editingId && canDeleteActive"
          type="button"
          class="tb-btn-danger mr-auto"
          @click="removeTask"
        >
          <Trash2 class="w-3.5 h-3.5" />删除
        </button>
        <button type="button" class="tb-btn-ghost" @click="drawerOpen = false">取消</button>
        <button v-if="isFormEditable" type="button" class="tb-btn-primary" :disabled="saving" @click="saveTask">
          {{ saving ? '保存中…' : (editingId ? '保存修改' : '创建任务') }}
        </button>
      </template>
    </SlideDrawer>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Plus, Search, Trash2 } from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const route = useRoute()
const router = useRouter()
const { user, showToast } = useAuth()

const columns = [
  { key: 'todo', label: '待处理', dot: '#94a3b8' },
  { key: 'doing', label: '进行中', dot: '#f59e0b' },
  { key: 'done', label: '已完成', dot: '#10b981' },
]

const tasks = ref([])
const members = ref([])
const loading = ref(true)
const viewMode = ref('kanban')
const keyword = ref('')
const priorityFilter = ref('all')
const quickDrafts = reactive({ todo: '', doing: '', done: '' })

// Drag state
const draggingId = ref(null)
const dragOverCol = ref(null)

// Drawer state
const drawerOpen = ref(false)
const editingId = ref(null)
const activeTask = ref(null)
const saving = ref(false)
const formErr = ref('')
const form = reactive({
  title: '', assignee_id: null, due_date: '', status: 'todo',
  description: '', progress: 0, priority: 'medium', source: 'manual', flow_instance_id: null,
})

const filtered = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  return tasks.value.filter(t => {
    if (priorityFilter.value !== 'all' && t.priority !== priorityFilter.value) return false
    if (!q) return true
    return t.title.toLowerCase().includes(q) || (t.assignee || '').toLowerCase().includes(q) || `tb-${t.id}`.includes(q)
  })
})

function tasksByCol(key) {
  return filtered.value.filter(t => t.status === key)
}

function canEdit(task) {
  if (!task || task.source === 'flow') return false
  const u = user.value
  if (!u) return false
  return Boolean(u.is_admin || task.creator_id === u.id || task.assignee_id === u.id)
}

const isFormEditable = computed(() => (!editingId.value ? true : canEdit(activeTask.value)))
const canDeleteActive = computed(() => {
  const t = activeTask.value
  const u = user.value
  if (!t || !u || t.source === 'flow') return false
  return Boolean(u.is_admin || t.creator_id === u.id)
})

function prioLabel(p) { return { high: '高', medium: '中', low: '低' }[p] || p }
function statusLabel(s) { return { todo: '待处理', doing: '进行中', done: '已完成' }[s] || s }
function prioStyle(p) {
  if (p === 'high') return 'background: var(--tb-danger-soft); color: var(--tb-danger);'
  if (p === 'medium') return 'background: var(--tb-warning-soft); color: var(--tb-warning);'
  return 'background: var(--tb-accent-soft); color: var(--tb-accent-text);'
}

async function load() {
  loading.value = true
  try {
    const [tRes, mRes] = await Promise.all([
      apiFetch('/tasks'),
      apiFetch('/users?purpose=assignee'),
    ])
    tasks.value = tRes.items || []
    members.value = mRes.members || []
  } catch (err) {
    showToast(err.message || '加载任务失败', 'error')
  } finally {
    loading.value = false
  }
}

function openCreate(status = 'todo') {
  editingId.value = null
  activeTask.value = null
  formErr.value = ''
  Object.assign(form, {
    title: '', assignee_id: null, due_date: '', status,
    description: '', progress: status === 'done' ? 100 : 0, priority: 'medium',
    source: 'manual', flow_instance_id: null,
  })
  drawerOpen.value = true
}

function openDetail(task) {
  editingId.value = task.id
  activeTask.value = task
  formErr.value = ''
  Object.assign(form, {
    title: task.title,
    assignee_id: task.assignee_id ?? null,
    due_date: task.due_date || '',
    status: task.status,
    description: task.description || '',
    progress: task.progress ?? 0,
    priority: task.priority || 'medium',
    source: task.source || 'manual',
    flow_instance_id: task.flow_instance_id ?? null,
  })
  drawerOpen.value = true
}

async function saveTask() {
  formErr.value = ''
  if (!form.title.trim()) {
    formErr.value = '任务标题不能为空'
    return
  }
  saving.value = true
  const payload = {
    title: form.title.trim(),
    assignee_id: form.assignee_id ? Number(form.assignee_id) : null,
    due_date: form.due_date || '',
    status: form.status,
    description: form.description || '',
    progress: form.status === 'done' ? 100 : Number(form.progress || 0),
    priority: form.priority,
  }
  try {
    if (editingId.value) {
      const updated = await apiFetch(`/tasks/${editingId.value}`, { method: 'PUT', body: payload })
      tasks.value = tasks.value.map(t => (t.id === updated.id ? updated : t))
      showToast('任务已更新', 'success')
    } else {
      const created = await apiFetch('/tasks', { method: 'POST', body: payload })
      tasks.value.unshift(created)
      showToast('任务已创建', 'success')
    }
    drawerOpen.value = false
  } catch (err) {
    formErr.value = err.message || '保存失败'
  } finally {
    saving.value = false
  }
}

async function quickAdd(colKey) {
  const title = (quickDrafts[colKey] || '').trim()
  if (!title) return
  try {
    const created = await apiFetch('/tasks', {
      method: 'POST',
      body: { title, status: colKey, priority: 'medium', progress: colKey === 'done' ? 100 : 0 },
    })
    tasks.value.unshift(created)
    quickDrafts[colKey] = ''
    showToast('已添加任务', 'success')
  } catch (err) {
    showToast(err.message || '创建失败', 'error')
  }
}

async function removeTask() {
  if (!editingId.value) return
  if (!confirm(`确定删除任务 TB-${editingId.value} 吗？`)) return
  try {
    await apiFetch(`/tasks/${editingId.value}`, { method: 'DELETE' })
    tasks.value = tasks.value.filter(t => t.id !== editingId.value)
    drawerOpen.value = false
    showToast('任务已删除', 'success')
  } catch (err) {
    formErr.value = err.message || '删除失败'
  }
}

// HTML5 Drag & Drop across Kanban columns
function onDragStart(task, evt) {
  if (!canEdit(task)) {
    evt.preventDefault()
    return
  }
  draggingId.value = task.id
  evt.dataTransfer.effectAllowed = 'move'
  evt.dataTransfer.setData('text/plain', String(task.id))
}
function onDragOver(colKey) { dragOverCol.value = colKey }
function onDragLeave(colKey) { if (dragOverCol.value === colKey) dragOverCol.value = null }
function onDragEnd() { draggingId.value = null; dragOverCol.value = null }

async function onDrop(targetCol) {
  const id = draggingId.value
  dragOverCol.value = null
  draggingId.value = null
  if (!id) return
  const task = tasks.value.find(t => t.id === id)
  if (!task || task.status === targetCol || !canEdit(task)) return

  const prevStatus = task.status
  const prevProgress = task.progress
  task.status = targetCol
  if (targetCol === 'done') task.progress = 100
  else if (targetCol === 'todo' && task.progress === 100) task.progress = 0

  try {
    const updated = await apiFetch(`/tasks/${task.id}`, {
      method: 'PUT',
      body: {
        title: task.title,
        assignee_id: task.assignee_id,
        due_date: task.due_date || '',
        status: targetCol,
        description: task.description || '',
        progress: task.progress,
        priority: task.priority,
      },
    })
    tasks.value = tasks.value.map(t => (t.id === updated.id ? updated : t))
  } catch (err) {
    task.status = prevStatus
    task.progress = prevProgress
    showToast(err.message || '移动失败', 'error')
  }
}

watch(() => route.query.create, (val) => {
  if (val === '1') {
    openCreate('todo')
    router.replace({ path: '/tasks', query: {} })
  }
})

onMounted(async () => {
  await load()
  if (route.query.create === '1') {
    openCreate('todo')
    router.replace({ path: '/tasks', query: {} })
  }
})
</script>
