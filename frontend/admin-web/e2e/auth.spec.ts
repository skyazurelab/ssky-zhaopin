import { expect, test } from '@playwright/test'
import {
  ADMIN_PASSWORD,
  ADMIN_USER,
  expectToast,
  loginAdmin,
  skipWithoutAdminAccount
} from './support/session'

test.describe('认证与会话', () => {
  test.beforeEach(() => {
    skipWithoutAdminAccount()
  })

  test('登录成功后进入工作台并渲染待办卡片', async ({ page }) => {
    await loginAdmin(page)

    await expect(page.locator('.stat')).toHaveCount(7)
    await expect(page.getByText('待审职位')).toBeVisible()
    await expect(page.locator('.sidebar-menu')).toBeVisible()
    await expect(page.locator('.readonly-banner')).toHaveCount(0)
  })

  test('密码错误时提示且停留在登录页', async ({ page }) => {
    await page.goto('/login')
    await page.getByPlaceholder('请输入账号').fill(ADMIN_USER)
    await page.getByPlaceholder('请输入密码').fill(`${ADMIN_PASSWORD}-wrong`)
    await page.getByRole('button', { name: '登录', exact: true }).click()

    const alert = page.locator('.el-alert--error').first()
    await expect(alert).toBeVisible()
    await expect(alert).toContainText('账号或密码错误')
    await expect(alert).toContainText('trace_id')
    await expect(page).toHaveURL(/\/login/)
  })

  test('未登录访问受保护页面跳转登录并携带 redirect', async ({ page }) => {
    await page.goto('/finance/orders')
    await page.waitForURL(/\/login\?redirect=/)

    await page.getByPlaceholder('请输入账号').fill(ADMIN_USER)
    await page.getByPlaceholder('请输入密码').fill(ADMIN_PASSWORD)
    await page.getByRole('button', { name: '登录', exact: true }).click()

    await page.waitForURL(/\/finance\/orders$/)
    await expect(page.locator('.page-title h2')).toHaveText('订单管理')
  })

  test('退出登录后会话被清空', async ({ page }) => {
    await loginAdmin(page)

    await page.locator('.topbar .user').click()
    await page.getByText('退出登录').click()

    await page.waitForURL(/\/login$/)
    await expectToast(page, '已退出登录')
    const stored = await page.evaluate(() => ({
      session: sessionStorage.getItem('recruit_admin_session'),
      readonly: sessionStorage.getItem('recruit_admin_readonly')
    }))
    expect(stored.session).toBeNull()
    expect(stored.readonly).toBeNull()
  })
})
