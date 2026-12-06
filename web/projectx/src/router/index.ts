/** 路由定义：登录页公开，订单页需要认证 */

import { createRouter, createWebHistory } from 'vue-router'
import { getToken } from '@/api/request'
import LoginView from '@/views/LoginView.vue'
import OrderView from '@/views/OrderView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', redirect: '/orders' },
    {
      path: '/login',
      name: 'login',
      component: LoginView,
      meta: { public: true },
    },
    {
      path: '/orders',
      name: 'orders',
      component: OrderView,
      meta: { requiresAuth: true },
    },
  ],
})

router.beforeEach((to) => {
  if (to.meta.requiresAuth && !getToken()) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (to.name === 'login' && getToken()) {
    return { name: 'orders' }
  }
  return true
})

// request.ts 在 401 时清除 Token 后派发此事件；由路由层统一处理跳转，避免双向依赖
window.addEventListener('auth:unauthorized', () => {
  void router.push({
    name: 'login',
    query: { redirect: router.currentRoute.value.fullPath },
  })
})

export default router
