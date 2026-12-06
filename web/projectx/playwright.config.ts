import { defineConfig, devices } from '@playwright/test'
import { isCiMode, resolveE2eMode, usesMock } from './e2e/mode'

// 单一事实来源：配置与 fixtures 共用同一模式解析结果
const mode = resolveE2eMode()
const ci = isCiMode(mode)

// 使用独立端口，避免复用其它前端项目占用 5173 的 dev server
const port = Number(process.env.E2E_PORT || 5188)
const baseURL = process.env.E2E_BASE_URL || `http://127.0.0.1:${port}`

export default defineConfig({
  testDir: './e2e',
  // live 模式在配置层收窄为冒烟用例，防止误把错误注入打到真实后端
  testMatch: usesMock(mode) ? '**/*.spec.ts' : '**/smoke.live.spec.ts',
  outputDir: './test-results',
  fullyParallel: true,
  forbidOnly: ci,
  retries: ci ? 2 : 0,
  // ci 模式落一份 JUnit 报告供流水线归档；mock / live 仅终端 + HTML
  reporter: ci
    ? [['list'], ['junit', { outputFile: 'test-results/junit.xml' }], ['html', { open: 'never' }]]
    : [['list'], ['html', { open: 'never' }]],
  use: {
    baseURL,
    trace: ci ? 'retain-on-failure' : 'on-first-retry',
    screenshot: 'only-on-failure',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  // 默认自动拉起 Vite；指定 E2E_BASE_URL 时复用已运行的开发服务器
  webServer: process.env.E2E_BASE_URL
    ? undefined
    : {
        command: `npm run dev -- --host 127.0.0.1 --port ${port} --strictPort`,
        url: baseURL,
        reuseExistingServer: false,
        timeout: 60_000,
      },
})
