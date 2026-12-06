/**
 * e2e 公共夹具
 *
 * mock / ci 模式拦截 /api/v1/** 返回契约一致的 mock 响应，无需启动后端。
 * live 模式不安装 mock，走真实后端（用于联调与发布前冒烟）。
 * 模式解析复用 e2e/mode.ts，与 playwright.config.ts 保持单一事实来源。
 */
import { test as base, expect, type Page, type Route } from '@playwright/test'
import type { ApiResponse, CreateOrderResult, CurrentUser, LoginResult } from '../src/api/types'
import { resolveE2eMode, usesMock } from './mode'

const e2eMode = resolveE2eMode()

export const TOKEN_KEY = 'projectx_token'
export const ORDER_NO = 'E2E202612060001'

const currentUser: CurrentUser = {
  userId: 1,
  username: 'admin',
  nickname: '管理员',
  email: 'admin@example.com',
  phone: '',
  roles: ['admin'],
  permissions: ['order:create', 'order:submit', 'order:cancel'],
}

export interface RequestLog {
  method: string
  path: string
  headers: Record<string, string | undefined>
  body: string | null
}

export interface MockApi {
  requests: RequestLog[]
}

function ok<T>(data: T): ApiResponse<T> {
  return { code: 0, message: 'ok', data }
}

async function handleMock(route: Route, mock: MockApi): Promise<void> {
  const request = route.request()
  const path = new URL(request.url()).pathname.replace(/^\/api\/v1/, '')
  mock.requests.push({
    method: request.method(),
    path,
    headers: request.headers(),
    body: request.postData(),
  })

  if (request.method() === 'POST' && path === '/auth/login') {
    const data: LoginResult = { token: 'e2e-token', roles: ['admin'] }
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify(ok(data)),
    })
    return
  }

  if (request.method() === 'GET' && path === '/auth/me') {
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify(ok(currentUser)),
    })
    return
  }

  if (request.method() === 'POST' && path === '/order') {
    const data: CreateOrderResult = {
      orderNo: ORDER_NO,
      orderId: 9001,
      status: 'Draft',
      totalAmount: '198.00',
    }
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify(ok(data)),
    })
    return
  }

  if (request.method() === 'POST' && /^\/order\/[^/]+\/(submit|cancel)$/.test(path)) {
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify(ok(null)),
    })
    return
  }

  await route.fulfill({
    status: 404,
    contentType: 'application/json',
    body: JSON.stringify({
      code: 40400,
      message: `未覆盖的 mock 接口: ${request.method()} ${path}`,
      data: null,
    }),
  })
}

export const test = base.extend<{ mockApi: MockApi }>({
  mockApi: [
    async ({ page }, use) => {
      const mock: MockApi = { requests: [] }
      if (usesMock(e2eMode)) {
        await page.route('**/api/v1/**', (route) => handleMock(route, mock))
      }
      await use(mock)
    },
    { auto: true },
  ],
})

export { expect }

/** 以示例账号登录，结束后停留在订单页 */
export async function login(page: Page): Promise<void> {
  await page.goto('/login')
  await page.getByLabel('用户名').fill('admin')
  await page.getByLabel('密码').fill('admin123')
  await page.getByRole('button', { name: '登录' }).click()
  await expect(page).toHaveURL(/\/orders$/)
}
