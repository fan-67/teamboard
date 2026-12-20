<template>
  <div class="team-page">
    <!-- 无权限 403 状态 -->
    <section v-if="!canManageTeam" class="forbidden-card">
      <div class="forbidden-code">403</div>
      <h1>暂无团队管理权限</h1>
      <p>仅拥有团队成员管理权限（<code>team:manage</code>）的管理员可查看和添加团队成员。</p>
      <router-link to="/dashboard" class="btn-primary link-btn">
        返回工作台
      </router-link>
    </section>

    <template v-else>
      <header class="page-header">
        <div class="header-main">
          <div>
            <span class="eyebrow">TEAM DIRECTORY</span>
            <h1>团队成员管理</h1>
            <p class="subtitle">查看团队成员档案、分工角色与账号安全状态，支持快速新增成员</p>
          </div>
          <button type="button" class="btn-primary" @click="openCreateModal">
            + 添加成员
          </button>
        </div>

        <div class="stats-row">
          <div class="stat-pill">
            <span class="stat-label">成员总数</span>
            <strong class="stat-value">{{ members.length }}</strong>
          </div>
          <div class="stat-pill">
            <span class="stat-label">管理员</span>
            <strong class="stat-value accent">{{ adminCount }}</strong>
          </div>
          <div class="stat-pill">
            <span class="stat-label">待首次改密</span>
            <strong class="stat-value warn-text">{{ pendingPwdCount }}</strong>
          </div>
        </div>
      </header>

      <section class="toolbar-card">
        <div class="search-box">
          <input
            v-model.trim="searchQuery"
            type="search"
            class="input-control"
            placeholder="搜索姓名、用户名、学院或学号..."
            aria-label="搜索团队成员"
          />
        </div>
        <button
          type="button"
          class="btn-ghost btn-sm"
          :disabled="loading"
          @click="loadMembers"
        >
          {{ loading ? '刷新中...' : '刷新' }}
        </button>
      </section>

      <div v-if="loadError" class="error-banner">
        <span>{{ loadError }}</span>
        <button type="button" class="btn-ghost btn-sm" @click="loadMembers">重试</button>
      </div>

      <div v-if="loading && members.length === 0" class="state-card">
        <div class="spinner" aria-hidden="true"></div>
        <p>正在加载团队成员...</p>
      </div>

      <section v-else class="table-card">
        <div v-if="filteredMembers.length === 0" class="state-card compact">
          <p>未找到匹配的团队成员</p>
          <button
            v-if="searchQuery"
            type="button"
            class="btn-ghost btn-sm"
            @click="searchQuery = ''"
          >
            清空搜索
          </button>
        </div>

        <div v-else class="table-scroll">
          <table class="data-table">
            <thead>
              <tr>
                <th>成员</th>
                <th>用户名</th>
                <th>系统角色</th>
                <th>团队分工</th>
                <th>学院</th>
                <th>学号</th>
                <th>加入日期</th>
                <th>账号状态</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="m in filteredMembers" :key="m.id">
                <td>
                  <div class="member-cell">
                    <span class="avatar" :class="{ admin: m.is_admin }">
                      {{ memberInitials(m) }}
                    </span>
                    <span class="member-name">{{ m.name }}</span>
                  </div>
                </td>
                <td class="mono">{{ m.username }}</td>
                <td>
                  <span class="role-badge" :class="roleClass(m.role)">
                    {{ m.role || '成员' }}
                  </span>
                </td>
                <td>{{ m.team_role || '—' }}</td>
                <td>{{ m.college || '—' }}</td>
                <td class="mono">{{ m.student_id || '—' }}</td>
                <td>{{ m.joined_at || '—' }}</td>
                <td>
                  <div class="status-group">
                    <span v-if="m.is_admin" class="status-badge badge-admin">管理员</span>
                    <span v-if="m.must_change_password" class="status-badge badge-warn">
                      待改密
                    </span>
                    <span
                      v-if="!m.is_admin && !m.must_change_password"
                      class="status-badge badge-ok"
                    >
                      正常
                    </span>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>

      <!-- 添加成员弹窗 -->
      <div v-if="showCreateModal" class="modal-backdrop" @click.self="closeCreateModal">
        <div class="modal-card" role="dialog" aria-modal="true" aria-label="添加团队成员">
          <header class="modal-head">
            <h2>添加团队成员</h2>
            <button type="button" class="icon-close" aria-label="关闭" @click="closeCreateModal">×</button>
          </header>

          <form class="modal-body" @submit.prevent="submitCreateMember">
            <div v-if="formError" class="form-alert">{{ formError }}</div>

            <div class="field-grid">
              <div class="field">
                <label for="member-username">用户名 <span class="req">*</span></label>
                <input
                  id="member-username"
                  v-model.trim="form.username"
                  type="text"
                  class="input-control"
                  minlength="3"
                  maxlength="32"
                  placeholder="登录账号（至少 3 个字符）"
                  required
                />
              </div>

              <div class="field">
                <label for="member-name">姓名 <span class="req">*</span></label>
                <input
                  id="member-name"
                  v-model.trim="form.name"
                  type="text"
                  class="input-control"
                  maxlength="50"
                  placeholder="成员真实姓名"
                  required
                />
              </div>
            </div>

            <div class="field-grid">
              <div class="field">
                <label for="member-role">角色 <span class="req">*</span></label>
                <select id="member-role" v-model="form.role" class="input-control">
                  <option v-for="r in roleOptions" :key="r" :value="r">{{ r }}</option>
                </select>
              </div>

              <div class="field">
                <label for="member-team-role">团队分工</label>
                <input
                  id="member-team-role"
                  v-model.trim="form.team_role"
                  type="text"
                  class="input-control"
                  maxlength="50"
                  placeholder="如：前端开发 / 策划"
                />
              </div>
            </div>

            <div class="field-grid">
              <div class="field">
                <label for="member-college">学院</label>
                <input
                  id="member-college"
                  v-model.trim="form.college"
                  type="text"
                  class="input-control"
                  maxlength="100"
                  placeholder="所属学院"
                />
              </div>

              <div class="field">
                <label for="member-student-id">学号 <span class="req">*</span></label>
                <input
                  id="member-student-id"
                  v-model.trim="form.student_id"
                  type="text"
                  class="input-control"
                  maxlength="100"
                  placeholder="数字或字母（用于生成初始密码）"
                  required
                />
              </div>
            </div>

            <div class="field">
              <label for="member-joined-at">加入日期</label>
              <input
                id="member-joined-at"
                v-model="form.joined_at"
                type="date"
                class="input-control"
              />
            </div>

            <p class="form-hint">
              新成员默认初始密码由后端根据学号生成（<code>ynau@学号</code>），首次登录将提示修改密码。
            </p>

            <footer class="modal-foot">
              <button type="button" class="btn-ghost" :disabled="submitting" @click="closeCreateModal">
                取消
              </button>
              <button type="submit" class="btn-primary" :disabled="submitting">
                {{ submitting ? '添加中...' : '确认添加' }}
              </button>
            </footer>
          </form>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { hasPermission, showToast } = useAuth()

const roleOptions = ['成员', '负责人', '管理员', '指导老师']

const canManageTeam = computed(() => hasPermission('team:manage'))

const members = ref([])
const loading = ref(false)
const loadError = ref('')
const searchQuery = ref('')

const showCreateModal = ref(false)
const submitting = ref(false)
const formError = ref('')

function getTodayIso() {
  const now = new Date()
  const y = now.getFullYear()
  const m = String(now.getMonth() + 1).padStart(2, '0')
  const d = String(now.getDate()).padStart(2, '0')
  return `${y}-${m}-${d}`
}

const form = reactive({
  username: '',
  name: '',
  role: '成员',
  team_role: '',
  college: '',
  student_id: '',
  joined_at: getTodayIso(),
})

const adminCount = computed(() => members.value.filter((m) => m.is_admin).length)
const pendingPwdCount = computed(
  () => members.value.filter((m) => m.must_change_password).length
)

const filteredMembers = computed(() => {
  const q = searchQuery.value.toLowerCase()
  if (!q) return members.value
  return members.value.filter((m) => {
    return (
      (m.name || '').toLowerCase().includes(q) ||
      (m.username || '').toLowerCase().includes(q) ||
      (m.college || '').toLowerCase().includes(q) ||
      (m.student_id || '').toLowerCase().includes(q)
    )
  })
})

function memberInitials(m) {
  if (m?.initials) return m.initials.slice(0, 2)
  return (m?.name || m?.username || '?').slice(0, 1)
}

function roleClass(role) {
  if (role === '管理员') return 'role-admin'
  if (role === '负责人') return 'role-lead'
  if (role === '指导老师') return 'role-mentor'
  return 'role-member'
}

async function loadMembers() {
  if (!canManageTeam.value) return
  loading.value = true
  loadError.value = ''
  try {
    const res = await apiFetch('/api/users')
    members.value = Array.isArray(res?.members) ? res.members : []
  } catch (err) {
    loadError.value = err?.message || '加载团队成员失败'
  } finally {
    loading.value = false
  }
}

function openCreateModal() {
  formError.value = ''
  form.username = ''
  form.name = ''
  form.role = '成员'
  form.team_role = ''
  form.college = ''
  form.student_id = ''
  form.joined_at = getTodayIso()
  showCreateModal.value = true
}

function closeCreateModal() {
  if (submitting.value) return
  showCreateModal.value = false
}

async function submitCreateMember() {
  formError.value = ''
  if (form.username.length < 3) {
    formError.value = '用户名长度不能少于 3 个字符'
    return
  }
  if (!form.name) {
    formError.value = '请填写成员姓名'
    return
  }
  if (!form.student_id) {
    formError.value = '请填写学号以生成初始密码'
    return
  }
  if (!/^[A-Za-z0-9]+$/.test(form.student_id)) {
    formError.value = '学号只能包含数字和字母'
    return
  }

  submitting.value = true
  try {
    const res = await apiFetch('/api/users', {
      method: 'POST',
      body: {
        username: form.username,
        name: form.name,
        role: form.role,
        team_role: form.team_role,
        college: form.college,
        student_id: form.student_id,
        joined_at: form.joined_at,
      },
    })
    showToast(res?.message || '成员添加成功', 'success')
    showCreateModal.value = false
    await loadMembers()
  } catch (err) {
    formError.value = err?.message || '添加成员失败'
  } finally {
    submitting.value = false
  }
}

watch(canManageTeam, (allowed) => {
  if (allowed && members.value.length === 0) {
    loadMembers()
  }
})

onMounted(() => {
  if (canManageTeam.value) {
    loadMembers()
  }
})
</script>

<style scoped>
.team-page {
  max-width: 1180px;
  margin: 0 auto;
  color: #16243d;
}

.forbidden-card {
  max-width: 480px;
  margin: 48px auto;
  background: #ffffff;
  border: 1px solid #e2e8f2;
  border-radius: 18px;
  padding: 40px 28px;
  text-align: center;
  box-shadow: 0 8px 24px rgba(11, 54, 110, 0.06);
}

.forbidden-code {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 64px;
  height: 64px;
  border-radius: 16px;
  background: #eef4ff;
  color: #0b366e;
  font-size: 24px;
  font-weight: 800;
  margin-bottom: 14px;
}

.forbidden-card h1 {
  margin: 0 0 8px;
  font-size: 20px;
  color: #0b366e;
}

.forbidden-card p {
  margin: 0 0 22px;
  font-size: 13.5px;
  color: #5c6c84;
  line-height: 1.6;
}

.link-btn {
  display: inline-block;
  text-decoration: none;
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

.stats-row {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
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
.stat-value.warn-text { color: #b45309; }

.toolbar-card {
  background: #ffffff;
  border: 1px solid #e2e8f2;
  border-radius: 14px;
  padding: 12px 16px;
  margin-bottom: 16px;
  display: flex;
  align-items: center;
  gap: 12px;
  flex-wrap: wrap;
}

.search-box {
  flex: 1;
  min-width: 220px;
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

.btn-sm {
  padding: 6px 12px;
  font-size: 12.5px;
}

button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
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

.member-cell {
  display: flex;
  align-items: center;
  gap: 10px;
}

.avatar {
  width: 32px;
  height: 32px;
  border-radius: 10px;
  background: #e6effc;
  color: #0b366e;
  font-size: 13px;
  font-weight: 700;
  display: inline-grid;
  place-items: center;
  flex-shrink: 0;
}

.avatar.admin {
  background: linear-gradient(135deg, #2f6fd0, #0b366e);
  color: #ffffff;
}

.member-name {
  font-weight: 700;
  color: #0b366e;
}

.mono {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 13px;
  color: #344763;
}

.role-badge {
  display: inline-block;
  font-size: 12px;
  font-weight: 600;
  padding: 2px 9px;
  border-radius: 6px;
}

.role-admin { background: #e0ecff; color: #0b366e; }
.role-lead { background: #eef0ff; color: #3f4fc3; }
.role-mentor { background: #e6f7f5; color: #0f766e; }
.role-member { background: #f1f5f9; color: #475569; }

.status-group {
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
}

.status-badge {
  display: inline-block;
  font-size: 11.5px;
  font-weight: 600;
  padding: 2px 8px;
  border-radius: 999px;
}

.badge-admin { background: #eef4ff; color: #1f5bbf; }
.badge-warn { background: #fef3c7; color: #b45309; }
.badge-ok { background: #dcfce7; color: #15803d; }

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

.form-hint {
  margin: 2px 0 14px;
  font-size: 12.5px;
  color: #5c6c84;
  line-height: 1.5;
}

.modal-foot {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  padding-top: 6px;
}

@media (max-width: 640px) {
  .stats-row,
  .field-grid {
    grid-template-columns: 1fr;
  }
}
</style>
