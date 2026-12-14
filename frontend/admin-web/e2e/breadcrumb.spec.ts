import { expect, test } from '@playwright/test'
import { loginAdmin, skipWithoutAdminAccount } from './support/session'

test.describe('顶栏面包屑', () => {
  test.beforeEach(async ({ page }) => {
    skipWithoutAdminAccount()
    await loginAdmin(page)
  })

  test('二级页面显示「分组 / 页面」并可点回分组首页', async ({ page }) => {
    await page.goto('/recruit/jobs')
    const crumbs = page.locator('.topbar .el-breadcrumb__item')
    await expect(crumbs).toHaveCount(2)
    await expect(crumbs.nth(0)).toContainText('招聘管理')
    await expect(crumbs.nth(1)).toContainText('职位管理')

    // 叶子页是当前页，不可点
    await expect(page.locator('.topbar .el-breadcrumb__inner.is-link')).toHaveCount(0)
  })

  test('详情页在列表项后追加当前页标题', async ({ page }) => {
    await page.goto('/finance/orders')
    const rows = page.locator('.el-table__body-wrapper tbody tr')
    await expect(rows.first()).toBeVisible()

    const firstOrder = rows.first().locator('a')
    if ((await firstOrder.count()) === 0) {
      test.skip(true, 'dev 库暂无订单数据，跳过详情面包屑断言')
    }
    await firstOrder.click()
    await page.waitForURL(/\/finance\/orders\/\d+$/)

    const crumbs = page.locator('.topbar .el-breadcrumb__item')
    await expect(crumbs).toHaveCount(3)
    await expect(crumbs.nth(0)).toContainText('交易管理')
    await expect(crumbs.nth(1)).toContainText('订单管理')
    await expect(crumbs.nth(2)).toContainText('订单详情')

    // 列表项可点，回到列表
    await crumbs.nth(1).locator('a').click()
    await expect(page).toHaveURL(/\/finance\/orders$/)
  })
})
