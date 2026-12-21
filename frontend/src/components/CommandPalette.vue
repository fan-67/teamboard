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
            placeholder="跳转页面、创建任务、切换主题…"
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
            没有找到匹配命令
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
import { useRouter } from 'vue-router'
import {
  Search, LayoutDashboard, KanbanSquare, GitPullRequestArrow, CalendarDays,
  Users, ShieldCheck, BellRing, Webhook, Zap, UserCircle, Sun, Moon, Plus,
  Gauge, Layers, FileCheck2,
} from 'lucide-vue-next'
import { useAuth } from '../stores/auth'
import { useTheme } from '../stores/theme'

const props = defineProps({ open: { type: Boolean, default: false } })
const emit = defineEmits(['close'])

const router = useRouter()
const { user } = useAuth()
const { isDark, toggleTheme } = useTheme()

const query = ref('')
const activeIndex = ref(0)
const inputRef = ref(null)

const commands = computed(() => {
  const list = [
    { id: 'go-dashboard', label: '前往 总览看板', hint: '页面', icon: LayoutDashboard, action: () => router.push('/dashboard') },
    { id: 'go-tasks', label: '前往 任务看板', hint: '页面', icon: KanbanSquare, action: () => router.push('/tasks') },
    { id: 'new-task', label: '快速新建任务', hint: '操作', icon: Plus, action: () => router.push('/tasks?create=1') },
    { id: 'go-flows', label: '前往 审批中心', hint: '页面', icon: GitPullRequestArrow, action: () => router.push('/flows') },
    { id: 'go-calendar', label: '前往 团队日历', hint: '页面', icon: CalendarDays, action: () => router.push('/calendar') },
    { id: 'go-personal', label: '前往 个人中心', hint: '页面', icon: UserCircle, action: () => router.push('/personal') },
    {
      id: 'toggle-theme',
      label: isDark.value ? '切换到 亮色模式' : '切换到 暗色模式',
      hint: '外观',
      icon: isDark.value ? Sun : Moon,
      action: () => toggleTheme(),
    },
  ]
  if (user.value?.is_admin) {
    list.splice(4, 0,
      { id: 'go-admin-overview', label: '前往 管理后台概览', hint: '管理后台', icon: Gauge, action: () => router.push('/admin/overview') },
      { id: 'go-admin-members', label: '前往 成员与权限', hint: '管理后台', icon: Users, action: () => router.push('/admin/members') },
      { id: 'go-admin-projects', label: '前往 空间管理', hint: '管理后台', icon: Layers, action: () => router.push('/admin/projects') },
      { id: 'go-admin-templates', label: '前往 审批模板', hint: '管理后台', icon: FileCheck2, action: () => router.push('/admin/templates') },
      { id: 'go-admin-automations', label: '前往 自动化规则', hint: '管理后台', icon: Zap, action: () => router.push('/admin/automations') },
      { id: 'go-admin-channels', label: '前往 通知渠道', hint: '管理后台', icon: BellRing, action: () => router.push('/admin/channels') },
      { id: 'go-admin-webhooks', label: '前往 Webhook 集成', hint: '管理后台', icon: Webhook, action: () => router.push('/admin/webhooks') },
      { id: 'go-admin-audit', label: '前往 审计日志', hint: '管理后台', icon: ShieldCheck, action: () => router.push('/admin/audit') },
    )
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
