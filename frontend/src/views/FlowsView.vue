<template>
  <div class="flows-page">
    <header class="page-header">
      <div class="header-main">
        <div>
          <span class="eyebrow">APPROVAL & WORKFLOW</span>
          <h1>流程审批中心</h1>
          <p class="subtitle">发起协作申请、审批待办事项并同步跟踪任务执行进度</p>
        </div>
        <button type="button" class="btn-primary" @click="openLaunchModal()">
          + 发起流程
        </button>
      </div>

      <nav class="tabs-bar" aria-label="流程分类">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          type="button"
          class="tab-btn"
          :class="{ active: activeTab === tab.key }"
          @click="switchTab(tab.key)"
        >
          <span>{{ tab.label }}</span>
          <span
            v-if="tab.key === 'todo' && todoBadgeCount > 0"
            class="tab-badge"
          >
            {{ todoBadgeCount }}
          </span>
        </button>
      </nav>
    </header>

    <div v-if="listError" class="error-banner">
      <span>{{ listError }}</span>
      <button type="button" class="btn-ghost btn-sm" @click="loadInstances">重试</button>
    </div>

    <div v-if="loadingList && instances.length === 0" class="state-card">
      <div class="spinner" aria-hidden="true"></div>
      <p>正在加载流程列表...</p>
    </div>

    <section v-else-if="instances.length === 0" class="state-card">
      <p class="empty-title">{{ emptyText }}</p>
      <button
        v-if="activeTab === 'mine' || activeTab === 'todo'"
        type="button"
        class="btn-primary btn-sm"
        @click="openLaunchModal()"
      >
        + 发起新流程
      </button>
    </section>

    <section v-else class="instance-list">
      <article
        v-for="item in instances"
        :key="item.id"
        class="instance-row"
        tabindex="0"
        @click="openDetailModal(item.id)"
        @keydown.enter="openDetailModal(item.id)"
      >
        <div class="row-main">
          <div class="row-head">
            <span class="template-tag" :class="`tone-${item.template_color || 'blue'}`">
              {{ item.template_name || '流程' }}
            </span>
            <h3 class="row-title">{{ item.title }}</h3>
            <span class="status-pill" :class="`status-${item.status}`">
              {{ statusLabel(item.status) }}
            </span>
            <span v-if="item.priority" class="priority-tag" :class="`priority-${item.priority}`">
              {{ priorityLabel(item.priority) }}
            </span>
          </div>

          <div class="row-meta">
            <span>发起人：<strong>{{ item.applicant_name || '—' }}</strong></span>
            <span>处理人：<strong>{{ item.assignee_name || '—' }}</strong></span>
            <span v-if="item.due_date">截止：{{ item.due_date }}</span>
            <span>发起于：{{ item.created_at || '—' }}</span>
          </div>
        </div>

        <div class="row-side">
          <div class="progress-mini">
            <div class="progress-track">
              <div
                class="progress-fill"
                :class="{ done: item.progress >= 100 }"
                :style="{ width: `${clampProgress(item.progress)}%` }"
              ></div>
            </div>
            <span class="progress-num">{{ clampProgress(item.progress) }}%</span>
          </div>
          <span class="row-arrow">查看详情 →</span>
        </div>
      </article>
    </section>

    <!-- 发起流程弹窗 -->
    <div v-if="showLaunchModal" class="modal-backdrop" @click.self="closeLaunchModal">
      <div class="modal-card" role="dialog" aria-modal="true" aria-label="发起流程">
        <header class="modal-head">
          <h2>{{ selectedTemplate ? `发起 · ${selectedTemplate.name}` : '选择流程模板' }}</h2>
          <button type="button" class="icon-close" aria-label="关闭" @click="closeLaunchModal">×</button>
        </header>

        <div class="modal-body">
          <div v-if="loadingTemplates" class="state-card compact">
            <p>正在加载流程模板...</p>
          </div>

          <!-- Step 1: 模板选择 -->
          <div v-else-if="!selectedTemplate" class="template-grid">
            <div v-if="templates.length === 0" class="state-card compact">
              暂无可用的流程模板
            </div>
            <button
              v-for="tpl in templates"
              :key="tpl.id"
              type="button"
              class="template-card"
              @click="selectTemplate(tpl)"
            >
              <div class="tpl-head">
                <span class="tpl-icon" :class="`tone-${tpl.color || 'blue'}`">
                  {{ templateBadgeText(tpl) }}
                </span>
                <span v-if="tpl.estimated_minutes" class="tpl-time">
                  约 {{ tpl.estimated_minutes }} 分钟
                </span>
              </div>
              <h3>{{ tpl.name }}</h3>
              <p>{{ tpl.description || '点击填写并提交申请' }}</p>
            </button>
          </div>

          <!-- Step 2: 动态表单 -->
          <form v-else @submit.prevent="submitLaunchForm">
            <div class="tpl-selected-bar">
              <div class="tpl-selected-info">
                <strong>{{ selectedTemplate.name }}</strong>
                <span>{{ selectedTemplate.description }}</span>
              </div>
              <button
                type="button"
                class="btn-ghost btn-sm"
                @click="selectedTemplate = null"
              >
                切换模板
              </button>
            </div>

            <div v-if="launchError" class="form-alert">{{ launchError }}</div>

            <div
              v-for="field in activeFormFields"
              :key="field.key"
              class="field"
            >
              <label :for="`flow-field-${field.key}`">
                {{ field.label }}
                <span v-if="field.required" class="req">*</span>
              </label>

              <input
                v-if="field.type === 'text'"
                :id="`flow-field-${field.key}`"
                v-model.trim="formData[field.key]"
                type="text"
                class="input-control"
                :maxlength="field.maxlength || undefined"
                :placeholder="field.placeholder || ''"
                :required="Boolean(field.required)"
              />

              <textarea
                v-else-if="field.type === 'textarea'"
                :id="`flow-field-${field.key}`"
                v-model.trim="formData[field.key]"
                class="input-control textarea"
                rows="3"
                :maxlength="field.maxlength || undefined"
                :placeholder="field.placeholder || ''"
                :required="Boolean(field.required)"
              ></textarea>

              <input
                v-else-if="field.type === 'date'"
                :id="`flow-field-${field.key}`"
                v-model="formData[field.key]"
                type="date"
                class="input-control"
                :required="Boolean(field.required)"
              />

              <select
                v-else-if="field.type === 'select'"
                :id="`flow-field-${field.key}`"
                v-model="formData[field.key]"
                class="input-control"
                :required="Boolean(field.required)"
              >
                <option value="">{{ field.placeholder || '请选择' }}</option>
                <template v-if="field.options_source === 'users'">
                  <option v-for="m in assigneeOptions" :key="m.id" :value="m.id">
                    {{ m.name }}{{ m.team_role ? ` · ${m.team_role}` : '' }}
                  </option>
                </template>
                <template v-else>
                  <option
                    v-for="opt in field.options || []"
                    :key="opt.value"
                    :value="opt.value"
                  >
                    {{ opt.label }}
                  </option>
                </template>
              </select>

              <div v-else-if="field.type === 'radio'" class="radio-group">
                <label
                  v-for="opt in field.options || []"
                  :key="opt.value"
                  class="radio-item"
                  :class="{ checked: formData[field.key] === opt.value }"
                >
                  <input
                    v-model="formData[field.key]"
                    type="radio"
                    :name="`flow-radio-${field.key}`"
                    :value="opt.value"
                    :required="Boolean(field.required)"
                  />
                  <span>{{ opt.label }}</span>
                </label>
              </div>

              <div v-else-if="field.type === 'file'" class="file-field">
                <input
                  :id="`flow-field-${field.key}`"
                  type="file"
                  multiple
                  class="file-input"
                  @change="onFileSelect(field.key, $event)"
                />
                <div v-if="Array.isArray(formData[field.key]) && formData[field.key].length" class="file-list">
                  <span v-for="(fname, idx) in formData[field.key]" :key="idx" class="file-chip">
                    {{ fname }}
                  </span>
                </div>
              </div>

              <input
                v-else
                :id="`flow-field-${field.key}`"
                v-model.trim="formData[field.key]"
                type="text"
                class="input-control"
                :placeholder="field.placeholder || ''"
                :required="Boolean(field.required)"
              />
            </div>

            <footer class="modal-foot">
              <button
                type="button"
                class="btn-ghost"
                :disabled="submittingLaunch"
                @click="closeLaunchModal"
              >
                取消
              </button>
              <button type="submit" class="btn-primary" :disabled="submittingLaunch">
                {{ submittingLaunch ? '提交中...' : '提交申请' }}
              </button>
            </footer>
          </form>
        </div>
      </div>
    </div>

    <!-- 流程详情弹窗 -->
    <div v-if="showDetailModal" class="modal-backdrop" @click.self="closeDetailModal">
      <div class="modal-card modal-lg" role="dialog" aria-modal="true" aria-label="流程详情">
        <header class="modal-head">
          <h2>{{ detail ? detail.title : '流程详情' }}</h2>
          <button type="button" class="icon-close" aria-label="关闭" @click="closeDetailModal">×</button>
        </header>

        <div class="modal-body">
          <div v-if="loadingDetail" class="state-card compact">
            <div class="spinner" aria-hidden="true"></div>
            <p>正在加载流程详情...</p>
          </div>

          <div v-else-if="detailError" class="form-alert">{{ detailError }}</div>

          <template v-else-if="detail">
            <div class="detail-summary">
              <div class="detail-badges">
                <span class="template-tag" :class="`tone-${detail.template_color || 'blue'}`">
                  {{ detail.template_name }}
                </span>
                <span class="status-pill" :class="`status-${detail.status}`">
                  {{ statusLabel(detail.status) }}
                </span>
                <span v-if="detail.priority" class="priority-tag" :class="`priority-${detail.priority}`">
                  优先级：{{ priorityLabel(detail.priority) }}
                </span>
              </div>

              <div class="detail-meta-grid">
                <div class="meta-cell">
                  <span class="meta-k">发起人</span>
                  <strong>{{ detail.applicant_name || '—' }}</strong>
                </div>
                <div class="meta-cell">
                  <span class="meta-k">审批/负责人</span>
                  <strong>{{ detail.assignee_name || '—' }}</strong>
                </div>
                <div class="meta-cell">
                  <span class="meta-k">截止时间</span>
                  <strong>{{ detail.due_date || '—' }}</strong>
                </div>
                <div class="meta-cell">
                  <span class="meta-k">当前进度</span>
                  <strong>{{ clampProgress(detail.progress) }}%</strong>
                </div>
                <div class="meta-cell">
                  <span class="meta-k">发起时间</span>
                  <strong>{{ detail.created_at || '—' }}</strong>
                </div>
                <div class="meta-cell">
                  <span class="meta-k">完成时间</span>
                  <strong>{{ detail.finished_at || '未完成' }}</strong>
                </div>
              </div>

              <div v-if="detail.remark" class="detail-remark">
                <span class="meta-k">审批备注：</span>{{ detail.remark }}
              </div>
            </div>

            <!-- 表单明细 -->
            <section class="detail-section">
              <h3>申请表单内容</h3>
              <div v-if="formattedFormEntries.length === 0" class="muted-empty">暂无表单详情</div>
              <dl v-else class="kv-grid">
                <div v-for="entry in formattedFormEntries" :key="entry.key" class="kv-item">
                  <dt>{{ entry.label }}</dt>
                  <dd>{{ entry.displayValue }}</dd>
                </div>
              </dl>
            </section>

            <!-- 审批与进度操作区 -->
            <section v-if="canApproveOrReject || canCancel || canUpdateProgress" class="detail-section action-panel">
              <h3>流程处理</h3>

              <div v-if="actionError" class="form-alert">{{ actionError }}</div>

              <div v-if="canApproveOrReject" class="action-block">
                <label for="flow-action-comment">审批意见</label>
                <textarea
                  id="flow-action-comment"
                  v-model.trim="actionComment"
                  class="input-control textarea"
                  rows="2"
                  maxlength="500"
                  placeholder="选填：输入审批意见或驳回原因"
                ></textarea>
                <div class="action-btn-row">
                  <button
                    type="button"
                    class="btn-success"
                    :disabled="acting"
                    @click="handleDecision('approve')"
                  >
                    通过
                  </button>
                  <button
                    type="button"
                    class="btn-danger"
                    :disabled="acting"
                    @click="handleDecision('reject')"
                  >
                    驳回
                  </button>
                </div>
              </div>

              <div v-if="canUpdateProgress" class="action-block">
                <div class="field-label-row">
                  <label for="flow-progress-slider">更新执行进度</label>
                  <span class="range-val">{{ progressDraft }}%</span>
                </div>
                <input
                  id="flow-progress-slider"
                  v-model.number="progressDraft"
                  type="range"
                  min="0"
                  max="100"
                  step="5"
                  class="range-control"
                />
                <input
                  v-model.trim="progressComment"
                  type="text"
                  class="input-control"
                  maxlength="500"
                  placeholder="进度说明（选填）"
                />
                <div class="action-btn-row">
                  <button
                    type="button"
                    class="btn-primary btn-sm"
                    :disabled="acting"
                    @click="handleUpdateProgress"
                  >
                    更新进度
                  </button>
                </div>
              </div>

              <div v-if="canCancel" class="action-block cancel-block">
                <button
                  type="button"
                  class="btn-ghost danger-outline"
                  :disabled="acting"
                  @click="handleCancel"
                >
                  撤销申请
                </button>
              </div>
            </section>

            <!-- 流转日志时间线 -->
            <section class="detail-section">
              <h3>流转记录</h3>
              <div v-if="!detail.logs || detail.logs.length === 0" class="muted-empty">暂无流转记录</div>
              <ol v-else class="timeline">
                <li v-for="log in detail.logs" :key="log.id" class="timeline-item">
                  <span class="timeline-dot" :class="`act-${log.action}`"></span>
                  <div class="timeline-content">
                    <div class="timeline-head">
                      <strong>{{ log.operator_name || '系统' }}</strong>
                      <span class="timeline-action">{{ logActionLabel(log.action) }}</span>
                      <span class="timeline-time">{{ log.created_at }}</span>
                    </div>
                    <p v-if="log.comment" class="timeline-comment">{{ log.comment }}</p>
                  </div>
                </li>
              </ol>
            </section>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, unref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const route = useRoute()
const router = useRouter()
const { user, todoCount, showToast, refreshTodoCount } = useAuth()
const currentUser = computed(() => unref(user) || {})

const tabs = [
  { key: 'todo', label: '待我处理' },
  { key: 'mine', label: '我发起的' },
  { key: 'handled', label: '我已处理' },
  { key: 'cc', label: '抄送我的' },
]

const fallbackFields = [
  { key: 'title', label: '事项标题', type: 'text', required: true, maxlength: 200, placeholder: '请输入事项标题' },
  { key: 'assignee', label: '审批/负责人', type: 'select', required: true, options_source: 'users', placeholder: '请选择负责人' },
  { key: 'remark', label: '申请说明', type: 'textarea', required: false, maxlength: 500, placeholder: '填写申请说明或备注' },
]

const activeTab = ref('todo')
const instances = ref([])
const loadingList = ref(false)
const listError = ref('')

const templates = ref([])
const loadingTemplates = ref(false)
const assigneeOptions = ref([])

const showLaunchModal = ref(false)
const selectedTemplate = ref(null)
const formData = reactive({})
const submittingLaunch = ref(false)
const launchError = ref('')

const showDetailModal = ref(false)
const detail = ref(null)
const loadingDetail = ref(false)
const detailError = ref('')
const actionComment = ref('')
const progressDraft = ref(0)
const progressComment = ref('')
const actionError = ref('')
const acting = ref(false)

const todoBadgeCount = computed(() => {
  const storeCount = Number(unref(todoCount) || 0)
  if (activeTab.value === 'todo') {
    return instances.value.length || storeCount
  }
  return storeCount
})

const emptyText = computed(() => {
  const map = {
    todo: '暂无待你处理的流程',
    mine: '你还没有发起过流程申请',
    handled: '暂无已处理的审批记录',
    cc: '暂无抄送给你的流程',
  }
  return map[activeTab.value] || '暂无流程记录'
})

const activeFormFields = computed(() => {
  const fields = selectedTemplate.value?.form_schema?.fields
  if (Array.isArray(fields) && fields.length > 0) {
    return fields
  }
  return fallbackFields
})

const canApproveOrReject = computed(() => {
  const d = detail.value
  return Boolean(d && d.assignee_id === currentUser.value.id && d.status === 'pending')
})

const canCancel = computed(() => {
  const d = detail.value
  return Boolean(d && d.applicant_id === currentUser.value.id && d.status === 'pending')
})

const canUpdateProgress = computed(() => {
  const d = detail.value
  return Boolean(
    d &&
      d.assignee_id === currentUser.value.id &&
      (d.status === 'pending' || d.status === 'approved')
  )
})

const formattedFormEntries = computed(() => {
  const d = detail.value
  if (!d || !d.form_data || typeof d.form_data !== 'object') return []

  const schemaFields = Array.isArray(d.template_form_schema?.fields)
    ? d.template_form_schema.fields
    : []
  const fieldMap = new Map(schemaFields.map((f) => [f.key, f]))

  return Object.entries(d.form_data).map(([key, val]) => {
    const field = fieldMap.get(key)
    const label = field?.label || key
    let displayValue = '—'

    if (key === 'assignee') {
      const matched = assigneeOptions.value.find((m) => String(m.id) === String(val))
      displayValue = d.assignee_name || matched?.name || (val ? String(val) : '—')
    } else if (field?.type === 'radio' || field?.type === 'select') {
      const opt = (field.options || []).find((o) => String(o.value) === String(val))
      displayValue = opt ? opt.label : (val ? String(val) : '—')
    } else if (Array.isArray(val)) {
      displayValue = val.length > 0 ? val.join('、') : '无'
    } else if (val !== null && val !== undefined && String(val).trim() !== '') {
      displayValue = String(val)
    }

    return { key, label, displayValue }
  })
})

function clampProgress(val) {
  const num = Number(val)
  if (!Number.isFinite(num)) return 0
  return Math.max(0, Math.min(100, Math.round(num)))
}

function statusLabel(status) {
  const map = {
    pending: '待处理',
    approved: '已通过',
    rejected: '已驳回',
    cancelled: '已撤销',
  }
  return map[status] || status
}

function priorityLabel(priority) {
  const map = { high: '高', normal: '中', medium: '中', low: '低' }
  return map[priority] || priority
}

function logActionLabel(action) {
  const map = {
    submit: '发起申请',
    approve: '审批通过',
    reject: '审批驳回',
    cancel: '撤销申请',
    update_progress: '更新进度',
  }
  return map[action] || action
}

function templateBadgeText(tpl) {
  return (tpl?.name || '流').slice(0, 1)
}

function switchTab(tabKey) {
  if (activeTab.value === tabKey) return
  activeTab.value = tabKey
  loadInstances()
}

async function loadInstances() {
  loadingList.value = true
  listError.value = ''
  try {
    const res = await apiFetch(`/api/flows/instances?type=${encodeURIComponent(activeTab.value)}`)
    instances.value = Array.isArray(res?.items) ? res.items : []
  } catch (err) {
    listError.value = err?.message || '加载流程列表失败'
  } finally {
    loadingList.value = false
  }
}

async function loadTemplates() {
  if (templates.value.length > 0) return templates.value
  loadingTemplates.value = true
  try {
    const res = await apiFetch('/api/flows/templates')
    templates.value = Array.isArray(res?.items) ? res.items : []
    return templates.value
  } catch (err) {
    showToast(err?.message || '加载流程模板失败', 'error')
    return []
  } finally {
    loadingTemplates.value = false
  }
}

async function loadAssignees() {
  if (assigneeOptions.value.length > 0) return
  try {
    const res = await apiFetch('/api/users?purpose=assignee')
    assigneeOptions.value = Array.isArray(res?.members) ? res.members : []
  } catch (err) {
    showToast(err?.message || '加载负责人列表失败', 'error')
  }
}

function initFormDataFor(tpl) {
  for (const k of Object.keys(formData)) {
    delete formData[k]
  }
  const fields =
    Array.isArray(tpl?.form_schema?.fields) && tpl.form_schema.fields.length > 0
      ? tpl.form_schema.fields
      : fallbackFields

  for (const f of fields) {
    if (f.type === 'file') {
      formData[f.key] = []
    } else if (f.default !== undefined) {
      formData[f.key] = f.default
    } else {
      formData[f.key] = ''
    }
  }
}

function selectTemplate(tpl) {
  selectedTemplate.value = tpl
  launchError.value = ''
  initFormDataFor(tpl)
}

async function openLaunchModal(templateId) {
  launchError.value = ''
  selectedTemplate.value = null
  showLaunchModal.value = true
  const [list] = await Promise.all([loadTemplates(), loadAssignees()])
  if (templateId !== undefined && templateId !== null && templateId !== '') {
    const matched = list.find((t) => String(t.id) === String(templateId))
    if (matched) {
      selectTemplate(matched)
    }
  }
}

function closeLaunchModal() {
  if (submittingLaunch.value) return
  showLaunchModal.value = false
  selectedTemplate.value = null
  if (route.query.template) {
    const q = { ...route.query }
    delete q.template
    router.replace({ query: q })
  }
}

function onFileSelect(fieldKey, event) {
  const files = Array.from(event?.target?.files || [])
  formData[fieldKey] = files.map((file) => file.name)
}

async function submitLaunchForm() {
  if (!selectedTemplate.value || submittingLaunch.value) return
  launchError.value = ''
  submittingLaunch.value = true
  try {
    const payloadData = { ...formData }
    await apiFetch('/api/flows/instances', {
      method: 'POST',
      body: {
        template_id: selectedTemplate.value.id,
        form_data: payloadData,
      },
    })
    showToast('流程申请已提交', 'success')
    showLaunchModal.value = false
    selectedTemplate.value = null
    if (route.query.template) {
      const q = { ...route.query }
      delete q.template
      router.replace({ query: q })
    }
    activeTab.value = 'mine'
    await Promise.all([loadInstances(), refreshTodoCount()])
  } catch (err) {
    launchError.value = err?.message || '提交流程失败'
  } finally {
    submittingLaunch.value = false
  }
}

async function openDetailModal(instanceId) {
  showDetailModal.value = true
  loadingDetail.value = true
  detailError.value = ''
  actionError.value = ''
  actionComment.value = ''
  progressComment.value = ''
  detail.value = null

  try {
    loadAssignees()
    const res = await apiFetch(`/api/flows/instances/${instanceId}`)
    detail.value = res
    progressDraft.value = clampProgress(res?.progress)
  } catch (err) {
    detailError.value = err?.message || '获取流程详情失败'
  } finally {
    loadingDetail.value = false
  }
}

function closeDetailModal() {
  if (acting.value) return
  showDetailModal.value = false
  detail.value = null
  if (route.query.instance) {
    const q = { ...route.query }
    delete q.instance
    router.replace({ query: q })
  }
}

async function handleDecision(action) {
  if (!detail.value || acting.value) return
  acting.value = true
  actionError.value = ''
  try {
    const updated = await apiFetch(`/api/flows/instances/${detail.value.id}/${action}`, {
      method: 'POST',
      body: { comment: actionComment.value || '' },
    })
    detail.value = updated
    progressDraft.value = clampProgress(updated?.progress)
    actionComment.value = ''
    showToast(action === 'approve' ? '已审批通过' : '已驳回申请', 'success')
    await Promise.all([loadInstances(), refreshTodoCount()])
  } catch (err) {
    actionError.value = err?.message || '审批操作失败'
  } finally {
    acting.value = false
  }
}

async function handleCancel() {
  if (!detail.value || acting.value) return
  acting.value = true
  actionError.value = ''
  try {
    const updated = await apiFetch(`/api/flows/instances/${detail.value.id}/cancel`, {
      method: 'POST',
      body: { comment: actionComment.value || '' },
    })
    detail.value = updated
    actionComment.value = ''
    showToast('流程申请已撤销', 'success')
    await Promise.all([loadInstances(), refreshTodoCount()])
  } catch (err) {
    actionError.value = err?.message || '撤销失败'
  } finally {
    acting.value = false
  }
}

async function handleUpdateProgress() {
  if (!detail.value || acting.value) return
  acting.value = true
  actionError.value = ''
  try {
    const updated = await apiFetch(`/api/flows/instances/${detail.value.id}/progress`, {
      method: 'POST',
      body: {
        progress: clampProgress(progressDraft.value),
        comment: progressComment.value || '',
      },
    })
    detail.value = updated
    progressDraft.value = clampProgress(updated?.progress)
    progressComment.value = ''
    showToast('进度已更新', 'success')
    await Promise.all([loadInstances(), refreshTodoCount()])
  } catch (err) {
    actionError.value = err?.message || '进度更新失败'
  } finally {
    acting.value = false
  }
}

watch(
  () => route.query.template,
  (tplId) => {
    if (tplId) {
      openLaunchModal(tplId)
    }
  }
)

watch(
  () => route.query.instance,
  (instId) => {
    if (instId) {
      openDetailModal(instId)
    }
  }
)

onMounted(() => {
  loadInstances()
  if (route.query.template) {
    openLaunchModal(route.query.template)
  } else if (route.query.instance) {
    openDetailModal(route.query.instance)
  }
})
</script>

<style scoped>
.flows-page {
  max-width: 1180px;
  margin: 0 auto;
  color: #16243d;
}

.page-header {
  background: #ffffff;
  border: 1px solid #e2e8f2;
  border-radius: 16px;
  padding: 20px 24px 0;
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

.page-header h1 {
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

.tabs-bar {
  display: flex;
  gap: 6px;
  margin-top: 18px;
  border-top: 1px solid #edf1f7;
  padding-top: 8px;
  overflow-x: auto;
}

.tab-btn {
  border: none;
  background: transparent;
  color: #5c6c84;
  font-size: 14px;
  font-weight: 600;
  padding: 10px 16px;
  border-bottom: 2px solid transparent;
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  gap: 7px;
  white-space: nowrap;
  transition: color 0.15s ease, border-color 0.15s ease;
}

.tab-btn:hover {
  color: #0b366e;
}

.tab-btn.active {
  color: #0b366e;
  border-bottom-color: #2f6fd0;
}

.tab-badge {
  background: #2f6fd0;
  color: #ffffff;
  font-size: 11.5px;
  font-weight: 700;
  padding: 1px 7px;
  border-radius: 999px;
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
  padding: 28px 16px;
}

.empty-title {
  margin: 0 0 14px;
  font-size: 14.5px;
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

/* Instance cards */
.instance-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.instance-row {
  background: #ffffff;
  border: 1px solid #e2e8f2;
  border-radius: 14px;
  padding: 16px 20px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 16px;
  cursor: pointer;
  transition: border-color 0.15s ease, box-shadow 0.15s ease;
}

.instance-row:hover {
  border-color: #b7cdec;
  box-shadow: 0 6px 18px rgba(11, 54, 110, 0.07);
}

.row-head {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 8px;
}

.row-title {
  margin: 0;
  font-size: 15.5px;
  font-weight: 700;
  color: #0b366e;
}

.row-meta {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;
  font-size: 12.5px;
  color: #5c6c84;
}

.row-meta strong {
  color: #2b3d57;
  font-weight: 600;
}

.row-side {
  display: flex;
  align-items: center;
  gap: 18px;
  flex-shrink: 0;
}

.progress-mini {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 130px;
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
}

.progress-fill.done {
  background: #16a34a;
}

.progress-num {
  font-size: 12px;
  font-weight: 700;
  color: #344763;
  min-width: 34px;
  text-align: right;
}

.row-arrow {
  font-size: 13px;
  font-weight: 600;
  color: #2f6fd0;
}

.template-tag {
  font-size: 11.5px;
  font-weight: 700;
  padding: 2px 9px;
  border-radius: 6px;
  background: #eaf1ff;
  color: #1f5bbf;
}

.tone-indigo { background: #eef0ff; color: #3f4fc3; }
.tone-teal { background: #e6f7f5; color: #0f766e; }
.tone-amber { background: #fef3c7; color: #b45309; }
.tone-cyan { background: #e0f2fe; color: #0369a1; }
.tone-ai { background: #f3e8ff; color: #7e22ce; }

.status-pill {
  font-size: 12px;
  font-weight: 600;
  padding: 2px 10px;
  border-radius: 999px;
}

.status-pending { background: #fef3c7; color: #b45309; }
.status-approved { background: #dcfce7; color: #15803d; }
.status-rejected { background: #fee2e2; color: #b91c1c; }
.status-cancelled { background: #eef2f6; color: #475569; }

.priority-tag {
  font-size: 11.5px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 6px;
}

.priority-high { background: #fee2e2; color: #b91c1c; }
.priority-normal,
.priority-medium { background: #e0ecff; color: #1d4ed8; }
.priority-low { background: #eef2f6; color: #475569; }

/* Buttons & inputs */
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

.btn-ghost.danger-outline {
  border-color: #f3c4c4;
  color: #c82333;
}

.btn-success {
  border: none;
  background: #16a34a;
  color: #ffffff;
  font-size: 13.5px;
  font-weight: 600;
  padding: 8px 18px;
  border-radius: 10px;
  cursor: pointer;
}

.btn-danger {
  border: none;
  background: #c82333;
  color: #ffffff;
  font-size: 13.5px;
  font-weight: 600;
  padding: 8px 18px;
  border-radius: 10px;
  cursor: pointer;
}

.btn-sm {
  padding: 6px 13px;
  font-size: 12.5px;
}

button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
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
}

.input-control:focus {
  outline: none;
  border-color: #2f6fd0;
  box-shadow: 0 0 0 3px rgba(47, 111, 208, 0.12);
}

.textarea {
  resize: vertical;
  min-height: 70px;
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
  max-width: 620px;
  max-height: 90vh;
  overflow-y: auto;
  background: #ffffff;
  border-radius: 16px;
  border: 1px solid #dce5f2;
  box-shadow: 0 20px 50px rgba(11, 54, 110, 0.22);
}

.modal-card.modal-lg {
  max-width: 720px;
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

.template-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.template-card {
  text-align: left;
  background: #f8fafd;
  border: 1px solid #e1e8f3;
  border-radius: 12px;
  padding: 14px;
  cursor: pointer;
  transition: border-color 0.15s ease, box-shadow 0.15s ease, transform 0.12s ease;
}

.template-card:hover {
  border-color: #2f6fd0;
  background: #ffffff;
  box-shadow: 0 6px 16px rgba(47, 111, 208, 0.1);
  transform: translateY(-1px);
}

.tpl-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.tpl-icon {
  width: 30px;
  height: 30px;
  border-radius: 8px;
  display: inline-grid;
  place-items: center;
  font-weight: 700;
  font-size: 14px;
}

.tpl-time {
  font-size: 11.5px;
  color: #6c7c93;
}

.template-card h3 {
  margin: 0 0 4px;
  font-size: 15px;
  color: #0b366e;
}

.template-card p {
  margin: 0;
  font-size: 12.5px;
  color: #5c6c84;
  line-height: 1.4;
}

.tpl-selected-bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
  background: #f4f7fc;
  border: 1px solid #e1e8f3;
  border-radius: 10px;
  padding: 10px 14px;
  margin-bottom: 16px;
}

.tpl-selected-info {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.tpl-selected-info strong {
  color: #0b366e;
  font-size: 14px;
}

.tpl-selected-info span {
  color: #5c6c84;
  font-size: 12px;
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

.radio-group {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.radio-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 7px 14px;
  border: 1px solid #d4dfee;
  border-radius: 8px;
  font-size: 13px;
  cursor: pointer;
  margin-bottom: 0;
}

.radio-item.checked {
  border-color: #2f6fd0;
  background: #eef4ff;
  color: #0b366e;
}

.file-input {
  font-size: 13px;
}

.file-list {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  margin-top: 8px;
}

.file-chip {
  font-size: 12px;
  background: #eef4ff;
  color: #1f5bbf;
  padding: 2px 8px;
  border-radius: 6px;
}

.modal-foot {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding-top: 8px;
}

/* Detail modal */
.detail-summary {
  background: #f7f9fc;
  border: 1px solid #e2e8f2;
  border-radius: 12px;
  padding: 14px 16px;
  margin-bottom: 16px;
}

.detail-badges {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}

.detail-meta-grid {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 10px 14px;
}

.meta-cell {
  display: flex;
  flex-direction: column;
  gap: 2px;
  font-size: 12.5px;
}

.meta-k {
  color: #708096;
  font-size: 12px;
}

.meta-cell strong {
  color: #0b366e;
}

.detail-remark {
  margin-top: 12px;
  padding-top: 10px;
  border-top: 1px solid #e6ecf5;
  font-size: 13px;
  color: #2b3d57;
}

.detail-section {
  margin-bottom: 18px;
}

.detail-section h3 {
  margin: 0 0 10px;
  font-size: 14.5px;
  font-weight: 700;
  color: #0b366e;
}

.muted-empty {
  font-size: 13px;
  color: #7c8ba1;
}

.kv-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  margin: 0;
}

.kv-item {
  background: #ffffff;
  border: 1px solid #e6ecf5;
  border-radius: 9px;
  padding: 10px 12px;
}

.kv-item dt {
  font-size: 12px;
  color: #708096;
  margin-bottom: 3px;
}

.kv-item dd {
  margin: 0;
  font-size: 13.5px;
  color: #16243d;
  font-weight: 500;
  word-break: break-word;
}

.action-panel {
  background: #f8fafd;
  border: 1px solid #dce5f2;
  border-radius: 12px;
  padding: 14px 16px;
}

.action-block {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.action-block + .action-block {
  margin-top: 14px;
  padding-top: 14px;
  border-top: 1px solid #e3eaf4;
}

.action-block label {
  font-size: 13px;
  font-weight: 600;
  color: #2b3d57;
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
}

.action-btn-row {
  display: flex;
  gap: 10px;
  flex-wrap: wrap;
}

.cancel-block {
  flex-direction: row;
  justify-content: flex-end;
}

/* Timeline */
.timeline {
  list-style: none;
  margin: 0;
  padding: 0 0 0 8px;
}

.timeline-item {
  position: relative;
  padding-left: 20px;
  padding-bottom: 14px;
  border-left: 2px solid #e2e8f2;
}

.timeline-item:last-child {
  padding-bottom: 0;
  border-left-color: transparent;
}

.timeline-dot {
  position: absolute;
  left: -6px;
  top: 4px;
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: #2f6fd0;
  border: 2px solid #ffffff;
}

.timeline-dot.act-approve { background: #16a34a; }
.timeline-dot.act-reject { background: #dc2626; }
.timeline-dot.act-cancel { background: #64748b; }

.timeline-head {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  font-size: 13px;
}

.timeline-action {
  background: #eef4ff;
  color: #1f5bbf;
  font-size: 11.5px;
  font-weight: 600;
  padding: 1px 7px;
  border-radius: 6px;
}

.timeline-time {
  margin-left: auto;
  font-size: 12px;
  color: #7c8ba1;
}

.timeline-comment {
  margin: 4px 0 0;
  font-size: 13px;
  color: #465872;
}

@media (max-width: 720px) {
  .instance-row {
    flex-direction: column;
    align-items: flex-start;
  }
  .row-side {
    width: 100%;
    justify-content: space-between;
  }
  .template-grid,
  .detail-meta-grid,
  .kv-grid {
    grid-template-columns: 1fr;
  }
}
</style>
