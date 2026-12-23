import { expect, test, type Page } from '@playwright/test'
import { ensureLogin } from './login'

// Celular estreito (360 px, o do app do celular).
test.use({ viewport: { width: 360, height: 740 } })
test.beforeEach(async ({ page, isMobile }) => {
  test.skip(!isMobile)
  await ensureLogin(page)
  await page.goto('/')
  await expect(page.getByTestId('now-title').locator('visible=true').first()).toBeVisible()
})

const go = (page: Page, name: string) => page.getByRole('navigation', { name: 'Seções' }).locator('visible=true').getByRole('button', { name }).click()

test('abas cabem em uma linha e o botão flutuante não cobre o fim da tela', async ({ page }) => {
  test.slow()
  for (const name of ['Espelho', 'Monitor', 'Apps', 'Jogos', 'Config', 'Usuários']) {
    await go(page, name)
    await expect(page.getByTestId('chunk-loading')).toHaveCount(0)
    const tabs = page.locator('main .seg').first()
    const n = (await tabs.count()) ? await tabs.getByRole('button').count() : 0
    for (let i = 0; i < Math.max(n, 1); i++) {
      if (n) {
        await tabs.getByRole('button').nth(i).click()
        const tops = await tabs.getByRole('button').evaluateAll((l) => l.map((b) => Math.round(b.getBoundingClientRect().top)))
        expect(new Set(tops).size, `${name}: abas em mais de uma linha`).toBe(1)
      }
      await expect(async () => {
        const covered = await page.evaluate(() => {
          scrollTo(0, document.documentElement.scrollHeight)
          const f = document.querySelector('.fab')!.getBoundingClientRect()
          return [...document.querySelectorAll('main :is(button, input, select, textarea, a)')].filter((e) => {
            const r = e.getBoundingClientRect()
            return r.width > 0 && r.right > f.left && r.left < f.right && r.bottom > f.top && r.top < f.bottom
          }).map((e) => e.getAttribute('aria-label') || e.textContent)
        })
        expect(covered, `${name}, aba ${i + 1}`).toEqual([])
      }).toPass({ timeout: 5000 })
    }
  }
})

test('espelho em tela cheia: menu e saída ao alcance do dedo', async ({ page }) => {
  await go(page, 'Espelho')
  await page.getByRole('group', { name: 'Seção da tela' }).getByRole('button', { name: 'Ao vivo' }).click()
  await page.getByTestId('mirror-start').click()
  await page.getByTestId('mirror-fullscreen').click()
  await page.getByTestId('mirror-more').click()
  const menu = page.getByTestId('mirror-menu')
  await menu.getByRole('button', { name: 'Sair da tela cheia' }).click()
  await expect(menu).toHaveCount(0)
  await expect(page.getByTestId('mirror-fullscreen')).toBeInViewport()
})

test('janela: foco entra, Esc fecha e o foco volta para quem abriu', async ({ page }) => {
  const fab = page.getByRole('button', { name: 'Abrir controle' })
  await go(page, 'Monitor')
  await fab.focus()
  await page.keyboard.press('Enter')
  const dlg = page.getByRole('dialog')
  await expect(dlg).toBeVisible()
  expect(await dlg.evaluate((d) => d.contains(document.activeElement))).toBe(true)
  await page.keyboard.press('Escape')
  await expect(dlg).toHaveCount(0)
  await expect(fab).toBeFocused()
})
