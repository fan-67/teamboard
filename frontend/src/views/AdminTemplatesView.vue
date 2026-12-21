<template>
  <div class="space-y-4">
    <!-- Header -->
    <div class="tb-card p-4 sm:p-5 flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <div class="space-y-0.5">
        <div class="text-sm font-semibold">{{ t('templates.title') }}</div>
        <p class="text-xs" style="color: var(--tb-text-muted);">
          {{ t('templates.subtitle', { total: adminTemplates.length, active: activeAdminTplCount }) }}
        </p>
      </div>
      <button type="button" class="tb-btn-primary shrink-0 self-start sm:self-center" @click="openTemplateEditor(null)">
        <Plus class="w-3.5 h-3.5" />{{ t('templates.createBtn') }}
      </button>
    </div>

    <div v-if="adminTplLoading" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">{{ t('templates.loading') }}</div>
    <div v-else-if="adminTemplates.length === 0" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">{{ t('templates.empty') }}</div>
    <div v-else class="grid grid-cols-1 lg:grid-cols-2 gap-3.5">
      <article
        v-for="tpl in adminTemplates"
        :key="tpl.id"
        class="tb-card p-4 sm:p-5 flex flex-col justify-between gap-4 transition-opacity"
        :class="tpl.is_active ? '' : 'opacity-75'"
      >
        <div class="space-y-3">
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0 space-y-1">
              <div class="flex items-center gap-2 flex-wrap">
                <h3 class="text-[14px] font-semibold truncate">{{ tpl.name }}</h3>
                <span
                  class="text-[11px] px-2 py-0.5 rounded-full font-medium shrink-0"
                  :style="tpl.is_active
                    ? 'background: var(--tb-success-soft); color: var(--tb-success);'
                    : 'background: var(--tb-subtle); color: var(--tb-text-muted);'"
                >{{ tpl.is_active ? t('templates.activeBadge') : t('templates.inactiveBadge') }}</span>
              </div>
              <p class="text-xs leading-relaxed" style="color: var(--tb-text-muted);">
                {{ tpl.description || t('templates.noDesc') }}
              </p>
            </div>
            <span
              class="inline-flex items-center gap-1 text-[11px] px-2.5 py-1 rounded-full font-medium shrink-0"
              :style="tpl.approval_mode === 'fixed'
                ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text);'
                : 'background: var(--tb-subtle); color: var(--tb-text-secondary);'"
            >
              <Lock v-if="tpl.approval_mode === 'fixed'" class="w-3 h-3" />
              <span>{{ tpl.approval_mode === 'fixed' ? t('templates.fixedMode') : t('templates.customMode') }}</span>
            </span>
          </div>

          <div class="p-3 rounded-xl border space-y-2 text-xs" style="background: var(--tb-subtle); border-color: var(--tb-border);">
            <div class="flex items-start justify-between gap-2">
              <span class="shrink-0" style="color: var(--tb-text-muted);">
                {{ tpl.approval_mode === 'fixed' ? t('templates.defaultChainLabel') : t('templates.ruleLabel') }}
              </span>
              <span class="text-right font-medium" style="color: var(--tb-text-secondary);">
                {{ templateApproverPreview(tpl) }}
              </span>
            </div>

            <div class="flex items-start justify-between gap-2 pt-1.5 border-t" style="border-color: var(--tb-border);">
              <span class="shrink-0" style="color: var(--tb-text-muted);">{{ t('templates.defaultCcLabel') }}</span>
              <div v-if="tpl.default_cc_users?.length" class="flex flex-wrap justify-end gap-1">
                <span
                  v-for="cc in tpl.default_cc_users"
                  :key="cc.id"
                  class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full border text-[11px]"
                  style="background: var(--tb-surface); border-color: var(--tb-border-strong);"
                >
                  {{ cc.name }}
                </span>
              </div>
              <span v-else style="color: var(--tb-text-muted);">{{ t('templates.none') }}</span>
            </div>
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t" style="border-color: var(--tb-border);">
          <button
            type="button"
            class="tb-btn-ghost !py-1.5 !px-3 text-xs"
            @click="openTemplateEditor(tpl)"
          >
            <Pencil class="w-3.5 h-3.5" />{{ t('templates.edit') }}
          </button>
          <button
            type="button"
            class="tb-btn-ghost !py-1.5 !px-3 text-xs"
            :style="tpl.is_active ? 'color: var(--tb-warning);' : 'color: var(--tb-success);'"
            :disabled="togglingTplId === tpl.id"
            @click="toggleTemplateActive(tpl)"
          >
            <Power class="w-3.5 h-3.5" />{{ togglingTplId === tpl.id ? t('templates.working') : (tpl.is_active ? t('templates.disable') : t('templates.enable')) }}
          </button>
        </div>
      </article>
    </div>

    <!-- Admin Template Editor Slide Drawer -->
    <SlideDrawer
      :open="tplEditorOpen"
      :subtitle="editingTplId ? `TPL-${editingTplId}` : t('templates.drawer.newSubtitle')"
      :title="editingTplId ? t('templates.drawer.editTitle') : t('templates.drawer.createTitle')"
      @close="tplEditorOpen = false"
    >
      <form class="space-y-4" @submit.prevent="saveTemplate">
        <div class="space-y-1.5">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
            {{ t('templates.drawer.name') }} <span style="color: var(--tb-danger);">*</span>
          </label>
          <input
            v-model="tplForm.name"
            type="text"
            maxlength="60"
            :placeholder="t('templates.drawer.namePlaceholder')"
            class="tb-input"
            required
          />
        </div>

        <div class="space-y-1.5">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('templates.drawer.description') }}</label>
          <textarea
            v-model="tplForm.description"
            rows="2"
            :placeholder="t('templates.drawer.descPlaceholder')"
            class="tb-input resize-none"
          />
        </div>

        <div class="space-y-1.5">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('templates.drawer.approvalMode') }}</label>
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
                <span>{{ t('templates.fixedMode') }}</span>
              </div>
              <p class="text-[11px] opacity-80">{{ t('templates.drawer.fixedDesc') }}</p>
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
                <span>{{ t('templates.customMode') }}</span>
              </div>
              <p class="text-[11px] opacity-80">{{ t('templates.drawer.customDesc') }}</p>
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
            <span class="text-xs font-semibold" style="color: var(--tb-text-secondary);">{{ t('templates.drawer.fixedChainTitle') }}</span>
            <span class="text-[11px] font-mono" style="color: var(--tb-text-muted);">{{ t('templates.drawer.stageCount', { count: tplForm.default_approver_ids.length }) }}</span>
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
              >{{ t('templates.drawer.stageLabel', { n: idx + 1 }) }}</span>
              <select
                v-model="tplForm.default_approver_ids[idx]"
                class="tb-input !py-1.5 text-xs flex-1 min-w-0"
              >
                <option value="">{{ t('templates.drawer.selectApprover') }}</option>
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
                :title="t('templates.drawer.moveUp')"
                :disabled="idx === 0"
                @click="moveTplApprover(idx, -1)"
              >
                <ArrowUp class="w-3.5 h-3.5" />
              </button>
              <button
                type="button"
                class="p-1.5 rounded-md border cursor-pointer transition-colors disabled:opacity-35 disabled:cursor-not-allowed hover:bg-[var(--tb-surface)]"
                style="border-color: var(--tb-border); color: var(--tb-text-secondary);"
                :title="t('templates.drawer.moveDown')"
                :disabled="idx === tplForm.default_approver_ids.length - 1"
                @click="moveTplApprover(idx, 1)"
              >
                <ArrowDown class="w-3.5 h-3.5" />
              </button>
              <button
                type="button"
                class="p-1.5 rounded-md cursor-pointer hover:bg-[var(--tb-danger-soft)]"
                style="color: var(--tb-danger);"
                :title="t('templates.drawer.removeStage')"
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
            {{ t('templates.drawer.addStage') }}
          </button>

          <p class="text-[11px]" style="color: var(--tb-text-muted);">
            {{ t('templates.drawer.fixedEmptyHint') }}
          </p>
        </div>

        <!-- Custom Mode Self-Approval Toggle -->
        <div
          v-else
          class="p-3.5 rounded-xl border flex items-center justify-between gap-3"
          style="background: var(--tb-subtle); border-color: var(--tb-border);"
        >
          <div class="space-y-0.5">
            <div class="text-xs font-semibold" style="color: var(--tb-text-secondary);">{{ t('templates.drawer.allowSelfTitle') }}</div>
            <p class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('templates.drawer.allowSelfDesc') }}</p>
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
            <span class="text-xs font-semibold" style="color: var(--tb-text-secondary);">{{ t('templates.drawer.defaultCcTitle') }}</span>
            <span v-if="tplForm.default_cc_ids.length > 0" class="text-[11px] font-mono" style="color: var(--tb-text-muted);">
              {{ t('templates.drawer.selectedCount', { count: tplForm.default_cc_ids.length }) }}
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
                :title="t('templates.drawer.removeCc')"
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
            <option value="">{{ t('templates.drawer.addCcPlaceholder') }}</option>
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
            <div class="text-xs font-semibold" style="color: var(--tb-text-secondary);">{{ t('templates.drawer.statusTitle') }}</div>
            <p class="text-[11px]" style="color: var(--tb-text-muted);">
              {{ tplForm.is_active ? t('templates.drawer.statusActiveDesc') : t('templates.drawer.statusInactiveDesc') }}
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
        <button type="button" class="tb-btn-ghost" @click="tplEditorOpen = false">{{ t('templates.drawer.cancel') }}</button>
        <button type="button" class="tb-btn-primary" :disabled="tplSaving" @click="saveTemplate">
          {{ tplSaving ? t('templates.drawer.saving') : t('templates.drawer.save') }}
        </button>
      </template>
    </SlideDrawer>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Plus, ArrowUp, ArrowDown, Trash2, X, Lock, Pencil, Power } from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { t } = useI18n()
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

function templateApproverPreview(tpl) {
  if (tpl.approval_mode !== 'fixed') {
    return t('templates.previewCustom', {
      rule: tpl.allow_self_approval ? t('templates.selfAllowed') : t('templates.selfBlocked'),
    })
  }
  if (Array.isArray(tpl.default_approver_ids) && tpl.default_approver_ids.length > 0 && Array.isArray(tpl.default_approvers) && tpl.default_approvers.length > 0) {
    return tpl.default_approvers.map(u => u.name).join(' → ')
  }
  return t('templates.defaultAdminApprover')
}

async function loadAdminTemplates(silent = false) {
  if (!silent) adminTplLoading.value = true
  try {
    const res = await apiFetch('/flows/templates?all=1')
    adminTemplates.value = res.items || []
  } catch (err) {
    if (!silent) showToast(err.message || t('templates.errors.loadFailed'), 'error')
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
    tplEditorErr.value = t('templates.errors.nameLength')
    return
  }

  let defaultApprovers = []
  if (tplForm.approval_mode === 'fixed') {
    if (tplForm.default_approver_ids.some(v => !Number(v))) {
      tplEditorErr.value = t('templates.errors.emptyStage')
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
      showToast(t('templates.toasts.updated'), 'success')
    } else {
      await apiFetch('/flows/templates', { method: 'POST', body: payload })
      showToast(t('templates.toasts.created'), 'success')
    }
    tplEditorOpen.value = false
    await loadAdminTemplates(true)
  } catch (err) {
    tplEditorErr.value = err.message || t('templates.errors.saveFailed')
  } finally {
    tplSaving.value = false
  }
}

async function toggleTemplateActive(tpl) {
  togglingTplId.value = tpl.id
  try {
    await apiFetch(`/flows/templates/${tpl.id}`, {
      method: 'PUT',
      body: { is_active: !tpl.is_active },
    })
    showToast(tpl.is_active ? t('templates.toasts.disabled', { name: tpl.name }) : t('templates.toasts.enabled', { name: tpl.name }), 'success')
    await loadAdminTemplates(true)
  } catch (err) {
    showToast(err.message || t('templates.errors.toggleFailed'), 'error')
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
