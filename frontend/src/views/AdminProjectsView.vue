<template>
  <div class="space-y-4">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <div>
        <h2 class="text-base font-semibold tracking-tight">{{ t('projects.title') }}</h2>
        <p class="text-xs mt-0.5" style="color: var(--tb-text-muted);">
          {{ t('projects.subtitle', { count: projects.length }) }}
        </p>
      </div>
      <button type="button" class="tb-btn-primary shrink-0 self-start sm:self-center" @click="openCreate">
        <Plus class="w-4 h-4" />{{ t('projects.createBtn') }}
      </button>
    </div>

    <div v-if="loading && projects.length === 0" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">
      {{ t('projects.loading') }}
    </div>
    <div v-else-if="projects.length === 0" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">
      {{ t('projects.empty') }}
    </div>
    <div v-else class="grid grid-cols-1 md:grid-cols-2 gap-3.5">
      <article
        v-for="p in projects"
        :key="p.id"
        class="tb-card p-4 sm:p-5 flex flex-col justify-between gap-4 transition-opacity"
        :class="p.is_archived ? 'opacity-75' : ''"
      >
        <div class="flex items-start justify-between gap-3">
          <div class="flex items-start gap-3 min-w-0">
            <span
              class="w-3 h-3 rounded-full shrink-0 mt-1.5"
              :style="`background: ${projectColorHex(p.color)};`"
            />
            <div class="min-w-0 space-y-1">
              <div class="flex items-center gap-2 flex-wrap">
                <h3 class="text-[15px] font-semibold truncate">{{ p.name }}</h3>
                <span
                  class="text-[11px] font-mono px-2 py-0.5 rounded-md shrink-0"
                  style="background: var(--tb-subtle); color: var(--tb-text-secondary);"
                >{{ p.key_code }}</span>
                <span
                  v-if="p.id === 1"
                  class="text-[11px] px-2 py-0.5 rounded-full font-medium shrink-0"
                  style="background: var(--tb-accent-soft); color: var(--tb-accent-text);"
                >{{ t('projects.defaultBadge') }}</span>
                <span
                  v-if="p.is_archived"
                  class="text-[11px] px-2 py-0.5 rounded-full font-medium shrink-0"
                  style="background: var(--tb-subtle); color: var(--tb-text-muted);"
                >{{ t('projects.archivedBadge') }}</span>
              </div>
              <p class="text-xs leading-relaxed" style="color: var(--tb-text-muted);">
                {{ p.description || t('projects.noDesc') }}
              </p>
            </div>
          </div>
        </div>

        <div class="flex items-center justify-end gap-2 pt-3 border-t" style="border-color: var(--tb-border);">
          <button
            type="button"
            class="tb-btn-ghost !py-1.5 !px-3 text-xs"
            @click="openEdit(p)"
          >
            <Pencil class="w-3.5 h-3.5" />{{ t('projects.edit') }}
          </button>
          <button
            v-if="p.id !== 1"
            type="button"
            class="tb-btn-ghost !py-1.5 !px-3 text-xs"
            @click="toggleArchive(p)"
          >
            <Archive class="w-3.5 h-3.5" />{{ p.is_archived ? t('projects.unarchive') : t('projects.archive') }}
          </button>
          <button
            v-if="p.id !== 1"
            type="button"
            class="tb-btn-danger !py-1.5 !px-3 text-xs"
            @click="removeSpace(p)"
          >
            <Trash2 class="w-3.5 h-3.5" />{{ t('projects.delete') }}
          </button>
        </div>
      </article>
    </div>

    <!-- Create / Edit Space SlideDrawer -->
    <SlideDrawer
      :open="drawerOpen"
      :subtitle="editingId ? `SPACE-${editingId}` : t('projects.drawer.newSubtitle')"
      :title="editingId ? t('projects.drawer.editTitle') : t('projects.drawer.createTitle')"
      @close="drawerOpen = false"
    >
      <form class="space-y-4" @submit.prevent="saveSpace">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
              {{ t('projects.drawer.name') }} <span style="color: var(--tb-danger);">*</span>
            </label>
            <input
              v-model="form.name"
              type="text"
              class="tb-input"
              :placeholder="t('projects.drawer.namePlaceholder')"
              maxlength="60"
              required
            />
          </div>
          <div class="space-y-1.5">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
              {{ t('projects.drawer.keyCode') }} <span style="color: var(--tb-danger);">*</span>
            </label>
            <input
              v-model="form.key_code"
              type="text"
              class="tb-input font-mono uppercase"
              :placeholder="t('projects.drawer.keyCodePlaceholder')"
              maxlength="16"
              required
            />
          </div>
        </div>

        <div class="space-y-1.5">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('projects.drawer.description') }}</label>
          <textarea
            v-model="form.description"
            rows="3"
            class="tb-input resize-none"
            :placeholder="t('projects.drawer.descPlaceholder')"
          />
        </div>

        <div class="space-y-2">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">{{ t('projects.drawer.colorLabel') }}</label>
          <div class="flex flex-wrap items-center gap-2.5 p-3 rounded-xl border" style="background: var(--tb-subtle); border-color: var(--tb-border);">
            <button
              v-for="c in PROJECT_COLORS"
              :key="c.key"
              type="button"
              class="flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg border text-xs cursor-pointer transition-colors"
              :style="form.color === c.key
                ? 'background: var(--tb-surface); border-color: var(--tb-accent); color: var(--tb-text); font-weight: 600;'
                : 'background: transparent; border-color: transparent; color: var(--tb-text-secondary);'"
              @click="form.color = c.key"
            >
              <span class="w-3 h-3 rounded-full shrink-0" :style="`background: ${c.hex};`" />
              <span>{{ t(`projects.colors.${c.key}`, c.label) }}</span>
            </button>
          </div>
        </div>

        <p v-if="formErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">
          {{ formErr }}
        </p>
      </form>

      <template #footer>
        <button type="button" class="tb-btn-ghost" @click="drawerOpen = false">{{ t('projects.drawer.cancel') }}</button>
        <button type="button" class="tb-btn-primary" :disabled="saving" @click="saveSpace">
          {{ saving ? t('projects.drawer.saving') : (editingId ? t('projects.drawer.saveEdit') : t('projects.drawer.saveCreate')) }}
        </button>
      </template>
    </SlideDrawer>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { Plus, Pencil, Archive, Trash2 } from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { useProjects, PROJECT_COLORS } from '../stores/projects'
import { useAuth } from '../stores/auth'

const { t } = useI18n()
const { showToast } = useAuth()
const {
  projects, loading, fetchProjects, createProject, updateProject, deleteProject,
  projectColorHex,
} = useProjects()

const drawerOpen = ref(false)
const editingId = ref(null)
const saving = ref(false)
const formErr = ref('')
const form = reactive({
  name: '',
  key_code: '',
  description: '',
  color: 'indigo',
})

function openCreate() {
  editingId.value = null
  formErr.value = ''
  Object.assign(form, { name: '', key_code: '', description: '', color: 'indigo' })
  drawerOpen.value = true
}

function openEdit(p) {
  editingId.value = p.id
  formErr.value = ''
  Object.assign(form, {
    name: p.name || '',
    key_code: p.key_code || '',
    description: p.description || '',
    color: p.color || 'indigo',
  })
  drawerOpen.value = true
}

async function saveSpace() {
  formErr.value = ''
  const name = form.name.trim()
  const key_code = form.key_code.trim().toUpperCase()
  if (!name || !key_code) {
    formErr.value = t('projects.errors.required')
    return
  }
  saving.value = true
  try {
    const payload = {
      name,
      key_code,
      description: form.description.trim(),
      color: form.color,
    }
    if (editingId.value) {
      await updateProject(editingId.value, payload)
      showToast(t('projects.toasts.updated'), 'success')
    } else {
      await createProject(payload)
      showToast(t('projects.toasts.created'), 'success')
    }
    drawerOpen.value = false
  } catch (err) {
    formErr.value = err.message || t('projects.errors.saveFailed')
  } finally {
    saving.value = false
  }
}

async function toggleArchive(p) {
  try {
    await updateProject(p.id, { is_archived: !p.is_archived })
    showToast(p.is_archived ? t('projects.toasts.unarchived') : t('projects.toasts.archived'), 'success')
  } catch (err) {
    showToast(err.message || t('projects.errors.opFailed'), 'error')
  }
}

async function removeSpace(p) {
  if (!confirm(t('projects.deleteConfirm', { name: p.name }))) return
  try {
    await deleteProject(p.id)
    showToast(t('projects.toasts.deleted'), 'success')
  } catch (err) {
    showToast(err.message || t('projects.errors.deleteFailed'), 'error')
  }
}

onMounted(() => {
  fetchProjects()
})
</script>
