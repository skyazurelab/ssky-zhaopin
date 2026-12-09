import { expect, test } from '@playwright/test'
import { expectNoPageError, loginAdmin, skipWithoutAdminAccount } from './support/session'

test.describe('招聘主链路', () => {
  test.beforeEach(async ({ page }) => {
    skipWithoutAdminAccount()
    await loginAdmin(page)
  })

  test('职位列表可加载并支持状态筛选', async ({ page }) => {
    await page.goto('/recruit/jobs')
    await expect(page.locator('.page-title h2')).toHaveText('职位管理')
    await expectNoPageError(page)
    await expect(page.locator('.el-table')).toBeVisible()

    await page.locator('.filters .el-select').first().click()
    await page.locator('.el-select-dropdown__item').filter({ hasText: '待审核' }).click()
    await page.getByRole('button', { name: '查询' }).click()

    await expect(page).toHaveURL(/status=pending_review/)
    await expect(page.locator('.el-table')).toBeVisible()
  })

  test('职位详情展示字段，驳回弹窗要求填写原因且取消不产生变更', async ({ page }) => {
    await page.goto('/recruit/jobs')
    const rows = page.locator('.el-table__body-wrapper tbody tr')
    await expect(rows.first()).toBeVisible()

    const firstTitle = rows.first().locator('a')
    if ((await firstTitle.count()) === 0) {
      test.skip(true, 'dev 库暂无职位数据，跳过详情断言')
    }

    await firstTitle.click()
    await page.waitForURL(/\/recruit\/jobs\/\d+$/)
    await expect(page.getByText('职位描述')).toBeVisible()

    await page.getByRole('button', { name: '驳回' }).click()
    const dialog = page.locator('.el-dialog').filter({ hasText: '驳回职位' })
    await expect(dialog).toBeVisible()
    await dialog.getByRole('button', { name: '确认' }).click()
    await expect(page.locator('.el-message--warning').filter({ hasText: '至少 5 个字' })).toBeVisible()

    await dialog.getByRole('button', { name: '取消' }).click()
    await expect(dialog).toBeHidden()
  })

  test('企业列表加载正常', async ({ page }) => {
    await page.goto('/recruit/companies')
    await expect(page.locator('.page-title h2')).toHaveText('企业管理')
    await expectNoPageError(page)
    await expect(page.locator('.el-table')).toBeVisible()
  })

  test('投递与面试列表加载正常', async ({ page }) => {
    await page.goto('/recruit/applications')
    await expect(page.locator('.page-title h2')).toHaveText('投递管理')
    await expectNoPageError(page)

    await page.goto('/recruit/interviews')
    await expect(page.locator('.page-title h2')).toHaveText('面试管理')
    await expectNoPageError(page)
  })
})
