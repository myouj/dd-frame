/** 认证相关接口 */

import { request, setToken, clearToken } from './request'
import type { LoginRequest, LoginResult, CurrentUser } from './types'

/** POST /auth/login —— 公开接口，无需 Token */
export async function login(data: LoginRequest): Promise<LoginResult> {
  const result = await request<LoginResult>('/auth/login', {
    method: 'POST',
    body: data,
    auth: false,
  })
  setToken(result.token)
  return result
}

/** GET /auth/me —— 需要 Token */
export function getCurrentUser(): Promise<CurrentUser> {
  return request<CurrentUser>('/auth/me')
}

/** 前端登出：仅清除本地 Token（后端 Token 无状态，无需调用接口） */
export function logout(): void {
  clearToken()
}
