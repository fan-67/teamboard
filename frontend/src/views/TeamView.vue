<template>
  <div class="space-y-4">
    <div v-if="!hasPermission('team:manage')" class="tb-card p-10 text-center space-y-3">
      <Users class="w-8 h-8 mx-auto opacity-40" />
      <div class="text-sm font-semibold">需要管理员权限</div>
      <p class="text-xs" style="color: var(--tb-text-muted);">成员与权限管理仅对拥有 team:manage 权限的管理员开放。</p>
      <router-link to="/dashboard" class="tb-btn-ghost">返回总览看板</router-link>
    </div>

    <template v-else>
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <input v-model="keyword" type="text" placeholder="搜索姓名 / 账号 / 学院 / 学号…" class="tb-input !py-1.5 sm:!w-64" />
        <button type="button" class="tb-btn-primary shrink-0" @click="openAdd">
          <Plus class="w-3.5 h-3.5" />添加成员
        </button>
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

      <div v-if="loading" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">加载中…</div>
      <div v-else-if="filtered.length === 0" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">暂无匹配成员</div>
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
                      {{ m.is_active === false ? '已停用' : '正常' }}
                    </span>
                    <span
                      v-if="m.must_change_password && m.is_active !== false"
                      class="text-[11px] px-2 py-0.5 rounded-full font-medium"
                      style="background: var(--tb-warning-soft); color: var(--tb-warning);"
                    >待改密</span>
                  </div>
                </div>
                <div class="text-xs font-mono truncate" style="color: var(--tb-text-muted);">
                  {{ m.username }} · {{ m.role }}<template v-if="m.team_role"> · {{ m.team_role }}</template>
                </div>
              </div>
            </div>
            <div class="flex items-center justify-end gap-2 pt-2 border-t" style="border-color: var(--tb-border);">
              <button type="button" class="tb-btn-ghost !py-1 !px-2.5 text-xs" @click="openEdit(m)">
                <Pencil class="w-3.5 h-3.5" />编辑
              </button>
              <button type="button" class="tb-btn-ghost !py-1 !px-2.5 text-xs" @click="openResetPwd(m)">
                <KeyRound class="w-3.5 h-3.5" />重置密码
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
                  <th class="px-5 py-3 font-medium">成员</th>
                  <th class="px-5 py-3 font-medium">账号</th>
                  <th class="px-5 py-3 font-medium">角色 / 职能</th>
                  <th class="px-5 py-3 font-medium">学院/部门</th>
                  <th class="px-5 py-3 font-medium">学号/工号</th>
                  <th class="px-5 py-3 font-medium">状态</th>
                  <th class="px-5 py-3 font-medium text-right">操作</th>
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
                      {{ m.role }}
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
                      >{{ m.is_active === false ? '已停用' : '正常' }}</span>
                      <span
                        v-if="m.must_change_password && m.is_active !== false"
                        class="text-[11px] px-2 py-0.5 rounded-full font-medium"
                        style="background: var(--tb-warning-soft); color: var(--tb-warning);"
                      >待改密</span>
                    </div>
                  </td>
                  <td class="px-5 py-3.5 text-right whitespace-nowrap">
                    <div class="inline-flex items-center gap-1.5">
                      <button type="button" class="tb-btn-ghost !py-1 !px-2.5 text-xs" @click="openEdit(m)">
                        <Pencil class="w-3.5 h-3.5" />编辑
                      </button>
                      <button type="button" class="tb-btn-ghost !py-1 !px-2.5 text-xs" @click="openResetPwd(m)">
                        <KeyRound class="w-3.5 h-3.5" />重置密码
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
      <SlideDrawer :open="drawerOpen" subtitle="团队成员" title="添加新成员" @close="drawerOpen = false">
        <form class="space-y-3.5" @submit.prevent="submitMember">
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">账号 *</label>
              <input v-model="form.username" type="text" class="tb-input" required placeholder="如 20260001" />
            </div>
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">姓名 *</label>
              <input v-model="form.name" type="text" class="tb-input" required placeholder="真实姓名" />
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">身份 / 角色</label>
              <select v-model="form.role" class="tb-input" @change="onAddRoleChange">
                <option value="成员">成员</option>
                <option value="负责人">负责人</option>
                <option value="指导老师">指导老师</option>
                <option value="系统管理员">系统管理员</option>
              </select>
            </div>
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">团队职能</label>
              <input v-model="form.team_role" type="text" class="tb-input" placeholder="如 后端 / 设计" />
            </div>
          </div>
          <label class="flex items-center justify-between p-3 rounded-xl border cursor-pointer" style="border-color: var(--tb-border); background: var(--tb-subtle);">
            <div>
              <div class="text-xs font-medium">授予管理后台权限（系统管理员/指导老师）</div>
              <div class="text-[11px]" style="color: var(--tb-text-muted);">允许进入管理后台管理成员、空间、审批模板与集成</div>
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
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">学号/工号</label>
              <input v-model="form.student_id" type="text" class="tb-input" />
            </div>
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">加入日期</label>
              <input v-model="form.joined_at" type="date" class="tb-input" />
            </div>
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">学院/部门</label>
            <input v-model="form.college" type="text" class="tb-input" />
          </div>
          <p class="text-[11px]" style="color: var(--tb-text-muted);">未填密码时默认生成初始密码（`tb@学号` 或 `tb@账号`），首次登录强制修改。</p>
          <p v-if="err" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ err }}</p>
        </form>
        <template #footer>
          <button type="button" class="tb-btn-ghost" @click="drawerOpen = false">取消</button>
          <button type="button" class="tb-btn-primary" :disabled="saving" @click="submitMember">{{ saving ? '创建中…' : '创建成员' }}</button>
        </template>
      </SlideDrawer>

      <!-- Edit Member Drawer -->
      <SlideDrawer
        :open="editDrawerOpen"
        :subtitle="editTarget ? `成员 @${editTarget.username}` : '编辑成员'"
        :title="editTarget ? `编辑：${editTarget.name}` : '编辑成员'"
        @close="editDrawerOpen = false"
      >
        <form class="space-y-3.5" @submit.prevent="submitEdit">
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">姓名 *</label>
              <input v-model="editForm.name" type="text" class="tb-input" maxlength="40" required />
            </div>
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">头像缩写</label>
              <input v-model="editForm.initials" type="text" class="tb-input" maxlength="4" placeholder="留空自动生成" />
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">身份 / 角色</label>
              <select v-model="editForm.role" class="tb-input" @change="onEditRoleChange">
                <option value="成员">成员</option>
                <option value="负责人">负责人</option>
                <option value="指导老师">指导老师</option>
                <option value="系统管理员">系统管理员</option>
                <option v-if="editForm.role === '管理员'" value="管理员">管理员</option>
              </select>
            </div>
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">团队职能</label>
              <input v-model="editForm.team_role" type="text" class="tb-input" placeholder="如 后端 / 设计" />
            </div>
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">学院/部门</label>
              <input v-model="editForm.college" type="text" class="tb-input" />
            </div>
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">学号/工号</label>
              <input v-model="editForm.student_id" type="text" class="tb-input" />
            </div>
          </div>

          <div class="space-y-2.5 pt-2">
            <label class="flex items-center justify-between p-3 rounded-xl border cursor-pointer" style="border-color: var(--tb-border); background: var(--tb-subtle);">
              <div>
                <div class="text-xs font-medium">授予管理后台权限（系统管理员/指导老师）</div>
                <div class="text-[11px]" style="color: var(--tb-text-muted);">允许管理成员、空间、审批模板、审计日志与 Webhook</div>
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
                <div class="text-xs font-medium">账号启用状态</div>
                <div class="text-[11px]" style="color: var(--tb-text-muted);">
                  {{ editTarget?.id === currentUser?.id ? '当前登录账号不可停用' : '停用后该成员将立即下线且无法登录' }}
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
          <button type="button" class="tb-btn-ghost" @click="editDrawerOpen = false">取消</button>
          <button type="button" class="tb-btn-primary" :disabled="editSaving" @click="submitEdit">{{ editSaving ? '保存中…' : '保存修改' }}</button>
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
            <h3 class="text-base font-semibold">重置成员密码</h3>
            <p class="text-xs" style="color: var(--tb-text-muted);">
              将为「{{ resetTarget?.name }}」（{{ resetTarget?.username }}）重置密码，重置后该成员当前会话将失效，下次登录需强制修改。
            </p>
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">自定义临时密码（可选，至少 6 位）</label>
            <input
              v-model="resetPasswordInput"
              type="text"
              class="tb-input font-mono text-xs"
              placeholder="留空则重置为默认 tb@学号 或 tb@账号"
            />
          </div>
          <p v-if="resetErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ resetErr }}</p>
          <div class="flex items-center justify-end gap-2 pt-1">
            <button type="button" class="tb-btn-ghost" @click="resetOpen = false">取消</button>
            <button type="button" class="tb-btn-primary" :disabled="resetSaving" @click="confirmResetPwd">
              {{ resetSaving ? '重置中…' : '确认重置' }}
            </button>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { Plus, Users, Pencil, KeyRound, X } from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { user: currentUser, hasPermission, showToast, setUser } = useAuth()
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
    showToast(e.message || '加载失败', 'error')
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
    err.value = '账号和姓名不能为空'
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
    showToast(res.message || '成员已创建', 'success')
    await load()
  } catch (e) {
    err.value = e.message || '创建失败'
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
    editErr.value = '姓名不能为空'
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
    showToast('成员信息已更新', 'success')
  } catch (e) {
    editErr.value = e.message || '更新失败'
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
    resetErr.value = '重置密码至少 6 位'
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
    resetResultMsg.value = res?.message || `已重置 ${resetTarget.value.name} 的密码`
    showToast('密码已重置', 'success')
    await load()
  } catch (e) {
    resetErr.value = e.message || '重置失败'
  } finally {
    resetSaving.value = false
  }
}

onMounted(load)
</script>
