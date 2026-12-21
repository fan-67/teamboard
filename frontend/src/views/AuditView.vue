<template>
  <div class="space-y-4">
    <div v-if="!hasPermission('team:manage')" class="tb-card p-10 text-center space-y-3">
      <ShieldCheck class="w-8 h-8 mx-auto opacity-40" />
      <div class="text-sm font-semibold">{{ t('audit.noPermTitle') }}</div>
      <p class="text-xs" style="color: var(--tb-text-muted);">{{ t('audit.noPermDesc') }}</p>
      <router-link to="/dashboard" class="tb-btn-ghost">{{ t('audit.backDashboard') }}</router-link>
    </div>

    <template v-else>
      <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <h2 class="text-base font-semibold tracking-tight">{{ t('audit.title') }}</h2>
          <p class="text-xs mt-0.5" style="color: var(--tb-text-muted);">{{ t('audit.subtitle') }}</p>
        </div>
        <div class="flex items-center gap-2">
          <input v-model="keyword" type="text" :placeholder="t('audit.searchPlaceholder')" class="tb-input !w-60 !py-1.5" />
          <button type="button" class="tb-btn-ghost !py-1.5" @click="load">{{ t('audit.refresh') }}</button>
        </div>
      </div>

      <div v-if="loading" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">{{ t('audit.loading') }}</div>
      <div v-else-if="filtered.length === 0" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">{{ t('audit.empty') }}</div>
      <template v-else>
        <div class="md:hidden space-y-2.5">
          <article v-for="row in filtered" :key="row.id" class="tb-card p-4 space-y-1.5 text-xs">
            <div class="flex items-center justify-between gap-2">
              <span class="font-mono px-2 py-0.5 rounded-md font-medium" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">{{ row.action }}</span>
              <span class="font-mono tabular-nums" style="color: var(--tb-text-muted);">{{ fmtTime(row.created_at) }}</span>
            </div>
            <div class="font-medium">{{ row.actor_name || '-' }} <span class="font-mono font-normal" style="color: var(--tb-text-muted);">→ {{ row.target_type }}#{{ row.target_id }}</span></div>
            <div v-if="row.detail" class="truncate" style="color: var(--tb-text-secondary);">{{ row.detail }}</div>
          </article>
        </div>
        <div class="hidden md:block tb-card overflow-hidden">
          <div class="overflow-x-auto">
            <table class="w-full text-[13px] text-left">
              <thead class="border-b" style="background: var(--tb-subtle); border-color: var(--tb-border); color: var(--tb-text-muted);">
                <tr>
                  <th class="px-5 py-3 font-medium">{{ t('audit.table.time') }}</th>
                  <th class="px-5 py-3 font-medium">{{ t('audit.table.actor') }}</th>
                  <th class="px-5 py-3 font-medium">{{ t('audit.table.action') }}</th>
                  <th class="px-5 py-3 font-medium">{{ t('audit.table.target') }}</th>
                  <th class="px-5 py-3 font-medium">{{ t('audit.table.detail') }}</th>
                  <th class="px-5 py-3 font-medium">{{ t('audit.table.ip') }}</th>
                </tr>
              </thead>
              <tbody class="divide-y" style="border-color: var(--tb-border);">
                <tr v-for="row in filtered" :key="row.id" class="hover:bg-[var(--tb-subtle)] transition-colors">
                  <td class="px-5 py-3.5 font-mono text-xs tabular-nums whitespace-nowrap" style="color: var(--tb-text-muted);">{{ fmtTime(row.created_at) }}</td>
                  <td class="px-5 py-3.5 font-medium whitespace-nowrap">{{ row.actor_name || '-' }}</td>
                  <td class="px-5 py-3.5 whitespace-nowrap">
                    <span class="font-mono text-xs px-2 py-0.5 rounded-md" style="background: var(--tb-accent-soft); color: var(--tb-accent-text);">{{ row.action }}</span>
                  </td>
                  <td class="px-5 py-3.5 font-mono text-xs whitespace-nowrap" style="color: var(--tb-text-secondary);">{{ row.target_type }}#{{ row.target_id }}</td>
                  <td class="px-5 py-3.5 max-w-xs truncate" style="color: var(--tb-text-secondary);">{{ row.detail || '-' }}</td>
                  <td class="px-5 py-3.5 font-mono text-xs whitespace-nowrap" style="color: var(--tb-text-muted);">{{ row.ip || '-' }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </template>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { ShieldCheck } from 'lucide-vue-next'
import { apiFetch } from '../api/http'
import { useAuth } from '../stores/auth'

const { t } = useI18n()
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
