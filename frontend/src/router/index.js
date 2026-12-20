import { createRouter, createWebHistory } from 'vue-router'
import { useAuth } from '../stores/auth'
import AppShell from '../components/AppShell.vue'
import LoginView from '../views/LoginView.vue'
import DashboardView from '../views/DashboardView.vue'
import PersonalView from '../views/PersonalView.vue'

const routes = [
  {
    path: '/login',
    name: 'login',
    component: LoginView,
    meta: { public: true, title: '登录' },
  },
  {
    path: '/',
    component: AppShell,
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'dashboard',
        component: DashboardView,
        meta: { title: '工作台' },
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
        meta: { title: '流程中心' },
      },
      {
        path: 'team',
        name: 'team',
        component: () => import('../views/TeamView.vue'),
        meta: { title: '成员管理', permission: 'team:manage' },
      },
      {
        path: 'personal',
        name: 'personal',
        component: PersonalView,
        meta: { title: '个人中心' },
      },
    ],
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/dashboard',
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

router.beforeEach(async (to) => {
  const { user, initialized, fetchMe, hasPermission, showToast } = useAuth()
  const isPublic = to.matched.some((record) => record.meta?.public)

  if (!initialized.value) {
    await fetchMe()
  }

  if (!isPublic && !user.value) {
    return {
      path: '/login',
      query: to.fullPath && to.fullPath !== '/' ? { redirect: to.fullPath } : undefined,
    }
  }

  if (isPublic && user.value) {
    return '/dashboard'
  }

  if (!isPublic && to.meta?.permission && !hasPermission(to.meta.permission)) {
    showToast('当前账号暂无权限访问该页面', 'warning')
    return '/dashboard'
  }

  return true
})

router.afterEach((to) => {
  const pageTitle = to.meta?.title
  if (pageTitle) {
    document.title = `${pageTitle} · 云创团队智慧调度系统`
  } else {
    document.title = '云创团队智慧调度系统 · Innovation Cloud'
  }
})

export default router
