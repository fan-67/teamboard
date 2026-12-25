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
    meta: { public: true, title: '系统初始化', titleKey: 'nav.setup' },
  },
  {
    path: '/login',
    name: 'login',
    component: () => import('../views/LoginView.vue'),
    meta: { public: true, title: '登录', titleKey: 'nav.login' },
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
        meta: { title: '今日待办', titleKey: 'nav.dashboard' },
      },
      {
        path: 'tasks',
        name: 'tasks',
        component: () => import('../views/TasksView.vue'),
        meta: { title: '任务列表', titleKey: 'nav.tasks' },
      },
      {
        path: 'progress',
        name: 'progress',
        component: () => import('../views/ProgressView.vue'),
        meta: { title: '项目进度', titleKey: 'nav.progress', reviewerOnly: true },
      },
      {
        path: 'flows',
        name: 'flows',
        component: () => import('../views/FlowsView.vue'),
        meta: { title: '审批中心', titleKey: 'nav.flows' },
      },
      {
        path: 'calendar',
        name: 'calendar',
        component: () => import('../views/CalendarView.vue'),
        meta: { title: '团队日历', titleKey: 'nav.calendar' },
      },
      {
        path: 'personal',
        name: 'personal',
        component: () => import('../views/PersonalView.vue'),
        meta: { title: '个人中心', titleKey: 'nav.personal' },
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
        meta: { title: '后台概览', titleKey: 'nav.adminOverview', adminOnly: true },
      },
      {
        path: 'members',
        name: 'admin-members',
        component: () => import('../views/TeamView.vue'),
        meta: { title: '成员与权限', titleKey: 'nav.adminMembers', adminOnly: true },
      },
      {
        path: 'projects',
        name: 'admin-projects',
        component: () => import('../views/AdminProjectsView.vue'),
        meta: { title: '空间管理', titleKey: 'nav.adminProjects', adminOnly: true },
      },
      {
        path: 'templates',
        name: 'admin-templates',
        component: () => import('../views/AdminTemplatesView.vue'),
        meta: { title: '审批模板', titleKey: 'nav.adminTemplates', adminOnly: true },
      },
      {
        path: 'automations',
        name: 'admin-automations',
        component: () => import('../views/AutomationsView.vue'),
        meta: { title: '自动化规则', titleKey: 'nav.adminAutomations', adminOnly: true },
      },
      {
        path: 'channels',
        name: 'admin-channels',
        component: () => import('../views/ChannelsView.vue'),
        meta: { title: '通知渠道', titleKey: 'nav.adminChannels', requiresAdmin: true, adminOnly: true },
      },
      {
        path: 'webhooks',
        name: 'admin-webhooks',
        component: () => import('../views/WebhooksView.vue'),
        meta: { title: 'Webhook 集成', titleKey: 'nav.adminWebhooks', adminOnly: true },
      },
      {
        path: 'audit',
        name: 'admin-audit',
        component: () => import('../views/AuditView.vue'),
        meta: { title: '审计日志', titleKey: 'nav.adminAudit', adminOnly: true },
      },
      {
        path: 'settings',
        name: 'admin-settings',
        component: () => import('../views/PersonalView.vue'),
        meta: { title: '个人与偏好设置', titleKey: 'nav.personal', adminOnly: true },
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

  let savedPortal = 'workspace'
  try {
    savedPortal = localStorage.getItem('teamboard_portal') || 'workspace'
  } catch {
    // ignore storage errors
  }

  if (to.path === '/setup') {
    if (!user.value) return { path: '/login' }
    return { path: (savedPortal === 'admin' && user.value.is_admin) ? '/admin/overview' : '/dashboard' }
  }
  if (!to.meta.public && !user.value) {
    return { path: '/login' }
  }
  if (user.value) {
    const activePortal = (savedPortal === 'admin' && user.value.is_admin) ? 'admin' : 'workspace'
    if (to.meta.public) {
      return { path: activePortal === 'admin' ? '/admin/overview' : '/dashboard' }
    }
    if (activePortal === 'admin' && !to.path.startsWith('/admin')) {
      return { path: to.path === '/personal' ? '/admin/settings' : '/admin/overview' }
    }
    if (activePortal === 'workspace' && to.path.startsWith('/admin')) {
      return { path: '/dashboard' }
    }
  }
  if (to.matched.some(record => record.meta.adminOnly) && !user.value?.is_admin) {
    return { path: '/dashboard' }
  }
  if (
    to.matched.some(record => record.meta.reviewerOnly) &&
    !(user.value?.is_admin || ['负责人', '指导老师', '系统管理员', '管理员'].includes(user.value?.role))
  ) {
    return { path: '/dashboard' }
  }
  return true
})

export default router
