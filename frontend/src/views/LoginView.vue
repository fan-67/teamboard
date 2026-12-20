<template>
  <div class="yc-login-page">
    <div class="yc-login-card">
      <div class="yc-login-brand">
        <img
          v-if="!logoError"
          src="/static/images/logo-blue.png"
          alt="Innovation Cloud"
          class="yc-login-logo"
          @error="logoError = true"
        />
        <div v-else class="yc-login-logo-fallback">YC</div>
        <h1 class="yc-login-title">云创团队智慧调度系统</h1>
        <p class="yc-login-subtitle">Innovation Cloud · 团队协同与审批平台</p>
      </div>

      <form class="yc-login-form" @submit.prevent="handleSubmit">
        <div
          v-if="errorMessage"
          class="yc-alert"
          :class="isRateLimited ? 'yc-alert-warning' : 'yc-alert-error'"
          role="alert"
        >
          {{ errorMessage }}
        </div>

        <div class="yc-form-group">
          <label class="yc-label" for="login-username">账号</label>
          <input
            id="login-username"
            v-model.trim="username"
            type="text"
            class="yc-input"
            autocomplete="username"
            placeholder="请输入团队账号"
            :disabled="submitting"
            required
          />
        </div>

        <div class="yc-form-group">
          <label class="yc-label" for="login-password">密码</label>
          <div class="yc-password-wrap">
            <input
              id="login-password"
              v-model="password"
              :type="showPassword ? 'text' : 'password'"
              class="yc-input yc-password-input"
              autocomplete="current-password"
              placeholder="请输入登录密码"
              :disabled="submitting"
              required
            />
            <button
              type="button"
              class="yc-password-toggle"
              :aria-label="showPassword ? '隐藏密码' : '显示密码'"
              @click="showPassword = !showPassword"
            >
              {{ showPassword ? '隐藏' : '显示' }}
            </button>
          </div>
        </div>

        <button
          type="submit"
          class="yc-btn yc-btn-navy yc-login-submit"
          :disabled="submitting"
        >
          <span v-if="submitting" class="yc-spinner" aria-hidden="true" />
          <span>{{ submitting ? '正在登录...' : '登录系统' }}</span>
        </button>
      </form>

      <div class="yc-login-footer">
        首次登录请使用管理员分配的初始密码，登录后按提示修改。
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuth } from '../stores/auth'

const route = useRoute()
const router = useRouter()
const { login, showToast } = useAuth()

const logoError = ref(false)
const username = ref('')
const password = ref('')
const showPassword = ref(false)
const submitting = ref(false)
const errorMessage = ref('')
const isRateLimited = ref(false)

async function handleSubmit() {
  errorMessage.value = ''
  isRateLimited.value = false

  if (!username.value || !password.value) {
    errorMessage.value = '请输入账号和密码'
    return
  }

  submitting.value = true
  try {
    await login(username.value, password.value)
    showToast('登录成功', 'success')
    const redirect =
      typeof route.query.redirect === 'string' && route.query.redirect.startsWith('/')
        ? route.query.redirect
        : '/dashboard'
    router.replace(redirect)
  } catch (err) {
    if (err?.status === 429) {
      isRateLimited.value = true
      const wait = err.retryAfter ? `（请约 ${err.retryAfter} 秒后重试）` : ''
      errorMessage.value = `${err.message || '登录尝试过于频繁，请稍后再试'}${wait}`
    } else {
      errorMessage.value = err?.message || '登录失败，请检查账号或密码'
    }
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.yc-login-page {
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 24px 16px;
  background:
    radial-gradient(circle at 12% 18%, rgba(47, 111, 208, 0.14) 0%, transparent 42%),
    radial-gradient(circle at 88% 82%, rgba(11, 54, 110, 0.12) 0%, transparent 45%),
    var(--yc-bg);
}

.yc-login-card {
  width: 100%;
  max-width: 420px;
  background: var(--yc-surface);
  border: 1px solid var(--yc-border);
  border-radius: var(--yc-radius-lg);
  box-shadow: var(--yc-shadow-lg);
  padding: 36px 32px 28px;
}

.yc-login-brand {
  text-align: center;
  margin-bottom: 26px;
}

.yc-login-logo {
  height: 52px;
  width: auto;
  max-width: 220px;
  object-fit: contain;
  margin: 0 auto 14px;
  display: block;
}

.yc-login-logo-fallback {
  width: 56px;
  height: 56px;
  margin: 0 auto 14px;
  border-radius: 14px;
  background: linear-gradient(135deg, var(--yc-primary) 0%, var(--yc-accent) 100%);
  color: #ffffff;
  font-size: 20px;
  font-weight: 700;
  display: grid;
  place-items: center;
}

.yc-login-title {
  font-size: 21px;
  font-weight: 700;
  color: var(--yc-primary);
  letter-spacing: 0.2px;
}

.yc-login-subtitle {
  margin-top: 6px;
  font-size: 13px;
  color: var(--yc-text-muted);
}

.yc-login-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.yc-password-wrap {
  position: relative;
  display: flex;
  align-items: center;
}

.yc-password-input {
  padding-right: 56px;
}

.yc-password-toggle {
  position: absolute;
  right: 10px;
  border: none;
  background: transparent;
  color: var(--yc-accent);
  font-size: 12px;
  font-weight: 500;
  padding: 4px 6px;
  border-radius: 4px;
}

.yc-password-toggle:hover {
  background: var(--yc-accent-soft);
}

.yc-login-submit {
  width: 100%;
  padding: 11px 16px;
  margin-top: 4px;
  font-size: 15px;
}

.yc-spinner {
  width: 15px;
  height: 15px;
  border: 2px solid rgba(255, 255, 255, 0.35);
  border-top-color: #ffffff;
  border-radius: 50%;
  animation: yc-spin 0.7s linear infinite;
}

@keyframes yc-spin {
  to {
    transform: rotate(360deg);
  }
}

.yc-login-footer {
  margin-top: 22px;
  padding-top: 16px;
  border-top: 1px solid var(--yc-border);
  text-align: center;
  font-size: 12px;
  color: var(--yc-text-muted);
}

@media (max-width: 480px) {
  .yc-login-card {
    padding: 28px 20px 22px;
  }
}
</style>
