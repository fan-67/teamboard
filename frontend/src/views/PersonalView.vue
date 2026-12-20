<template>
  <div class="yc-personal">
    <!-- User Profile Card -->
    <section class="yc-card">
      <div class="yc-card-header">
        <h2 class="yc-card-title">个人资料</h2>
        <span v-if="user?.is_admin" class="yc-badge yc-badge-info">系统管理员</span>
      </div>
      <div class="yc-card-body">
        <div class="yc-profile-hero">
          <div class="yc-profile-avatar">{{ avatarText }}</div>
          <div class="yc-profile-summary">
            <div class="yc-profile-name-row">
              <h3 class="yc-profile-name">{{ user?.name || '未设置姓名' }}</h3>
              <span class="yc-badge yc-badge-neutral">{{ user?.role || '成员' }}</span>
            </div>
            <p class="yc-profile-sub">
              {{ user?.team_role || '团队成员' }} · 账号 {{ user?.username || '-' }}
            </p>
          </div>
        </div>

        <dl class="yc-profile-grid">
          <div v-for="field in profileFields" :key="field.label" class="yc-profile-field">
            <dt class="yc-field-label">{{ field.label }}</dt>
            <dd class="yc-field-value">{{ field.value || '未填写' }}</dd>
          </div>
        </dl>
      </div>
    </section>

    <!-- Self-service Change Password Card -->
    <section class="yc-card">
      <div class="yc-card-header">
        <h2 class="yc-card-title">修改登录密码</h2>
        <span class="yc-pwd-hint">建议定期更新密码以保障账号安全</span>
      </div>
      <div class="yc-card-body">
        <form class="yc-pwd-form" @submit.prevent="handleSubmit">
          <div v-if="formError" class="yc-alert yc-alert-error" role="alert">
            {{ formError }}
          </div>
          <div v-if="formSuccess" class="yc-alert yc-alert-success" role="status">
            {{ formSuccess }}
          </div>

          <div class="yc-form-group">
            <label class="yc-label" for="personal-old-pwd">原密码</label>
            <input
              id="personal-old-pwd"
              v-model="form.oldPassword"
              type="password"
              class="yc-input"
              autocomplete="current-password"
              placeholder="请输入当前密码"
              :disabled="submitting"
              required
            />
          </div>

          <div class="yc-form-group">
            <label class="yc-label" for="personal-new-pwd">新密码</label>
            <input
              id="personal-new-pwd"
              v-model="form.newPassword"
              type="password"
              class="yc-input"
              autocomplete="new-password"
              placeholder="至少 6 位，且不能与原密码或初始密码相同"
              :disabled="submitting"
              required
            />
          </div>

          <div class="yc-form-group">
            <label class="yc-label" for="personal-confirm-pwd">确认新密码</label>
            <input
              id="personal-confirm-pwd"
              v-model="form.confirmPassword"
              type="password"
              class="yc-input"
              autocomplete="new-password"
              placeholder="请再次输入新密码"
              :disabled="submitting"
              required
            />
          </div>

          <div class="yc-pwd-actions">
            <button
              type="submit"
              class="yc-btn yc-btn-primary"
              :disabled="submitting"
            >
              {{ submitting ? '提交中...' : '保存新密码' }}
            </button>
          </div>
        </form>
      </div>
    </section>
  </div>
</template>

<script setup>
import { computed, reactive, ref } from 'vue'
import { useAuth } from '../stores/auth'

const { user, changePassword, showToast } = useAuth()

const submitting = ref(false)
const formError = ref('')
const formSuccess = ref('')

const form = reactive({
  oldPassword: '',
  newPassword: '',
  confirmPassword: '',
})

const avatarText = computed(() => {
  const u = user.value
  if (!u) return 'U'
  if (u.initials) return u.initials
  if (u.name) return u.name.slice(0, 1)
  if (u.username) return u.username.slice(0, 1).toUpperCase()
  return 'U'
})

const profileFields = computed(() => {
  const u = user.value || {}
  return [
    { label: '姓名', value: u.name },
    { label: '账号', value: u.username },
    { label: '系统角色', value: u.role },
    { label: '团队分工', value: u.team_role },
    { label: '学院', value: u.college },
    { label: '学号', value: u.student_id },
    { label: '加入时间', value: u.joined_at },
  ]
})

async function handleSubmit() {
  formError.value = ''
  formSuccess.value = ''

  const { oldPassword, newPassword, confirmPassword } = form
  if (!oldPassword || !newPassword || !confirmPassword) {
    formError.value = '请完整填写原密码与新密码'
    return
  }
  if (newPassword.length < 6) {
    formError.value = '新密码长度不能少于 6 位'
    return
  }
  if (newPassword === oldPassword) {
    formError.value = '新密码不能与原密码相同'
    return
  }
  if (newPassword !== confirmPassword) {
    formError.value = '两次输入的新密码不一致'
    return
  }

  submitting.value = true
  try {
    const res = await changePassword(oldPassword, newPassword)
    form.oldPassword = ''
    form.newPassword = ''
    form.confirmPassword = ''
    const msg = res?.message || '密码修改成功'
    formSuccess.value = msg
    showToast(msg, 'success')
  } catch (err) {
    formError.value = err?.message || '密码修改失败，请重试'
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.yc-personal {
  display: grid;
  grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr);
  gap: 20px;
  align-items: start;
}

.yc-profile-hero {
  display: flex;
  align-items: center;
  gap: 16px;
  padding-bottom: 20px;
  margin-bottom: 20px;
  border-bottom: 1px solid var(--yc-border);
}

.yc-profile-avatar {
  width: 60px;
  height: 60px;
  border-radius: 16px;
  background: linear-gradient(135deg, var(--yc-primary) 0%, var(--yc-accent) 100%);
  color: #ffffff;
  font-size: 22px;
  font-weight: 700;
  display: grid;
  place-items: center;
  flex-shrink: 0;
}

.yc-profile-name-row {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
}

.yc-profile-name {
  font-size: 19px;
  font-weight: 700;
  color: var(--yc-primary);
}

.yc-profile-sub {
  margin-top: 4px;
  font-size: 13px;
  color: var(--yc-text-muted);
}

.yc-profile-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
  margin: 0;
}

.yc-profile-field {
  padding: 12px 14px;
  border-radius: var(--yc-radius-sm);
  background: var(--yc-surface-subtle);
  border: 1px solid var(--yc-border);
}

.yc-field-label {
  font-size: 12px;
  color: var(--yc-text-muted);
}

.yc-field-value {
  margin: 4px 0 0;
  font-size: 14px;
  font-weight: 600;
  color: var(--yc-text);
  word-break: break-word;
}

.yc-pwd-hint {
  font-size: 12px;
  color: var(--yc-text-muted);
}

.yc-pwd-form {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.yc-pwd-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 4px;
}

@media (max-width: 960px) {
  .yc-personal {
    grid-template-columns: 1fr;
  }
}

@media (max-width: 520px) {
  .yc-profile-grid {
    grid-template-columns: 1fr;
  }
}
</style>
