<template>
  <div class="space-y-4">
    <div v-if="!hasPermission('team:manage')" class="tb-card p-10 text-center space-y-3">
      <Users class="w-8 h-8 mx-auto opacity-40" />
      <div class="text-sm font-semibold">{{ t('team.noPermTitle') }}</div>
      <p class="text-xs" style="color: var(--tb-text-muted);">{{ t('team.noPermDesc') }}</p>
      <router-link to="/dashboard" class="tb-btn-ghost">{{ t('team.backDashboard') }}</router-link>
    </div>

    <template v-else>
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <h1 class="text-xl font-semibold tracking-tight">{{ t('nav.adminMembers') }}</h1>
        <div class="flex flex-col sm:flex-row sm:items-center gap-2.5">
          <input v-model="keyword" type="text" :placeholder="t('team.searchPlaceholder')" class="tb-input !py-1.5 sm:!w-64" />
          <button type="button" class="tb-btn-primary shrink-0" @click="openAdd">
            <Plus class="w-3.5 h-3.5" />{{ t('team.addMember') }}
          </button>
        </div>
      </div>

      <!-- Password Reset Result Banner -->
      <div
        v-if="resetResultMsg"
        class="p-3.5 rounded-xl border flex items-center justify-between gap-3 text-xs"
        style="background: var(--tb-success-soft); border-color: var(--tb-success); color: var(--tb-success);"
      >
        <span class="font-medium">{{ resetResultMsg }}</span>
        <button type="button" class="p-1 rounded cursor-pointer hover:opacity-75 shrink-0" @click="resetResultMsg = ''">
          <X class="w-3.5 h-3.5" />
        </button>
      </div>

      <div v-if="loading" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">{{ t('team.loading') }}</div>
      <div v-else-if="filtered.length === 0" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">{{ t('team.empty') }}</div>
      <template v-else>
        <!-- Mobile Cards -->
        <div class="md:hidden space-y-3">
          <article v-for="m in filtered" :key="m.id" class="tb-card p-4 space-y-3">
            <div class="flex items-center gap-3">
              <div
                class="w-10 h-10 rounded-full flex items-center justify-center text-xs font-semibold text-white shrink-0"
                :style="m.is_active === false ? 'background: var(--tb-text-muted);' : 'background: var(--tb-accent);'"
              >
                {{ (m.initials || m.name || 'U').slice(0, 2) }}
              </div>
              <div class="min-w-0 flex-1 space-y-0.5">
                <div class="flex items-center justify-between gap-2">
                  <span class="text-[14px] font-semibold truncate">{{ m.name }}</span>
                  <div class="flex items-center gap-1 shrink-0">
                    <span
                      class="text-[11px] px-2 py-0.5 rounded-full font-medium"
                      :style="m.is_active === false
                        ? 'background: var(--tb-danger-soft); color: var(--tb-danger);'
                        : 'background: var(--tb-success-soft); color: var(--tb-success);'"
                    >
                      {{ m.is_active === false ? t('team.statusDisabled') : t('team.statusActive') }}
                    </span>
                    <span
                      v-if="m.must_change_password && m.is_active !== false"
                      class="text-[11px] px-2 py-0.5 rounded-full font-medium"
                      style="background: var(--tb-warning-soft); color: var(--tb-warning);"
                    >{{ t('team.statusMustChangePwd') }}</span>
                  </div>
                </div>
                <div class="text-xs font-mono truncate" style="color: var(--tb-text-muted);">
                  {{ m.username }} · {{ roleLabel(m.role) }}<template v-if="m.team_role"> · {{ m.team_role }}</template>
                </div>
              </div>
            </div>
            <div class="flex items-center justify-end gap-2 pt-2 border-t" style="border-color: var(--tb-border);">
              <button type="button" class="tb-btn-ghost !py-1 !px-2.5 text-xs" @click="openEdit(m)">
                <Pencil class="w-3.5 h-3.5" />{{ t('team.edit') }}
              </button>
              <button type="button" class="tb-btn-ghost !py-1 !px-2.5 text-xs" @click="openResetPwd(m)">
                <KeyRound class="w-3.5 h-3.5" />{{ t('team.resetPwd') }}
              </button>
            </div>
          </article>
        </div>

        <!-- Desktop Table -->
        <div class="hidden md:block tb-card overflow-hidden">
          <div class="overflow-x-auto">
            <table class="w-full text-[13px] text-left">
              <thead class="border-b" style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-muted);">
                <tr>
                  <th class="px-5 py-3 font-medium">{{ t('team.table.member') }}</th>
                  <th class="px-5 py-3 font-medium">{{ t('team.table.username') }}</th>
                  <th class="px-5 py-3 font-medium">{{ t('team.table.roleFunction') }}</th>
                  <th class="px-5 py-3 font-medium">{{ t('team.table.college') }}</th>
                  <th class="px-5 py-3 font-medium">{{ t('team.table.studentId') }}</th>
                  <th class="px-5 py-3 font-medium">{{ t('team.table.status') }}</th>
                  <th class="px-5 py-3 font-medium text-right">{{ t('team.table.actions') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y" style="border-color: var(--tb-border);">
                <tr v-for="m in filtered" :key="m.id" class="hover:bg-[var(--tb-subtle)] transition-colors">
                  <td class="px-5 py-3.5">
                    <div class="flex items-center gap-3">
                      <div
                        class="w-8 h-8 rounded-full flex items-center justify-center text-xs font-semibold text-white shrink-0"
                        :style="m.is_active === false ? 'background: var(--tb-text-muted);' : 'background: var(--tb-accent);'"
                      >
                        {{ (m.initials || m.name || 'U').slice(0, 2) }}
                      </div>
                      <span class="font-medium" :class="m.is_active === false ? 'opacity-60' : ''">{{ m.name }}</span>
                    </div>
                  </td>
                  <td class="px-5 py-3.5 font-mono text-xs" style="color: var(--tb-text-secondary);">{{ m.username }}</td>
                  <td class="px-5 py-3.5">
                    <span class="text-xs px-2.5 py-0.5 rounded-full font-medium" :style="m.is_admin ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text);' : 'background: var(--tb-subtle); color: var(--tb-text-secondary);'">
                      {{ roleLabel(m.role) }}
                    </span>
                    <span v-if="m.team_role" class="ml-1.5 text-xs" style="color: var(--tb-text-muted);">{{ m.team_role }}</span>
                  </td>
                  <td class="px-5 py-3.5" style="color: var(--tb-text-secondary);">{{ m.college || '-' }}</td>
                  <td class="px-5 py-3.5 font-mono text-xs" style="color: var(--tb-text-muted);">{{ m.student_id || '-' }}</td>
                  <td class="px-5 py-3.5">
                    <div class="flex items-center gap-1.5">
                      <span
                        class="text-xs px-2.5 py-0.5 rounded-full font-medium"
                        :style="m.is_active === false
                          ? 'background: var(--tb-danger-soft); color: var(--tb-danger);'
                          : 'background: var(--tb-success-soft); color: var(--tb-success);'"
                      >{{ m.is_active === false ? t('team.statusDisabled') : t('team.statusActive') }}</span>
                      <span
                        v-if="m.must_change_password && m.is_active !== false"
                        class="text-[11px] px-2 py-0.5 rounded-full font-medium"
                        style="background: var(--tb-warning-soft); color: var(--tb-warning);"
                      >{{ t('team.statusMustChangePwd') }}</span>
                    </div>
                  </td>
                  <td class="px-5 py-3.5 text-right whitespace-nowrap">
                    <div class="inline-flex items-center gap-1.5">
                      <button type="button" class="tb-btn-ghost !py-1 !px-2.5 text-xs" @click="openEdit(m)">
                        <Pencil class="w-3.5 h-3.5" />{{ t('team.edit') }}
                      </button>
                      <button type="button" class="tb-btn-ghost !py-1 !px-2.5 text-xs" @click="openResetPwd(m)">
                        <KeyRound class="w-3.5 h-3.5" />{{ t('team.resetPwd') }}
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </template>

      <!-- Add Member Drawer -->
      <SlideDrawer :open="drawerOpen" :subtitle="t('team.addDrawer.subtitle')" :title="t('team.addDrawer.title')" @close="drawerOpen = false">
        <form class="space-y-3.5" @submit.prevent="submitMember">
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('team.addDrawer.username') }}</label>
              <input v-model="form.username" type="text" class="tb-input" required :placeholder="t('team.addDrawer.usernamePlaceholder')" />
            </div>
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('team.addDrawer.name') }}</label>
              <input v-model="form.name" type="text" class="tb-input" required :placeholder="t('team.addDrawer.namePlaceholder')" />
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('team.addDrawer.role') }}</label>
              <select v-model="form.role" class="tb-input" @change="onAddRoleChange">
                <option value="成员">{{ t('team.roles.member') }}</option>
                <option value="负责人">{{ t('team.roles.lead') }}</option>
                <option value="指导老师">{{ t('team.roles.advisor') }}</option>
                <option value="系统管理员">{{ t('team.roles.sysAdmin') }}</option>
              </select>
            </div>
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('team.addDrawer.teamRole') }}</label>
              <input v-model="form.team_role" type="text" class="tb-input" :placeholder="t('team.addDrawer.teamRolePlaceholder')" />
            </div>
          </div>
          <label class="flex items-center justify-between p-3 rounded-xl border cursor-pointer" style="border-color: var(--tb-border); background: var(--tb-subtle);">
            <div>
              <div class="text-xs font-medium">{{ t('team.addDrawer.grantAdminTitle') }}</div>
              <div class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('team.addDrawer.grantAdminDesc') }}</div>
            </div>
            <input
              v-model="form.is_admin"
              type="checkbox"
              class="w-4 h-4 accent-indigo-600"
              :disabled="form.role === '系统管理员'"
            />
          </label>
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('team.addDrawer.studentId') }}</label>
              <input v-model="form.student_id" type="text" class="tb-input" />
            </div>
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('team.addDrawer.joinedAt') }}</label>
              <input v-model="form.joined_at" type="date" class="tb-input" />
            </div>
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('team.addDrawer.college') }}</label>
            <input v-model="form.college" type="text" class="tb-input" />
          </div>
          <p class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('team.addDrawer.defaultPwdHint') }}</p>
          <p v-if="err" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ err }}</p>
        </form>
        <template #footer>
          <button type="button" class="tb-btn-ghost" @click="drawerOpen = false">{{ t('team.addDrawer.cancel') }}</button>
          <button type="button" class="tb-btn-primary" :disabled="saving" @click="submitMember">{{ saving ? t('team.addDrawer.creating') : t('team.addDrawer.create') }}</button>
        </template>
      </SlideDrawer>

      <!-- Edit Member Drawer -->
      <SlideDrawer
        :open="editDrawerOpen"
        :subtitle="editTarget ? t('team.editDrawer.subtitleWithUser', { username: editTarget.username }) : t('team.editDrawer.subtitleFallback')"
        :title="editTarget ? t('team.editDrawer.titleWithName', { name: editTarget.name }) : t('team.editDrawer.titleFallback')"
        @close="editDrawerOpen = false"
      >
        <form class="space-y-3.5" @submit.prevent="submitEdit">
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('team.editDrawer.name') }}</label>
              <input v-model="editForm.name" type="text" class="tb-input" maxlength="40" required />
            </div>
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('team.editDrawer.initials') }}</label>
              <input v-model="editForm.initials" type="text" class="tb-input" maxlength="4" :placeholder="t('team.editDrawer.initialsPlaceholder')" />
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('team.editDrawer.role') }}</label>
              <select v-model="editForm.role" class="tb-input" @change="onEditRoleChange">
                <option value="成员">{{ t('team.roles.member') }}</option>
                <option value="负责人">{{ t('team.roles.lead') }}</option>
                <option value="指导老师">{{ t('team.roles.advisor') }}</option>
                <option value="系统管理员">{{ t('team.roles.sysAdmin') }}</option>
                <option v-if="editForm.role === '管理员'" value="管理员">{{ t('team.roles.admin') }}</option>
              </select>
            </div>
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('team.editDrawer.teamRole') }}</label>
              <input v-model="editForm.team_role" type="text" class="tb-input" :placeholder="t('team.editDrawer.teamRolePlaceholder')" />
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('team.editDrawer.college') }}</label>
              <input v-model="editForm.college" type="text" class="tb-input" />
            </div>
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('team.editDrawer.studentId') }}</label>
              <input v-model="editForm.student_id" type="text" class="tb-input" />
            </div>
          </div>

          <div class="space-y-2.5 pt-2">
            <label class="flex items-center justify-between p-3 rounded-xl border cursor-pointer" style="border-color: var(--tb-border); background: var(--tb-subtle);">
              <div>
                <div class="text-xs font-medium">{{ t('team.editDrawer.grantAdminTitle') }}</div>
                <div class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('team.editDrawer.grantAdminDesc') }}</div>
              </div>
              <input
                v-model="editForm.is_admin"
                type="checkbox"
                class="w-4 h-4 accent-indigo-600"
                :disabled="editForm.role === '系统管理员'"
              />
            </label>

            <label
              class="flex items-center justify-between p-3 rounded-xl border"
              :class="editTarget?.id === currentUser?.id ? 'opacity-65 cursor-not-allowed' : 'cursor-pointer'"
              style="border-color: var(--tb-border); background: var(--tb-subtle);"
            >
              <div>
                <div class="text-xs font-medium">{{ t('team.editDrawer.activeTitle') }}</div>
                <div class="text-[11px]" style="color: var(--tb-text-muted);">
                  {{ editTarget?.id === currentUser?.id ? t('team.editDrawer.activeSelfDesc') : t('team.editDrawer.activeOtherDesc') }}
                </div>
              </div>
              <input
                v-model="editForm.is_active"
                type="checkbox"
                class="w-4 h-4 accent-indigo-600"
                :disabled="editTarget?.id === currentUser?.id"
              />
            </label>
          </div>

          <p v-if="editErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ editErr }}</p>
        </form>
        <template #footer>
          <button type="button" class="tb-btn-ghost" @click="editDrawerOpen = false">{{ t('team.editDrawer.cancel') }}</button>
          <button type="button" class="tb-btn-primary" :disabled="editSaving" @click="submitEdit">{{ editSaving ? t('team.editDrawer.saving') : t('team.editDrawer.save') }}</button>
        </template>
      </SlideDrawer>

      <!-- Reset Password Modal -->
      <div
        v-if="resetOpen"
        class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/45 backdrop-blur-[1px]"
        @mousedown.self="resetOpen = false"
      >
        <div class="tb-card w-full max-w-sm p-5 space-y-4 shadow-2xl">
          <div class="space-y-1">
            <h3 class="text-base font-semibold">{{ t('team.resetModal.title') }}</h3>
            <p class="text-xs" style="color: var(--tb-text-muted);">
              {{ t('team.resetModal.desc', { name: resetTarget?.name || '', username: resetTarget?.username || '' }) }}
            </p>
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('team.resetModal.customPwdLabel') }}</label>
            <input
              v-model="resetPasswordInput"
              type="text"
              class="tb-input font-mono text-xs"
              :placeholder="t('team.resetModal.customPwdPlaceholder')"
            />
          </div>
          <p v-if="resetErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ resetErr }}</p>
          <div class="flex items-center justify-end gap-2 pt-1">
            <button type="button" class="tb-btn-ghost" @click="resetOpen = false">{{ t('team.resetModal.cancel') }}</button>
            <button type="button" class="tb-btn-primary" :disabled="resetSaving" @click="confirmResetPwd">
              {{ resetSaving ? t('team.resetModal.resetting') : t('team.resetModal.confirm') }}
            </button>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Plus, Users, Pencil, KeyRound, X } from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { t } = useI18n()
const { user: currentUser, hasPermission, showToast, setUser } = useAuth()

function roleLabel(role) {
  const map = {
    '成员': t('team.roles.member'),
    '负责人': t('team.roles.lead'),
    '指导老师': t('team.roles.advisor'),
    '系统管理员': t('team.roles.sysAdmin'),
    '管理员': t('team.roles.admin'),
  }
  return map[role] || role
}
const members = ref([])
const loading = ref(false)
const keyword = ref('')

// Create
const drawerOpen = ref(false)
const saving = ref(false)
const err = ref('')
const form = reactive({ username: '', name: '', role: '成员', team_role: '', student_id: '', college: '', joined_at: '', is_admin: false })

// Edit
const editDrawerOpen = ref(false)
const editTarget = ref(null)
const editSaving = ref(false)
const editErr = ref('')
const editForm = reactive({
  name: '', role: '成员', team_role: '', college: '', student_id: '', initials: '', is_admin: false, is_active: true,
})

// Reset password
const resetOpen = ref(false)
const resetTarget = ref(null)
const resetPasswordInput = ref('')
const resetSaving = ref(false)
const resetErr = ref('')
const resetResultMsg = ref('')

const filtered = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  if (!q) return members.value
  return members.value.filter(m =>
    [m.name, m.username, m.college, m.student_id, m.team_role].some(v => (v || '').toLowerCase().includes(q)),
  )
})

async function load() {
  if (!hasPermission('team:manage')) return
  loading.value = true
  try {
    const res = await apiFetch('/users')
    members.value = res.members || []
  } catch (e) {
    showToast(e.message || t('team.errors.loadFailed'), 'error')
  } finally {
    loading.value = false
  }
}

function openAdd() {
  err.value = ''
  Object.assign(form, { username: '', name: '', role: '成员', team_role: '', student_id: '', college: '', joined_at: '', is_admin: false })
  drawerOpen.value = true
}

function onAddRoleChange() {
  if (form.role === '系统管理员' || form.role === '指导老师') {
    form.is_admin = true
  } else {
    form.is_admin = false
  }
}

async function submitMember() {
  err.value = ''
  if (!form.username.trim() || !form.name.trim()) {
    err.value = t('team.errors.usernameNameRequired')
    return
  }
  saving.value = true
  try {
    const { is_admin, ...createPayload } = form
    const res = await apiFetch('/users', { method: 'POST', body: createPayload })
    if (is_admin && res?.user && !res.user.is_admin) {
      await apiFetch(`/users/${res.user.id}`, {
        method: 'PUT',
        body: { is_admin: true },
      })
    }
    drawerOpen.value = false
    showToast(res.message || t('team.toasts.created'), 'success')
    await load()
  } catch (e) {
    err.value = e.message || t('team.errors.createFailed')
  } finally {
    saving.value = false
  }
}

function openEdit(m) {
  editTarget.value = m
  editErr.value = ''
  Object.assign(editForm, {
    name: m.name || '',
    role: m.role || '成员',
    team_role: m.team_role || '',
    college: m.college || '',
    student_id: m.student_id || '',
    initials: m.initials || '',
    is_admin: Boolean(m.is_admin),
    is_active: m.is_active !== false,
  })
  editDrawerOpen.value = true
}

function onEditRoleChange() {
  if (editForm.role === '系统管理员' || editForm.role === '指导老师' || editForm.role === '管理员') {
    editForm.is_admin = true
  } else {
    editForm.is_admin = false
  }
}

async function submitEdit() {
  if (!editTarget.value) return
  editErr.value = ''
  if (!editForm.name.trim()) {
    editErr.value = t('team.errors.nameRequired')
    return
  }
  editSaving.value = true
  try {
    const res = await apiFetch(`/users/${editTarget.value.id}`, {
      method: 'PUT',
      body: {
        name: editForm.name.trim(),
        role: editForm.role,
        team_role: editForm.team_role.trim(),
        college: editForm.college.trim(),
        student_id: editForm.student_id.trim(),
        initials: editForm.initials.trim(),
        is_admin: editForm.is_admin,
        is_active: editForm.is_active,
      },
    })
    if (res?.user) {
      members.value = members.value.map(m => (m.id === res.user.id ? res.user : m))
      if (res.user.id === currentUser.value?.id) {
        setUser(res.user)
      }
    } else {
      await load()
    }
    editDrawerOpen.value = false
    showToast(t('team.toasts.updated'), 'success')
  } catch (e) {
    editErr.value = e.message || t('team.errors.updateFailed')
  } finally {
    editSaving.value = false
  }
}

function openResetPwd(m) {
  resetTarget.value = m
  resetPasswordInput.value = ''
  resetErr.value = ''
  resetOpen.value = true
}

async function confirmResetPwd() {
  if (!resetTarget.value) return
  resetErr.value = ''
  const pwd = resetPasswordInput.value.trim()
  if (pwd && pwd.length < 6) {
    resetErr.value = t('team.errors.pwdMinLength')
    return
  }
  resetSaving.value = true
  try {
    const body = pwd ? { password: pwd } : {}
    const res = await apiFetch(`/users/${resetTarget.value.id}/reset-password`, {
      method: 'POST',
      body,
    })
    resetOpen.value = false
    resetResultMsg.value = res?.message || t('team.toasts.resetFallback', { name: resetTarget.value.name })
    showToast(t('team.toasts.resetDone'), 'success')
    await load()
  } catch (e) {
    resetErr.value = e.message || t('team.errors.resetFailed')
  } finally {
    resetSaving.value = false
  }
}

onMounted(load)
</script>
