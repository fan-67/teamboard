<template>
  <div class="space-y-4">
    <div v-if="!hasPermission('team:manage')" class="tb-card p-10 text-center space-y-3">
      <Webhook class="w-8 h-8 mx-auto opacity-40" />
      <div class="text-sm font-semibold">需要管理员权限</div>
      <p class="text-xs" style="color: var(--tb-text-muted);">Webhook 集成管理仅对拥有 team:manage 权限的管理员开放。</p>
      <router-link to="/dashboard" class="tb-btn-ghost">返回总览看板</router-link>
    </div>

    <template v-else>
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <h2 class="text-base font-semibold tracking-tight">Webhook 集成</h2>
          <p class="text-xs mt-0.5" style="color: var(--tb-text-muted);">
            将任务、评论、审批流与项目空间事件实时推送至外部 HTTP 接口，支持 HMAC-SHA256 签名验证。
          </p>
        </div>
        <button type="button" class="tb-btn-primary shrink-0" @click="openCreate">
          <Plus class="w-4 h-4" />新建 Webhook
        </button>
      </div>

      <div v-if="loading" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">加载中…</div>
      <div v-else-if="webhooks.length === 0" class="tb-card py-12 text-center space-y-2.5">
        <Webhook class="w-8 h-8 mx-auto opacity-35" />
        <div class="text-sm font-medium">尚未配置 Webhook</div>
        <p class="text-xs" style="color: var(--tb-text-muted);">点击右上角「新建 Webhook」添加外部事件接收端点。</p>
      </div>

      <div v-else class="grid grid-cols-1 gap-3.5">
        <article
          v-for="wh in webhooks"
          :key="wh.id"
          class="tb-card p-4 sm:p-5 space-y-3.5 transition-colors"
        >
          <div class="flex flex-col sm:flex-row sm:items-start justify-between gap-3">
            <div class="min-w-0 space-y-1.5">
              <div class="flex flex-wrap items-center gap-2">
                <h3 class="text-[15px] font-semibold truncate">{{ wh.name }}</h3>
                <span
                  class="text-[11px] px-2 py-0.5 rounded-full font-medium"
                  :style="wh.is_active
                    ? 'background: var(--tb-success-soft); color: var(--tb-success);'
                    : 'background: var(--tb-subtle); color: var(--tb-text-muted);'"
                >{{ wh.is_active ? '已启用' : '已停用' }}</span>
                <span
                  class="inline-flex items-center gap-1 text-[11px] px-2 py-0.5 rounded-full font-medium"
                  :style="wh.has_secret
                    ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text);'
                    : 'background: var(--tb-subtle); color: var(--tb-text-muted);'"
                >
                  <ShieldCheck v-if="wh.has_secret" class="w-3 h-3" />
                  <Shield v-else class="w-3 h-3" />
                  {{ wh.has_secret ? '已配置签名' : '未签名' }}
                </span>
              </div>

              <div class="text-xs font-mono truncate" style="color: var(--tb-text-secondary);" :title="wh.url">
                {{ maskUrl(wh.url) }}
              </div>
            </div>

            <div class="flex flex-wrap items-center gap-2 shrink-0">
              <button
                type="button"
                class="tb-btn-ghost !py-1.5 !px-3 text-xs"
                :disabled="testingId === wh.id"
                @click="testWebhook(wh)"
              >
                <Send class="w-3.5 h-3.5" />
                {{ testingId === wh.id ? '发送中…' : '测试发送' }}
              </button>
              <button
                type="button"
                class="tb-btn-ghost !py-1.5 !px-2.5 text-xs"
                @click="toggleActive(wh)"
              >
                {{ wh.is_active ? '停用' : '启用' }}
              </button>
              <button
                type="button"
                class="tb-btn-ghost !py-1.5 !px-2.5 text-xs"
                @click="openEdit(wh)"
              >
                <Pencil class="w-3.5 h-3.5" />编辑
              </button>
              <button
                type="button"
                class="tb-btn-danger !py-1.5 !px-2.5 text-xs"
                @click="removeWebhook(wh)"
              >
                <Trash2 class="w-3.5 h-3.5" />删除
              </button>
            </div>
          </div>

          <!-- Subscribed events -->
          <div class="flex flex-wrap items-center gap-1.5">
            <span class="text-[11px] mr-1" style="color: var(--tb-text-muted);">订阅事件：</span>
            <span
              v-for="ev in (wh.events?.length ? wh.events : ['*'])"
              :key="ev"
              class="text-[11px] font-mono px-2 py-0.5 rounded-md border"
              style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-secondary);"
            >{{ eventLabel(ev) }}</span>
          </div>

          <!-- Last delivery status -->
          <div
            class="flex flex-wrap items-center justify-between gap-2 pt-2.5 border-t text-xs"
            style="border-color: var(--tb-border); color: var(--tb-text-muted);"
          >
            <div class="flex items-center gap-2 min-w-0">
              <span>最近投递：</span>
              <span
                v-if="wh.last_status"
                class="font-mono px-1.5 py-0.5 rounded text-[11px]"
                :style="deliveryStyle(wh.last_status)"
              >{{ wh.last_status }}</span>
              <span v-else>尚未触发</span>
              <span v-if="wh.last_error" class="truncate" style="color: var(--tb-danger);" :title="wh.last_error">
                {{ wh.last_error }}
              </span>
            </div>
            <span v-if="wh.last_triggered_at" class="font-mono text-[11px] tabular-nums">
              {{ fmtTime(wh.last_triggered_at) }}
            </span>
          </div>
        </article>
      </div>

      <!-- Create / Edit Drawer -->
      <SlideDrawer
        :open="drawerOpen"
        subtitle="WEBHOOK 集成"
        :title="editingId ? '编辑 Webhook' : '新建 Webhook'"
        @close="drawerOpen = false"
      >
        <form class="space-y-4" @submit.prevent="saveWebhook">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">名称 *</label>
            <input v-model="form.name" type="text" class="tb-input" placeholder="如：飞书通知机器人" maxlength="60" required />
          </div>

          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">接收地址 (URL) *</label>
            <input v-model="form.url" type="url" class="tb-input font-mono text-xs" placeholder="https://example.com/webhook" required />
          </div>

          <div class="space-y-1">
            <div class="flex items-center justify-between">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">签名密钥 (HMAC Secret)</label>
              <button
                v-if="editingId && editingHasSecret && !form.clearSecret"
                type="button"
                class="text-[11px] underline cursor-pointer"
                style="color: var(--tb-danger);"
                @click="form.clearSecret = true; form.secret = ''"
              >清除已有密钥</button>
            </div>
            <input
              v-model="form.secret"
              type="password"
              class="tb-input font-mono text-xs"
              :disabled="form.clearSecret"
              :placeholder="editingId && editingHasSecret
                ? (form.clearSecret ? '保存后将移除签名密钥' : '留空保持原有密钥不变')
                : '可选，用于生成 X-TeamBoard-Signature 请求头'"
            />
          </div>

          <div class="space-y-2">
            <label class="text-xs font-medium block" style="color: var(--tb-text-secondary);">订阅事件</label>
            <div class="flex flex-wrap gap-1.5">
              <button
                v-for="ev in EVENT_OPTIONS"
                :key="ev.value"
                type="button"
                class="px-2.5 py-1.5 rounded-lg border text-xs cursor-pointer transition-colors"
                :style="isEventSelected(ev.value)
                  ? 'background: var(--tb-accent-soft); border-color: var(--tb-accent); color: var(--tb-accent-text); font-weight: 500;'
                  : 'background: var(--tb-surface); border-color: var(--tb-border); color: var(--tb-text-secondary);'"
                @click="toggleEvent(ev.value)"
              >
                <span class="font-mono">{{ ev.value }}</span>
                <span class="ml-1 opacity-75">{{ ev.label }}</span>
              </button>
            </div>
          </div>

          <label class="flex items-center justify-between p-3 rounded-xl border cursor-pointer" style="border-color: var(--tb-border); background: var(--tb-subtle);">
            <div>
              <div class="text-xs font-medium">启用状态</div>
              <div class="text-[11px]" style="color: var(--tb-text-muted);">关闭后将暂停向该地址推送事件</div>
            </div>
            <input v-model="form.is_active" type="checkbox" class="w-4 h-4 accent-indigo-600" />
          </label>

          <p v-if="formErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ formErr }}</p>
        </form>

        <template #footer>
          <button type="button" class="tb-btn-ghost" @click="drawerOpen = false">取消</button>
          <button type="button" class="tb-btn-primary" :disabled="saving" @click="saveWebhook">
            {{ saving ? '保存中…' : (editingId ? '保存修改' : '创建 Webhook') }}
          </button>
        </template>
      </SlideDrawer>
    </template>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { Webhook, Plus, Send, Pencil, Trash2, Shield, ShieldCheck } from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { hasPermission, showToast } = useAuth()

const EVENT_OPTIONS = [
  { value: '*', label: '全部事件' },
  { value: 'task.created', label: '任务创建' },
  { value: 'task.updated', label: '任务更新' },
  { value: 'task.commented', label: '任务评论' },
  { value: 'flow.created', label: '发起审批' },
  { value: 'flow.approved', label: '审批通过' },
  { value: 'flow.rejected', label: '审批驳回' },
  { value: 'project.created', label: '空间创建' },
]

const webhooks = ref([])
const loading = ref(false)
const testingId = ref(null)

const drawerOpen = ref(false)
const editingId = ref(null)
const editingHasSecret = ref(false)
const saving = ref(false)
const formErr = ref('')
const form = reactive({
  name: '',
  url: '',
  secret: '',
  clearSecret: false,
  events: ['*'],
  is_active: true,
})

function maskUrl(raw) {
  if (!raw) return '-'
  try {
    const u = new URL(raw)
    const path = u.pathname || ''
    if (path.length <= 10) return `${u.origin}${path}`
    return `${u.origin}${path.slice(0, 6)}••••${path.slice(-4)}`
  } catch {
    if (raw.length <= 24) return raw
    return `${raw.slice(0, 14)}••••${raw.slice(-6)}`
  }
}

function eventLabel(ev) {
  if (ev === '*') return '* (全部)'
  return ev
}

function deliveryStyle(status) {
  const s = String(status || '').toLowerCase()
  if (s.startsWith('2') || s === 'ok' || s === 'success') {
    return 'background: var(--tb-success-soft); color: var(--tb-success);'
  }
  return 'background: var(--tb-danger-soft); color: var(--tb-danger);'
}

function fmtTime(iso) {
  if (!iso) return ''
  return iso.replace('T', ' ').replace('Z', '')
}

function isEventSelected(val) {
  return form.events.includes(val)
}

function toggleEvent(val) {
  if (val === '*') {
    form.events = ['*']
    return
  }
  const next = form.events.filter((e) => e !== '*')
  const idx = next.indexOf(val)
  if (idx >= 0) next.splice(idx, 1)
  else next.push(val)
  form.events = next.length > 0 ? next : ['*']
}

async function load() {
  if (!hasPermission('team:manage')) return
  loading.value = true
  try {
    const res = await apiFetch('/webhooks')
    webhooks.value = res.items || []
  } catch (err) {
    showToast(err.message || '加载 Webhook 失败', 'error')
  } finally {
    loading.value = false
  }
}

function openCreate() {
  editingId.value = null
  editingHasSecret.value = false
  formErr.value = ''
  Object.assign(form, {
    name: '',
    url: '',
    secret: '',
    clearSecret: false,
    events: ['*'],
    is_active: true,
  })
  drawerOpen.value = true
}

function openEdit(wh) {
  editingId.value = wh.id
  editingHasSecret.value = Boolean(wh.has_secret)
  formErr.value = ''
  Object.assign(form, {
    name: wh.name || '',
    url: wh.url || '',
    secret: '',
    clearSecret: false,
    events: Array.isArray(wh.events) && wh.events.length ? [...wh.events] : ['*'],
    is_active: Boolean(wh.is_active),
  })
  drawerOpen.value = true
}

async function saveWebhook() {
  formErr.value = ''
  if (!form.name.trim() || !form.url.trim()) {
    formErr.value = '名称和接收地址不能为空'
    return
  }
  saving.value = true
  try {
    const payload = {
      name: form.name.trim(),
      url: form.url.trim(),
      events: form.events.length ? form.events : ['*'],
      is_active: form.is_active,
    }
    if (!editingId.value) {
      if (form.secret.trim()) payload.secret = form.secret.trim()
      const created = await apiFetch('/webhooks', { method: 'POST', body: payload })
      webhooks.value.unshift(created)
      showToast('Webhook 已创建', 'success')
    } else {
      if (form.clearSecret) {
        payload.secret = ''
      } else if (form.secret.trim()) {
        payload.secret = form.secret.trim()
      }
      const updated = await apiFetch(`/webhooks/${editingId.value}`, { method: 'PUT', body: payload })
      webhooks.value = webhooks.value.map((w) => (w.id === updated.id ? updated : w))
      showToast('Webhook 已更新', 'success')
    }
    drawerOpen.value = false
  } catch (err) {
    formErr.value = err.message || '保存失败'
  } finally {
    saving.value = false
  }
}

async function toggleActive(wh) {
  try {
    const updated = await apiFetch(`/webhooks/${wh.id}`, {
      method: 'PUT',
      body: { is_active: !wh.is_active },
    })
    webhooks.value = webhooks.value.map((w) => (w.id === updated.id ? updated : w))
    showToast(updated.is_active ? '已启用 Webhook' : '已停用 Webhook', 'success')
  } catch (err) {
    showToast(err.message || '操作失败', 'error')
  }
}

async function testWebhook(wh) {
  testingId.value = wh.id
  try {
    const res = await apiFetch(`/webhooks/${wh.id}/test`, { method: 'POST' })
    if (res?.webhook) {
      webhooks.value = webhooks.value.map((w) => (w.id === res.webhook.id ? res.webhook : w))
    }
    if (res?.ok) {
      showToast(`测试推送成功（${res.status || '200'}）`, 'success')
    } else {
      showToast(`测试推送失败：${res?.error || res?.status || '未知错误'}`, 'error')
    }
  } catch (err) {
    showToast(err.message || '测试发送失败', 'error')
  } finally {
    testingId.value = null
  }
}

async function removeWebhook(wh) {
  if (!confirm(`确定删除 Webhook「${wh.name}」吗？`)) return
  try {
    await apiFetch(`/webhooks/${wh.id}`, { method: 'DELETE' })
    webhooks.value = webhooks.value.filter((w) => w.id !== wh.id)
    showToast('Webhook 已删除', 'success')
  } catch (err) {
    showToast(err.message || '删除失败', 'error')
  }
}

onMounted(load)
</script>
