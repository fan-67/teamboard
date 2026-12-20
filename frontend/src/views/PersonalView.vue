<template>
  <div class="max-w-2xl space-y-5">
    <div class="tb-card p-5 space-y-4">
      <div class="flex items-center gap-3.5">
        <div
          class="w-12 h-12 rounded-full flex items-center justify-center text-base font-semibold text-white shrink-0"
          style="background: var(--tb-accent);"
        >{{ (user?.initials || user?.name || 'U').slice(0, 2) }}</div>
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

    <div class="tb-card p-5 space-y-3">
      <div class="text-sm font-semibold">外观主题</div>
      <div class="grid grid-cols-3 gap-2">
        <button
          v-for="opt in themeOpts"
          :key="opt.value"
          type="button"
          class="px-3 py-2 rounded-lg border text-xs font-medium cursor-pointer transition-colors"
          :style="preference === opt.value
            ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent); color: var(--tb-accent-text);'
            : 'background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-secondary);'"
          @click="setTheme(opt.value)"
        >{{ opt.label }}</button>
      </div>
    </div>

    <form class="tb-card p-5 space-y-3.5" @submit.prevent="onChangePwd">
      <div class="text-sm font-semibold">修改密码</div>
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">当前密码</label>
          <input v-model="oldPwd" type="password" class="tb-input" required />
        </div>
        <div class="space-y-1">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">新密码（至少 6 位）</label>
          <input v-model="newPwd" type="password" class="tb-input" minlength="6" required />
        </div>
      </div>
      <p v-if="err" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ err }}</p>
      <div class="flex justify-end">
        <button type="submit" class="tb-btn-primary" :disabled="saving">{{ saving ? '保存中…' : '更新密码' }}</button>
      </div>
    </form>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useAuth } from '../stores/auth'
import { useTheme } from '../stores/theme'

const { user, changePassword, showToast } = useAuth()
const { preference, setTheme } = useTheme()

const oldPwd = ref('')
const newPwd = ref('')
const err = ref('')
const saving = ref(false)

const themeOpts = [
  { value: 'system', label: '跟随系统' },
  { value: 'light', label: '亮色模式' },
  { value: 'dark', label: '暗色模式' },
]

const profileRows = computed(() => [
  ['账号', user.value?.username],
  ['角色', user.value?.role],
  ['团队职能', user.value?.team_role],
  ['所属学院/部门', user.value?.college],
  ['学号/工号', user.value?.student_id],
  ['加入日期', user.value?.joined_at],
])

async function onChangePwd() {
  err.value = ''
  saving.value = true
  try {
    await changePassword(oldPwd.value, newPwd.value)
    oldPwd.value = ''
    newPwd.value = ''
    showToast('密码已更新', 'success')
  } catch (e) {
    err.value = e.message || '修改失败'
  } finally {
    saving.value = false
  }
}
</script>
