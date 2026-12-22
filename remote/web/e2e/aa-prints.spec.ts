import { test } from '@playwright/test'
import { ensureLogin } from './login'
test('prints temporarios', async ({ page, isMobile }) => {
  await ensureLogin(page)
  const shot = async (n: string) => {
    await page.waitForTimeout(700)
    const b = (await page.screenshot({ type: 'jpeg', quality: 45, scale: 'css' })).toString('base64')
    for (let i = 0; i * 3000 < b.length; i++) console.log(`@@${n}@@${b.slice(i * 3000, (i + 1) * 3000)}`)
  }
  const go = (n: string) => page.getByRole('navigation', { name: 'Seções' }).locator('visible=true').getByRole('button', { name: n }).click()
  await page.goto('/')
  await page.getByTestId('app').first().waitFor()
  await shot(isMobile ? 'cel-inicio' : 'pc-inicio')
  if (isMobile) return
  await go('Monitor'); await shot('pc-monitor')
  await page.setViewportSize({ width: 1024, height: 768 }); await go('Início'); await shot('pc-1024')
})
