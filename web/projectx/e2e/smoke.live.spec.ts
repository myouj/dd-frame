/**
 * 真实后端冒烟：仅在 E2E_MODE=live 时运行
 *
 * 前置条件：后端已启动、已执行 make db-seed、VITE_API_PROXY 指向正确地址。
 */
import { expect, test } from '@playwright/test'
import { resolveE2eMode } from './mode'

test.skip(resolveE2eMode() !== 'live', '需启动后端并设置 E2E_MODE=live')

test('真实后端：登录并进入订单页', async ({ page }) => {
  await page.goto('/login')
  await page.getByRole('button', { name: '登录' }).click()

  await expect(page).toHaveURL(/\/orders$/)
  await expect(page.getByRole('heading', { name: '订单示例' })).toBeVisible()
})
