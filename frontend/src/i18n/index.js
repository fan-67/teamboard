import { createI18n } from 'vue-i18n'
import { zh as coreZh, en as coreEn } from './locales/core'
import { zh as workspaceZh, en as workspaceEn } from './locales/workspace'
import { zh as adminZh, en as adminEn } from './locales/admin'

const STORAGE_KEY = 'teamboard_locale'
const SUPPORTED = ['zh-CN', 'en-US']

export function detectLocale() {
  try {
    const saved = localStorage.getItem(STORAGE_KEY)
    if (saved && SUPPORTED.includes(saved)) return saved
  } catch {
    // ignore storage errors
  }
  const nav = (typeof navigator !== 'undefined' && (navigator.language || navigator.userLanguage)) || 'en-US'
  return nav.toLowerCase().startsWith('zh') ? 'zh-CN' : 'en-US'
}

const initialLocale = detectLocale()
if (typeof document !== 'undefined') {
  document.documentElement.lang = initialLocale
}

const i18n = createI18n({
  legacy: false,
  locale: initialLocale,
  fallbackLocale: 'en-US',
  messages: {
    'zh-CN': { ...coreZh, ...workspaceZh, ...adminZh },
    'en-US': { ...coreEn, ...workspaceEn, ...adminEn },
  },
})

export function setLocale(next) {
  const loc = SUPPORTED.includes(next) ? next : 'zh-CN'
  i18n.global.locale.value = loc
  if (typeof document !== 'undefined') {
    document.documentElement.lang = loc
  }
  try {
    localStorage.setItem(STORAGE_KEY, loc)
  } catch {
    // ignore
  }
  return loc
}

export function toggleLocale() {
  return setLocale(i18n.global.locale.value === 'zh-CN' ? 'en-US' : 'zh-CN')
}

export function currentLocale() {
  return i18n.global.locale.value
}

export default i18n
