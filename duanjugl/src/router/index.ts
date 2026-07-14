import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { getUser } from '@/api/request'
import NProgress from 'nprogress'
import 'nprogress/nprogress.css'

NProgress.configure({ showSpinner: false, trickleSpeed: 120 })

const routes: RouteRecordRaw[] = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { title: '登录', public: true },
  },
  {
    path: '/',
    component: () => import('@/layouts/MainLayout.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/Dashboard.vue'),
        meta: { title: '仪表盘', icon: 'Odometer' },
      },
      {
        path: 'users',
        name: 'Users',
        component: () => import('@/views/Users.vue'),
        meta: { title: '用户管理', icon: 'User' },
      },
      {
        path: 'categories',
        name: 'Categories',
        component: () => import('@/views/Categories.vue'),
        meta: { title: '分类管理', icon: 'Collection' },
      },
      {
        path: 'dramas',
        name: 'Dramas',
        component: () => import('@/views/Dramas.vue'),
        meta: { title: '短剧管理', icon: 'Film' },
      },
      {
        path: 'dramas/:id/episodes',
        name: 'Episodes',
        component: () => import('@/views/Episodes.vue'),
        meta: { title: '集数管理', parent: 'Dramas' },
      },
      {
        path: 'media',
        name: 'Media',
        component: () => import('@/views/Media.vue'),
        meta: { title: '媒体库', icon: 'Picture' },
      },
      {
        path: 'appeals',
        name: 'Appeals',
        component: () => import('@/views/Appeals.vue'),
        meta: { title: '申诉管理', icon: 'Warning' },
      },
      {
        path: 'vip-plans',
        name: 'VipPlans',
        component: () => import('@/views/VipPlans.vue'),
        meta: { title: '套餐管理', icon: 'GoldMedal' },
      },
      {
        path: 'orders',
        name: 'Orders',
        component: () => import('@/views/Orders.vue'),
        meta: { title: '订单管理', icon: 'Money' },
      },
      {
        path: 'diamonds',
        name: 'DiamondTransactions',
        component: () => import('@/views/DiamondTransactions.vue'),
        meta: { title: '钻石流水', icon: 'Coin' },
      },
      {
        path: 'config',
        name: 'SystemConfig',
        component: () => import('@/views/SystemConfig.vue'),
        meta: { title: '系统配置', icon: 'Setting' },
      },
    ],
  },
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    component: () => import('@/views/NotFound.vue'),
    meta: { title: '404', public: true },
  },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior: () => ({ top: 0 }),
})

// 标记是否已完成首次会话恢复
let sessionChecked = false

router.beforeEach(async (to, _from, next) => {
  NProgress.start()
  document.title = to.meta.title ? `${to.meta.title} - Brisk TV 管理后台` : 'Brisk TV 管理后台'
  const isPublic = to.meta.public === true
  const authStore = useAuthStore()

  // 首次导航时尝试从 Cookie 恢复会话
  if (!sessionChecked) {
    sessionChecked = true
    if (!authStore.isLoggedIn && !getUser()) {
      await authStore.fetchMe()
    }
  }

  const loggedIn = authStore.isLoggedIn

  if (isPublic) {
    if (to.path === '/login' && loggedIn) {
      next('/dashboard')
    } else {
      next()
    }
    return
  }
  if (!loggedIn) {
    next(`/login?redirect=${encodeURIComponent(to.fullPath)}`)
    return
  }
  next()
})

router.afterEach(() => {
  NProgress.done()
})

export default router
