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

    <!-- Sidebar (floats seamlessly on soft shell background) -->
    <aside
      :class="[
        'fixed inset-y-0 left-0 z-40 w-[244px] flex flex-col transition-transform duration-200 lg:static lg:translate-x-0 shrink-0 px-3.5 py-4',
        mobileMenuOpen ? 'translate-x-0 shadow-2xl' : '-translate-x-full',
      ]"
      style="background: var(--tb-shell);"
    >
      <!-- Brand Header -->
      <div class="flex items-center justify-between px-2 pb-4">
        <router-link to="/dashboard" class="flex items-center gap-3 min-w-0" @click="mobileMenuOpen = false">
          <div
            class="w-9 h-9 rounded-xl flex items-center justify-center text-xs font-bold text-white shadow-sm shrink-0"
            style="background: linear-gradient(135deg, var(--tb-accent), var(--tb-accent-hover));"
          >TB</div>
          <div class="min-w-0">
            <div class="text-[15px] font-semibold tracking-tight leading-tight truncate">TeamBoard</div>
            <div class="text-[12px] truncate mt-0.5" style="color: var(--tb-text-muted);">{{ t('shell.brandSubtitle') }}</div>
          </div>
        </router-link>
        <span class="text-[11px] font-mono px-1.5 py-0.5 rounded-md shrink-0" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">v{{ appVersion || '0.2.2' }}</span>
      </div>

      <!-- Subtle Space Switcher -->
      <div v-if="visibleProjects.length > 1" class="relative mb-3" ref="spaceMenuRef">
        <button
          type="button"
          class="w-full flex items-center justify-between gap-2 px-3 py-2 rounded-xl text-[13px] cursor-pointer transition-colors hover:bg-[var(--tb-surface)]"
          style="background: color-mix(in srgb, var(--tb-surface) 68%, transparent); border: 1px solid var(--tb-border); color: var(--tb-text);"
          @click.stop="spaceMenuOpen = !spaceMenuOpen; notifOpen = false"
        >
          <span class="flex items-center gap-2 min-w-0">
            <span
              class="w-2 h-2 rounded-full shrink-0"
              :style="activeProject
                ? `background: ${projectColorHex(activeProject.color)};`
                : 'background: var(--tb-text-muted);'"
            />
            <span class="truncate font-medium">{{ activeProject ? activeProject.name : t('shell.allSpaces') }}</span>
            <span
              v-if="activeProject"
              class="text-[10px] font-mono px-1 py-0.2 rounded shrink-0"
              style="background: var(--tb-subtle); color: var(--tb-text-muted);"
            >{{ activeProject.key_code }}</span>
          </span>
          <ChevronsUpDown class="w-3.5 h-3.5 shrink-0" style="color: var(--tb-text-muted);" />
        </button>

        <Transition name="tb-fade">
          <div
            v-if="spaceMenuOpen"
            class="absolute left-0 right-0 mt-1.5 z-50 rounded-xl border p-1.5 shadow-xl space-y-0.5"
            style="background: var(--tb-surface-elevated); border-color: var(--tb-border-strong);"
          >
            <button
              type="button"
              class="w-full flex items-center justify-between gap-2 px-2.5 py-2 rounded-lg text-xs cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
              :style="activeProjectId === 0 ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 600;' : 'color: var(--tb-text);'"
              @click="selectSpace(0)"
            >
              <span class="flex items-center gap-2 min-w-0">
                <span class="w-2 h-2 rounded-full shrink-0" style="background: var(--tb-text-muted);" />
                <span class="truncate">{{ t('shell.allSpaces') }}</span>
              </span>
              <Check v-if="activeProjectId === 0" class="w-3.5 h-3.5 shrink-0" />
            </button>

            <button
              v-for="p in visibleProjects"
              :key="p.id"
              type="button"
              class="w-full flex items-center justify-between gap-2 px-2.5 py-2 rounded-lg text-xs cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
              :style="activeProjectId === p.id ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text); font-weight: 600;' : 'color: var(--tb-text);'"
              @click="selectSpace(p.id)"
            >
              <span class="flex items-center gap-2 min-w-0">
                <span class="w-2 h-2 rounded-full shrink-0" :style="`background: ${projectColorHex(p.color)};`" />
                <span class="truncate">{{ p.name }}</span>
                <span class="text-[10px] font-mono opacity-65 shrink-0">{{ p.key_code }}</span>
              </span>
              <Check v-if="activeProjectId === p.id" class="w-3.5 h-3.5 shrink-0" />
            </button>

          </div>
        </Transition>
      </div>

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

      <!-- Navigation -->
      <nav class="flex-1 overflow-y-auto space-y-6 text-[13.5px]">
        <div class="space-y-1">
          <div class="px-3 pb-1.5 text-[11px] font-semibold uppercase tracking-wider" style="color: var(--tb-text-muted);">{{ t('shell.workspaceSection') }}</div>
          <router-link
            v-for="item in workspaceNav"
            :key="item.to"
            :to="item.to"
            class="flex items-center justify-between gap-2.5 px-3 py-2.5 rounded-xl transition-all"
            :style="isActive(item.to)
              ? 'background: var(--tb-surface); color: var(--tb-text); font-weight: 600; box-shadow: var(--tb-shadow-sm);'
              : 'color: var(--tb-text-secondary);'"
            @click="mobileMenuOpen = false"
          >
            <span class="flex items-center gap-3 min-w-0">
              <component :is="item.icon" class="w-[18px] h-[18px] shrink-0" :style="isActive(item.to) ? 'color: var(--tb-accent);' : 'opacity: 0.78;'" />
              <span class="truncate">{{ item.label }}</span>
            </span>
            <span
              v-if="item.badge && item.badge > 0"
              class="text-[11px] font-mono font-medium px-2 py-0.5 rounded-full tabular-nums"
              style="background: var(--tb-warning-soft); color: var(--tb-warning);"
            >{{ item.badge }}</span>
          </router-link>
        </div>

      </nav>

      <!-- Admin Console Entry (is_admin only) & User Footer Card -->
      <div class="pt-4 mt-auto space-y-2.5">
        <router-link
          v-if="user?.is_admin"
          to="/admin/overview"
          class="w-full flex items-center justify-between gap-2 px-3 py-2.5 rounded-xl text-[13px] font-medium border transition-colors hover:opacity-90"
          style="background: var(--tb-accent-soft); border-color: color-mix(in srgb, var(--tb-accent) 28%, transparent); color: var(--tb-accent-text);"
          @click="mobileMenuOpen = false"
        >
          <span class="flex items-center gap-2.5 min-w-0">
            <Shield class="w-4 h-4 shrink-0" />
            <span class="truncate">{{ t('shell.adminConsole') }}</span>
          </span>
          <ArrowUpRight class="w-3.5 h-3.5 shrink-0 opacity-75" />
        </router-link>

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
              <div class="text-[13px] font-medium truncate">{{ user?.name || t('shell.defaultUser') }}</div>
              <div class="text-[11px] truncate" style="color: var(--tb-text-muted);">{{ user?.role || t('shell.defaultRole') }}</div>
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

    <!-- Inset Floating Workspace Panel (distinct modern SaaS feel) -->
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
              :aria-label="t('shell.openMenu')"
              @click="mobileMenuOpen = true"
            >
              <Menu class="w-5 h-5" />
            </button>
            <div class="flex items-center gap-2 min-w-0">
              <span class="text-[13px] hidden sm:inline" style="color: var(--tb-text-muted);">{{ t('shell.workspaceBreadcrumb') }}</span>
              <span class="text-[13px] hidden sm:inline" style="color: var(--tb-border-strong);">/</span>
              <h1 class="text-[15px] sm:text-base font-semibold tracking-tight truncate">{{ pageTitle }}</h1>
            </div>
            <!-- Compact Mobile Space Selector -->
            <select
              v-if="visibleProjects.length > 1"
              :value="activeProjectId"
              :aria-label="t('shell.switchSpace')"
              class="lg:hidden text-[11px] font-medium px-2 py-1 rounded-lg border max-w-[112px] truncate outline-none"
              style="background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-secondary);"
              @change="setActiveProject(Number($event.target.value))"
            >
              <option :value="0">{{ t('shell.allSpaces') }}</option>
              <option v-for="p in visibleProjects" :key="p.id" :value="p.id">{{ p.name }}</option>
            </select>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <router-link
              v-if="user?.is_admin"
              to="/admin/overview"
              class="inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-xl border text-xs font-medium transition-colors hover:opacity-90"
              style="background: var(--tb-accent-soft); border-color: color-mix(in srgb, var(--tb-accent) 28%, transparent); color: var(--tb-accent-text);"
              :title="t('shell.enterAdmin')"
            >
              <Shield class="w-3.5 h-3.5 shrink-0" />
              <span class="hidden sm:inline">{{ t('shell.adminConsole') }}</span>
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

            <!-- Notifications Bell -->
            <div class="relative" ref="notifMenuRef">
              <button
                type="button"
                class="relative p-2 sm:px-2.5 sm:py-1.5 rounded-xl border cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
                style="background: var(--tb-surface); border-color: var(--tb-border-strong); color: var(--tb-text-secondary);"
                :aria-label="t('shell.notificationsTitle')"
                @click.stop="toggleNotifications"
              >
                <Bell class="w-4 h-4" />
                <span
                  v-if="unreadCount > 0"
                  class="absolute -top-1 -right-1 min-w-[17px] h-[17px] px-1 rounded-full text-[10px] font-mono font-semibold flex items-center justify-center text-white"
                  style="background: var(--tb-accent);"
                >{{ unreadCount > 99 ? '99+' : unreadCount }}</span>
              </button>

              <Transition name="tb-fade">
                <div
                  v-if="notifOpen"
                  class="fixed sm:absolute left-3 right-3 sm:left-auto sm:right-0 top-16 sm:top-full sm:mt-2 sm:w-[360px] z-50 rounded-2xl border shadow-2xl overflow-hidden"
                  style="background: var(--tb-surface-elevated); border-color: var(--tb-border-strong);"
                >
                  <div class="flex items-center justify-between px-4 py-3 border-b" style="border-color: var(--tb-border);">
                    <div class="flex items-center gap-2">
                      <span class="text-xs font-semibold">{{ t('shell.notifications') }}</span>
                      <span
                        v-if="unreadCount > 0"
                        class="text-[10px] font-mono px-1.5 py-0.5 rounded-full"
                        style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
                      >{{ t('shell.unreadCount', { count: unreadCount }) }}</span>
                    </div>
                    <button
                      v-if="unreadCount > 0"
                      type="button"
                      class="text-[11px] font-medium flex items-center gap-1 cursor-pointer hover:opacity-80"
                      style="color: var(--tb-accent-text);"
                      @click="markAllRead"
                    >
                      <CheckCheck class="w-3.5 h-3.5" />{{ t('shell.markAllRead') }}
                    </button>
                  </div>

                  <div class="max-h-[62vh] sm:max-h-[380px] overflow-y-auto divide-y" style="border-color: var(--tb-border);">
                    <div v-if="notifLoading && notifications.length === 0" class="py-10 text-center text-xs" style="color: var(--tb-text-muted);">
                      {{ t('shell.loadingNotifications') }}
                    </div>
                    <div v-else-if="notifications.length === 0" class="py-10 text-center text-xs" style="color: var(--tb-text-muted);">
                      {{ t('shell.noNotifications') }}
                    </div>
                    <button
                      v-for="n in notifications"
                      :key="n.id"
                      type="button"
                      class="w-full text-left px-4 py-3 flex items-start gap-2.5 cursor-pointer transition-colors hover:bg-[var(--tb-subtle)]"
                      :style="!n.is_read ? 'background: color-mix(in srgb, var(--tb-accent-soft) 35%, transparent);' : ''"
                      @click="onClickNotif(n)"
                    >
                      <span
                        class="w-2 h-2 rounded-full mt-1.5 shrink-0"
                        :style="!n.is_read ? 'background: var(--tb-accent);' : 'background: transparent;'"
                      />
                      <div class="min-w-0 flex-1 space-y-0.5">
                        <div class="text-xs font-medium leading-snug">{{ n.title }}</div>
                        <div v-if="n.body" class="text-[11px] line-clamp-2" style="color: var(--tb-text-secondary);">{{ n.body }}</div>
                        <div class="text-[10px] font-mono pt-0.5" style="color: var(--tb-text-muted);">{{ fmtTime(n.created_at) }}</div>
                      </div>
                    </button>
                  </div>
                </div>
              </Transition>
            </div>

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

        <!-- Subtle Network / SSE Status Banner (ONLY when offline or reconnecting) -->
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

        <!-- Scrollable Page Body with generous breathing room -->
        <main class="flex-1 px-4 sm:px-7 lg:px-10 py-6 sm:py-8 pb-24 lg:pb-10 w-full max-w-[1280px] mx-auto min-w-0">
          <router-view />
        </main>
      </div>
    </div>

    <!-- Mobile Bottom Tab Bar (native-app feel on phones) -->
    <nav
      class="lg:hidden fixed bottom-0 inset-x-0 z-30 border-t backdrop-blur-lg safe-bottom"
      style="background: color-mix(in srgb, var(--tb-surface) 92%, transparent); border-color: var(--tb-border);"
    >
      <div class="grid grid-cols-5 h-16">
        <router-link
          v-for="item in mobileTabs"
          :key="item.to"
          :to="item.to"
          class="relative flex flex-col items-center justify-center gap-1 text-[11px] transition-colors"
          :style="isActive(item.to) ? 'color: var(--tb-accent); font-weight: 600;' : 'color: var(--tb-text-muted);'"
        >
          <component :is="item.icon" class="w-5 h-5" />
          <span>{{ item.shortLabel }}</span>
          <span
            v-if="item.badge && item.badge > 0"
            class="absolute top-2 right-[24%] min-w-[16px] h-4 px-1 rounded-full text-[10px] font-mono font-semibold flex items-center justify-center text-white"
            style="background: var(--tb-warning);"
          >{{ item.badge }}</span>
        </router-link>
        <button
          type="button"
          class="flex flex-col items-center justify-center gap-1 text-[11px] cursor-pointer"
          style="color: var(--tb-text-muted);"
          @click="mobileMenuOpen = true"
        >
          <Menu class="w-5 h-5" />
          <span>{{ t('common.more') }}</span>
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
  LayoutDashboard, KanbanSquare, GitPullRequestArrow, CalendarDays, Shield, ArrowUpRight,
  UserCircle, Search, LogOut, Menu, Sun, Moon, Languages, Lock, Bell,
  CheckCheck, ChevronsUpDown, Check, WifiOff, RefreshCw,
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
const { user, todoCount, toast, appVersion, logout, changePassword, refreshTodoCount, showToast } = useAuth()
const { isDark, toggleTheme } = useTheme()
const { isOnline, sseState, connect, disconnect, onEvent } = useRealtime()
const {
  visibleProjects, activeProjectId, activeProject,
  setActiveProject, fetchProjects, resetProjects, projectColorHex,
} = useProjects()
const {
  items: notifications, unreadCount, loading: notifLoading,
  fetchNotifications, markNotificationsRead, resetNotifications,
} = useNotifications()

const mobileMenuOpen = ref(false)
const cmdOpen = ref(false)
const oldPwd = ref('')
const newPwd = ref('')
const pwdErr = ref('')
const pwdSaving = ref(false)

// Space switcher
const spaceMenuOpen = ref(false)
const spaceMenuRef = ref(null)

// Notifications popover
const notifOpen = ref(false)
const notifMenuRef = ref(null)

let stopRealtime = null

const pageTitle = computed(() => (route.meta.titleKey ? t(route.meta.titleKey) : (route.meta.title || t('shell.workspaceFallback'))))
const userInitials = computed(() => (user.value?.initials || user.value?.name || 'U').slice(0, 2))
const showNetworkBanner = computed(() => !isOnline.value || sseState.value === 'offline' || sseState.value === 'reconnecting')

const workspaceNav = computed(() => [
  { to: '/dashboard', label: t('nav.dashboard'), shortLabel: t('nav.dashboardShort'), icon: LayoutDashboard },
  { to: '/tasks', label: t('nav.tasks'), shortLabel: t('nav.tasksShort'), icon: KanbanSquare },
  { to: '/flows', label: t('nav.flows'), shortLabel: t('nav.flowsShort'), icon: GitPullRequestArrow, badge: todoCount.value },
  { to: '/calendar', label: t('nav.calendar'), shortLabel: t('nav.calendarShort'), icon: CalendarDays },
])
const mobileTabs = computed(() => workspaceNav.value)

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

function fmtTime(iso) {
  if (!iso) return ''
  return iso.replace('T', ' ').replace('Z', '')
}

function selectSpace(id) {
  setActiveProject(id)
  spaceMenuOpen.value = false
  mobileMenuOpen.value = false
}

function toggleNotifications() {
  notifOpen.value = !notifOpen.value
  spaceMenuOpen.value = false
  if (notifOpen.value) {
    fetchNotifications()
  }
}

async function markAllRead() {
  try {
    await markNotificationsRead([])
  } catch (err) {
    showToast(err.message || t('shell.actionFailed'), 'error')
  }
}

async function onClickNotif(n) {
  if (!n.is_read) {
    markNotificationsRead([n.id]).catch(() => {})
  }
  notifOpen.value = false
  if (n.link) {
    router.push(n.link)
  }
}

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
  } else if (e.key === 'Escape') {
    spaceMenuOpen.value = false
    notifOpen.value = false
  }
}

function onDocClick(e) {
  if (spaceMenuOpen.value && spaceMenuRef.value && !spaceMenuRef.value.contains(e.target)) {
    spaceMenuOpen.value = false
  }
  if (notifOpen.value && notifMenuRef.value && !notifMenuRef.value.contains(e.target)) {
    notifOpen.value = false
  }
}

const isReadyAuthed = computed(() => Boolean(user.value && !user.value.must_change_password))

watch(
  isReadyAuthed,
  (ok) => {
    if (ok) {
      connect()
      refreshTodoCount()
      fetchProjects()
      fetchNotifications()
    } else {
      disconnect()
      resetNotifications()
    }
  },
  { immediate: true },
)

onMounted(() => {
  window.addEventListener('keydown', onGlobalKey)
  document.addEventListener('click', onDocClick)
  stopRealtime = onEvent((ev) => {
    fetchNotifications()
    const t = ev?.type || ''
    if (t.startsWith('flow.')) refreshTodoCount()
    if (t.startsWith('project.')) fetchProjects()
  })
})

onUnmounted(() => {
  window.removeEventListener('keydown', onGlobalKey)
  document.removeEventListener('click', onDocClick)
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
