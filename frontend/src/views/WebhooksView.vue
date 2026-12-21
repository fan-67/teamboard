<template>
  <div class="space-y-4">
    <div v-if="!hasPermission('team:manage')" class="tb-card p-10 text-center space-y-3">
      <Webhook class="w-8 h-8 mx-auto opacity-40" />
      <div class="text-sm font-semibold">{{ t('webhooks.noPermTitle') }}</div>
      <p class="text-xs" style="color: var(--tb-text-muted);">{{ t('webhooks.noPermDesc') }}</p>
      <router-link to="/dashboard" class="tb-btn-ghost">{{ t('webhooks.backDashboard') }}</router-link>
    </div>

    <template v-else>
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <h2 class="text-base font-semibold tracking-tight">{{ t('webhooks.title') }}</h2>
          <p class="text-xs mt-0.5" style="color: var(--tb-text-muted);">
            {{ t('webhooks.subtitle') }}
          </p>
        </div>
        <button type="button" class="tb-btn-primary shrink-0" @click="openCreate">
          <Plus class="w-4 h-4" />{{ t('webhooks.createBtn') }}
        </button>
      </div>

      <div v-if="loading" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">{{ t('webhooks.loading') }}</div>
      <div v-else-if="webhooks.length === 0" class="tb-card py-12 text-center space-y-2.5">
        <Webhook class="w-8 h-8 mx-auto opacity-35" />
        <div class="text-sm font-medium">{{ t('webhooks.emptyTitle') }}</div>
        <p class="text-xs" style="color: var(--tb-text-muted);">{{ t('webhooks.emptyDesc') }}</p>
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
                >{{ wh.is_active ? t('webhooks.activeBadge') : t('webhooks.inactiveBadge') }}</span>
                <span
                  class="inline-flex items-center gap-1 text-[11px] px-2 py-0.5 rounded-full font-medium"
                  :style="wh.has_secret
                    ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text);'
                    : 'background: var(--tb-subtle); color: var(--tb-text-muted);'"
                >
                  <ShieldCheck v-if="wh.has_secret" class="w-3 h-3" />
                  <Shield v-else class="w-3 h-3" />
                  {{ wh.has_secret ? t('webhooks.signedBadge') : t('webhooks.unsignedBadge') }}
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
                {{ testingId === wh.id ? t('webhooks.sending') : t('webhooks.testSend') }}
              </button>
              <button
                type="button"
                class="tb-btn-ghost !py-1.5 !px-2.5 text-xs"
                @click="toggleActive(wh)"
              >
                {{ wh.is_active ? t('webhooks.disable') : t('webhooks.enable') }}
              </button>
              <button
                type="button"
                class="tb-btn-ghost !py-1.5 !px-2.5 text-xs"
                @click="openEdit(wh)"
              >
                <Pencil class="w-3.5 h-3.5" />{{ t('webhooks.edit') }}
              </button>
              <button
                type="button"
                class="tb-btn-danger !py-1.5 !px-2.5 text-xs"
                @click="removeWebhook(wh)"
              >
                <Trash2 class="w-3.5 h-3.5" />{{ t('webhooks.delete') }}
              </button>
            </div>
          </div>

          <!-- Subscribed events -->
          <div class="flex flex-wrap items-center gap-1.5">
            <span class="text-[11px] mr-1" style="color: var(--tb-text-muted);">{{ t('webhooks.eventsPrefix') }}</span>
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
              <span>{{ t('webhooks.lastDelivery') }}</span>
              <span
                v-if="wh.last_status"
                class="font-mono px-1.5 py-0.5 rounded text-[11px]"
                :style="deliveryStyle(wh.last_status)"
              >{{ wh.last_status }}</span>
              <span v-else>{{ t('webhooks.neverTriggered') }}</span>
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
        :subtitle="t('webhooks.drawer.subtitle')"
        :title="editingId ? t('webhooks.drawer.editTitle') : t('webhooks.drawer.createTitle')"
        @close="drawerOpen = false"
      >
        <form class="space-y-4" @submit.prevent="saveWebhook">
          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('webhooks.drawer.nameLabel') }}</label>
            <input v-model="form.name" type="text" class="tb-input" :placeholder="t('webhooks.drawer.namePlaceholder')" maxlength="60" required />
          </div>

          <div class="space-y-1">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('webhooks.drawer.urlLabel') }}</label>
            <input v-model="form.url" type="url" class="tb-input font-mono text-xs" placeholder="https://example.com/webhook" required />
          </div>

          <div class="space-y-1">
            <div class="flex items-center justify-between">
              <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('webhooks.drawer.secretLabel') }}</label>
              <button
                v-if="editingId && editingHasSecret && !form.clearSecret"
                type="button"
                class="text-[11px] underline cursor-pointer"
                style="color: var(--tb-danger);"
                @click="form.clearSecret = true; form.secret = ''"
              >{{ t('webhooks.drawer.clearSecret') }}</button>
            </div>
            <input
              v-model="form.secret"
              type="password"
              class="tb-input font-mono text-xs"
              :disabled="form.clearSecret"
              :placeholder="editingId && editingHasSecret
                ? (form.clearSecret ? t('webhooks.drawer.secretPlaceholderClear') : t('webhooks.drawer.secretPlaceholderKeep'))
                : t('webhooks.drawer.secretPlaceholderNew')"
            />
          </div>

          <div class="space-y-2">
            <label class="text-xs font-medium block" style="color: var(--tb-text-secondary);">{{ t('webhooks.drawer.eventsLabel') }}</label>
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
              <div class="text-xs font-medium">{{ t('webhooks.drawer.enableTitle') }}</div>
              <div class="text-[11px]" style="color: var(--tb-text-muted);">{{ t('webhooks.drawer.enableDesc') }}</div>
            </div>
            <input v-model="form.is_active" type="checkbox" class="w-4 h-4 accent-indigo-600" />
          </label>

          <p v-if="formErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">{{ formErr }}</p>
        </form>

        <template #footer>
          <button type="button" class="tb-btn-ghost" @click="drawerOpen = false">{{ t('webhooks.drawer.cancel') }}</button>
          <button type="button" class="tb-btn-primary" :disabled="saving" @click="saveWebhook">
            {{ saving ? t('webhooks.drawer.saving') : (editingId ? t('webhooks.drawer.saveEdit') : t('webhooks.drawer.saveCreate')) }}
          </button>
        </template>
      </SlideDrawer>
    </template>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Webhook, Plus, Send, Pencil, Trash2, Shield, ShieldCheck } from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { t } = useI18n()
const { hasPermission, showToast } = useAuth()

const EVENT_OPTIONS = computed(() => [
  { value: '*', label: t('webhooks.events.all') },
  { value: 'task.created', label: t('webhooks.events.task_created') },
  { value: 'task.updated', label: t('webhooks.events.task_updated') },
  { value: 'task.commented', label: t('webhooks.events.task_commented') },
  { value: 'flow.created', label: t('webhooks.events.flow_created') },
  { value: 'flow.approved', label: t('webhooks.events.flow_approved') },
  { value: 'flow.rejected', label: t('webhooks.events.flow_rejected') },
  { value: 'project.created', label: t('webhooks.events.project_created') },
])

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
  if (ev === '*') return t('webhooks.allEventsTag')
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
    showToast(err.message || t('webhooks.errors.loadFailed'), 'error')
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
    formErr.value = t('webhooks.errors.required')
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
      showToast(t('webhooks.toasts.created'), 'success')
    } else {
      if (form.clearSecret) {
        payload.secret = ''
      } else if (form.secret.trim()) {
        payload.secret = form.secret.trim()
      }
      const updated = await apiFetch(`/webhooks/${editingId.value}`, { method: 'PUT', body: payload })
      webhooks.value = webhooks.value.map((w) => (w.id === updated.id ? updated : w))
      showToast(t('webhooks.toasts.updated'), 'success')
    }
    drawerOpen.value = false
  } catch (err) {
    formErr.value = err.message || t('webhooks.errors.saveFailed')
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
    showToast(updated.is_active ? t('webhooks.toasts.enabled') : t('webhooks.toasts.disabled'), 'success')
  } catch (err) {
    showToast(err.message || t('webhooks.errors.opFailed'), 'error')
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
      showToast(t('webhooks.toasts.testSuccess', { status: res.status || '200' }), 'success')
    } else {
      showToast(t('webhooks.toasts.testFailed', { error: res?.error || res?.status || t('webhooks.errors.unknownError') }), 'error')
    }
  } catch (err) {
    showToast(err.message || t('webhooks.errors.testFailed'), 'error')
  } finally {
    testingId.value = null
  }
}

async function removeWebhook(wh) {
  if (!confirm(t('webhooks.deleteConfirm', { name: wh.name }))) return
  try {
    await apiFetch(`/webhooks/${wh.id}`, { method: 'DELETE' })
    webhooks.value = webhooks.value.filter((w) => w.id !== wh.id)
    showToast(t('webhooks.toasts.deleted'), 'success')
  } catch (err) {
    showToast(err.message || t('webhooks.errors.deleteFailed'), 'error')
  }
}

onMounted(load)
</script>
