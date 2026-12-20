import { createRouter, createWebHistory } from 'vue-router'
import AppShell from '../components/AppShell.vue'
import LoginView from '../views/LoginView.vue'
import DashboardView from '../views/DashboardView.vue'
import TasksView from '../views/TasksView.vue'
import FlowsView from '../views/FlowsView.vue'
import TeamView from '../views/TeamView.vue'
import AuditView from '../views/AuditView.vue'
import PersonalView from '../views/PersonalView.vue'
import { useAuth } from '../stores/auth'

const routes = [
  { path: '/login', name: 'login', component: LoginView, meta: { public: true, title: '登录' } },
  { path: '/', redirect: '/dashboard' },
  {
    path: '/',
    component: AppShell,
    children: [
      { path: 'dashboard', name: 'dashboard', component: DashboardView, meta: { title: '总览看板' } },
      { path: 'tasks', name: 'tasks', component: TasksView, meta: { title: '任务看板' } },
      { path: 'flows', name: 'flows', component: FlowsView, meta: { title: '审批中心' } },
      { path: 'team', name: 'team', component: TeamView, meta: { title: '成员与权限', permission: 'team:manage' } },
      { path: 'audit', name: 'audit', component: AuditView, meta: { title: '审计日志', permission: 'team:manage' } },
      { path: 'personal', name: 'personal', component: PersonalView, meta: { title: '个人中心' } },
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
