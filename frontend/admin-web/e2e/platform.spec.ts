import { expect, test } from '@playwright/test'
import { expectNoPageError, loginPlatform, skipWithoutPlatformAccount } from './support/session'

test.describe('平台控制台', () => {
  test.beforeEach(() => {
    skipWithoutPlatformAccount()
  })

  test('平台登录后进入租户列表', async ({ page }) => {
    const menusResponse = page.waitForResponse(
      (response) => response.url().includes('/platform/v1/menus') && response.status() === 200,
      { timeout: 20_000 }
    )
    await loginPlatform(page)
    const menus = await (await menusResponse).json()
    expect(menus.data.list.length).toBeGreaterThanOrEqual(3)
    await expectNoPageError(page)
    await expect(page.locator('.sidebar-menu')).toContainText('租户管理')
    await expect(page.locator('.sidebar-menu')).toContainText('套餐模板')
    await expect(page.locator('.sidebar-menu')).toContainText('平台审计')
    await expect(page.locator('.el-table')).toBeVisible()
  })

  test('租户详情的六个标签页均可打开', async ({ page }) => {
    await loginPlatform(page)

    const firstTenant = page.locator('.el-table__body-wrapper tbody tr').first()
    if ((await firstTenant.count()) === 0) {
      test.skip(true, 'dev 库暂无租户数据')
    }
    await firstTenant.getByRole('button', { name: '详情' }).click()
    await page.waitForURL(/\/platform\/tenants\/\d+$/)

    for (const label of ['资料', '域名', '配额', '订阅', '微信', '代登录']) {
      await page.getByRole('tab', { name: label }).click()
      await expect(page.locator('.el-tab-pane:visible')).toHaveCount(1)
      await expectNoPageError(page)
    }
  })

  test('套餐模板与平台审计可加载', async ({ page }) => {
    await loginPlatform(page)

    await page.goto('/platform/packages')
    await expect(page.locator('.page-title h2')).toHaveText('套餐模板')
    await expectNoPageError(page)

    await page.goto('/platform/audit-logs')
    await expect(page.locator('.page-title h2')).toHaveText('平台审计')
    await expectNoPageError(page)
  })
})
