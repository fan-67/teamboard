import { createRouter, createWebHistory } from 'vue-router'
import AppShell from '../components/AppShell.vue'
import { useAuth } from '../stores/auth'

const routes = [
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
        path: 'team',
        name: 'team',
        component: () => import('../views/TeamView.vue'),
        meta: { title: '成员与权限', permission: 'team:manage' },
      },
      {
        path: 'audit',
        name: 'audit',
        component: () => import('../views/AuditView.vue'),
        meta: { title: '审计日志', permission: 'team:manage' },
      },
      {
        path: 'webhooks',
        name: 'webhooks',
        component: () => import('../views/WebhooksView.vue'),
        meta: { title: 'Webhook 集成', permission: 'team:manage' },
      },
      {
        path: 'automations',
        name: 'automations',
        component: () => import('../views/AutomationsView.vue'),
        meta: { title: '自动化规则', permission: 'team:manage' },
      },
      {
        path: 'personal',
        name: 'personal',
        component: () => import('../views/PersonalView.vue'),
        meta: { title: '个人中心' },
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
  const { user, initialized, fetchMe } = useAuth()
  if (!initialized.value) {
    try {
      await fetchMe()
    } catch {
      // unauthenticated
    }
  }
  if (!to.meta.public && !user.value) {
    return { path: '/login' }
  }
  if (to.meta.public && user.value) {
    return { path: '/dashboard' }
  }
  return true
})

export default router
