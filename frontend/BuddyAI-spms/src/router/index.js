import { createRouter, createWebHistory } from 'vue-router'
import SuperLogin from '../views/super/SuperLogin.vue'
import SuperDashboard from '../views/super/SuperDashboard.vue'
import AgentAuditCenter from '../views/super/AgentAuditCenter.vue'
import { hasToken } from '../utils/auth'

const routes = [
  {
    path: '/',
    redirect: '/login'
  },
  {
    path: '/login',
    name: 'SuperLogin',
    component: SuperLogin,
    meta: { requiresAuth: false }
  },
  {
    path: '/dashboard',
    name: 'SuperDashboard',
    component: SuperDashboard,
    meta: { requiresAuth: true }
  },
  {
    path: '/audit-center',
    name: 'AgentAuditCenter',
    component: AgentAuditCenter,
    meta: { requiresAuth: true }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach((to, from, next) => {
  const isAuthenticated = hasToken()
  
  // 如果访问需要认证的路由但未登录，跳转到登录页
  if (to.meta.requiresAuth && !isAuthenticated) {
    next('/login')
    return
  }
  
  // 如果已登录但访问登录页，跳转到 dashboard
  if (to.path === '/login' && isAuthenticated) {
    next('/dashboard')
    return
  }
  
  next()
})

export default router

