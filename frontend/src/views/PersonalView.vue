<template>
  <div class="max-w-2xl space-y-5">
    <h1 class="text-xl font-semibold tracking-tight">{{ t('nav.personal') }}</h1>
    <div class="tb-card p-5 space-y-4">
      <div class="flex items-center gap-3.5">
        <div
          class="w-12 h-12 rounded-full flex items-center justify-center text-base font-semibold text-white shrink-0"
          style="background: var(--tb-accent);"
        >{{ (user?.initials || user?.name || 'U').slice(0, 4) }}</div>
        <div>
          <div class="text-base font-semibold">{{ user?.name }}</div>
          <div class="text-xs mt-0.5" style="color: var(--tb-text-muted);">{{ user?.username }} · {{ user?.role }}</div>
        </div>
      </div>

      <dl class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-3 border-t text-xs" style="border-color: var(--tb-border);">
        <div v-for="[label, val] in profileRows" :key="label" class="p-2.5 rounded-lg" style="background: var(--tb-subtle);">
          <dt style="color: var(--tb-text-muted);">{{ label }}</dt>
          <dd class="font-medium mt-0.5">{{ val || '-' }}</dd>
        </div>
      </dl>
    </div>

    <!-- Editable Profile Form -->
    <form class="tb-card p-5 space-y-3.5" @submit.prevent="onSaveProfile">
      <div class="text-sm font-semibold">{{ t('personal.profileTitle') }}</div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('personal.nameLabel') }} *</label>
          <input v-model="profileForm.name" type="text" class="tb-input" maxlength="40" required />
        </div>
        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('personal.initialsLabel') }}</label>
          <input v-model="profileForm.initials" type="text" class="tb-input" maxlength="4" :placeholder="t('personal.initialsPlaceholder')" />
        </div>
        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('personal.teamRoleLabel') }}</label>
          <input v-model="profileForm.team_role" type="text" class="tb-input" :placeholder="t('personal.teamRolePlaceholder')" />
        </div>
        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('personal.collegeLabel') }}</label>
          <input v-model="profileForm.college" type="text" class="tb-input" :placeholder="t('personal.collegePlaceholder')" />
        </div>
      </div>
      <p v-if="profileErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ profileErr }}</p>
      <div class="flex justify-end">
        <button type="submit" class="tb-btn-primary" :disabled="profileSaving">{{ profileSaving ? t('common.saving') : t('personal.saveProfile') }}</button>
      </div>
    </form>

    <div class="tb-card p-5 space-y-4">
      <div class="text-sm font-semibold">{{ t('personal.preferencesTitle') }}</div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
        <div class="space-y-2">
          <div class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('personal.themeTitle') }}</div>
          <div class="grid grid-cols-3 gap-2">
            <button
              v-for="opt in themeOpts"
              :key="opt.value"
              type="button"
              class="px-2.5 py-2 rounded-lg border text-xs font-medium cursor-pointer transition-colors"
              :style="preference === opt.value
                ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent); color: var(--tb-accent-text);'
                : 'background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-secondary);'"
              @click="setTheme(opt.value)"
            >{{ opt.label }}</button>
          </div>
        </div>
        <div class="space-y-2">
          <div class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('personal.languageTitle') }}</div>
          <div class="grid grid-cols-2 gap-2">
            <button
              v-for="opt in localeOpts"
              :key="opt.value"
              type="button"
              class="px-3 py-2 rounded-lg border text-xs font-medium cursor-pointer transition-colors"
              :style="locale === opt.value
                ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent); color: var(--tb-accent-text);'
                : 'background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-secondary);'"
              @click="setLocale(opt.value)"
            >{{ opt.label }}</button>
          </div>
        </div>
      </div>
    </div>

    <form class="tb-card p-5 space-y-3.5" @submit.prevent="onChangePwd">
      <div class="text-sm font-semibold">{{ t('personal.changePwdTitle') }}</div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('personal.currentPwd') }}</label>
          <input v-model="oldPwd" type="password" class="tb-input" required />
        </div>
        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('personal.newPwdMin6') }}</label>
          <input v-model="newPwd" type="password" class="tb-input" minlength="6" required />
        </div>
      </div>
      <p v-if="err" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ err }}</p>
      <div class="flex justify-end">
        <button type="submit" class="tb-btn-primary" :disabled="saving">{{ saving ? t('common.saving') : t('personal.updatePwd') }}</button>
      </div>
    </form>
  </div>
</template>

<script setup>
import { ref, reactive, computed, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { setLocale } from '../i18n'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'
import { useTheme } from '../stores/theme'

const { t, locale } = useI18n()
const { user, changePassword, showToast, setUser } = useAuth()
const { preference, setTheme } = useTheme()

const profileForm = reactive({
  name: user.value?.name || '',
  team_role: user.value?.team_role || '',
  college: user.value?.college || '',
  initials: user.value?.initials || '',
})
const profileErr = ref('')
const profileSaving = ref(false)

watch(
  () => user.value,
  (u) => {
    if (!u) return
    profileForm.name = u.name || ''
    profileForm.team_role = u.team_role || ''
    profileForm.college = u.college || ''
    profileForm.initials = u.initials || ''
  },
  { immediate: true },
)

const oldPwd = ref('')
const newPwd = ref('')
const err = ref('')
const saving = ref(false)

const themeOpts = computed(() => [
  { value: 'system', label: t('personal.themeSystem') },
  { value: 'light', label: t('personal.themeLight') },
  { value: 'dark', label: t('personal.themeDark') },
])

const localeOpts = computed(() => [
  { value: 'zh-CN', label: t('personal.langZh') },
  { value: 'en-US', label: t('personal.langEn') },
])

const profileRows = computed(() => [
  [t('personal.account'), user.value?.username],
  [t('personal.role'), user.value?.role],
  [t('personal.studentId'), user.value?.student_id],
  [t('personal.joinedAt'), user.value?.joined_at],
])

async function onSaveProfile() {
  profileErr.value = ''
  if (!profileForm.name.trim()) {
    profileErr.value = t('personal.nameRequired')
    return
  }
  profileSaving.value = true
  try {
    const res = await apiFetch('/users/me', {
      method: 'PUT',
      body: {
        name: profileForm.name.trim(),
        team_role: profileForm.team_role.trim(),
        college: profileForm.college.trim(),
        initials: profileForm.initials.trim(),
      },
    })
    if (res?.user) {
      setUser(res.user)
    }
    showToast(t('personal.profileUpdated'), 'success')
  } catch (e) {
    profileErr.value = e.message || t('personal.saveFailed')
  } finally {
    profileSaving.value = false
  }
}

async function onChangePwd() {
  err.value = ''
  saving.value = true
  try {
    await changePassword(oldPwd.value, newPwd.value)
    oldPwd.value = ''
    newPwd.value = ''
    showToast(t('personal.pwdUpdated'), 'success')
  } catch (e) {
    err.value = e.message || t('personal.pwdUpdateFailed')
  } finally {
    saving.value = false
  }
}
</script>
