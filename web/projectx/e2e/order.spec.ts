/** 订单主流程 e2e：创建 → 提交 → 取消，并校验请求契约 */
import { expect, login, ORDER_NO, test } from './fixtures'

test('创建、提交、取消订单主流程', async ({ page, mockApi }) => {
  await login(page)

  await page.getByRole('button', { name: '创建订单' }).click()
  await expect(page.locator('.notice.success')).toContainText(`订单 ${ORDER_NO} 创建成功`)
  await expect(page.locator('.badge')).toHaveText('Draft')
  await expect(page.getByText('¥ 198.00')).toBeVisible()

  await page.getByRole('button', { name: '提交', exact: true }).click()
  await expect(page.locator('.badge')).toHaveText('Submitted')

  await page.getByRole('button', { name: '取消' }).click()
  await expect(page.locator('.badge')).toHaveText('Cancelled')

  const created = mockApi.requests.find((r) => r.method === 'POST' && r.path === '/order')
  expect(created?.headers.authorization).toBe('Bearer e2e-token')

  const cancelled = mockApi.requests.find((r) => r.method === 'POST' && r.path.endsWith('/cancel'))
  expect(cancelled?.headers['content-type']).toContain('application/x-www-form-urlencoded')
  expect(cancelled?.body).toContain('reason=')
})

test('业务错误码同时展示 code 与 message', async ({ page }) => {
  await login(page)
  await page.route('**/api/v1/order', (route) =>
    route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ code: 40900, message: '订单已存在', data: null }),
    }),
  )

  await page.getByRole('button', { name: '创建订单' }).click()

  await expect(page.locator('.notice.error')).toContainText('[40900] 订单已存在')
})
