<template>
  <div class="min-h-screen flex" style="background: var(--tb-shell); color: var(--tb-text);">
    <!-- Mobile Sidebar Backdrop -->
    <Transition name="tb-fade">
      <div
        v-if="mobileMenuOpen"
        class="fixed inset-0 z-30 bg-black/35 backdrop-blur-[1px] lg:hidden"
        @click="mobileMenuOpen = false"
      />
    </Transition>

    <!-- Admin Sidebar -->
    <aside
      :class="[
        'fixed inset-y-0 left-0 z-40 w-[244px] flex flex-col transition-transform duration-200 lg:static lg:translate-x-0 shrink-0 px-3.5 py-4',
        mobileMenuOpen ? 'translate-x-0 shadow-2xl' : '-translate-x-full',
      ]"
      style="background: var(--tb-shell);"
    >
      <!-- Brand Header + Admin Pill -->
      <div class="flex items-center justify-between gap-2 px-2 pb-4">
        <router-link to="/admin/overview" class="flex items-center gap-2.5 min-w-0" @click="mobileMenuOpen = false">
          <div
            class="w-9 h-9 rounded-xl flex items-center justify-center text-xs font-bold text-white shadow-sm shrink-0"
            style="background: linear-gradient(135deg, var(--tb-accent), var(--tb-accent-hover));"
          >TB</div>
          <div class="min-w-0">
            <div class="flex items-center gap-1.5">
              <span class="text-[15px] font-semibold tracking-tight leading-tight truncate">TeamBoard</span>
              <span class="text-[10px] font-mono px-1 py-0.5 rounded" style="background: var(--tb-subtle); color: var(--tb-text-muted);">v{{ appVersion || '0.2.2' }}</span>
            </div>
            <div class="text-[11px] truncate mt-0.5" style="color: var(--tb-text-muted);">{{ t('shell.adminSubtitle') }}</div>
          </div>
        </router-link>
        <span
          class="text-[10px] font-semibold px-2 py-0.5 rounded-full shrink-0"
          style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
        >{{ t('shell.adminConsole') }}</span>
      </div>

      <!-- Back to User Workspace -->
      <router-link
        to="/dashboard"
        class="w-full flex items-center justify-between gap-2 px-3 py-2.5 mb-3 rounded-xl text-[13px] font-medium transition-colors border hover:bg-[var(--tb-surface)]"
        style="background: color-mix(in srgb, var(--tb-surface) 75%, transparent); border-color: var(--tb-border-strong); color: var(--tb-text);"
        @click="mobileMenuOpen = false"
      >
        <span class="flex items-center gap-2 min-w-0">
          <ArrowLeft class="w-4 h-4 shrink-0" style="color: var(--tb-accent);" />
          <span class="truncate">{{ t('shell.backToWorkspace') }}</span>
        </span>
        <span class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('shell.workspaceTag') }}</span>
      </router-link>

      <!-- Command Search Pill -->
      <button
        type="button"
        class="w-full flex items-center justify-between gap-2 px-3 py-2.5 mb-5 rounded-xl text-[13px] cursor-pointer transition-colors"
        style="background: var(--tb-surface); color: var(--tb-text-muted); box-shadow: var(--tb-shadow-sm);"
        @click="cmdOpen = true"
      >
        <span class="flex items-center gap-2 truncate"><Search class="w-4 h-4 shrink-0" /><span>{{ t('shell.searchOrCmd') }}</span></span>
        <kbd class="font-mono text-[11px] px-1.5 py-0.5 rounded-md shrink-0" style="background: var(--tb-subtle); color: var(--tb-text-secondary);">⌘K</kbd>
      </button>

      <!-- Admin Navigation -->
      <nav class="flex-1 overflow-y-auto space-y-1 text-[13.5px]">
        <div class="px-3 pb-1.5 text-[11px] font-semibold uppercase tracking-wider" style="color: var(--tb-text-muted);">{{ t('shell.adminSection') }}</div>
        <router-link
          v-for="item in adminNav"
          :key="item.to"
          :to="item.to"
          class="flex items-center gap-3 px-3 py-2.5 rounded-xl transition-all"
          :style="isActive(item.to)
            ? 'background: var(--tb-surface); color: var(--tb-text); font-weight: 600; box-shadow: var(--tb-shadow-sm);'
            : 'color: var(--tb-text-secondary);'"
          @click="mobileMenuOpen = false"
        >
          <component :is="item.icon" class="w-[18px] h-[18px] shrink-0" :style="isActive(item.to) ? 'color: var(--tb-accent);' : 'opacity: 0.78;'" />
          <span class="truncate">{{ item.label }}</span>
        </router-link>
      </nav>

      <!-- User Footer Card -->
      <div class="pt-4 mt-auto">
        <div
          class="flex items-center justify-between gap-2 px-3 py-2.5 rounded-xl"
          style="background: var(--tb-surface); box-shadow: var(--tb-shadow-sm);"
        >
          <router-link to="/personal" class="flex items-center gap-2.5 min-w-0 flex-1" @click="mobileMenuOpen = false">
            <div
              class="w-8 h-8 rounded-full flex items-center justify-center text-xs font-semibold text-white shrink-0"
              style="background: var(--tb-accent);"
            >{{ userInitials }}</div>
            <div class="min-w-0">
              <div class="text-[13px] font-medium truncate">{{ user?.name || t('shell.defaultAdmin') }}</div>
              <div class="text-[11px] truncate" style="color: var(--tb-text-muted);">{{ user?.role || t('shell.defaultAdminRole') }}</div>
            </div>
          </router-link>
          <button
            type="button"
            class="p-1.5 rounded-lg cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
            style="color: var(--tb-text-muted);"
            :title="t('shell.logout')"
            @click="onLogout"
          >
            <LogOut class="w-4 h-4" />
          </button>
        </div>
      </div>
    </aside>

    <!-- Inset Floating Admin Panel -->
    <div class="flex-1 flex flex-col min-w-0 lg:p-2.5 lg:pl-0">
      <div
        class="flex-1 flex flex-col min-w-0 lg:rounded-2xl overflow-hidden"
        style="background: var(--tb-bg); box-shadow: var(--tb-shadow-sm);"
      >
        <!-- Top Bar -->
        <header
          class="h-14 sm:h-16 px-4 sm:px-7 flex items-center justify-between gap-3 border-b sticky top-0 z-20 shrink-0 backdrop-blur-md"
          style="background: color-mix(in srgb, var(--tb-bg) 88%, transparent); border-color: var(--tb-border);"
        >
          <div class="flex items-center gap-2.5 sm:gap-3 min-w-0">
            <button
              type="button"
              class="p-2 -ml-1 rounded-xl lg:hidden cursor-pointer hover:bg-[var(--tb-hover)]"
              style="color: var(--tb-text-secondary);"
              :aria-label="t('shell.openAdminMenu')"
              @click="mobileMenuOpen = true"
            >
              <Menu class="w-5 h-5" />
            </button>
            <div class="flex items-center gap-2 min-w-0">
              <span
                class="text-[11px] font-semibold px-2 py-0.5 rounded-full hidden sm:inline-flex items-center gap-1"
                style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
              >
                <Shield class="w-3 h-3" />
                {{ t('shell.adminConsole') }}
              </span>
              <span class="text-[13px] hidden sm:inline" style="color: var(--tb-border-strong);">/</span>
              <h1 class="text-[15px] sm:text-base font-semibold tracking-tight truncate">{{ pageTitle }}</h1>
            </div>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <router-link
              to="/dashboard"
              class="tb-btn-ghost !px-2.5 !py-1.5 !rounded-xl text-xs lg:hidden"
            >
              <ArrowLeft class="w-3.5 h-3.5" />
              <span>{{ t('shell.workspaceShort') }}</span>
            </router-link>

            <button
              type="button"
              class="p-2 sm:hidden rounded-xl cursor-pointer hover:bg-[var(--tb-hover)]"
              style="color: var(--tb-text-secondary);"
              :aria-label="t('common.search')"
              @click="cmdOpen = true"
            >
              <Search class="w-[18px] h-[18px]" />
            </button>

            <button
              type="button"
              class="tb-btn-ghost !px-3 !py-1.5 !rounded-xl"
              :title="isDark ? t('shell.switchToLight') : t('shell.switchToDark')"
              @click="toggleTheme"
            >
              <Sun v-if="isDark" class="w-4 h-4" />
              <Moon v-else class="w-4 h-4" />
              <span class="hidden sm:inline text-[13px]">{{ isDark ? t('shell.light') : t('shell.dark') }}</span>
            </button>

            <button
              type="button"
              class="tb-btn-ghost !px-2.5 !py-1.5 !rounded-xl"
              :title="t('shell.switchLanguage')"
              @click="toggleLocale"
            >
              <Languages class="w-4 h-4" />
              <span class="text-[12px] font-medium">{{ locale === 'zh-CN' ? '中 / EN' : 'EN / 中' }}</span>
            </button>

            <router-link to="/personal" class="tb-btn-ghost !px-3 !py-1.5 !rounded-xl hidden sm:inline-flex">
              <UserCircle class="w-4 h-4" />
              <span class="text-[13px]">{{ t('shell.personalSettings') }}</span>
            </router-link>
          </div>
        </header>

        <!-- Network / SSE Status Banner -->
        <Transition name="tb-fade">
          <div
            v-if="showNetworkBanner"
            class="px-4 sm:px-7 py-1.5 border-b text-xs flex items-center justify-center gap-2 shrink-0"
            :style="!isOnline || sseState === 'offline'
              ? 'background: var(--tb-danger-soft); color: var(--tb-danger); border-color: var(--tb-border);'
              : 'background: var(--tb-warning-soft); color: var(--tb-warning); border-color: var(--tb-border);'"
          >
            <WifiOff v-if="!isOnline || sseState === 'offline'" class="w-3.5 h-3.5 shrink-0" />
            <RefreshCw v-else class="w-3.5 h-3.5 shrink-0 animate-spin" />
            <span>
              {{ !isOnline || sseState === 'offline'
                ? t('shell.offlineBanner')
                : t('shell.reconnectingBanner') }}
            </span>
          </div>
        </Transition>

        <!-- Scrollable Page Body -->
        <main class="flex-1 px-4 sm:px-7 lg:px-10 py-6 sm:py-8 pb-24 lg:pb-10 w-full max-w-[1280px] mx-auto min-w-0">
          <router-view />
        </main>
      </div>
    </div>

    <!-- Mobile Bottom Tab Bar -->
    <nav
      class="lg:hidden fixed bottom-0 inset-x-0 z-30 border-t backdrop-blur-lg safe-bottom"
      style="background: color-mix(in srgb, var(--tb-surface) 92%, transparent); border-color: var(--tb-border);"
    >
      <div class="grid grid-cols-4 h-16">
        <router-link
          v-for="item in mobileTabs"
          :key="item.to"
          :to="item.to"
          class="flex flex-col items-center justify-center gap-1 text-[11px] transition-colors"
          :style="isActive(item.to) ? 'color: var(--tb-accent); font-weight: 600;' : 'color: var(--tb-text-muted);'"
        >
          <component :is="item.icon" class="w-5 h-5" />
          <span>{{ item.shortLabel }}</span>
        </router-link>
        <button
          type="button"
          class="flex flex-col items-center justify-center gap-1 text-[11px] cursor-pointer"
          style="color: var(--tb-text-muted);"
          @click="mobileMenuOpen = true"
        >
          <Menu class="w-5 h-5" />
          <span>{{ t('shell.allAdmin') }}</span>
        </button>
      </div>
    </nav>

    <!-- Command Palette -->
    <CommandPalette :open="cmdOpen" @close="cmdOpen = false" />

    <!-- Force Password Change Modal -->
    <div
      v-if="user?.must_change_password"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-black/50 backdrop-blur-sm"
    >
      <div class="tb-card w-full max-w-sm p-6 shadow-2xl space-y-4">
        <div class="space-y-1.5">
          <div class="flex items-center gap-2 text-base font-semibold">
            <Lock class="w-4 h-4" style="color: var(--tb-accent);" />
            <span>{{ t('shell.forcePwdTitle') }}</span>
          </div>
          <p class="text-[13px]" style="color: var(--tb-text-muted);">{{ t('shell.forcePwdDesc') }}</p>
        </div>
        <form class="space-y-3.5" @submit.prevent="submitForcePwd">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('shell.currentPassword') }}</label>
            <input v-model="oldPwd" type="password" class="tb-input" required />
          </div>
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('shell.newPasswordMin6') }}</label>
            <input v-model="newPwd" type="password" class="tb-input" minlength="6" required />
          </div>
          <p v-if="pwdErr" class="text-xs px-3 py-2 rounded-lg" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ pwdErr }}</p>
          <button type="submit" class="tb-btn-primary w-full" :disabled="pwdSaving">
            {{ pwdSaving ? t('common.submitting') : t('shell.submitAndContinue') }}
          </button>
        </form>
      </div>
    </div>

    <!-- Global Toast -->
    <Transition name="tb-toast">
      <div
        v-if="toast.visible"
        class="fixed bottom-20 lg:bottom-6 right-4 lg:right-6 z-50 px-4 py-3 rounded-xl border shadow-lg text-[13px] font-medium max-w-xs"
        :style="toastStyle"
      >
        {{ toast.message }}
      </div>
    </Transition>
  </div>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  Gauge, Users, Layers, FileCheck2, Zap, BellRing, Webhook, ShieldCheck,
  ArrowLeft, Search, LogOut, Menu, Sun, Moon, Languages, UserCircle, Shield,
  Lock, WifiOff, RefreshCw,
} from 'lucide-vue-next'
import CommandPalette from './CommandPalette.vue'
import { toggleLocale } from '../i18n'
import { useAuth } from '../stores/auth'
import { useTheme } from '../stores/theme'
import { useRealtime } from '../stores/realtime'
import { useProjects } from '../stores/projects'
import { useNotifications } from '../stores/notifications'

const route = useRoute()
const router = useRouter()
const { t, locale } = useI18n()
const { user, toast, appVersion, logout, changePassword, refreshTodoCount, showToast } = useAuth()
const { isDark, toggleTheme } = useTheme()
const { isOnline, sseState, connect, disconnect, onEvent } = useRealtime()
const { fetchProjects, resetProjects } = useProjects()
const { resetNotifications } = useNotifications()

const mobileMenuOpen = ref(false)
const cmdOpen = ref(false)
const oldPwd = ref('')
const newPwd = ref('')
const pwdErr = ref('')
const pwdSaving = ref(false)

let stopRealtime = null

const pageTitle = computed(() => (route.meta.titleKey ? t(route.meta.titleKey) : (route.meta.title || t('shell.adminFallback'))))
const userInitials = computed(() => (user.value?.initials || user.value?.name || 'A').slice(0, 2))
const showNetworkBanner = computed(() => !isOnline.value || sseState.value === 'offline' || sseState.value === 'reconnecting')

const adminNav = computed(() => [
  { to: '/admin/overview', shortLabel: t('nav.adminOverviewShort'), label: t('nav.adminOverview'), icon: Gauge },
  { to: '/admin/members', shortLabel: t('nav.adminMembersShort'), label: t('nav.adminMembers'), icon: Users },
  { to: '/admin/projects', shortLabel: t('nav.adminProjectsShort'), label: t('nav.adminProjects'), icon: Layers },
  { to: '/admin/templates', shortLabel: t('nav.adminTemplatesShort'), label: t('nav.adminTemplates'), icon: FileCheck2 },
  { to: '/admin/automations', shortLabel: t('nav.adminAutomationsShort'), label: t('nav.adminAutomations'), icon: Zap },
  { to: '/admin/channels', shortLabel: t('nav.adminChannelsShort'), label: t('nav.adminChannels'), icon: BellRing },
  { to: '/admin/webhooks', shortLabel: t('nav.adminWebhooksShort'), label: t('nav.adminWebhooks'), icon: Webhook },
  { to: '/admin/audit', shortLabel: t('nav.adminAuditShort'), label: t('nav.adminAudit'), icon: ShieldCheck },
])

const mobileTabs = computed(() => [
  adminNav.value[0],
  adminNav.value[1],
  adminNav.value[3],
])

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
  disconnect()
  resetNotifications()
  resetProjects()
  await logout()
  router.push('/login')
}

async function submitForcePwd() {
  pwdErr.value = ''
  if (newPwd.value.length < 6) {
    pwdErr.value = t('shell.newPwdTooShort')
    return
  }
  pwdSaving.value = true
  try {
    await changePassword(oldPwd.value, newPwd.value)
    oldPwd.value = ''
    newPwd.value = ''
    showToast(t('shell.pwdUpdated'), 'success')
    await refreshTodoCount()
  } catch (err) {
    pwdErr.value = err.message || t('shell.updateFailed')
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

const isReadyAuthed = computed(() => Boolean(user.value && !user.value.must_change_password))

watch(
  isReadyAuthed,
  (ok) => {
    if (ok) {
      connect()
      fetchProjects()
      refreshTodoCount()
    } else {
      disconnect()
    }
  },
  { immediate: true },
)

onMounted(() => {
  window.addEventListener('keydown', onGlobalKey)
  stopRealtime = onEvent((ev) => {
    const t = ev?.type || ''
    if (t.startsWith('project.')) fetchProjects()
  })
})

onUnmounted(() => {
  window.removeEventListener('keydown', onGlobalKey)
  if (stopRealtime) stopRealtime()
  disconnect()
})
</script>

<style scoped>
.tb-fade-enter-active, .tb-fade-leave-active { transition: opacity 180ms ease; }
.tb-fade-enter-from, .tb-fade-leave-to { opacity: 0; }
.tb-toast-enter-active, .tb-toast-leave-active { transition: all 180ms ease; }
.tb-toast-enter-from, .tb-toast-leave-to { opacity: 0; transform: translateY(8px); }
</style>
