import { ref, computed } from 'vue'
import { apiFetch } from '../api/http'

const STORAGE_KEY = 'tb_project_id'

function readSavedProjectId() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw === null || raw === '') return 0
    const parsed = Number(raw)
    return Number.isInteger(parsed) && parsed >= 0 ? parsed : 0
  } catch {
    return 0
  }
}

const projects = ref([])
const loading = ref(false)
const activeProjectId = ref(readSavedProjectId())

const activeProject = computed(() => {
  if (!activeProjectId.value) return null
  return projects.value.find((p) => p.id === activeProjectId.value) || null
})

const visibleProjects = computed(() => projects.value.filter((p) => !p.is_archived))

export const PROJECT_COLORS = [
  { key: 'indigo', label: '靛蓝', hex: '#4c5bb8' },
  { key: 'blue', label: '天蓝', hex: '#2d6fb8' },
  { key: 'emerald', label: '翠绿', hex: '#1f8760' },
  { key: 'amber', label: '琥珀', hex: '#c2781a' },
  { key: 'rose', label: '玫红', hex: '#c94141' },
  { key: 'slate', label: '石板', hex: '#64748b' },
]

export function projectColorHex(color) {
  const found = PROJECT_COLORS.find((c) => c.key === color)
  if (found) return found.hex
  if (typeof color === 'string' && color.startsWith('#')) return color
  return '#4c5bb8'
}

export function setActiveProject(id) {
  const next = Number(id) || 0
  activeProjectId.value = next
  try {
    localStorage.setItem(STORAGE_KEY, String(next))
  } catch {
    // ignore storage errors
  }
}

export async function fetchProjects() {
  loading.value = true
  try {
    const res = await apiFetch('/projects')
    projects.value = res.items || []
    if (
      activeProjectId.value > 0 &&
      !projects.value.some((p) => p.id === activeProjectId.value)
    ) {
      setActiveProject(0)
    }
    return projects.value
  } catch {
    return projects.value
  } finally {
    loading.value = false
  }
}

export async function createProject(payload) {
  const created = await apiFetch('/projects', { method: 'POST', body: payload })
  projects.value = [...projects.value, created]
  return created
}

export async function updateProject(id, payload) {
  const updated = await apiFetch(`/projects/${id}`, { method: 'PUT', body: payload })
  projects.value = projects.value.map((p) => (p.id === updated.id ? updated : p))
  return updated
}

export async function deleteProject(id) {
  await apiFetch(`/projects/${id}`, { method: 'DELETE' })
  projects.value = projects.value.filter((p) => p.id !== id)
  if (activeProjectId.value === id) {
    setActiveProject(0)
  }
}

export function resetProjects() {
  projects.value = []
}

export function useProjects() {
  return {
    projects,
    visibleProjects,
    activeProjectId,
    activeProject,
    loading,
    setActiveProject,
    fetchProjects,
    createProject,
    updateProject,
    deleteProject,
    resetProjects,
    projectColorHex,
  }
}
