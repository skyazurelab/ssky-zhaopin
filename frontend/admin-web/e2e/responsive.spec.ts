import { expect, test } from '@playwright/test'
import { loginAdmin, skipWithoutAdminAccount } from './support/session'

const PAGES = [
  { path: '/dashboard', title: '工作台' },
  { path: '/recruit/jobs', title: '职位管理' },
  { path: '/finance/orders', title: '订单管理' },
  { path: '/finance/plans', title: '套餐与订阅' }
]

const VIEWPORTS = [
  { width: 1024, height: 768 },
  { width: 1280, height: 800 },
  { width: 1440, height: 900 }
]

test.describe('响应式回归（1024 / 1280 / 1440）', () => {
  test.beforeEach(async ({ page }) => {
    skipWithoutAdminAccount()
    await loginAdmin(page)
  })

  for (const viewport of VIEWPORTS) {
    test(`${viewport.width}px 宽度下无页面级横向溢出`, async ({ page }) => {
      await page.setViewportSize(viewport)

      for (const item of PAGES) {
        await page.goto(item.path)
        await expect(page.locator('.page-title h2')).toHaveText(item.title)
        await page.waitForLoadState('networkidle')

        const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
        expect(overflow, `${item.path} 在 ${viewport.width}px 下横向溢出 ${overflow}px`).toBeLessThanOrEqual(1)

        // 1024 下侧栏应自动折叠（64px），1280/1440 展开（224px）
        const sidebarWidth = await page.locator('.sidebar').evaluate((el) => el.getBoundingClientRect().width)
        expect(sidebarWidth, `${viewport.width}px 下侧栏宽度`).toBeLessThanOrEqual(viewport.width < 1200 ? 70 : 230)
        expect(sidebarWidth).toBeGreaterThanOrEqual(viewport.width < 1200 ? 60 : 200)

        await page.screenshot({
          path: `test-results/screens/${item.title}-${viewport.width}.png`,
          fullPage: true
        })
      }
    })
  }
})
