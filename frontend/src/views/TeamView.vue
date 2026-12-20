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
        <input v-model="keyword" type="text" placeholder="搜索姓名 / 账号 / 学院 / 学号…" class="tb-input !py-1.5 !w-64" />
        <button type="button" class="tb-btn-primary shrink-0" @click="openAdd">
          <Plus class="w-3.5 h-3.5" />添加成员
        </button>
      </div>

      <div v-if="loading" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">加载中…</div>
      <div v-else-if="filtered.length === 0" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">暂无匹配成员</div>
      <template v-else>
        <div class="md:hidden space-y-3">
          <article v-for="m in filtered" :key="m.id" class="tb-card p-4 flex items-center gap-3">
            <div class="w-10 h-10 rounded-full flex items-center justify-center text-xs font-semibold text-white shrink-0" style="background: var(--tb-accent);">
              {{ (m.initials || m.name || 'U').slice(0, 2) }}
            </div>
            <div class="min-w-0 flex-1 space-y-0.5">
              <div class="flex items-center justify-between gap-2">
                <span class="text-[14px] font-semibold truncate">{{ m.name }}</span>
                <span class="text-[11px] px-2 py-0.5 rounded-full font-medium shrink-0" :style="m.must_change_password ? 'background: var(--tb-warning-soft); color: var(--tb-warning);' : 'background: var(--tb-success-soft); color: var(--tb-success);'">
                  {{ m.must_change_password ? '待改密' : '正常' }}
                </span>
              </div>
              <div class="text-xs font-mono truncate" style="color: var(--tb-text-muted);">{{ m.username }} · {{ m.role }}<template v-if="m.team_role"> · {{ m.team_role }}</template></div>
            </div>
          </article>
        </div>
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
                </tr>
              </thead>
              <tbody class="divide-y" style="border-color: var(--tb-border);">
                <tr v-for="m in filtered" :key="m.id" class="hover:bg-[var(--tb-subtle)] transition-colors">
                  <td class="px-5 py-3.5">
                    <div class="flex items-center gap-3">
                      <div class="w-8 h-8 rounded-full flex items-center justify-center text-xs font-semibold text-white shrink-0" style="background: var(--tb-accent);">
                        {{ (m.initials || m.name || 'U').slice(0, 2) }}
                      </div>
                      <span class="font-medium">{{ m.name }}</span>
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
                    <span
                      class="text-xs px-2.5 py-0.5 rounded-full font-medium"
                      :style="m.must_change_password
                        ? 'background: var(--tb-warning-soft); color: var(--tb-warning);'
                        : 'background: var(--tb-success-soft); color: var(--tb-success);'"
                    >{{ m.must_change_password ? '待改密' : '正常' }}</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </template>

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
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">角色</label>
              <select v-model="form.role" class="tb-input">
                <option value="成员">成员</option>
                <option value="负责人">负责人</option>
                <option value="管理员">管理员</option>
                <option value="指导老师">指导老师</option>
              </select>
            </div>
            <div class="space-y-1">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">团队职能</label>
              <input v-model="form.team_role" type="text" class="tb-input" placeholder="如 后端 / 设计" />
            </div>
          </div>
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
    </template>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { Plus, Users } from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { hasPermission, showToast } = useAuth()
const members = ref([])
const loading = ref(false)
const keyword = ref('')
const drawerOpen = ref(false)
const saving = ref(false)
const err = ref('')
const form = reactive({ username: '', name: '', role: '成员', team_role: '', student_id: '', college: '', joined_at: '' })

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
  Object.assign(form, { username: '', name: '', role: '成员', team_role: '', student_id: '', college: '', joined_at: '' })
  drawerOpen.value = true
}

async function submitMember() {
  err.value = ''
  if (!form.username.trim() || !form.name.trim()) {
    err.value = '账号和姓名不能为空'
    return
  }
  saving.value = true
  try {
    const res = await apiFetch('/users', { method: 'POST', body: { ...form } })
    drawerOpen.value = false
    showToast(res.message || '成员已创建', 'success')
    await load()
  } catch (e) {
    err.value = e.message || '创建失败'
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>
