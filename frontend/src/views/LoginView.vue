<template>
  <div class="min-h-screen flex flex-col items-center justify-center p-4 relative" style="background: var(--tb-bg); color: var(--tb-text);">
    <button
      type="button"
      class="tb-btn-ghost absolute top-4 right-4 !px-2.5 !py-1.5"
      @click="toggleTheme"
    >
      <Sun v-if="isDark" class="w-3.5 h-3.5" />
      <Moon v-else class="w-3.5 h-3.5" />
      <span class="text-xs">{{ isDark ? '亮色' : '暗色' }}</span>
    </button>

    <div class="w-full max-w-[360px] space-y-6">
      <div class="flex flex-col items-center text-center space-y-2.5">
        <div
          class="w-10 h-10 rounded-xl flex items-center justify-center text-sm font-bold text-white shadow-sm"
          style="background: var(--tb-accent);"
        >TB</div>
        <div>
          <h1 class="text-xl font-semibold tracking-tight">登录 TeamBoard</h1>
          <p class="text-xs mt-1" style="color: var(--tb-text-muted);">轻量级团队协作看板与审批工作台</p>
        </div>
      </div>

      <form class="tb-card p-6 space-y-4 shadow-sm" @submit.prevent="onSubmit">
        <div class="space-y-1.5">
          <label for="username" class="text-xs font-medium" style="color: var(--tb-text-secondary);">账号</label>
          <input
            id="username"
            v-model="username"
            type="text"
            class="tb-input"
            placeholder="请输入账号或学号"
            autocomplete="username"
            required
          />
        </div>
        <div class="space-y-1.5">
          <label for="password" class="text-xs font-medium" style="color: var(--tb-text-secondary);">密码</label>
          <div class="relative">
            <input
              id="password"
              v-model="password"
              :type="showPwd ? 'text' : 'password'"
              class="tb-input pr-10"
              placeholder="请输入密码"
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
          {{ submitting ? '登录中…' : '登录' }}
        </button>
      </form>

      <p class="text-center text-[11px]" style="color: var(--tb-text-muted);">
        Go + Vue 3 · 单二进制交付 · SQLite / PostgreSQL
      </p>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { Sun, Moon, Eye, EyeOff } from 'lucide-vue-next'
import { useAuth } from '../stores/auth'
import { useTheme } from '../stores/theme'

const router = useRouter()
const { login } = useAuth()
const { isDark, toggleTheme } = useTheme()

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
    router.push('/dashboard')
  } catch (err) {
    if (err.status === 429) {
      errorMsg.value = err.message || '尝试次数过多，请稍后再试'
    } else {
      errorMsg.value = err.message || '账号或密码错误'
    }
  } finally {
    submitting.value = false
  }
}
</script>
