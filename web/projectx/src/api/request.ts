/**
 * 统一请求封装
 *
 * 职责：
 * 1. 自动注入 Authorization: Bearer <token>
 * 2. 解析后端统一响应 { code, message, data }
 * 3. 把业务错误码转换为前端异常
 * 4. 401 时清除登录态并跳转登录页
 */

import type { ApiResponse } from './types'

const TOKEN_KEY = 'projectx_token'

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(token: string): void {
  localStorage.setItem(TOKEN_KEY, token)
}

export function clearToken(): void {
  localStorage.removeItem(TOKEN_KEY)
}

/** 前端统一错误对象 */
export class ApiError extends Error {
  constructor(
    public readonly code: number,
    message: string,
  ) {
    super(message)
    this.name = 'ApiError'
  }
}

interface RequestOptions {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  body?: unknown
  /** form-urlencoded 参数（后端用 c.PostForm 读取时使用） */
  form?: Record<string, string>
  /** 公开接口无需 Token，默认 true */
  auth?: boolean
}

/** 请求方法，路径相对于 /api/v1 */
export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  const { method = 'GET', body, form, auth = true } = options

  const headers: Record<string, string> = {}
  let payload: string | undefined

  if (form) {
    headers['Content-Type'] = 'application/x-www-form-urlencoded'
    payload = new URLSearchParams(form).toString()
  } else if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
    payload = JSON.stringify(body)
  }

  if (auth) {
    const token = getToken()
    if (token) {
      headers.Authorization = `Bearer ${token}`
    }
  }

  let response: Response
  try {
    response = await fetch(`/api/v1${path}`, { method, headers, body: payload })
  } catch {
    throw new ApiError(-1, '网络异常，请检查后端服务是否已启动')
  }

  let result: ApiResponse<T>
  try {
    result = (await response.json()) as ApiResponse<T>
  } catch {
    throw new ApiError(-1, `响应格式异常（HTTP ${response.status}）`)
  }

  if (!response.ok || result.code !== 0) {
    // 认证失效：清除登录态并通知路由守卫跳转。
    // 登录接口自身返回 40100 属于凭据错误，不应清除 Token 或触发跳转。
    if (auth && (response.status === 401 || result.code === 40100 || result.code === 40101)) {
      clearToken()
      window.dispatchEvent(new CustomEvent('auth:unauthorized'))
    }
    throw new ApiError(result.code, result.message || `请求失败（HTTP ${response.status}）`)
  }

  return result.data as T
}
