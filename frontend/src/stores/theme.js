import { ref, computed } from 'vue'

const STORAGE_KEY = 'tb_theme' // 'system' | 'light' | 'dark'
const preference = ref('system')
const systemDark = ref(false)
let initialized = false

const isDark = computed(() => {
  if (preference.value === 'dark') return true
  if (preference.value === 'light') return false
  return systemDark.value
})

function applyDomTheme() {
  const root = document.documentElement
  root.classList.toggle('dark', isDark.value)
}

export function initTheme() {
  if (initialized) return
  initialized = true
  try {
    const saved = localStorage.getItem(STORAGE_KEY)
    if (saved === 'light' || saved === 'dark' || saved === 'system') {
      preference.value = saved
    }
  } catch {
    // ignore storage errors
  }
  const mq = window.matchMedia('(prefers-color-scheme: dark)')
  systemDark.value = mq.matches
  const listener = (e) => {
    systemDark.value = e.matches
    if (preference.value === 'system') applyDomTheme()
  }
  if (mq.addEventListener) mq.addEventListener('change', listener)
  applyDomTheme()
}

export function setTheme(mode) {
  if (!['system', 'light', 'dark'].includes(mode)) return
  preference.value = mode
  try {
    localStorage.setItem(STORAGE_KEY, mode)
  } catch {
    // ignore storage errors
  }
  applyDomTheme()
}

export function toggleTheme() {
  setTheme(isDark.value ? 'light' : 'dark')
}

export function useTheme() {
  initTheme()
  return { preference, isDark, setTheme, toggleTheme }
}
