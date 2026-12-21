import { createRouter, createWebHistory } from 'vue-router'
import AppShell from '../components/AppShell.vue'
import AdminShell from '../components/AdminShell.vue'
import { apiFetch } from '../api/http'
import { useAuth, setAppVersion } from '../stores/auth'

let setupChecked = false
let isInitialized = true

export function markSystemInitialized() {
  setupChecked = true
  isInitialized = true
}

async function ensureSetupStatus() {
  if (setupChecked) return isInitialized
  try {
    const res = await apiFetch('/setup/status')
    isInitialized = Boolean(res?.initialized)
    if (res?.version) setAppVersion(res.version)
    setupChecked = true
  } catch {
    isInitialized = true
    setupChecked = true
  }
  return isInitialized
}

const routes = [
  {
    path: '/setup',
    name: 'setup',
    component: () => import('../views/SetupView.vue'),
    meta: { public: true, title: '系统初始化' },
  },
  {
    path: '/login',
    name: 'login',
    component: () => import('../views/LoginView.vue'),
    meta: { public: true, title: '登录' },
  },
  { path: '/', redirect: '/dashboard' },
  {
    path: '/',
    component: AppShell,
    children: [
      {
        path: 'dashboard',
        name: 'dashboard',
        component: () => import('../views/DashboardView.vue'),
        meta: { title: '总览看板' },
      },
      {
        path: 'tasks',
        name: 'tasks',
        component: () => import('../views/TasksView.vue'),
        meta: { title: '任务看板' },
      },
      {
        path: 'flows',
        name: 'flows',
        component: () => import('../views/FlowsView.vue'),
        meta: { title: '审批中心' },
      },
      {
        path: 'calendar',
        name: 'calendar',
        component: () => import('../views/CalendarView.vue'),
        meta: { title: '团队日历' },
      },
      {
        path: 'personal',
        name: 'personal',
        component: () => import('../views/PersonalView.vue'),
        meta: { title: '个人中心' },
      },
    ],
  },
  // Legacy admin route redirects
  { path: '/team', redirect: '/admin/members' },
  { path: '/audit', redirect: '/admin/audit' },
  { path: '/webhooks', redirect: '/admin/webhooks' },
  { path: '/automations', redirect: '/admin/automations' },
  // Dedicated Admin Console
  {
    path: '/admin',
    component: AdminShell,
    meta: { adminOnly: true },
    children: [
      { path: '', redirect: '/admin/overview' },
      {
        path: 'overview',
        name: 'admin-overview',
        component: () => import('../views/AdminOverviewView.vue'),
        meta: { title: '后台概览', adminOnly: true },
      },
      {
        path: 'members',
        name: 'admin-members',
        component: () => import('../views/TeamView.vue'),
        meta: { title: '成员与权限', adminOnly: true },
      },
      {
        path: 'projects',
        name: 'admin-projects',
        component: () => import('../views/AdminProjectsView.vue'),
        meta: { title: '空间管理', adminOnly: true },
      },
      {
        path: 'templates',
        name: 'admin-templates',
        component: () => import('../views/AdminTemplatesView.vue'),
        meta: { title: '审批模板', adminOnly: true },
      },
      {
        path: 'automations',
        name: 'admin-automations',
        component: () => import('../views/AutomationsView.vue'),
        meta: { title: '自动化规则', adminOnly: true },
      },
      {
        path: 'channels',
        name: 'admin-channels',
        component: () => import('../views/ChannelsView.vue'),
        meta: { title: '通知渠道', requiresAdmin: true, adminOnly: true },
      },
      {
        path: 'webhooks',
        name: 'admin-webhooks',
        component: () => import('../views/WebhooksView.vue'),
        meta: { title: 'Webhook 集成', adminOnly: true },
      },
      {
        path: 'audit',
        name: 'admin-audit',
        component: () => import('../views/AuditView.vue'),
        meta: { title: '审计日志', adminOnly: true },
      },
    ],
  },
  { path: '/:pathMatch(.*)*', redirect: '/dashboard' },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach(async (to) => {
  const ready = await ensureSetupStatus()
  if (!ready) {
    if (to.path !== '/setup') {
      return { path: '/setup' }
    }
    return true
  }

  const { user, initialized, fetchMe } = useAuth()
  if (!initialized.value) {
    try {
      await fetchMe()
    } catch {
      // unauthenticated
    }
  }

  if (to.path === '/setup') {
    return { path: user.value ? '/dashboard' : '/login' }
  }
  if (!to.meta.public && !user.value) {
    return { path: '/login' }
  }
  if (to.meta.public && user.value) {
    return { path: '/dashboard' }
  }
  if (to.matched.some(record => record.meta.adminOnly) && !user.value?.is_admin) {
    return { path: '/dashboard' }
  }
  return true
})

export default router
