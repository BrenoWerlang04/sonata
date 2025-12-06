import { test, expect } from '@playwright/test'

test.describe('Home Page', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/')
  })

  test('should display home page title', async ({ page }) => {
    await expect(page.locator('h1')).toContainText('Nuvem de Palavras')
  })

  test('should have create room button', async ({ page }) => {
    const createButton = page.getByRole('link', { name: /criar sala/i })
    await expect(createButton).toBeVisible()
  })

  test('should have join room button', async ({ page }) => {
    const joinButton = page.getByRole('link', { name: /entrar.*sala/i })
    await expect(joinButton).toBeVisible()
  })

  test('should navigate to create room page', async ({ page }) => {
    await page.getByRole('link', { name: /criar sala/i }).click()
    await expect(page).toHaveURL(/.*create/)
  })

  test('should navigate to join room page', async ({ page }) => {
    await page.getByRole('link', { name: /entrar.*sala/i }).click()
    await expect(page).toHaveURL(/.*join/)
  })

  test('should have theme toggle button', async ({ page }) => {
    const themeToggle = page.getByRole('button', { name: /toggle theme/i })
    await expect(themeToggle).toBeVisible()
  })

  test('should toggle theme when clicking theme button', async ({ page }) => {
    const themeToggle = page.getByRole('button', { name: /toggle theme/i })
    const htmlElement = page.locator('html')

    const initialTheme = await htmlElement.getAttribute('data-theme')
    await themeToggle.click()

    await page.waitForTimeout(100)
    const newTheme = await htmlElement.getAttribute('data-theme')

    expect(newTheme).not.toBe(initialTheme)
  })
})
