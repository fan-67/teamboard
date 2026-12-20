<template>
  <div class="space-y-4">
    <div v-if="!hasPermission('team:manage')" class="tb-card p-10 text-center space-y-3">
      <ShieldCheck class="w-8 h-8 mx-auto opacity-40" />
      <div class="text-sm font-semibold">需要管理员权限</div>
      <p class="text-xs" style="color: var(--tb-text-muted);">审计日志仅对拥有 team:manage 权限的管理员开放。</p>
      <router-link to="/dashboard" class="tb-btn-ghost">返回总览看板</router-link>
    </div>

    <template v-else>
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <h2 class="text-base font-semibold tracking-tight">操作审计日志</h2>
          <p class="text-xs mt-0.5" style="color: var(--tb-text-muted);">记录登录、改密、成员变更、任务与审批流关键操作。</p>
        </div>
        <div class="flex items-center gap-2">
          <input v-model="keyword" type="text" placeholder="搜索动作 / 操作人 / 详情…" class="tb-input !w-60 !py-1.5" />
          <button type="button" class="tb-btn-ghost !py-1.5" @click="load">刷新</button>
        </div>
      </div>

      <div class="tb-card overflow-hidden">
        <div class="overflow-x-auto">
          <table class="w-full text-xs text-left">
            <thead class="border-b" style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-muted);">
              <tr>
                <th class="px-4 py-2.5 font-medium">时间 (UTC)</th>
                <th class="px-4 py-2.5 font-medium">操作人</th>
                <th class="px-4 py-2.5 font-medium">动作</th>
                <th class="px-4 py-2.5 font-medium">对象</th>
                <th class="px-4 py-2.5 font-medium">详情</th>
                <th class="px-4 py-2.5 font-medium">来源 IP</th>
              </tr>
            </thead>
            <tbody class="divide-y" style="border-color: var(--tb-border);">
              <tr v-if="loading">
                <td colspan="6" class="px-4 py-8 text-center" style="color: var(--tb-text-muted);">加载中…</td>
              </tr>
              <tr v-else-if="filtered.length === 0">
                <td colspan="6" class="px-4 py-8 text-center" style="color: var(--tb-text-muted);">暂无匹配的审计记录</td>
              </tr>
              <tr v-for="row in filtered" :key="row.id" class="hover:bg-[var(--tb-subtle)] transition-colors">
                <td class="px-4 py-2.5 font-mono tabular-nums whitespace-nowrap" style="color: var(--tb-text-muted);">{{ fmtTime(row.created_at) }}</td>
                <td class="px-4 py-2.5 font-medium whitespace-nowrap">{{ row.actor_name || '-' }}</td>
                <td class="px-4 py-2.5 whitespace-nowrap">
                  <span class="font-mono px-1.5 py-0.5 rounded" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">{{ row.action }}</span>
                </td>
                <td class="px-4 py-2.5 font-mono whitespace-nowrap" style="color: var(--tb-text-secondary);">{{ row.target_type }}#{{ row.target_id }}</td>
                <td class="px-4 py-2.5 max-w-xs truncate" style="color: var(--tb-text-secondary);">{{ row.detail || '-' }}</td>
                <td class="px-4 py-2.5 font-mono whitespace-nowrap" style="color: var(--tb-text-muted);">{{ row.ip || '-' }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ShieldCheck } from 'lucide-vue-next'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { hasPermission } = useAuth()
const items = ref([])
const loading = ref(false)
const keyword = ref('')

const filtered = computed(() => {
  const q = keyword.value.trim().toLowerCase()
  if (!q) return items.value
  return items.value.filter(r =>
    [r.action, r.actor_name, r.target_type, r.detail, r.ip].some(v => (v || '').toLowerCase().includes(q)),
  )
})

function fmtTime(iso) {
  if (!iso) return '-'
  return iso.replace('T', ' ').replace('Z', '')
}

async function load() {
  if (!hasPermission('team:manage')) return
  loading.value = true
  try {
    const res = await apiFetch('/audit?limit=150')
    items.value = res.items || []
  } catch {
    items.value = []
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>
