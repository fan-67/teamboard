<template>
  <div class="space-y-4">
    <!-- Header -->
    <div class="tb-card p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <div class="space-y-0.5">
        <div class="text-sm font-semibold">流程模板与审批路由配置</div>
        <p class="text-xs" style="color: var(--tb-text-muted);">
          共 {{ adminTemplates.length }} 个模板 · {{ activeAdminTplCount }} 个启用中，可配置固定审批链与默认强制抄送人
        </p>
      </div>
      <button type="button" class="tb-btn-primary shrink-0 self-start sm:self-center" @click="openTemplateEditor(null)">
        <Plus class="w-3.5 h-3.5" />新建模板
      </button>
    </div>

    <div v-if="adminTplLoading" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">加载模板中…</div>
    <div v-else-if="adminTemplates.length === 0" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">暂无流程模板，点击右上角新建</div>
    <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-3.5">
      <article
        v-for="t in adminTemplates"
        :key="t.id"
        class="tb-card p-4 sm:p-5 flex flex-col justify-between gap-4 transition-opacity"
        :class="t.is_active ? '' : 'opacity-75'"
      >
        <div class="space-y-3">
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0 space-y-1">
              <div class="flex items-center gap-2 flex-wrap">
                <h3 class="text-[14px] font-semibold truncate">{{ t.name }}</h3>
                <span
                  class="text-[11px] px-2 py-0.5 rounded-full font-medium shrink-0"
                  :style="t.is_active
                    ? 'background: var(--tb-success-soft); color: var(--tb-success);'
                    : 'background: var(--tb-subtle); color: var(--tb-text-muted);'"
                >{{ t.is_active ? '启用中' : '已停用' }}</span>
              </div>
              <p class="text-xs leading-relaxed" style="color: var(--tb-text-muted);">
                {{ t.description || '暂无说明' }}
              </p>
            </div>
            <span
              class="inline-flex items-center gap-1 text-[11px] px-2.5 py-1 rounded-full font-medium shrink-0"
              :style="t.approval_mode === 'fixed'
                ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text);'
                : 'background: var(--tb-subtle); color: var(--tb-text-secondary);'"
            >
              <Lock v-if="t.approval_mode === 'fixed'" class="w-3 h-3" />
              <span>{{ t.approval_mode === 'fixed' ? '固定审批链' : '发起人自选' }}</span>
            </span>
          </div>

          <div class="p-3 rounded-xl border space-y-2 text-xs" style="background: var(--tb-subtle); border-color: var(--tb-border);">
            <div class="flex items-start justify-between gap-2">
              <span class="shrink-0" style="color: var(--tb-text-muted);">
                {{ t.approval_mode === 'fixed' ? '默认审批链' : '审批规则' }}
              </span>
              <span class="text-right font-medium" style="color: var(--tb-text-secondary);">
                {{ templateApproverPreview(t) }}
              </span>
            </div>

            <div class="flex items-start justify-between gap-2 pt-1.5 border-t" style="border-color: var(--tb-border);">
              <span class="shrink-0" style="color: var(--tb-text-muted);">默认抄送</span>
              <div v-if="t.default_cc_users?.length" class="flex flex-wrap justify-end gap-1">
                <span
                  v-for="cc in t.default_cc_users"
                  :key="cc.id"
                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full border text-[11px]"
                  style="background: var(--tb-surface); border-color: var(--tb-border-strong);"
                >
                  {{ cc.name }}
                </span>
              </div>
              <span v-else style="color: var(--tb-text-muted);">无</span>
            </div>
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t" style="border-color: var(--tb-border);">
          <button
            type="button"
            class="tb-btn-ghost !py-1.5 !px-3 text-xs"
            @click="openTemplateEditor(t)"
          >
            <Pencil class="w-3.5 h-3.5" />编辑
          </button>
          <button
            type="button"
            class="tb-btn-ghost !py-1.5 !px-3 text-xs"
            :style="t.is_active ? 'color: var(--tb-warning);' : 'color: var(--tb-success);'"
            :disabled="togglingTplId === t.id"
            @click="toggleTemplateActive(t)"
          >
            <Power class="w-3.5 h-3.5" />{{ togglingTplId === t.id ? '处理中…' : (t.is_active ? '停用' : '启用') }}
          </button>
        </div>
      </article>
    </div>

    <!-- Admin Template Editor Slide Drawer -->
    <SlideDrawer
      :open="tplEditorOpen"
      :subtitle="editingTplId ? `TPL-${editingTplId}` : '新建模板'"
      :title="editingTplId ? '编辑流程模板' : '新建流程模板'"
      @close="tplEditorOpen = false"
    >
      <form class="space-y-4" @submit.prevent="saveTemplate">
        <div class="space-y-1.5">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
            模板名称 <span style="color: var(--tb-danger);">*</span>
          </label>
          <input
            v-model="tplForm.name"
            type="text"
            maxlength="60"
            placeholder="例如：采购报销审批"
            class="tb-input"
            required
          />
        </div>

        <div class="space-y-1.5">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">说明</label>
          <textarea
            v-model="tplForm.description"
            rows="2"
            placeholder="简述该流程适用场景或注意事项…"
            class="tb-input resize-none"
          />
        </div>

        <div class="space-y-1.5">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">审批模式</label>
          <div class="grid grid-cols-2 gap-2.5">
            <button
              type="button"
              class="p-3 rounded-xl border text-left cursor-pointer transition-colors space-y-1"
              :style="tplForm.approval_mode === 'fixed'
                ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent); color: var(--tb-accent-text);'
                : 'background: var(--tb-surface); border-color: var(--tb-border-strong); color: var(--tb-text-secondary);'"
              @click="tplForm.approval_mode = 'fixed'"
            >
              <div class="flex items-center gap-1.5 text-xs font-semibold">
                <Lock class="w-3.5 h-3.5" />
                <span>固定审批链</span>
              </div>
              <p class="text-[11px] opacity-80">统一配置节点，发起人不可改</p>
            </button>
            <button
              type="button"
              class="p-3 rounded-xl border text-left cursor-pointer transition-colors space-y-1"
              :style="tplForm.approval_mode === 'custom'
                ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent); color: var(--tb-accent-text);'
                : 'background: var(--tb-surface); border-color: var(--tb-border-strong); color: var(--tb-text-secondary);'"
              @click="tplForm.approval_mode = 'custom'"
            >
              <div class="flex items-center gap-1.5 text-xs font-semibold">
                <span>发起人自选</span>
              </div>
              <p class="text-[11px] opacity-80">发起时自由编排多级审批人</p>
            </button>
          </div>
        </div>

        <!-- Fixed Approver Chain Builder -->
        <div
          v-if="tplForm.approval_mode === 'fixed'"
          class="p-3.5 rounded-xl border space-y-2.5"
          style="background: var(--tb-subtle); border-color: var(--tb-border);"
        >
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-semibold" style="color: var(--tb-text-secondary);">固定审批人链</span>
            <span class="text-[11px] font-mono" style="color: var(--tb-text-muted);">{{ tplForm.default_approver_ids.length }} 级</span>
          </div>

          <div v-if="tplForm.default_approver_ids.length > 0" class="space-y-2">
            <div
              v-for="(aid, idx) in tplForm.default_approver_ids"
              :key="idx"
              class="flex items-center gap-1.5"
            >
              <span
                class="text-[11px] font-mono px-2 py-1 rounded-md shrink-0 font-medium"
                style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
              >第 {{ idx + 1 }} 级</span>
              <select
                v-model="tplForm.default_approver_ids[idx]"
                class="tb-input !py-1.5 text-xs flex-1 min-w-0"
              >
                <option value="">请选择审批成员</option>
                <option
                  v-for="m in members"
                  :key="m.id"
                  :value="String(m.id)"
                  :disabled="isTplApproverTaken(m.id, idx)"
                >
                  {{ m.name }}（{{ m.role }}）
                </option>
              </select>
              <button
                type="button"
                class="p-1.5 rounded-md border cursor-pointer transition-colors disabled:opacity-35 disabled:cursor-not-allowed hover:bg-[var(--tb-surface)]"
                style="border-color: var(--tb-border); color: var(--tb-text-secondary);"
                title="上移"
                :disabled="idx === 0"
                @click="moveTplApprover(idx, -1)"
              >
                <ArrowUp class="w-3.5 h-3.5" />
              </button>
              <button
                type="button"
                class="p-1.5 rounded-md border cursor-pointer transition-colors disabled:opacity-35 disabled:cursor-not-allowed hover:bg-[var(--tb-surface)]"
                style="border-color: var(--tb-border); color: var(--tb-text-secondary);"
                title="下移"
                :disabled="idx === tplForm.default_approver_ids.length - 1"
                @click="moveTplApprover(idx, 1)"
              >
                <ArrowDown class="w-3.5 h-3.5" />
              </button>
              <button
                type="button"
                class="p-1.5 rounded-md cursor-pointer hover:bg-[var(--tb-danger-soft)]"
                style="color: var(--tb-danger);"
                title="移除节点"
                @click="removeTplApprover(idx)"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </div>
          </div>

          <button
            v-if="tplForm.default_approver_ids.length < 5"
            type="button"
            class="w-full py-1.5 px-3 rounded-lg border border-dashed text-xs font-medium cursor-pointer transition-colors hover:border-[var(--tb-accent)]"
            style="border-color: var(--tb-border-strong); color: var(--tb-accent-text); background: var(--tb-surface);"
            @click="addTplApprover"
          >
            + 添加固定审批节点
          </button>

          <p class="text-[11px]" style="color: var(--tb-text-muted);">
            留空时默认由系统管理员终审
          </p>
        </div>

        <!-- Custom Mode Self-Approval Toggle -->
        <div
          v-else
          class="p-3.5 rounded-xl border flex items-center justify-between gap-3"
          style="background: var(--tb-subtle); border-color: var(--tb-border);"
        >
          <div class="space-y-0.5">
            <div class="text-xs font-semibold" style="color: var(--tb-text-secondary);">允许发起人自审</div>
            <p class="text-[11px]" style="color: var(--tb-text-muted);">关闭后普通成员发起时不可选择自己作为审批人</p>
          </div>
          <button
            type="button"
            role="switch"
            :aria-checked="tplForm.allow_self_approval"
            class="relative inline-flex h-5 w-9 shrink-0 cursor-pointer rounded-full transition-colors"
            :style="tplForm.allow_self_approval ? 'background: var(--tb-accent);' : 'background: var(--tb-border-strong);'"
            @click="tplForm.allow_self_approval = !tplForm.allow_self_approval"
          >
            <span
              class="inline-block h-4 w-4 rounded-full bg-white shadow transition-transform mt-0.5"
              :class="tplForm.allow_self_approval ? 'translate-x-4.5' : 'translate-x-0.5'"
            />
          </button>
        </div>

        <!-- Default CC Recipients (Mandatory) -->
        <div class="p-3.5 rounded-xl border space-y-2.5" style="background: var(--tb-subtle); border-color: var(--tb-border);">
          <div class="flex items-center justify-between gap-2">
            <span class="text-xs font-semibold" style="color: var(--tb-text-secondary);">默认抄送人（强制抄送）</span>
            <span v-if="tplForm.default_cc_ids.length > 0" class="text-[11px] font-mono" style="color: var(--tb-text-muted);">
              已选 {{ tplForm.default_cc_ids.length }} 人
            </span>
          </div>

          <div v-if="selectedTplCCMembers.length > 0" class="flex flex-wrap gap-1.5">
            <span
              v-for="m in selectedTplCCMembers"
              :key="m.id"
              class="inline-flex items-center gap-1.5 pl-1.5 pr-2 py-1 rounded-full border text-xs"
              style="background: var(--tb-surface); border-color: var(--tb-border-strong);"
            >
              <span
                class="w-4 h-4 rounded-full text-[9px] font-semibold text-white flex items-center justify-center shrink-0"
                style="background: var(--tb-accent);"
              >{{ (m.initials || m.name || '?').slice(0, 2) }}</span>
              <span>{{ m.name }}</span>
              <button
                type="button"
                class="cursor-pointer opacity-60 hover:opacity-100"
                title="移除默认抄送人"
                @click="removeTplCC(m.id)"
              >
                <X class="w-3 h-3" />
              </button>
            </span>
          </div>

          <select
            class="tb-input !py-1.5 text-xs"
            :value="''"
            @change="onAddTplCC($event)"
          >
            <option value="">+ 添加默认抄送成员…</option>
            <option v-for="m in availableTplCCMembers" :key="m.id" :value="String(m.id)">
              {{ m.name }}（{{ m.role }}）
            </option>
          </select>
        </div>

        <!-- Active Status Toggle -->
        <div
          class="p-3.5 rounded-xl border flex items-center justify-between gap-3"
          style="background: var(--tb-subtle); border-color: var(--tb-border);"
        >
          <div class="space-y-0.5">
            <div class="text-xs font-semibold" style="color: var(--tb-text-secondary);">模板启用状态</div>
            <p class="text-[11px]" style="color: var(--tb-text-muted);">
              {{ tplForm.is_active ? '启用中：团队成员可在发起流程中选用此模板' : '已停用：仅管理员在模板管理中可见' }}
            </p>
          </div>
          <button
            type="button"
            role="switch"
            :aria-checked="tplForm.is_active"
            class="relative inline-flex h-5 w-9 shrink-0 cursor-pointer rounded-full transition-colors"
            :style="tplForm.is_active ? 'background: var(--tb-accent);' : 'background: var(--tb-border-strong);'"
            @click="tplForm.is_active = !tplForm.is_active"
          >
            <span
              class="inline-block h-4 w-4 rounded-full bg-white shadow transition-transform mt-0.5"
              :class="tplForm.is_active ? 'translate-x-4.5' : 'translate-x-0.5'"
            />
          </button>
        </div>

        <p v-if="tplEditorErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">
          {{ tplEditorErr }}
        </p>
      </form>

      <template #footer>
        <button type="button" class="tb-btn-ghost" @click="tplEditorOpen = false">取消</button>
        <button type="button" class="tb-btn-primary" :disabled="tplSaving" @click="saveTemplate">
          {{ tplSaving ? '保存中…' : '保存模板' }}
        </button>
      </template>
    </SlideDrawer>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { Plus, ArrowUp, ArrowDown, Trash2, X, Lock, Pencil, Power } from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { showToast } = useAuth()

const members = ref([])
const adminTemplates = ref([])
const adminTplLoading = ref(false)
const togglingTplId = ref(null)
const tplEditorOpen = ref(false)
const editingTplId = ref(null)
const tplSaving = ref(false)
const tplEditorErr = ref('')

const tplForm = reactive({
  name: '',
  description: '',
  approval_mode: 'fixed',
  default_approver_ids: [],
  default_cc_ids: [],
  allow_self_approval: false,
  is_active: true,
})

const activeAdminTplCount = computed(() => adminTemplates.value.filter(t => t.is_active).length)
const selectedTplCCMembers = computed(() =>
  tplForm.default_cc_ids.map(id => members.value.find(m => m.id === id)).filter(Boolean),
)
const availableTplCCMembers = computed(() =>
  members.value.filter(m => !tplForm.default_cc_ids.includes(m.id)),
)

function templateApproverPreview(t) {
  if (t.approval_mode !== 'fixed') {
    return `发起人自选 · ${t.allow_self_approval ? '允许自审' : '禁止自审'}`
  }
  if (Array.isArray(t.default_approver_ids) && t.default_approver_ids.length > 0 && Array.isArray(t.default_approvers) && t.default_approvers.length > 0) {
    return t.default_approvers.map(u => u.name).join(' → ')
  }
  return '默认总负责人（管理员）'
}

async function loadAdminTemplates(silent = false) {
  if (!silent) adminTplLoading.value = true
  try {
    const res = await apiFetch('/flows/templates?all=1')
    adminTemplates.value = res.items || []
  } catch (err) {
    if (!silent) showToast(err.message || '加载模板失败', 'error')
  } finally {
    adminTplLoading.value = false
  }
}

function openTemplateEditor(tpl) {
  tplEditorErr.value = ''
  if (tpl) {
    editingTplId.value = tpl.id
    tplForm.name = tpl.name || ''
    tplForm.description = tpl.description || ''
    tplForm.approval_mode = tpl.approval_mode === 'fixed' ? 'fixed' : 'custom'
    tplForm.default_approver_ids = Array.isArray(tpl.default_approver_ids)
      ? tpl.default_approver_ids.map(id => String(id))
      : []
    tplForm.default_cc_ids = Array.isArray(tpl.default_cc_ids) ? [...tpl.default_cc_ids] : []
    tplForm.allow_self_approval = Boolean(tpl.allow_self_approval)
    tplForm.is_active = tpl.is_active !== false
  } else {
    editingTplId.value = null
    tplForm.name = ''
    tplForm.description = ''
    tplForm.approval_mode = 'fixed'
    tplForm.default_approver_ids = []
    tplForm.default_cc_ids = []
    tplForm.allow_self_approval = false
    tplForm.is_active = true
  }
  tplEditorOpen.value = true
}

function isTplApproverTaken(memberId, currentIdx) {
  return tplForm.default_approver_ids.some((val, idx) => idx !== currentIdx && Number(val) === memberId)
}

function addTplApprover() {
  if (tplForm.default_approver_ids.length < 5) {
    tplForm.default_approver_ids.push('')
  }
}

function removeTplApprover(idx) {
  tplForm.default_approver_ids.splice(idx, 1)
}

function moveTplApprover(idx, delta) {
  const next = idx + delta
  if (next < 0 || next >= tplForm.default_approver_ids.length) return
  const arr = [...tplForm.default_approver_ids]
  ;[arr[idx], arr[next]] = [arr[next], arr[idx]]
  tplForm.default_approver_ids = arr
}

function onAddTplCC(event) {
  const uid = Number(event.target.value)
  if (uid > 0 && !tplForm.default_cc_ids.includes(uid)) {
    tplForm.default_cc_ids.push(uid)
  }
  event.target.value = ''
}

function removeTplCC(uid) {
  tplForm.default_cc_ids = tplForm.default_cc_ids.filter(id => id !== uid)
}

async function saveTemplate() {
  tplEditorErr.value = ''
  const name = tplForm.name.trim()
  if (!name || name.length > 60) {
    tplEditorErr.value = '模板名称需为 1-60 个字符'
    return
  }

  let defaultApprovers = []
  if (tplForm.approval_mode === 'fixed') {
    if (tplForm.default_approver_ids.some(v => !Number(v))) {
      tplEditorErr.value = '请为已添加的审批节点选择成员，或移除空白节点'
      return
    }
    defaultApprovers = tplForm.default_approver_ids.map(v => Number(v)).filter(n => n > 0)
  }

  const payload = {
    name,
    description: tplForm.description.trim(),
    approval_mode: tplForm.approval_mode,
    default_approver_ids: defaultApprovers,
    default_cc_ids: tplForm.default_cc_ids.map(Number).filter(n => n > 0),
    allow_self_approval: tplForm.approval_mode === 'custom' ? Boolean(tplForm.allow_self_approval) : false,
    is_active: Boolean(tplForm.is_active),
  }

  tplSaving.value = true
  try {
    if (editingTplId.value) {
      await apiFetch(`/flows/templates/${editingTplId.value}`, { method: 'PUT', body: payload })
      showToast('模板已更新', 'success')
    } else {
      await apiFetch('/flows/templates', { method: 'POST', body: payload })
      showToast('模板已创建', 'success')
    }
    tplEditorOpen.value = false
    await loadAdminTemplates(true)
  } catch (err) {
    tplEditorErr.value = err.message || '保存失败'
  } finally {
    tplSaving.value = false
  }
}

async function toggleTemplateActive(t) {
  togglingTplId.value = t.id
  try {
    await apiFetch(`/flows/templates/${t.id}`, {
      method: 'PUT',
      body: { is_active: !t.is_active },
    })
    showToast(t.is_active ? `已停用「${t.name}」` : `已启用「${t.name}」`, 'success')
    await loadAdminTemplates(true)
  } catch (err) {
    showToast(err.message || '切换状态失败', 'error')
  } finally {
    togglingTplId.value = null
  }
}

onMounted(async () => {
  try {
    const [mRes] = await Promise.all([
      apiFetch('/users?purpose=assignee'),
      loadAdminTemplates(),
    ])
    members.value = mRes?.members || []
  } catch {
    await loadAdminTemplates()
  }
})
</script>
