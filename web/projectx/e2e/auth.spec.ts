/** 认证链路 e2e：路由守卫、登录、错误码展示、401 失效处理 */
import { expect, login, TOKEN_KEY, test } from './fixtures'

test('未登录访问订单页会跳转登录页并保留 redirect', async ({ page }) => {
  await page.goto('/orders')

  await expect(page).toHaveURL(
    (url) => url.pathname === '/login' && url.searchParams.get('redirect') === '/orders',
  )
  await expect(page.getByRole('heading', { name: '登录' })).toBeVisible()
})

test('登录成功后进入订单页', async ({ page }) => {
  await login(page)

  await expect(page.getByRole('heading', { name: '订单示例' })).toBeVisible()
  await expect(page.getByRole('heading', { name: '创建订单' })).toBeVisible()
})

test('登录失败展示后端错误码与消息', async ({ page }) => {
  await page.route('**/api/v1/auth/login', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ code: 40100, message: '用户名或密码错误', data: null }),
    }),
  )

  await page.goto('/login')
  await page.getByRole('button', { name: '登录' }).click()

  await expect(page.locator('.notice, .error').first()).toContainText('用户名或密码错误')
  await expect(page).toHaveURL(/\/login$/)
})

test('接口返回 401 时清除 Token 并跳回登录页', async ({ page }) => {
  await login(page)
  expect(await page.evaluate((key) => localStorage.getItem(key), TOKEN_KEY)).toBe('e2e-token')

  await page.route('**/api/v1/order', (route) =>
    route.fulfill({
      status: 401,
      contentType: 'application/json',
      body: JSON.stringify({ code: 40101, message: '登录已过期', data: null }),
    }),
  )

  await page.getByRole('button', { name: '创建订单' }).click()

  await expect(page).toHaveURL(
    (url) => url.pathname === '/login' && url.searchParams.get('redirect') === '/orders',
  )
  expect(await page.evaluate((key) => localStorage.getItem(key), TOKEN_KEY)).toBeNull()
})
