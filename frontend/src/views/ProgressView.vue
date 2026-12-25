<template>
  <div class="space-y-6">
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <div class="space-y-1">
        <h2 class="text-xl font-semibold tracking-tight">{{ t('progress.pageTitle') }}</h2>
        <p class="text-xs" style="color: var(--tb-text-muted);">{{ t('progress.pageSubtitle') }}</p>
      </div>
      <router-link to="/tasks?create=1" class="tb-btn-primary shrink-0 self-start sm:self-auto">
        <Plus class="w-4 h-4" />{{ t('progress.newTaskBtn') }}
      </router-link>
    </div>

    <ProgressOverviewPanel :project-id="activeProjectId" :admin-mode="false" />
  </div>
</template>

<script setup>
import { useI18n } from 'vue-i18n'
import { Plus } from 'lucide-vue-next'
import ProgressOverviewPanel from '../components/ProgressOverviewPanel.vue'
import { useProjects } from '../stores/projects'

const { t } = useI18n()
const { activeProjectId } = useProjects()
</script>
