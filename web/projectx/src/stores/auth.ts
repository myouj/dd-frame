/** 认证状态：Token + 当前用户 + 权限判断 */

import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import { getCurrentUser, login as apiLogin, logout as apiLogout } from '@/api/auth'
import { getToken } from '@/api/request'
import type { CurrentUser, LoginRequest } from '@/api/types'

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string | null>(getToken())
  const user = ref<CurrentUser | null>(null)
  const loading = ref(false)

  const isAuthenticated = computed(() => !!token.value)
  const roles = computed(() => user.value?.roles ?? [])
  const permissions = computed(() => user.value?.permissions ?? [])

  function hasRole(role: string): boolean {
    return roles.value.includes(role) || roles.value.includes('admin')
  }

  function hasPermission(code: string): boolean {
    if (hasRole('admin')) return true
    return permissions.value.includes(code)
  }

  async function login(data: LoginRequest): Promise<void> {
    loading.value = true
    try {
      const result = await apiLogin(data)
      token.value = result.token
      await loadUser()
    } finally {
      loading.value = false
    }
  }

  async function loadUser(): Promise<void> {
    if (!token.value) return
    user.value = await getCurrentUser()
  }

  function logout(): void {
    apiLogout()
    token.value = null
    user.value = null
  }

  return {
    token,
    user,
    loading,
    isAuthenticated,
    roles,
    permissions,
    hasRole,
    hasPermission,
    login,
    loadUser,
    logout,
  }
})
