import { createRouter, createWebHistory } from 'vue-router'
import VendorLogin from '../views/vendor/VendorLogin.vue'
import VendorDashboard from '../views/vendor/VendorDashboard.vue'
import AgentManagement from '../views/vendor/AgentManagement.vue'
import AgentEdit from '../views/vendor/AgentEdit.vue'
import { hasToken } from '@/utils/auth'

const routes = [
  {
    path: '/',
    redirect: '/vendor/login'
  },
  {
    path: '/vendor/login',
    name: 'VendorLogin',
    component: VendorLogin
  },
  {
    path: '/vendor/dashboard',
    name: 'VendorDashboard',
    component: VendorDashboard,
    meta: { requiresAuth: true }
  },
  {
    path: '/vendor/agents',
    name: 'AgentManagement',
    component: AgentManagement,
    meta: { requiresAuth: true }
  },
  {
    path: '/vendor/agent/create',
    name: 'AgentCreate',
    component: AgentEdit,
    meta: { requiresAuth: true }
  },
  {
    path: '/vendor/agent/edit/:id',
    name: 'AgentEdit',
    component: AgentEdit,
    meta: { requiresAuth: true }
  },
  {
    path: '/vendor/brand/:brandId/device-type/:deviceTypeId/agents',
    name: 'DeviceTypeAgents',
    component: AgentManagement,
    meta: { requiresAuth: true }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 全局前置守卫
router.beforeEach((to, from, next) => {
  if (to.meta.requiresAuth && !hasToken()) {
    // 如果需要认证但没有 token，则跳转到登录页
    next('/vendor/login')
  } else if (to.path === '/vendor/login' && hasToken()) {
    // 如果已登录用户访问登录页，则跳转到 dashboard
    next('/vendor/dashboard')
  } else {
    next() // 正常放行
  }
})

export default router

