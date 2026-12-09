import { expect, test, type Page } from '@playwright/test'

export const ADMIN_USER = process.env.E2E_ADMIN_USER ?? 'admin'
export const ADMIN_PASSWORD = process.env.E2E_ADMIN_PASSWORD ?? ''
export const PLATFORM_USER = process.env.E2E_PLATFORM_USER ?? 'ops'
export const PLATFORM_PASSWORD = process.env.E2E_PLATFORM_PASSWORD ?? ''

/** 未提供账号时跳过用例（CI 无凭据场景仍可跑构建） */
export function skipWithoutAdminAccount(): void {
  test.skip(!ADMIN_PASSWORD, '未配置 E2E_ADMIN_PASSWORD，见 e2e/.env.e2e.example')
}

export function skipWithoutPlatformAccount(): void {
  test.skip(!PLATFORM_PASSWORD, '未配置 E2E_PLATFORM_PASSWORD，见 e2e/.env.e2e.example')
}

export async function loginAdmin(page: Page): Promise<void> {
  await page.goto('/login')
  await page.getByPlaceholder('请输入账号').fill(ADMIN_USER)
  await page.getByPlaceholder('请输入密码').fill(ADMIN_PASSWORD)
  await page.getByRole('button', { name: '登录', exact: true }).click()
  await page.waitForURL(/\/dashboard$/, { timeout: 20_000 })
  await expect(page.locator('.page-title h2')).toHaveText('工作台')
}

export async function loginPlatform(page: Page): Promise<void> {
  await page.goto('/platform/login')
  await page.getByPlaceholder('请输入平台账号').fill(PLATFORM_USER)
  await page.getByPlaceholder('请输入密码').fill(PLATFORM_PASSWORD)
  await page.getByRole('button', { name: '进入平台控制台' }).click()
  await page.waitForURL(/\/platform\/tenants$/, { timeout: 20_000 })
  await expect(page.locator('.page-title h2')).toHaveText('租户管理')
}

/** 页面级错误块（含 trace_id 的 el-alert / DataTable error）不应出现 */
export async function expectNoPageError(page: Page): Promise<void> {
  await expect(page.locator('.el-alert--error')).toHaveCount(0)
}

export async function expectToast(page: Page, text: string): Promise<void> {
  await expect(page.locator('.el-message').filter({ hasText: text }).first()).toBeVisible()
}

/** ElMessageBox / el-dialog 的确认按钮 */
export async function confirmMessageBox(page: Page): Promise<void> {
  await page.locator('.el-message-box').getByRole('button', { name: '确定' }).click()
}
