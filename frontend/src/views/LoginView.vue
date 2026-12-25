<template>
  <div class="min-h-screen flex flex-col items-center justify-center p-4 relative" style="background: var(--tb-bg); color: var(--tb-text);">
    <div class="absolute top-4 right-4 flex items-center gap-2">
      <button
        type="button"
        class="tb-btn-ghost !px-2.5 !py-1.5"
        :title="t('shell.switchLanguage')"
        @click="toggleLocale"
      >
        <Languages class="w-3.5 h-3.5" />
        <span class="text-xs">{{ locale === 'zh-CN' ? '中 / EN' : 'EN / 中' }}</span>
      </button>
      <button
        type="button"
        class="tb-btn-ghost !px-2.5 !py-1.5"
        @click="toggleTheme"
      >
        <Sun v-if="isDark" class="w-3.5 h-3.5" />
        <Moon v-else class="w-3.5 h-3.5" />
        <span class="text-xs">{{ isDark ? t('shell.light') : t('shell.dark') }}</span>
      </button>
    </div>

    <div class="w-full max-w-[360px] space-y-6">
      <div class="flex flex-col items-center text-center space-y-2.5">
        <div
          class="w-10 h-10 rounded-xl flex items-center justify-center text-sm font-bold text-white shadow-sm"
          style="background: var(--tb-accent);"
        >TB</div>
        <div>
          <h1 class="text-xl font-semibold tracking-tight">{{ t('auth.loginTitle') }}</h1>
          <p class="text-xs mt-1" style="color: var(--tb-text-muted);">
            {{ portal === 'admin' ? t('auth.loginSubtitleAdmin') : t('auth.loginSubtitle') }}
          </p>
        </div>
      </div>

      <form class="tb-card p-6 space-y-4 shadow-sm" @submit.prevent="onSubmit">
        <div
          class="grid grid-cols-2 p-1 rounded-xl border text-xs"
          style="background: var(--tb-subtle); border-color: var(--tb-border);"
          role="tablist"
        >
          <button
            type="button"
            role="tab"
            :aria-selected="portal === 'workspace'"
            class="flex items-center justify-center gap-1.5 py-1.5 px-2.5 rounded-lg cursor-pointer transition-all"
            :style="portal === 'workspace'
              ? 'background: var(--tb-surface); color: var(--tb-text); font-weight: 600; box-shadow: var(--tb-shadow-sm);'
              : 'color: var(--tb-text-muted);'"
            @click="portal = 'workspace'"
          >
            <LayoutDashboard class="w-3.5 h-3.5 shrink-0" />
            <span>{{ t('auth.portalWorkspace') }}</span>
          </button>
          <button
            type="button"
            role="tab"
            :aria-selected="portal === 'admin'"
            class="flex items-center justify-center gap-1.5 py-1.5 px-2.5 rounded-lg cursor-pointer transition-all"
            :style="portal === 'admin'
              ? 'background: var(--tb-surface); color: var(--tb-accent-text); font-weight: 600; box-shadow: var(--tb-shadow-sm);'
              : 'color: var(--tb-text-muted);'"
            @click="portal = 'admin'"
          >
            <Shield class="w-3.5 h-3.5 shrink-0" />
            <span>{{ t('auth.portalAdmin') }}</span>
          </button>
        </div>

        <div class="space-y-1.5">
          <label for="username" class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('auth.username') }}</label>
          <input
            id="username"
            v-model="username"
            type="text"
            class="tb-input"
            :placeholder="t('auth.usernamePlaceholder')"
            autocomplete="username"
            required
          />
        </div>
        <div class="space-y-1.5">
          <label for="password" class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('auth.password') }}</label>
          <div class="relative">
            <input
              id="password"
              v-model="password"
              :type="showPwd ? 'text' : 'password'"
              class="tb-input pr-10"
              :placeholder="t('auth.passwordPlaceholder')"
              autocomplete="current-password"
              required
            />
            <button
              type="button"
              class="absolute inset-y-0 right-0 px-2.5 flex items-center cursor-pointer"
              style="color: var(--tb-text-muted);"
              @click="showPwd = !showPwd"
            >
              <EyeOff v-if="showPwd" class="w-4 h-4" />
              <Eye v-else class="w-4 h-4" />
            </button>
          </div>
        </div>

        <p
          v-if="errorMsg"
          class="text-xs px-3 py-2 rounded-lg"
          style="background: var(--tb-danger-soft); color: var(--tb-danger);"
          role="alert"
        >{{ errorMsg }}</p>

        <button type="submit" class="tb-btn-primary w-full !py-2" :disabled="submitting">
          {{ submitting ? t('auth.signingIn') : t('auth.signIn') }}
        </button>
      </form>

      <p class="text-center text-[11px]" style="color: var(--tb-text-muted);">
        {{ t('auth.loginFooter') }}
      </p>
    </div>
  </div>
</template>

<script setup>
import { ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Sun, Moon, Eye, EyeOff, Languages, LayoutDashboard, Shield } from 'lucide-vue-next'
import { toggleLocale } from '../i18n'
import { useAuth } from '../stores/auth'
import { useTheme } from '../stores/theme'

const PORTAL_STORAGE_KEY = 'teamboard_portal'

const route = useRoute()
const router = useRouter()
const { t, locale } = useI18n()
const { user, login, showToast } = useAuth()
const { isDark, toggleTheme } = useTheme()

function readInitialPortal() {
  if (route.query.portal === 'admin') return 'admin'
  try {
    const saved = localStorage.getItem(PORTAL_STORAGE_KEY)
    if (saved === 'admin' || saved === 'workspace') return saved
  } catch {
    // ignore storage errors
  }
  return 'workspace'
}

const portal = ref(readInitialPortal())
watch(
  portal,
  (val) => {
    try {
      localStorage.setItem(PORTAL_STORAGE_KEY, val)
    } catch {
      // ignore storage errors
    }
  },
  { immediate: true },
)

const username = ref('')
const password = ref('')
const showPwd = ref(false)
const submitting = ref(false)
const errorMsg = ref('')

async function onSubmit() {
  errorMsg.value = ''
  submitting.value = true
  try {
    await login(username.value.trim(), password.value)
    if (portal.value === 'admin') {
      if (user.value?.is_admin) {
        router.push('/admin/overview')
      } else {
        showToast(t('auth.adminPermissionFallback'), 'info')
        router.push('/dashboard')
      }
    } else {
      router.push('/dashboard')
    }
  } catch (err) {
    if (err.status === 429) {
      errorMsg.value = err.message || t('auth.tooManyAttempts')
    } else {
      errorMsg.value = err.message || t('auth.invalidCredentials')
    }
  } finally {
    submitting.value = false
  }
}
</script>
