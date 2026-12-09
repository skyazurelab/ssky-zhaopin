import { expect, test } from '@playwright/test'
import { PLATFORM_PASSWORD, PLATFORM_USER, skipWithoutPlatformAccount } from './support/session'

const API = process.env.E2E_API_BASE_URL ?? 'http://127.0.0.1:8000'

test.describe('平台代登录（只读会话）', () => {
  test('票据落地为只读会话，写操作按钮被禁用', async ({ page, request }) => {
    skipWithoutPlatformAccount()

    const login = await request.post(`${API}/platform/v1/auth/login`, {
      data: { username: PLATFORM_USER, password: PLATFORM_PASSWORD }
    })
    expect(login.ok(), `平台登录失败：${login.status()}`).toBeTruthy()
    const platformToken = (await login.json()).data.access_token as string

    const tenants = await request.get(`${API}/platform/v1/tenants?page=1&page_size=50`, {
      headers: { Authorization: `Bearer ${platformToken}` }
    })
    expect(tenants.ok()).toBeTruthy()
    const tenantList = (await tenants.json()).data.list as { id: number; code: string }[]
    const tenant = tenantList.find((item) => item.code === 'demo') ?? tenantList[0]
    test.skip(!tenant, 'dev 库没有租户，无法验证代登录')

    const created = await request.post(`${API}/platform/v1/tenants/${tenant.id}/impersonations`, {
      headers: { Authorization: `Bearer ${platformToken}` },
      data: { reason: 'E2E 自动化：验证代登录只读会话', target: 'admin' }
    })
    expect(created.ok(), `签发代登录票据失败：${created.status()}`).toBeTruthy()
    const ticket = (await created.json()).data.ticket as string
    expect(ticket).toBeTruthy()

    await page.goto(`/auth/impersonate?ticket=${encodeURIComponent(ticket)}`)
    await page.waitForURL(/\/dashboard$/)

    const banner = page.locator('.readonly-banner')
    await expect(banner).toBeVisible()
    await expect(banner).toContainText('只读会话')

    // 代登录会话带只读 refresh token，站内跳转正常
    await page.locator('.sidebar-menu').getByText('招聘管理').click()
    await page.locator('.sidebar-menu').getByText('职位管理').click()
    await page.waitForURL(/\/recruit\/jobs$/)
    await expect(banner).toBeVisible()

    const firstRow = page.locator('.el-table__body-wrapper tbody tr').first()
    if ((await firstRow.count()) === 0) {
      test.skip(true, 'dev 库暂无职位数据，跳过写按钮断言')
    }
    await expect(firstRow).toBeVisible()
    await expect(firstRow.getByRole('button', { name: '通过' })).toBeDisabled()
    await expect(firstRow.getByRole('button', { name: '删除' })).toBeDisabled()

    // 刷新页面后仍应停留在只读会话，而不是掉回登录页
    await page.reload()
    await page.waitForURL(/\/recruit\/jobs$/)
    await expect(page.locator('.readonly-banner')).toBeVisible()
    await expect(page.locator('.readonly-banner')).toContainText('只读会话')
    await expect(firstRow).toBeVisible()
    await expect(firstRow.getByRole('button', { name: '通过' })).toBeDisabled()
  })
})
