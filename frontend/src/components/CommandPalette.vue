<template>
  <Teleport to="body">
    <div
      v-if="open"
      class="fixed inset-0 z-50 flex items-start justify-center pt-[14vh] px-4 bg-black/40 backdrop-blur-[1px]"
      @mousedown.self="$emit('close')"
    >
      <div
        class="w-full max-w-lg rounded-xl border shadow-2xl overflow-hidden"
        style="background: var(--tb-surface-elevated); border-color: var(--tb-border); color: var(--tb-text);"
      >
        <div class="flex items-center gap-2.5 px-4 py-3 border-b" style="border-color: var(--tb-border);">
          <Search class="w-4 h-4 shrink-0" style="color: var(--tb-text-muted);" />
          <input
            ref="inputRef"
            v-model="query"
            type="text"
            :placeholder="t('cmd.placeholder')"
            class="w-full bg-transparent text-sm outline-none"
            @keydown.down.prevent="move(1)"
            @keydown.up.prevent="move(-1)"
            @keydown.enter.prevent="runSelected"
            @keydown.esc.prevent="$emit('close')"
          />
          <kbd class="text-[11px] font-mono px-1.5 py-0.5 rounded border shrink-0" style="color: var(--tb-text-muted); border-color: var(--tb-border);">ESC</kbd>
        </div>
        <div class="max-h-72 overflow-y-auto p-1.5">
          <div v-if="filtered.length === 0" class="py-8 text-center text-xs" style="color: var(--tb-text-muted);">
            {{ t('cmd.empty') }}
          </div>
          <button
            v-for="(item, idx) in filtered"
            :key="item.id"
            type="button"
            class="w-full flex items-center justify-between gap-3 px-3 py-2 rounded-lg text-left text-sm cursor-pointer transition-colors"
            :style="idx === activeIndex ? 'background: var(--tb-accent-soft); color: var(--tb-accent-text);' : 'color: var(--tb-text);'"
            @mouseenter="activeIndex = idx"
            @click="execute(item)"
          >
            <span class="flex items-center gap-2.5 min-w-0">
              <component :is="item.icon" class="w-4 h-4 shrink-0 opacity-75" />
              <span class="truncate">{{ item.label }}</span>
            </span>
            <span class="text-xs opacity-60 shrink-0">{{ item.hint }}</span>
          </button>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
import { ref, computed, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import {
  Search, LayoutDashboard, KanbanSquare, BarChart3, GitPullRequestArrow, CalendarDays,
  Users, ShieldCheck, BellRing, Webhook, Zap, UserCircle, Sun, Moon, Plus,
  Gauge, Layers, FileCheck2, Settings,
} from 'lucide-vue-next'
import { useAuth } from '../stores/auth'
import { useTheme } from '../stores/theme'

const props = defineProps({ open: { type: Boolean, default: false } })
const emit = defineEmits(['close'])

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const { isReviewer } = useAuth()
const { isDark, toggleTheme } = useTheme()

const query = ref('')
const activeIndex = ref(0)
const inputRef = ref(null)

const isAdminPortal = computed(() => route.path.startsWith('/admin'))

const commands = computed(() => {
  const themeCmd = {
    id: 'toggle-theme',
    label: isDark.value ? t('cmd.switchToLight') : t('cmd.switchToDark'),
    hint: t('cmd.hintTheme'),
    icon: isDark.value ? Sun : Moon,
    action: () => toggleTheme(),
  }

  if (isAdminPortal.value) {
    return [
      { id: 'go-admin-overview', label: t('cmd.goAdminOverview'), hint: t('cmd.hintAdmin'), icon: Gauge, action: () => router.push('/admin/overview') },
      { id: 'go-admin-members', label: t('cmd.goAdminMembers'), hint: t('cmd.hintAdmin'), icon: Users, action: () => router.push('/admin/members') },
      { id: 'go-admin-projects', label: t('cmd.goAdminProjects'), hint: t('cmd.hintAdmin'), icon: Layers, action: () => router.push('/admin/projects') },
      { id: 'go-admin-templates', label: t('cmd.goAdminTemplates'), hint: t('cmd.hintAdmin'), icon: FileCheck2, action: () => router.push('/admin/templates') },
      { id: 'go-admin-automations', label: t('cmd.goAdminAutomations'), hint: t('cmd.hintAdmin'), icon: Zap, action: () => router.push('/admin/automations') },
      { id: 'go-admin-channels', label: t('cmd.goAdminChannels'), hint: t('cmd.hintAdmin'), icon: BellRing, action: () => router.push('/admin/channels') },
      { id: 'go-admin-webhooks', label: t('cmd.goAdminWebhooks'), hint: t('cmd.hintAdmin'), icon: Webhook, action: () => router.push('/admin/webhooks') },
      { id: 'go-admin-audit', label: t('cmd.goAdminAudit'), hint: t('cmd.hintAdmin'), icon: ShieldCheck, action: () => router.push('/admin/audit') },
      { id: 'go-admin-settings', label: t('cmd.goAdminSettings'), hint: t('cmd.hintAdmin'), icon: Settings, action: () => router.push('/admin/settings') },
      themeCmd,
    ]
  }

  const list = [
    { id: 'go-dashboard', label: t('cmd.goDashboard'), hint: t('cmd.hintPage'), icon: LayoutDashboard, action: () => router.push('/dashboard') },
    { id: 'go-tasks', label: t('cmd.goTasks'), hint: t('cmd.hintPage'), icon: KanbanSquare, action: () => router.push('/tasks') },
    { id: 'new-task', label: t('cmd.newTask'), hint: t('cmd.hintAction'), icon: Plus, action: () => router.push('/tasks?create=1') },
    { id: 'go-flows', label: t('cmd.goFlows'), hint: t('cmd.hintPage'), icon: GitPullRequestArrow, action: () => router.push('/flows') },
    { id: 'go-calendar', label: t('cmd.goCalendar'), hint: t('cmd.hintPage'), icon: CalendarDays, action: () => router.push('/calendar') },
    { id: 'go-personal', label: t('cmd.goPersonal'), hint: t('cmd.hintPage'), icon: UserCircle, action: () => router.push('/personal') },
    themeCmd,
  ]
  if (isReviewer.value) {
    list.splice(2, 0, {
      id: 'go-progress',
      label: t('cmd.goProgress'),
      hint: t('cmd.hintPage'),
      icon: BarChart3,
      action: () => router.push('/progress'),
    })
  }
  return list
})

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return commands.value
  return commands.value.filter(c => c.label.toLowerCase().includes(q) || c.hint.toLowerCase().includes(q))
})

watch(() => props.open, async (val) => {
  if (val) {
    query.value = ''
    activeIndex.value = 0
    await nextTick()
    inputRef.value?.focus()
  }
})
watch(filtered, () => { activeIndex.value = 0 })

function move(delta) {
  const len = filtered.value.length
  if (!len) return
  activeIndex.value = (activeIndex.value + delta + len) % len
}
function execute(item) {
  item.action()
  emit('close')
}
function runSelected() {
  const item = filtered.value[activeIndex.value]
  if (item) execute(item)
}
</script>
