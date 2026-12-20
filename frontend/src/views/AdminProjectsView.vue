<template>
  <div class="space-y-4">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
      <div>
        <h2 class="text-base font-semibold tracking-tight">项目空间管理</h2>
        <p class="text-xs mt-0.5" style="color: var(--tb-text-muted);">
          共 {{ projects.length }} 个空间 · 统一维护项目空间名称、标识 Key、颜色与归档状态。
        </p>
      </div>
      <button type="button" class="tb-btn-primary shrink-0 self-start sm:self-center" @click="openCreate">
        <Plus class="w-4 h-4" />新建空间
      </button>
    </div>

    <div v-if="loading && projects.length === 0" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">
      加载项目空间中…
    </div>
    <div v-else-if="projects.length === 0" class="tb-card py-12 text-center text-[13px]" style="color: var(--tb-text-muted);">
      暂无项目空间，点击右上角新建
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
                >默认空间</span>
                <span
                  v-if="p.is_archived"
                  class="text-[11px] px-2 py-0.5 rounded-full font-medium shrink-0"
                  style="background: var(--tb-subtle); color: var(--tb-text-muted);"
                >已归档</span>
              </div>
              <p class="text-xs leading-relaxed" style="color: var(--tb-text-muted);">
                {{ p.description || '暂无空间说明' }}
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
            <Pencil class="w-3.5 h-3.5" />编辑
          </button>
          <button
            v-if="p.id !== 1"
            type="button"
            class="tb-btn-ghost !py-1.5 !px-3 text-xs"
            @click="toggleArchive(p)"
          >
            <Archive class="w-3.5 h-3.5" />{{ p.is_archived ? '取消归档' : '归档' }}
          </button>
          <button
            v-if="p.id !== 1"
            type="button"
            class="tb-btn-danger !py-1.5 !px-3 text-xs"
            @click="removeSpace(p)"
          >
            <Trash2 class="w-3.5 h-3.5" />删除
          </button>
        </div>
      </article>
    </div>

    <!-- Create / Edit Space SlideDrawer -->
    <SlideDrawer
      :open="drawerOpen"
      :subtitle="editingId ? `SPACE-${editingId}` : '新建空间'"
      :title="editingId ? '编辑项目空间' : '新建项目空间'"
      @close="drawerOpen = false"
    >
      <form class="space-y-4" @submit.prevent="saveSpace">
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
          <div class="space-y-1.5">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
              空间名称 <span style="color: var(--tb-danger);">*</span>
            </label>
            <input
              v-model="form.name"
              type="text"
              class="tb-input"
              placeholder="如：前端重构"
              maxlength="60"
              required
            />
          </div>
          <div class="space-y-1.5">
            <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">
              标识 Key <span style="color: var(--tb-danger);">*</span>
            </label>
            <input
              v-model="form.key_code"
              type="text"
              class="tb-input font-mono uppercase"
              placeholder="如：FE"
              maxlength="16"
              required
            />
          </div>
        </div>

        <div class="space-y-1.5">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">描述</label>
          <textarea
            v-model="form.description"
            rows="3"
            class="tb-input resize-none"
            placeholder="可选，简要说明该空间的协作范围"
          />
        </div>

        <div class="space-y-2">
          <label class="text-xs font-medium" style="color: var(--tb-text-secondary);">主题标识色</label>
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
              <span>{{ c.label }}</span>
            </button>
          </div>
        </div>

        <p v-if="formErr" class="text-xs px-2.5 py-1.5 rounded-md" style="background: var(--tb-danger-soft); color: var(--tb-danger);">
          {{ formErr }}
        </p>
      </form>

      <template #footer>
        <button type="button" class="tb-btn-ghost" @click="drawerOpen = false">取消</button>
        <button type="button" class="tb-btn-primary" :disabled="saving" @click="saveSpace">
          {{ saving ? '保存中…' : (editingId ? '保存修改' : '创建空间') }}
        </button>
      </template>
    </SlideDrawer>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { Plus, Pencil, Archive, Trash2 } from 'lucide-vue-next'
import SlideDrawer from '../components/SlideDrawer.vue'
import { useProjects, PROJECT_COLORS } from '../stores/projects'
import { useAuth } from '../stores/auth'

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
    formErr.value = '空间名称和标识 Key 不能为空'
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
      showToast('项目空间已更新', 'success')
    } else {
      await createProject(payload)
      showToast('项目空间已创建', 'success')
    }
    drawerOpen.value = false
  } catch (err) {
    formErr.value = err.message || '保存失败'
  } finally {
    saving.value = false
  }
}

async function toggleArchive(p) {
  try {
    await updateProject(p.id, { is_archived: !p.is_archived })
    showToast(p.is_archived ? '已取消归档' : '空间已归档', 'success')
  } catch (err) {
    showToast(err.message || '操作失败', 'error')
  }
}

async function removeSpace(p) {
  if (!confirm(`确定删除空间「${p.name}」吗？该操作不可撤销。`)) return
  try {
    await deleteProject(p.id)
    showToast('项目空间已删除', 'success')
  } catch (err) {
    showToast(err.message || '删除失败', 'error')
  }
}

onMounted(() => {
  fetchProjects()
})
</script>
