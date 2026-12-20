<template>
  <div class="min-h-screen flex" style="background: var(--tb-bg); color: var(--tb-text);">
    <!-- Mobile Backdrop -->
    <div
      v-if="mobileMenuOpen"
      class="fixed inset-0 z-30 bg-black/40 lg:hidden"
      @click="mobileMenuOpen = false"
    />

    <!-- Left Sidebar -->
    <aside
      :class="[
        'fixed inset-y-0 left-0 z-40 w-56 flex flex-col border-r transition-transform duration-200 lg:static lg:translate-x-0 shrink-0',
        mobileMenuOpen ? 'translate-x-0' : '-translate-x-full',
      ]"
      style="background: var(--tb-sidebar); border-color: var(--tb-border);"
    >
      <!-- Brand -->
      <div class="h-13 px-3.5 flex items-center justify-between border-b shrink-0" style="border-color: var(--tb-border);">
        <router-link to="/dashboard" class="flex items-center gap-2.5 min-w-0">
          <div
            class="w-7 h-7 rounded-lg flex items-center justify-center text-xs font-bold text-white shrink-0"
            style="background: var(--tb-accent);"
          >TB</div>
          <div class="min-w-0">
            <div class="text-sm font-semibold tracking-tight leading-none truncate">TeamBoard</div>
            <div class="text-[11px] mt-0.5 truncate" style="color: var(--tb-text-muted);">团队协作工作台</div>
          </div>
        </router-link>
        <span class="text-[10px] font-mono px-1.5 py-0.5 rounded" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">v0.2</span>
      </div>

      <!-- Command Palette Trigger -->
      <div class="px-3 pt-3">
        <button
          type="button"
          class="w-full flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg border text-xs cursor-pointer transition-colors hover:border-[var(--tb-border-strong)]"
          style="background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-muted);"
          @click="cmdOpen = true"
        >
          <span class="flex items-center gap-1.5 truncate"><Search class="w-3.5 h-3.5 shrink-0" /><span>搜索或命令…</span></span>
          <kbd class="font-mono text-[10px] px-1 py-0.5 rounded border shrink-0" style="border-color: var(--tb-border);">⌘K</kbd>
        </button>
      </div>

      <!-- Navigation -->
      <nav class="flex-1 overflow-y-auto px-2.5 py-3 space-y-5 text-[13px]">
        <div class="space-y-0.5">
          <div class="px-2 pb-1 text-[11px] font-medium uppercase tracking-wider" style="color: var(--tb-text-muted);">工作空间</div>
          <router-link
            v-for="item in workspaceNav"
            :key="item.to"
            :to="item.to"
            class="flex items-center justify-between gap-2 px-2.5 py-1.5 rounded-lg transition-colors"
            :style="isActive(item.to)
              ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;'
              : 'color: var(--tb-text-secondary);'"
            @click="mobileMenuOpen = false"
          >
            <span class="flex items-center gap-2 min-w-0">
              <component :is="item.icon" class="w-4 h-4 shrink-0" />
              <span class="truncate">{{ item.label }}</span>
            </span>
            <span
              v-if="item.badge && item.badge > 0"
              class="text-[11px] font-mono px-1.5 py-0.2 rounded-full tabular-nums"
              style="background: var(--tb-warning-soft); color: var(--tb-warning);"
            >{{ item.badge }}</span>
          </router-link>
        </div>

        <div v-if="hasPermission('team:manage')" class="space-y-0.5">
          <div class="px-2 pb-1 text-[11px] font-medium uppercase tracking-wider" style="color: var(--tb-text-muted);">管理</div>
          <router-link
            v-for="item in adminNav"
            :key="item.to"
            :to="item.to"
            class="flex items-center gap-2 px-2.5 py-1.5 rounded-lg transition-colors"
            :style="isActive(item.to)
              ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 500;'
              : 'color: var(--tb-text-secondary);'"
            @click="mobileMenuOpen = false"
          >
            <component :is="item.icon" class="w-4 h-4 shrink-0" />
            <span class="truncate">{{ item.label }}</span>
          </router-link>
        </div>
      </nav>

      <!-- Footer User -->
      <div class="p-2.5 border-t space-y-1.5" style="border-color: var(--tb-border);">
        <div class="flex items-center justify-between gap-2 px-2 py-1.5 rounded-lg" style="background: var(--tb-surface); border: 1px solid var(--tb-border);">
          <router-link to="/personal" class="flex items-center gap-2 min-w-0 flex-1" @click="mobileMenuOpen = false">
            <div
              class="w-7 h-7 rounded-full flex items-center justify-center text-xs font-semibold text-white shrink-0"
              style="background: var(--tb-accent);"
            >{{ userInitials }}</div>
            <div class="min-w-0">
              <div class="text-xs font-medium truncate">{{ user?.name || '用户' }}</div>
              <div class="text-[11px] truncate" style="color: var(--tb-text-muted);">{{ user?.role || '成员' }}</div>
            </div>
          </router-link>
          <button
            type="button"
            class="p-1 rounded-md cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
            style="color: var(--tb-text-muted);"
            title="退出登录"
            @click="onLogout"
          >
            <LogOut class="w-3.5 h-3.5" />
          </button>
        </div>
      </div>
    </aside>

    <!-- Main Column -->
    <div class="flex-1 flex flex-col min-w-0">
      <header
        class="h-13 px-4 lg:px-6 flex items-center justify-between gap-3 border-b sticky top-0 z-20 shrink-0 backdrop-blur-md"
        style="background: color-mix(in srgb, var(--tb-surface) 90%, transparent); border-color: var(--tb-border);"
      >
        <div class="flex items-center gap-2.5 min-w-0">
          <button
            type="button"
            class="p-1.5 rounded-md border lg:hidden cursor-pointer"
            style="border-color: var(--tb-border); color: var(--tb-text-secondary);"
            @click="mobileMenuOpen = true"
          >
            <Menu class="w-4 h-4" />
          </button>
          <span class="text-xs hidden sm:inline" style="color: var(--tb-text-muted);">TeamBoard</span>
          <span class="text-xs hidden sm:inline" style="color: var(--tb-border-strong);">/</span>
          <h1 class="text-sm font-semibold truncate">{{ pageTitle }}</h1>
        </div>
        <div class="flex items-center gap-2 shrink-0">
          <button
            type="button"
            class="tb-btn-ghost !px-2.5 !py-1.5"
            :title="isDark ? '切换亮色模式' : '切换暗色模式'"
            @click="toggleTheme"
          >
            <Sun v-if="isDark" class="w-3.5 h-3.5" />
            <Moon v-else class="w-3.5 h-3.5" />
            <span class="hidden sm:inline text-xs">{{ isDark ? '亮色' : '暗色' }}</span>
          </button>
          <router-link to="/personal" class="tb-btn-ghost !px-2.5 !py-1.5 hidden sm:inline-flex">
            <UserCircle class="w-3.5 h-3.5" />
            <span class="text-xs">个人设置</span>
          </router-link>
        </div>
      </header>

      <main class="flex-1 p-4 lg:p-6 max-w-[1440px] w-full mx-auto min-w-0">
        <router-view />
      </main>
    </div>

    <!-- Command Palette -->
    <CommandPalette :open="cmdOpen" @close="cmdOpen = false" />

    <!-- Mandatory Force Password Change Modal -->
    <div
      v-if="user?.must_change_password"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/55 backdrop-blur-xs"
    >
      <div class="tb-card w-full max-w-sm p-6 shadow-2xl space-y-4">
        <div class="space-y-1">
          <div class="flex items-center gap-2 text-sm font-semibold">
            <Lock class="w-4 h-4" style="color: var(--tb-accent);" />
            <span>首次登录请修改初始密码</span>
          </div>
          <p class="text-xs" style="color: var(--tb-text-muted);">为了保障账号安全，修改密码后即可正常使用全部功能。</p>
        </div>
        <form class="space-y-3" @submit.prevent="submitForcePwd">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">当前密码</label>
            <input v-model="oldPwd" type="password" class="tb-input" required />
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">新密码（至少 6 位）</label>
            <input v-model="newPwd" type="password" class="tb-input" minlength="6" required />
          </div>
          <p v-if="pwdErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ pwdErr }}</p>
          <button type="submit" class="tb-btn-primary w-full" :disabled="pwdSaving">
            {{ pwdSaving ? '提交中…' : '确认修改并继续' }}
          </button>
        </form>
      </div>
    </div>

    <!-- Global Toast -->
    <Transition name="tb-toast">
      <div
        v-if="toast.visible"
        class="fixed bottom-5 right-5 z-50 px-3.5 py-2.5 rounded-lg border shadow-lg text-xs font-medium max-w-xs"
        :style="toastStyle"
      >
        {{ toast.message }}
      </div>
    </Transition>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  LayoutDashboard, KanbanSquare, GitPullRequestArrow, Users, ShieldCheck,
  UserCircle, Search, LogOut, Menu, Sun, Moon, Lock,
} from 'lucide-vue-next'
import CommandPalette from './CommandPalette.vue'
import { useAuth } from '../stores/auth'
import { useTheme } from '../stores/theme'

const route = useRoute()
const router = useRouter()
const { user, todoCount, toast, hasPermission, logout, changePassword, refreshTodoCount, showToast } = useAuth()
const { isDark, toggleTheme } = useTheme()

const mobileMenuOpen = ref(false)
const cmdOpen = ref(false)
const oldPwd = ref('')
const newPwd = ref('')
const pwdErr = ref('')
const pwdSaving = ref(false)

const pageTitle = computed(() => route.meta.title || '工作台')
const userInitials = computed(() => (user.value?.initials || user.value?.name || 'U').slice(0, 2))

const workspaceNav = computed(() => [
  { to: '/dashboard', label: '总览看板', icon: LayoutDashboard },
  { to: '/tasks', label: '任务看板', icon: KanbanSquare },
  { to: '/flows', label: '审批中心', icon: GitPullRequestArrow, badge: todoCount.value },
])
const adminNav = [
  { to: '/team', label: '成员与权限', icon: Users },
  { to: '/audit', label: '审计日志', icon: ShieldCheck },
]

function isActive(path) {
  return route.path === path || route.path.startsWith(path + '/')
}

const toastStyle = computed(() => {
  if (toast.value.type === 'error') {
    return 'background: var(--tb-danger-soft); color: var(--tb-danger); border-color: var(--tb-danger);'
  }
  if (toast.value.type === 'success') {
    return 'background: var(--tb-success-soft); color: var(--tb-success); border-color: var(--tb-success);'
  }
  return 'background: var(--tb-surface-elevated); color: var(--tb-text); border-color: var(--tb-border-strong);'
})

async function onLogout() {
  await logout()
  router.push('/login')
}

async function submitForcePwd() {
  pwdErr.value = ''
  if (newPwd.value.length < 6) {
    pwdErr.value = '新密码至少 6 位'
    return
  }
  pwdSaving.value = true
  try {
    await changePassword(oldPwd.value, newPwd.value)
    oldPwd.value = ''
    newPwd.value = ''
    showToast('密码已更新', 'success')
    await refreshTodoCount()
  } catch (err) {
    pwdErr.value = err.message || '修改失败'
  } finally {
    pwdSaving.value = false
  }
}

function onGlobalKey(e) {
  if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
    e.preventDefault()
    cmdOpen.value = !cmdOpen.value
  }
}

onMounted(() => {
  window.addEventListener('keydown', onGlobalKey)
  if (user.value && !user.value.must_change_password) {
    refreshTodoCount()
  }
})
onUnmounted(() => window.removeEventListener('keydown', onGlobalKey))
</script>

<style scoped>
.tb-toast-enter-active, .tb-toast-leave-active { transition: all 180ms ease; }
.tb-toast-enter-from, .tb-toast-leave-to { opacity: 0; transform: translateY(8px); }
</style>
