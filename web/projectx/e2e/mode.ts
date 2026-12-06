/**
 * e2e 运行模式：单一事实来源。
 *
 * playwright.config.ts 与 fixtures.ts 必须共用这里的解析结果，禁止各自读取
 * process.env 判断模式，避免「配置按 CI 跑、用例却按 mock 跑」的漂移。
 *
 * - mock（默认）：本地/提交门禁，mock 数据，三层断言全量
 * - ci：流水线门禁，mock 数据 + 严格配置（禁 only / 重试 / JUnit）
 * - live：真实后端联调与发布冒烟，不安装 mock，仅跑冒烟用例
 */
export const E2E_MODES = ['mock', 'ci', 'live'] as const

export type E2eMode = (typeof E2E_MODES)[number]

/** E2E_MODE 优先；未设置时，CI 环境默认 ci，本地默认 mock */
export function resolveE2eMode(env: NodeJS.ProcessEnv = process.env): E2eMode {
  const raw = (env.E2E_MODE ?? '').trim().toLowerCase()
  if (!raw) {
    return env.CI ? 'ci' : 'mock'
  }
  if (!E2E_MODES.includes(raw as E2eMode)) {
    throw new Error(`E2E_MODE 非法: ${raw}，可选值: ${E2E_MODES.join(' / ')}`)
  }
  return raw as E2eMode
}

/** mock 与 ci 使用 fixture 拦截请求；live 走真实后端 */
export function usesMock(mode: E2eMode): boolean {
  return mode !== 'live'
}

export function isCiMode(mode: E2eMode): boolean {
  return mode === 'ci'
}
