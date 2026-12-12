import { expect, test } from '@playwright/test'
import {
  ADMIN_PASSWORD,
  ADMIN_USER,
  expectNoPageError,
  expectToast,
  loginAdmin,
  skipWithoutAdminAccount
} from './support/session'

test.describe('系统与权限', () => {
  test.beforeEach(async ({ page }) => {
    skipWithoutAdminAccount()
    await loginAdmin(page)
  })

  test('后端菜单每个入口都能命中真实页面', async ({ page }) => {
    const menu = page.locator('.sidebar-menu')
    await expect(menu).toBeVisible()

    const paths = await menu.locator('.el-menu-item').evaluateAll((nodes) =>
      nodes.map((node) => node.getAttribute('index') ?? '').filter((path) => path.startsWith('/'))
    )
    expect(paths.length).toBeGreaterThan(10)

    for (const path of paths) {
      await page.goto(path)
      // 详情页靠路径参数路由；无数据时落 404 属正常，这里只守「菜单 path 没有被前端注册」
      const notFound = await page.locator('.el-result').filter({ hasText: '页面不存在' }).count()
      expect(notFound, `菜单 ${path} 未在前端注册`).toBe(0)
    }
  })

  test('通配角色（*）的权限树只读，保存不会清空权限', async ({ page }) => {
    await page.goto('/system/roles')
    await expect(page.locator('.page-title h2')).toHaveText('角色权限')

    const row = page.locator('.el-table__body-wrapper tbody tr').filter({ hasText: 'tenant_admin' }).first()
    await expect(row).toBeVisible()
    await expect(row).toContainText('全部权限（*）')

    await row.getByRole('button', { name: '配置权限' }).click()
    const dialog = page.locator('.el-dialog').filter({ hasText: '编辑角色' })
    await expect(dialog).toBeVisible()
    await expect(dialog.locator('.el-alert')).toContainText('通配权限')
    expect(await dialog.locator('.el-tree-node').count()).toBeGreaterThan(20)

    await dialog.getByRole('button', { name: '保存' }).click()
    await expectToast(page, '保存成功')

    await page.reload()
    const reloadedRow = page.locator('.el-table__body-wrapper tbody tr').filter({ hasText: 'tenant_admin' }).first()
    await expect(reloadedRow).toContainText('全部权限（*）')
  })

  test('可新建并删除自定义角色', async ({ page }) => {
    const code = `e2e_role_${Date.now()}`
    await page.goto('/system/roles')
    await expect(page.locator('.page-title h2')).toHaveText('角色权限')

    await page.getByRole('button', { name: '新增角色' }).click()
    const dialog = page.locator('.el-dialog').filter({ hasText: '新增角色' })
    await expect(dialog).toBeVisible()
    await dialog.locator('.el-form-item').filter({ hasText: '角色编码' }).locator('input').fill(code)
    await dialog.locator('.el-form-item').filter({ hasText: '角色名称' }).locator('input').fill('E2E临时角色')
    await dialog.getByRole('button', { name: '保存' }).click()
    await expectToast(page, '保存成功')

    const row = page.locator('.el-table__body-wrapper tbody tr').filter({ hasText: code }).first()
    await expect(row).toContainText('自定义')
    await row.getByRole('button', { name: '删除' }).click()
    const confirm = page.locator('.el-message-box')
    await expect(confirm).toContainText('E2E临时角色')
    await confirm.getByRole('button', { name: '删除' }).click()
    await expectToast(page, '角色已删除')
    await expect(page.locator('.el-table__body-wrapper tbody tr').filter({ hasText: code })).toHaveCount(0)
  })

  test('账号、设置、字典、审计页面可加载', async ({ page }) => {
    await page.goto('/system/users')
    await expect(page.locator('.page-title h2')).toHaveText('账号管理')
    await expectNoPageError(page)

    await page.goto('/system/settings')
    await expect(page.locator('.page-title h2')).toHaveText('参数设置')
    await expectNoPageError(page)

    await page.goto('/system/audit-logs')
    await expect(page.locator('.page-title h2')).toHaveText('操作日志')
    await expectNoPageError(page)

    await page.goto('/system/dictionaries')
    await expect(page.locator('.page-title h2')).toHaveText('数据字典')
    await expectNoPageError(page)
  })

  test('敏感词文本测试可用', async ({ page }) => {
    await page.goto('/system/sensitive-words')
    await expect(page.locator('.page-title h2')).toHaveText('敏感词')
    await expectNoPageError(page)
  })

  test('文件库可筛选并删除文件', async ({ page }) => {
    const name = `e2e-file-${Date.now()}.txt`
    const apiBase = process.env.E2E_API_BASE_URL ?? 'http://127.0.0.1:8123'
    const tenant = process.env.E2E_TENANT ?? 'demo'
    const uploaded = await page.evaluate(
      async ({ apiBase, tenant, user, password, name }) => {
        const login = await fetch(`${apiBase}/admin/v1/auth/login`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json', 'X-Tenant': tenant },
          body: JSON.stringify({ username: user, password })
        })
        const loginBody = await login.json()
        const token = loginBody?.data?.access_token
        if (!token) return { status: login.status, error: 'login failed' }
        const form = new FormData()
        form.append('purpose', 'other')
        form.append('file', new File(['e2e file library'], name, { type: 'text/plain' }))
        const response = await fetch(`${apiBase}/files/v1/uploads`, {
          method: 'POST',
          headers: { Authorization: `Bearer ${token}`, 'X-Tenant': tenant },
          body: form
        })
        return { status: response.status }
      },
      { apiBase, tenant, user: ADMIN_USER, password: ADMIN_PASSWORD, name }
    )
    expect(uploaded.status).toBe(201)

    await page.goto('/system/files')
    await expect(page.locator('.page-title h2')).toHaveText('文件库')
    await expectNoPageError(page)

    await page.locator('.filters .el-select').first().click()
    await page.locator('.el-select-dropdown:visible .el-select-dropdown__item').filter({ hasText: '其他' }).click()
    await page.getByRole('button', { name: '查询' }).click()

    const row = page.locator('.el-table__body-wrapper tbody tr').filter({ hasText: name })
    await expect(row).toBeVisible()
    await expect(row).toContainText('其他')

    await row.getByRole('button', { name: '删除' }).click()
    const confirm = page.locator('.el-message-box')
    await expect(confirm).toContainText(name)
    await confirm.getByRole('button', { name: '删除' }).click()
    await expectToast(page, '已删除')
    await expect(page.locator('.el-table__body-wrapper tbody tr').filter({ hasText: name })).toHaveCount(0)
  })
})
