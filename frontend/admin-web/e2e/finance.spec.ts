import { expect, test } from '@playwright/test'
import { expectNoPageError, loginAdmin, skipWithoutAdminAccount } from './support/session'

test.describe('交易与退款', () => {
  test.beforeEach(async ({ page }) => {
    skipWithoutAdminAccount()
    await loginAdmin(page)
  })

  test('订单列表与详情可加载', async ({ page }) => {
    await page.goto('/finance/orders')
    await expect(page.locator('.page-title h2')).toHaveText('订单管理')
    await expectNoPageError(page)
    await expect(page.locator('.el-table')).toBeVisible()

    const rows = page.locator('.el-table__body-wrapper tbody tr')
    if ((await rows.count()) === 0) {
      test.skip(true, 'dev 库暂无订单数据（可执行 e2e/support/dev-seed.sql），跳过详情断言')
    }
    const firstOrderLink = rows.first().locator('a')
    if ((await firstOrderLink.count()) === 0) {
      test.skip(true, 'dev 库暂无订单数据，跳过详情断言')
    }
    await firstOrderLink.click()
    await page.waitForURL(/\/finance\/orders\/\d+$/)
    await expect(page.getByText('订单金额')).toBeVisible()
    await expect(page.getByText('已退金额')).toBeVisible()
  })

  test('退款弹窗校验原因长度且取消不提交', async ({ page }) => {
    await page.goto('/finance/orders')
    await expect(page.locator('.page-title h2')).toHaveText('订单管理')

    const refundButton = page.locator('.el-table__body-wrapper tbody tr').getByRole('button', { name: '退款' }).first()
    await expect(page.locator('.el-table__body-wrapper')).toBeVisible()
    await expect(page.locator('.el-loading-mask')).toHaveCount(0)
    if ((await refundButton.count()) === 0) {
      test.skip(true, 'dev 库暂无“已支付”订单，跳过退款弹窗断言')
    }
    await refundButton.click()

    const dialog = page.locator('.el-dialog').filter({ hasText: '订单退款' })
    await expect(dialog).toBeVisible()
    await expect(dialog.getByText('实付金额')).toBeVisible()
    await expect(dialog.getByText('已退金额')).toBeVisible()

    await dialog.getByRole('button', { name: '确认退款' }).click()
    await expect(page.locator('.el-message--warning').filter({ hasText: '至少 5 个字的退款原因' })).toBeVisible()

    await dialog.getByRole('button', { name: '取消' }).click()
    await expect(dialog).toBeHidden()
  })

  test('发票列表可加载', async ({ page }) => {
    await page.goto('/finance/invoices')
    await expect(page.locator('.page-title h2')).toHaveText('发票管理')
    await expectNoPageError(page)
  })

  test('套餐与订阅两个标签可加载', async ({ page }) => {
    await page.goto('/finance/plans')
    await expect(page.locator('.page-title h2')).toHaveText('套餐与订阅')
    await expectNoPageError(page)

    await expect(page.getByRole('tab', { name: '套餐模板' })).toBeVisible()
    await expect(page.getByRole('tab', { name: '企业订阅' })).toBeVisible()
    await expect(page.locator('.plan-card, .el-empty').first()).toBeVisible()

    await page.getByRole('tab', { name: '企业订阅' }).click()
    await expect(page.locator('.el-table__header')).toContainText('配额用量')
    await expect(page.locator('.el-table__header')).toContainText('剩余天数')
    const rows = page.locator('.el-table__body-wrapper tbody tr')
    const empty = page.locator('.el-table__empty-text')
    await expect(rows.first().or(empty)).toBeVisible()
  })

  test('生效中的企业订阅二次确认后可取消', async ({ page }) => {
    await page.goto('/finance/plans')
    await page.getByRole('tab', { name: '企业订阅' }).click()
    await expect(page.locator('.el-table__header')).toBeVisible()
    await expect(page.locator('.el-loading-mask')).toHaveCount(0)

    const body = page.locator('.el-table__body-wrapper')
    const cancelButton = body.getByRole('button', { name: '取消订阅' }).first()
    if ((await cancelButton.count()) === 0) {
      test.skip(true, 'dev 库暂无生效中订阅（或无 subscription.cancel 权限），跳过取消断言')
    }
    const activeCount = await body.getByRole('button', { name: '取消订阅' }).count()

    await cancelButton.click()
    const dialog = page.locator('.el-message-box').filter({ hasText: '取消订阅' })
    await expect(dialog).toBeVisible()
    await expect(dialog).toContainText('配额立即停止扣减')
    await dialog.getByRole('button', { name: '再想想' }).click()
    await expect(dialog).toBeHidden()
    await expect(body.getByRole('button', { name: '取消订阅' })).toHaveCount(activeCount)

    await cancelButton.click()
    await expect(dialog).toBeVisible()
    await dialog.getByRole('button', { name: '确认取消' }).click()
    await expect(page.locator('.el-message--success').filter({ hasText: '订阅已取消' })).toBeVisible()
    await expect(page.locator('.el-loading-mask')).toHaveCount(0)
    await expect(body.getByRole('button', { name: '取消订阅' })).toHaveCount(activeCount - 1)
    await expectNoPageError(page)
  })

  test('代企业续费弹窗预填企业并提交正确请求', async ({ page }) => {
    await page.goto('/finance/plans')
    await page.getByRole('tab', { name: '企业订阅' }).click()
    await expect(page.locator('.el-table__header')).toBeVisible()
    await expect(page.locator('.el-loading-mask')).toHaveCount(0)

    const rowRenew = page
      .locator('.el-table__body-wrapper tbody tr')
      .getByRole('button', { name: '续费' })
      .first()
    if ((await rowRenew.count()) === 0) {
      test.skip(true, 'dev 库暂无订阅行（或无 subscription.renew 权限），跳过续费弹窗断言')
    }

    let payload: Record<string, any> | null = null
    await page.route('**/admin/v1/companies/*/package-orders', async (route) => {
      payload = route.request().postDataJSON()
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          code: 0,
          msg: 'ok',
          data: {
            order: { id: 1, order_no: 'PO-E2E', type: 'package', status: 'paid', title: '标准版', amount_cent: 9900, payable_cent: 9900, created_at: '', updated_at: '' },
            subscription: {
              id: 1,
              company_id: 12,
              company_name: '星辰科技有限公司',
              package_id: 3,
              package_name: '标准版',
              status: 'active',
              start_at: '2026-12-07T00:00:00+08:00',
              end_at: '2027-01-06T00:00:00+08:00',
              days_left: 30,
              quota: {}
            }
          },
          trace_id: 'e2e-trace-renew'
        })
      })
    })

    await rowRenew.click()
    const dialog = page.locator('.el-dialog').filter({ hasText: '代企业续费' })
    await expect(dialog).toBeVisible()
    await expect(dialog.locator('input').first()).not.toHaveValue('')

    await dialog.locator('.el-select').click()
    const dropdown = page.locator('.el-select-dropdown:visible')
    await expect(dropdown).toBeVisible()
    await dropdown.locator('.el-select-dropdown__item').first().click()
    await expect(dropdown).toBeHidden()

    await dialog.getByPlaceholder('线下收款凭证，如对公转账流水号、合同编号').fill('E2E 对公转账')
    await dialog.getByRole('button', { name: '确认开通' }).click()

    await expect(page.locator('.el-message--success').filter({ hasText: '开通' })).toBeVisible()
    expect(payload).not.toBeNull()
    expect(payload!.package_id).toBeGreaterThan(0)
    expect(payload!.remark).toBe('E2E 对公转账')
    await expect(dialog).toBeHidden()
    await expectNoPageError(page)
  })

  test('接口失败时 trace_id 可一键复制', async ({ page }) => {
    await page.context().grantPermissions(['clipboard-read', 'clipboard-write'])
    await page.route('**/admin/v1/subscriptions**', (route) =>
      route.fulfill({
        status: 500,
        contentType: 'application/json',
        body: JSON.stringify({ code: 500, msg: '服务暂时不可用', trace_id: 'e2e-trace-0001' })
      })
    )

    await page.goto('/finance/plans')
    await page.getByRole('tab', { name: '企业订阅' }).click()

    const alert = page.locator('.el-alert--error').first()
    await expect(alert).toContainText('服务暂时不可用')
    await expect(alert).toContainText('trace_id: e2e-trace-0001')
    await alert.getByRole('button', { name: '复制' }).click()
    await expect(page.locator('.el-message--success').filter({ hasText: 'trace_id 已复制' })).toBeVisible()
    expect(await page.evaluate(() => navigator.clipboard.readText())).toBe('e2e-trace-0001')
  })
})
