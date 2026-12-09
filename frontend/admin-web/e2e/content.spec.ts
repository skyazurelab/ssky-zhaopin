import { expect, test } from '@playwright/test'
import { confirmMessageBox, expectNoPageError, expectToast, loginAdmin, skipWithoutAdminAccount } from './support/session'

test.describe('内容运营', () => {
  test.beforeEach(async ({ page }) => {
    skipWithoutAdminAccount()
    await loginAdmin(page)
  })

  test('资讯创建 → 发布 → 下线 → 删除闭环', async ({ page }) => {
    const title = `E2E 自动化-${Date.now()}`

    await page.goto('/content/articles/new')
    await expect(page.locator('.page-title h2')).toHaveText('新建资讯')
    await page.getByPlaceholder('请输入标题').fill(title)
    await page.getByPlaceholder('支持 Markdown 风格的纯文本').fill('E2E 自动化正文：用于回归资讯发布链路，可在用例结束后自动删除。')
    await page.getByRole('button', { name: '保存' }).click()

    await expectToast(page, '创建成功')
    await page.waitForURL(/\/content\/articles\/\d+$/)

    await page.goto('/content/articles')
    await page.getByPlaceholder('标题关键词').fill(title)
    await page.getByRole('button', { name: '查询' }).click()

    const row = page.locator('.el-table__body-wrapper tbody tr').filter({ hasText: title }).first()
    await expect(row).toBeVisible()

    await row.getByRole('button', { name: '发布' }).click()
    await expectToast(page, '已发布')
    await expect(row.getByText('已发布')).toBeVisible()

    await row.getByRole('button', { name: '下线' }).click()
    await confirmMessageBox(page)
    await expectToast(page, '已下线')
    await expect(row.getByText('已下线')).toBeVisible()

    await row.getByRole('button', { name: '删除' }).click()
    await confirmMessageBox(page)
    await expectToast(page, '已删除')
    await expect(page.locator('.el-table__body-wrapper')).not.toContainText(title)
  })

  test('内容审核与招聘会页面可加载', async ({ page }) => {
    await page.goto('/content/moderation')
    await expect(page.locator('.page-title h2')).toHaveText('内容审核')
    await expectNoPageError(page)

    await page.goto('/content/job-fairs')
    await expect(page.locator('.page-title h2')).toHaveText('招聘会')
    await expectNoPageError(page)
  })
})
