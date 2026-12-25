<template>
  <div class="min-h-screen flex flex-col items-center justify-center p-4 sm:p-6 relative" style="background: var(--tb-bg); color: var(--tb-text);">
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

    <div class="w-full max-w-[460px] space-y-6 my-8">
      <!-- Brand Header -->
      <div class="flex flex-col items-center text-center space-y-2.5">
        <div
          class="w-11 h-11 rounded-xl flex items-center justify-center text-sm font-bold text-white shadow-sm"
          style="background: linear-gradient(135deg, var(--tb-accent), var(--tb-accent-hover));"
        >TB</div>
        <div>
          <h1 class="text-xl font-semibold tracking-tight">{{ t('auth.setup.title') }}</h1>
          <p class="text-xs mt-1" style="color: var(--tb-text-muted);">{{ t('auth.setup.subtitle') }}</p>
        </div>
      </div>

      <!-- Step Indicator -->
      <div class="flex items-center justify-center gap-2 text-xs">
        <div
          class="flex items-center gap-1.5 px-3 py-1 rounded-full border font-medium transition-colors"
          :style="step === 1
            ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent); color: var(--tb-accent-text);'
            : 'background: var(--tb-success-soft); border-color: transparent; color: var(--tb-success);'"
        >
          <Check v-if="step > 1" class="w-3.5 h-3.5" />
          <span v-else class="font-mono">1</span>
          <span>{{ t('auth.setup.step1Badge') }}</span>
        </div>
        <div class="w-6 h-px" style="background: var(--tb-border-strong);" />
        <div
          class="flex items-center gap-1.5 px-3 py-1 rounded-full border font-medium transition-colors"
          :style="step === 2
            ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent); color: var(--tb-accent-text);'
            : 'background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-muted);'"
        >
          <span class="font-mono">2</span>
          <span>{{ t('auth.setup.step2Badge') }}</span>
        </div>
      </div>

      <!-- Step 1: Create Initial Admin -->
      <form v-if="step === 1" class="tb-card p-6 space-y-4 shadow-sm" @submit.prevent="submitStep1">
        <div class="space-y-0.5 pb-1 border-b" style="border-color: var(--tb-border);">
          <h2 class="text-sm font-semibold">{{ t('auth.setup.step1Heading') }}</h2>
          <p class="text-xs" style="color: var(--tb-text-muted);">{{ t('auth.setup.step1Desc') }}</p>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <label for="setup-username" class="text-xs font-medium" style="color: var(--tb-text-secondary);">
              {{ t('auth.setup.adminUsername') }} <span style="color: var(--tb-danger);">*</span>
            </label>
            <input
              id="setup-username"
              v-model="adminForm.username"
              type="text"
              class="tb-input font-mono text-xs"
              :placeholder="t('auth.setup.adminUsernamePlaceholder')"
              autocomplete="username"
              required
            />
          </div>
          <div class="space-y-1.5">
            <label for="setup-name" class="text-xs font-medium" style="color: var(--tb-text-secondary);">
              {{ t('auth.setup.fullName') }} <span style="color: var(--tb-danger);">*</span>
            </label>
            <input
              id="setup-name"
              v-model="adminForm.name"
              type="text"
              class="tb-input"
              :placeholder="t('auth.setup.fullNamePlaceholder')"
              maxlength="40"
              required
            />
          </div>
        </div>

        <div class="space-y-1.5">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('auth.setup.roleLabel') }}</label>
          <div class="grid grid-cols-2 gap-2.5">
            <button
              v-for="r in adminRoleOptions"
              :key="r.value"
              type="button"
              class="px-3 py-2 rounded-xl border text-xs font-medium cursor-pointer transition-colors flex items-center justify-center gap-1.5"
              :style="adminForm.role === r.value
                ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent); color: var(--tb-accent-text);'
                : 'background: var(--tb-surface); border-color: var(--tb-border-strong); color: var(--tb-text-secondary);'"
              @click="adminForm.role = r.value"
            >
              <Shield class="w-3.5 h-3.5" />
              <span>{{ r.label }}</span>
            </button>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <label for="setup-password" class="text-xs font-medium" style="color: var(--tb-text-secondary);">
              {{ t('auth.setup.adminPassword') }} <span style="color: var(--tb-danger);">*</span>
            </label>
            <div class="relative">
              <input
                id="setup-password"
                v-model="adminForm.password"
                :type="showPwd ? 'text' : 'password'"
                class="tb-input pr-9"
                :placeholder="t('auth.setup.passwordMin8Placeholder')"
                autocomplete="new-password"
                minlength="8"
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

          <div class="space-y-1.5">
            <label for="setup-confirm" class="text-xs font-medium" style="color: var(--tb-text-secondary);">
              {{ t('auth.setup.confirmPassword') }} <span style="color: var(--tb-danger);">*</span>
            </label>
            <input
              id="setup-confirm"
              v-model="adminForm.confirmPassword"
              :type="showPwd ? 'text' : 'password'"
              class="tb-input"
              :placeholder="t('auth.setup.confirmPasswordPlaceholder')"
              autocomplete="new-password"
              minlength="8"
              required
            />
          </div>
        </div>

        <div class="space-y-1.5">
          <label for="setup-workspace" class="text-xs font-medium" style="color: var(--tb-text-secondary);">
            {{ t('auth.setup.defaultWorkspace') }} <span class="font-normal" style="color: var(--tb-text-muted);">({{ t('common.optional') }})</span>
          </label>
          <input
            id="setup-workspace"
            v-model="adminForm.workspace_name"
            type="text"
            class="tb-input"
            :placeholder="t('auth.setup.defaultWorkspacePlaceholder')"
            maxlength="60"
          />
        </div>

        <p
          v-if="step1Err"
          class="text-xs px-3 py-2 rounded-lg"
          style="background: var(--tb-danger-soft); color: var(--tb-danger);"
          role="alert"
        >{{ step1Err }}</p>

        <button type="submit" class="tb-btn-primary w-full !py-2.5" :disabled="step1Saving">
          {{ step1Saving ? t('auth.setup.initializing') : t('auth.setup.createAdminContinue') }}
        </button>
      </form>

      <!-- Step 2: Quick Add Initial Team Members -->
      <div v-else class="tb-card p-6 space-y-5 shadow-sm">
        <div
          class="p-3 rounded-xl flex items-center gap-2.5 text-xs font-medium"
          style="background: var(--tb-success-soft); color: var(--tb-success);"
        >
          <CheckCircle2 class="w-4 h-4 shrink-0" />
          <span>{{ t('auth.setup.adminCreatedToast') }}</span>
        </div>

        <div class="space-y-0.5">
          <h2 class="text-sm font-semibold">{{ t('auth.setup.step2Heading') }}</h2>
          <p class="text-xs" style="color: var(--tb-text-muted);">{{ t('auth.setup.step2Desc') }}</p>
        </div>

        <form class="p-4 rounded-xl border space-y-3" style="background: var(--tb-subtle); border-color: var(--tb-border);" @submit.prevent="addMember">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
            <div class="space-y-1">
              <label class="text-[11px] font-medium" style="color: var(--tb-text-secondary);">
                {{ t('auth.setup.memberUsername') }} <span style="color: var(--tb-danger);">*</span>
              </label>
              <input
                v-model="memberForm.username"
                type="text"
                class="tb-input !py-1.5 text-xs font-mono"
                :placeholder="t('auth.setup.memberUsernamePlaceholder')"
                required
              />
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-medium" style="color: var(--tb-text-secondary);">
                {{ t('auth.setup.fullName') }} <span style="color: var(--tb-danger);">*</span>
              </label>
              <input
                v-model="memberForm.name"
                type="text"
                class="tb-input !py-1.5 text-xs"
                :placeholder="t('auth.setup.memberNamePlaceholder')"
                required
              />
            </div>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
            <div class="space-y-1">
              <label class="text-[11px] font-medium" style="color: var(--tb-text-secondary);">{{ t('auth.setup.roleLabel') }}</label>
              <select v-model="memberForm.role" class="tb-input !py-1.5 text-xs">
                <option value="成员">{{ t('auth.setup.roleMember') }}</option>
                <option value="负责人">{{ t('auth.setup.roleLead') }}</option>
                <option value="指导老师">{{ t('auth.setup.roleAdvisor') }}</option>
                <option value="系统管理员">{{ t('auth.setup.roleAdmin') }}</option>
              </select>
            </div>
            <div class="space-y-1">
              <label class="text-[11px] font-medium" style="color: var(--tb-text-secondary);">{{ t('auth.setup.initialPasswordOptional') }}</label>
              <input
                v-model="memberForm.password"
                type="text"
                class="tb-input !py-1.5 text-xs font-mono"
                :placeholder="t('auth.setup.initialPasswordPlaceholder')"
              />
            </div>
          </div>

          <p
            v-if="memberErr"
            class="text-xs px-2.5 py-1.5 rounded-lg"
            style="background: var(--tb-danger-soft); color: var(--tb-danger);"
          >{{ memberErr }}</p>

          <div class="flex justify-end">
            <button type="submit" class="tb-btn-ghost !py-1.5 !px-3 text-xs" :disabled="memberSaving">
              <UserPlus class="w-3.5 h-3.5" />
              {{ memberSaving ? t('auth.setup.addingMember') : t('auth.setup.addToTeam') }}
            </button>
          </div>
        </form>

        <!-- Added Members Live List -->
        <div v-if="addedMembers.length > 0" class="space-y-2">
          <div class="text-xs font-medium" style="color: var(--tb-text-secondary);">
            {{ t('auth.setup.addedMembersCount', { count: addedMembers.length }) }}
          </div>
          <div class="max-h-44 overflow-y-auto space-y-1.5">
            <div
              v-for="m in addedMembers"
              :key="m.id || m.username"
              class="px-3 py-2 rounded-xl border flex items-center justify-between gap-2 text-xs"
              style="background: var(--tb-surface); border-color: var(--tb-border);"
            >
              <div class="flex items-center gap-2.5 min-w-0">
                <span
                  class="w-6 h-6 rounded-full text-[10px] font-semibold text-white flex items-center justify-center shrink-0"
                  style="background: var(--tb-accent);"
                >{{ (m.initials || m.name || 'U').slice(0, 2) }}</span>
                <span class="font-medium truncate">{{ m.name }}</span>
                <span class="font-mono text-[11px] truncate" style="color: var(--tb-text-muted);">@{{ m.username }}</span>
              </div>
              <span
                class="text-[11px] px-2 py-0.5 rounded-full shrink-0"
                :style="m.is_admin
                  ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text);'
                  : 'background: var(--tb-subtle); color: var(--tb-text-secondary);'"
              >{{ m.role }}</span>
            </div>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5 pt-2 border-t" style="border-color: var(--tb-border);">
          <button type="button" class="tb-btn-ghost w-full !py-2.5" @click="go('/admin/overview')">
            <Shield class="w-4 h-4" />
            <span>{{ t('auth.setup.enterAdmin') }}</span>
          </button>
          <button type="button" class="tb-btn-primary w-full !py-2.5" @click="go('/dashboard')">
            <span>{{ t('auth.setup.enterWorkspace') }}</span>
            <ArrowRight class="w-4 h-4" />
          </button>
        </div>
      </div>

      <p class="text-center text-[11px]" style="color: var(--tb-text-muted);">
        {{ t('auth.setup.footer') }}
      </p>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { Sun, Moon, Eye, EyeOff, Check, CheckCircle2, Shield, UserPlus, ArrowRight, Languages } from 'lucide-vue-next'
import { toggleLocale } from '../i18n'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'
import { useTheme } from '../stores/theme'
import { markSystemInitialized } from '../router'

const router = useRouter()
const { t, locale } = useI18n()
const { setUser, refreshTodoCount } = useAuth()
const { isDark, toggleTheme } = useTheme()

const adminRoleOptions = computed(() => [
  { value: '系统管理员', label: t('auth.setup.roleAdmin') },
  { value: '指导老师', label: t('auth.setup.roleAdvisor') },
])

const step = ref(1)
const showPwd = ref(false)
const step1Saving = ref(false)
const step1Err = ref('')

const adminForm = reactive({
  username: '',
  name: '',
  role: '系统管理员',
  password: '',
  confirmPassword: '',
  workspace_name: '',
})

const memberSaving = ref(false)
const memberErr = ref('')
const addedMembers = ref([])
const memberForm = reactive({
  username: '',
  name: '',
  role: '成员',
  password: '',
})

const USERNAME_RE = /^[A-Za-z0-9._-]{3,32}$/

async function submitStep1() {
  step1Err.value = ''
  const username = adminForm.username.trim()
  const name = adminForm.name.trim()
  if (!USERNAME_RE.test(username)) {
    step1Err.value = t('auth.setup.errUsernameRule')
    return
  }
  if (!name) {
    step1Err.value = t('auth.setup.errNameRequired')
    return
  }
  if (adminForm.password.length < 8) {
    step1Err.value = t('auth.setup.errPwdMin8')
    return
  }
  if (adminForm.password !== adminForm.confirmPassword) {
    step1Err.value = t('auth.setup.errPwdMismatch')
    return
  }

  step1Saving.value = true
  try {
    const payload = {
      username,
      name,
      role: adminForm.role,
      password: adminForm.password,
    }
    const ws = adminForm.workspace_name.trim()
    if (ws) payload.workspace_name = ws

    const res = await apiFetch('/setup/init', {
      method: 'POST',
      body: payload,
    })
    if (res?.user) {
      setUser(res.user)
    }
    markSystemInitialized()
    await refreshTodoCount()
    step.value = 2
  } catch (err) {
    step1Err.value = err.message || t('auth.setup.errInitFailed')
  } finally {
    step1Saving.value = false
  }
}

async function addMember() {
  memberErr.value = ''
  const username = memberForm.username.trim()
  const name = memberForm.name.trim()
  if (!username || !name) {
    memberErr.value = t('auth.setup.errMemberRequired')
    return
  }
  const pwd = memberForm.password.trim()
  if (pwd && pwd.length < 6) {
    memberErr.value = t('auth.setup.errMemberPwdMin6')
    return
  }

  memberSaving.value = true
  try {
    const payload = {
      username,
      name,
      role: memberForm.role,
    }
    if (pwd) payload.password = pwd

    const res = await apiFetch('/users', {
      method: 'POST',
      body: payload,
    })
    if (res?.user) {
      addedMembers.value.push(res.user)
    }
    Object.assign(memberForm, { username: '', name: '', role: '成员', password: '' })
  } catch (err) {
    memberErr.value = err.message || t('auth.setup.errAddMemberFailed')
  } finally {
    memberSaving.value = false
  }
}

function go(path) {
  try {
    localStorage.setItem('teamboard_portal', path.startsWith('/admin') ? 'admin' : 'workspace')
  } catch {
    // ignore storage errors
  }
  router.push(path)
}
</script>
