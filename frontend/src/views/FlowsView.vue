<template>
  <div class="space-y-4">
    <!-- Tabs + Action -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <div class="inline-flex p-0.5 rounded-lg border text-xs overflow-x-auto max-w-full" style="background: var(--tb-surface); border-color: var(--tb-border);">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          type="button"
          class="px-3 py-1.5 rounded-md whitespace-nowrap cursor-pointer transition-colors flex items-center gap-1.5"
          :style="activeTab === tab.key
            ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;'
            : 'color: var(--tb-text-muted);'"
          @click="switchTab(tab.key)"
        >
          <span>{{ tab.label }}</span>
          <span v-if="tab.key === 'todo' && todoCount > 0" class="font-mono px-1.5 rounded-full text-[10px]" style="background: var(--tb-warning-soft); color: var(--tb-warning);">{{ todoCount }}</span>
        </button>
      </div>
      <button type="button" class="tb-btn-primary shrink-0" @click="openLaunch(null)">
        <Plus class="w-3.5 h-3.5" />发起流程
      </button>
    </div>

    <!-- Instance List (stacked cards on mobile, spacious table on desktop) -->
    <div v-if="loading" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">加载中…</div>
    <div v-else-if="instances.length === 0" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">该分类下暂无流程记录</div>
    <template v-else>
      <div class="md:hidden space-y-3">
        <article
          v-for="item in instances"
          :key="item.id"
          class="tb-card p-4 space-y-2.5 cursor-pointer"
          @click="openDetail(item.id)"
        >
          <div class="flex items-center justify-between gap-2 text-xs">
            <span class="font-mono" style="color: var(--tb-text-muted);">FL-{{ item.id }} · {{ item.template_name }}</span>
            <span class="px-2 py-0.5 rounded-full font-medium" :style="statusStyle(item.status)">{{ statusLabel(item.status) }}</span>
          </div>
          <div class="text-[14px] font-semibold">{{ item.title }}</div>
          <div class="flex items-center justify-between text-xs" style="color: var(--tb-text-muted);">
            <span>{{ item.applicant_name || '-' }} → {{ item.assignee_name || '-' }}</span>
            <span class="font-mono tabular-nums">{{ item.progress ?? 0 }}%</span>
          </div>
        </article>
      </div>
      <div class="hidden md:block tb-card overflow-hidden">
        <div class="overflow-x-auto">
          <table class="w-full text-[13px] text-left">
            <thead class="border-b" style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-muted);">
              <tr>
                <th class="px-5 py-3 font-medium">编号</th>
                <th class="px-5 py-3 font-medium">流程标题</th>
                <th class="px-5 py-3 font-medium">类型</th>
                <th class="px-5 py-3 font-medium">发起人</th>
                <th class="px-5 py-3 font-medium">审批人</th>
                <th class="px-5 py-3 font-medium">状态</th>
                <th class="px-5 py-3 font-medium">进度</th>
              </tr>
            </thead>
            <tbody class="divide-y" style="border-color: var(--tb-border);">
              <tr
                v-for="item in instances"
                :key="item.id"
                class="cursor-pointer hover:bg-[var(--tb-subtle)] transition-colors"
                @click="openDetail(item.id)"
              >
                <td class="px-5 py-3.5 font-mono text-xs" style="color: var(--tb-text-muted);">FL-{{ item.id }}</td>
                <td class="px-5 py-3.5 font-medium">{{ item.title }}</td>
                <td class="px-5 py-3.5" style="color: var(--tb-text-secondary);">{{ item.template_name }}</td>
                <td class="px-5 py-3.5">{{ item.applicant_name || '-' }}</td>
                <td class="px-5 py-3.5">{{ item.assignee_name || '-' }}</td>
                <td class="px-5 py-3.5">
                  <span class="text-xs px-2.5 py-0.5 rounded-full font-medium" :style="statusStyle(item.status)">{{ statusLabel(item.status) }}</span>
                </td>
                <td class="px-5 py-3.5 font-mono tabular-nums text-xs">{{ item.progress ?? 0 }}%</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>

    <!-- Launch Flow Slide Drawer -->
    <SlideDrawer
      :open="launchOpen"
      subtitle="流程模板"
      :title="selectedTpl ? `发起：${selectedTpl.name}` : '选择流程模板'"
      @close="launchOpen = false"
    >
      <div v-if="!selectedTpl" class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
        <button
          v-for="tpl in templates"
          :key="tpl.id"
          type="button"
          class="tb-card p-3.5 text-left cursor-pointer hover:border-[var(--tb-accent)] transition-colors space-y-1"
          @click="selectTemplate(tpl)"
        >
          <div class="text-sm font-medium">{{ tpl.name }}</div>
          <div class="text-xs" style="color: var(--tb-text-muted);">{{ tpl.description }}</div>
        </button>
      </div>

      <form v-else class="space-y-3.5" @submit.prevent="submitFlow">
        <button type="button" class="text-xs underline cursor-pointer" style="color: var(--tb-text-muted);" @click="selectedTpl = null">← 返回重选模板</button>

        <div v-for="field in tplFields" :key="field.name" class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
            {{ field.label }} <span v-if="field.required" style="color: var(--tb-danger);">*</span>
          </label>
          <textarea
            v-if="field.type === 'textarea'"
            v-model="formData[field.name]"
            rows="3"
            class="tb-input resize-none"
            :required="field.required"
          />
          <select
            v-else-if="field.type === 'select' && field.options_source === 'users'"
            v-model="formData[field.name]"
            class="tb-input"
            :required="field.required"
          >
            <option value="">请选择成员</option>
            <option v-for="m in members" :key="m.id" :value="String(m.id)">{{ m.name }}（{{ m.role }}）</option>
          </select>
          <div v-else-if="field.type === 'radio'" class="flex flex-wrap gap-2">
            <label
              v-for="opt in field.options"
              :key="opt.value"
              class="px-3 py-1.5 rounded-lg border text-xs cursor-pointer transition-colors"
              :style="formData[field.name] === opt.value
                ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent); color: var(--tb-accent-text);'
                : 'border-color: var(--tb-border); color: var(--tb-text-secondary);'"
            >
              <input v-model="formData[field.name]" type="radio" :value="opt.value" class="sr-only" />
              {{ opt.label }}
            </label>
          </div>
          <input
            v-else
            v-model="formData[field.name]"
            :type="field.type === 'date' ? 'date' : 'text'"
            class="tb-input"
            :required="field.required"
          />
        </div>

        <p v-if="launchErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ launchErr }}</p>
      </form>

      <template v-if="selectedTpl" #footer>
        <button type="button" class="tb-btn-ghost" @click="launchOpen = false">取消</button>
        <button type="button" class="tb-btn-primary" :disabled="submitting" @click="submitFlow">
          {{ submitting ? '提交中…' : '提交申请' }}
        </button>
      </template>
    </SlideDrawer>

    <!-- Flow Detail Slide Drawer -->
    <SlideDrawer
      :open="detailOpen"
      :subtitle="detail ? `FL-${detail.id} · ${detail.template_name}` : ''"
      :title="detail?.title || '流程详情'"
      @close="detailOpen = false"
    >
      <div v-if="detail" class="space-y-5 text-xs">
        <div class="grid grid-cols-2 gap-3 p-3 rounded-xl border" style="background: var(--tb-subtle); border-color: var(--tb-border);">
          <div><div style="color: var(--tb-text-muted);">状态</div><span class="inline-block mt-1 px-2 py-0.5 rounded-full font-medium" :style="statusStyle(detail.status)">{{ statusLabel(detail.status) }}</span></div>
          <div><div style="color: var(--tb-text-muted);">进度</div><div class="font-mono font-semibold mt-1">{{ detail.progress ?? 0 }}%</div></div>
          <div><div style="color: var(--tb-text-muted);">发起人</div><div class="font-medium mt-1">{{ detail.applicant_name || '-' }}</div></div>
          <div><div style="color: var(--tb-text-muted);">审批人</div><div class="font-medium mt-1">{{ detail.assignee_name || '-' }}</div></div>
        </div>

        <div v-if="detailEntries.length" class="space-y-2">
          <div class="font-medium" style="color: var(--tb-text-secondary);">表单内容</div>
          <dl class="divide-y rounded-xl border" style="border-color: var(--tb-border);">
            <div v-for="[k, v] in detailEntries" :key="k" class="px-3 py-2 flex justify-between gap-3">
              <dt style="color: var(--tb-text-muted);">{{ k }}</dt>
              <dd class="text-right font-medium break-all">{{ v }}</dd>
            </div>
          </dl>
        </div>

        <!-- Contextual Progress Update -->
        <div v-if="canProgress" class="p-3 rounded-xl border space-y-2" style="border-color: var(--tb-border);">
          <div class="flex items-center justify-between">
            <span class="font-medium" style="color: var(--tb-text-secondary);">更新执行进度</span>
            <span class="font-mono tabular-nums">{{ progressDraft }}%</span>
          </div>
          <input v-model.number="progressDraft" type="range" min="0" max="100" step="5" class="w-full accent-indigo-500" />
          <div class="flex justify-end">
            <button type="button" class="tb-btn-ghost !py-1 !px-2.5" :disabled="acting" @click="updateProgress">保存进度</button>
          </div>
        </div>

        <!-- Approval / Cancel Comment -->
        <div v-if="canDecide || canCancel" class="space-y-1.5">
          <label class="font-medium" style="color: var(--tb-text-secondary);">处理意见</label>
          <textarea v-model="actionComment" rows="2" class="tb-input resize-none" placeholder="可选填写审批意见或备注…" />
        </div>

        <!-- Timeline Logs -->
        <div class="space-y-2">
          <div class="font-medium" style="color: var(--tb-text-secondary);">流转记录</div>
          <div class="space-y-2.5 border-l pl-3.5" style="border-color: var(--tb-border-strong);">
            <div v-for="log in detail.logs" :key="log.id" class="space-y-0.5">
              <div>
                <span class="font-medium">{{ log.operator_name || '系统' }}</span>
                <span class="ml-1.5" style="color: var(--tb-text-muted);">{{ actionLabel(log.action) }}</span>
              </div>
              <div v-if="log.comment" style="color: var(--tb-text-secondary);">{{ log.comment }}</div>
              <div class="font-mono text-[11px]" style="color: var(--tb-text-muted);">{{ fmtTime(log.created_at) }}</div>
            </div>
          </div>
        </div>
      </div>

      <template v-if="detail && (canDecide || canCancel)" #footer>
        <button v-if="canCancel" type="button" class="tb-btn-danger mr-auto" :disabled="acting" @click="runAction('cancel')">撤销申请</button>
        <template v-if="canDecide">
          <button type="button" class="tb-btn-danger" :disabled="acting" @click="runAction('reject')">驳回</button>
          <button type="button" class="tb-btn-primary" :disabled="acting" @click="runAction('approve')">通过</button>
        </template>
      </template>
    </SlideDrawer>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Plus } from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'
import { useRealtime } from '../stores/realtime'

const route = useRoute()
const router = useRouter()
const { user, todoCount, refreshTodoCount, showToast } = useAuth()
const { onEvent } = useRealtime()
let stopListen = null

const tabs = [
  { key: 'todo', label: '待我处理' },
  { key: 'mine', label: '我发起的' },
  { key: 'handled', label: '我已处理' },
  { key: 'cc', label: '抄送我的' },
]

const activeTab = ref('todo')
const instances = ref([])
const templates = ref([])
const members = ref([])
const loading = ref(false)

// Launch drawer
const launchOpen = ref(false)
const selectedTpl = ref(null)
const formData = reactive({})
const launchErr = ref('')
const submitting = ref(false)

// Detail drawer
const detailOpen = ref(false)
const detail = ref(null)
const actionComment = ref('')
const progressDraft = ref(0)
const acting = ref(false)

const tplFields = computed(() => {
  const fields = selectedTpl.value?.form_schema?.fields
  if (Array.isArray(fields) && fields.length > 0) return fields
  return [
    { name: 'title', label: '申请标题', type: 'text', required: true },
    { name: 'assignee', label: '审批人', type: 'select', options_source: 'users', required: true },
    { name: 'description', label: '说明', type: 'textarea', required: false },
  ]
})

const canDecide = computed(() => detail.value && detail.value.status === 'pending' && detail.value.assignee_id === user.value?.id)
const canCancel = computed(() => detail.value && detail.value.status === 'pending' && detail.value.applicant_id === user.value?.id)
const canProgress = computed(() => detail.value && (detail.value.status === 'pending' || detail.value.status === 'approved') && detail.value.assignee_id === user.value?.id)

const detailEntries = computed(() => {
  const fd = detail.value?.form_data || {}
  return Object.entries(fd).filter(([, v]) => v !== '' && v !== null && v !== undefined)
})

function statusLabel(s) {
  return { pending: '待处理', approved: '已通过', rejected: '已驳回', cancelled: '已撤销' }[s] || s
}
function statusStyle(s) {
  if (s === 'approved') return 'background: var(--tb-success-soft); color: var(--tb-success);'
  if (s === 'rejected') return 'background: var(--tb-danger-soft); color: var(--tb-danger);'
  if (s === 'cancelled') return 'background: var(--tb-subtle); color: var(--tb-text-muted);'
  return 'background: var(--tb-warning-soft); color: var(--tb-warning);'
}
function actionLabel(a) {
  return { submit: '发起了申请', approve: '通过了申请', reject: '驳回了申请', cancel: '撤销了申请', update_progress: '更新了进度' }[a] || a
}
function fmtTime(iso) { return iso ? iso.replace('T', ' ').replace('Z', '') : '-' }

async function loadInstances(silent = false) {
  if (!silent) loading.value = true
  try {
    const res = await apiFetch(`/flows/instances?type=${encodeURIComponent(activeTab.value)}`)
    instances.value = res.items || []
  } catch (err) {
    if (!silent) showToast(err.message || '加载失败', 'error')
  } finally {
    loading.value = false
  }
}

async function switchTab(key) {
  activeTab.value = key
  await loadInstances()
}

function selectTemplate(tpl) {
  selectedTpl.value = tpl
  launchErr.value = ''
  Object.keys(formData).forEach(k => delete formData[k])
  for (const f of tplFields.value) {
    formData[f.name] = f.default ?? ''
  }
}

function openLaunch(tpl) {
  launchOpen.value = true
  if (tpl) selectTemplate(tpl)
  else selectedTpl.value = null
}

async function submitFlow() {
  if (!selectedTpl.value) return
  launchErr.value = ''
  submitting.value = true
  try {
    const created = await apiFetch('/flows/instances', {
      method: 'POST',
      body: { template_id: selectedTpl.value.id, form_data: { ...formData } },
    })
    launchOpen.value = false
    showToast('流程已发起', 'success')
    await Promise.all([loadInstances(), refreshTodoCount()])
    detail.value = created
    progressDraft.value = created.progress ?? 0
    detailOpen.value = true
  } catch (err) {
    launchErr.value = err.message || '提交失败'
  } finally {
    submitting.value = false
  }
}

async function openDetail(id) {
  try {
    const d = await apiFetch(`/flows/instances/${id}`)
    detail.value = d
    progressDraft.value = d.progress ?? 0
    actionComment.value = ''
    detailOpen.value = true
  } catch (err) {
    showToast(err.message || '读取详情失败', 'error')
  }
}

async function runAction(action) {
  if (!detail.value) return
  acting.value = true
  try {
    const updated = await apiFetch(`/flows/instances/${detail.value.id}/${action}`, {
      method: 'POST',
      body: { comment: actionComment.value.trim() },
    })
    detail.value = updated
    actionComment.value = ''
    showToast('操作成功', 'success')
    await Promise.all([loadInstances(), refreshTodoCount()])
  } catch (err) {
    showToast(err.message || '操作失败', 'error')
  } finally {
    acting.value = false
  }
}

async function updateProgress() {
  if (!detail.value) return
  acting.value = true
  try {
    const updated = await apiFetch(`/flows/instances/${detail.value.id}/progress`, {
      method: 'POST',
      body: { progress: Number(progressDraft.value), comment: `进度更新至 ${progressDraft.value}%` },
    })
    detail.value = updated
    showToast('进度已更新', 'success')
    await loadInstances()
  } catch (err) {
    showToast(err.message || '更新失败', 'error')
  } finally {
    acting.value = false
  }
}

async function handleQueryTriggers() {
  if (route.query.template) {
    const id = Number(route.query.template)
    const tpl = templates.value.find(t => t.id === id)
    if (tpl) openLaunch(tpl)
    router.replace({ path: '/flows', query: {} })
  } else if (route.query.instance) {
    await openDetail(Number(route.query.instance))
    router.replace({ path: '/flows', query: {} })
  }
}

watch(() => route.query, handleQueryTriggers)

onMounted(async () => {
  try {
    const [tplRes, mRes] = await Promise.all([
      apiFetch('/flows/templates'),
      apiFetch('/users?purpose=assignee'),
    ])
    templates.value = tplRes.items || []
    members.value = mRes.members || []
  } catch {
    // handled gracefully
  }
  await loadInstances()
  await handleQueryTriggers()
  stopListen = onEvent(async (ev) => {
    const t = ev?.type || ''
    if (t.startsWith('flow.')) {
      loadInstances(true)
      refreshTodoCount()
      if (detailOpen.value && detail.value?.id && ev.target_id === detail.value.id) {
        try {
          const fresh = await apiFetch(`/flows/instances/${detail.value.id}`)
          detail.value = fresh
        } catch {
          // ignore
        }
      }
    }
  })
})
onUnmounted(() => {
  if (stopListen) stopListen()
})
</script>
