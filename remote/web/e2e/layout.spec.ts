import { expect, test, type Page } from '@playwright/test'
import { openPage } from './menu'
import { ensureLogin } from './login'

const tab = (page: Page, group: string, name: string) => page.getByRole('group', { name: group }).getByRole('button', { name, exact: true })

// cada tela (e aba da Config) que a pessoa admin alcança pelo menu
const screens: [string, (p: Page) => Promise<void>][] = [
  ...['Início', 'Espelho', 'Monitor', 'Apps', 'Jogos', 'Usuários'].map((n) =>
    [n, (p: Page) => openPage(p, n)] as [string, (p: Page) => Promise<void>]),
  ...['Controle', 'Projetor', 'Painel', 'Rede', 'Conta', 'IA'].map((n) =>
    [`Config > ${n}`, async (p: Page) => {
      await openPage(p, 'Config')
      await tab(p, 'Seção da configuração', n).click()
    }] as [string, (p: Page) => Promise<void>]),
]

test.beforeEach(async ({ page }) => {
  await ensureLogin(page)
  await page.goto('/')
  await expect(page.getByTestId('now-title')).toBeVisible()
})

test('nenhum tooltip sai da tela nem repete o texto do botão', async ({ page }) => {
  test.slow()
  const vp = page.viewportSize()!
  for (const [name, open] of screens) {
    await open(page)
    await expect(page.getByTestId('chunk-loading')).toHaveCount(0)
    await expect(page.locator('main .skeleton')).toHaveCount(0) // a lista de elementos é por posição: só vale com a tela carregada
    for (const el of (await page.locator('[data-tip]:visible').all()).slice(0, 25)) {
      // relê a cada tentativa: o elemento é por posição, e a tela pode terminar de carregar no meio
      await expect(async () => {
        if (!(await el.count())) return
        // mostra e mede no mesmo passo: qualquer rolagem esconde o tooltip, e entre duas chamadas ele sumiria
        const t = await el.evaluate((e) => {
          e.dispatchEvent(new PointerEvent('pointerover', { bubbles: true, pointerType: 'mouse' }))
          const box = document.querySelector('[role="tooltip"]')!
          const b = box.getBoundingClientRect()
          return { text: (e.textContent ?? '').trim().toLowerCase(), say: (e.getAttribute('data-tip') ?? '').trim(), shown: box.textContent, x: b.x, y: b.y, w: b.width, h: b.height }
        }, undefined, { timeout: 500 })
        expect(t.say.toLowerCase(), `${name}: tooltip repete o botão`).not.toBe(t.text)
        expect(t.shown).toBe(t.say)
        expect(t.w > 0 && t.x >= 0 && t.y >= 0 && t.x + t.w <= vp.width && t.y + t.h <= vp.height, `${name}: ${JSON.stringify(t)}`).toBe(true)
      }).toPass({ timeout: 5000 })
    }
  }
})

test('botões com altura de toque e nada estoura a largura da tela', async ({ page }) => {
  test.slow()
  for (const [name, open] of screens) {
    await open(page)
    await expect(page.getByTestId('chunk-loading')).toHaveCount(0)
    const small = await page.locator('main button:visible').evaluateAll((l) => l
      .filter((b) => !b.closest('.pill, .q-item') && b.getBoundingClientRect().height < 37.5)
      .map((b) => `${b.textContent || b.getAttribute('aria-label')} (${Math.round(b.getBoundingClientRect().height)}px)`))
    expect(small, name).toEqual([])
    expect(await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth), name).toBeLessThanOrEqual(0)
  }
})

test('botão flutuante do controle fica preso no canto direito', async ({ page, isMobile }) => {
  test.skip(!isMobile)
  await openPage(page, 'Monitor') // na Início o controle já está na tela
  const b = (await page.getByRole('button', { name: 'Abrir controle' }).boundingBox())!
  const vp = page.viewportSize()!
  expect(Math.round(vp.width - b.x - b.width)).toBe(16)
  expect(b.y + b.height).toBeLessThan(vp.height)
})

test('Config no celular: lista de seções, e o menu volta para ela', async ({ page, isMobile }) => {
  test.skip(!isMobile)
  await openPage(page, 'Config')
  const list = page.getByRole('group', { name: 'Seção da configuração' })
  await expect(list.getByRole('button')).toHaveCount(6)
  await tab(page, 'Seção da configuração', 'Projetor').click()
  await expect(page.getByTestId('idle-enabled')).toBeVisible()
  await expect(list).toHaveCount(0)
  await page.getByRole('button', { name: 'Voltar às configurações' }).click()
  await tab(page, 'Seção da configuração', 'Controle').click()
  await expect(page.getByTestId('shortcuts-config')).toBeVisible()
  await openPage(page, 'Config')
  await expect(list).toBeVisible()
})

test('Config em abas e subabas, lembradas ao recarregar', async ({ page, isMobile }) => {
  test.skip(isMobile)
  await openPage(page, 'Config')
  await expect(page.getByTestId('shortcuts-config')).toBeVisible()
  await tab(page, 'Seção da configuração', 'Projetor').click()
  await expect(page.getByTestId('idle-enabled')).toBeVisible()
  await expect(page.getByTestId('thermal-enabled')).toBeVisible()
  await expect(page.getByTestId('shortcuts-config')).toHaveCount(0)
  await page.reload()
  await openPage(page, 'Config')
  await expect(page.getByTestId('thermal-enabled')).toBeVisible()
})

test('logs ao vivo: nível, app, texto, pausa e download', async ({ page }) => {
  await openPage(page, 'Monitor')
  await tab(page, 'Seção do monitor', 'Logs').click()
  const logs = page.getByTestId('logs')
  const lines = logs.locator('.log-line')
  await expect(lines.filter({ hasText: 'ExoPlayerImpl' }).first()).toBeVisible()
  await expect(lines.filter({ hasText: 'MediaCodec' }).first()).toContainText('com.amazon.amazonvideo.livingroom')

  await logs.getByRole('combobox', { name: 'App', exact: true }).selectOption('io.github.aedev.flow')
  await expect(lines.filter({ hasText: 'MediaCodec' })).toHaveCount(0)
  await logs.getByRole('combobox', { name: 'App', exact: true }).selectOption('')

  await logs.getByRole('combobox', { name: 'Nível' }).selectOption('E')
  await expect(lines.filter({ hasText: 'IgnitionPlayer' }).first()).toBeVisible()
  await expect(lines.filter({ hasText: 'ExoPlayerImpl' })).toHaveCount(0)

  await logs.getByRole('button', { name: 'Pausar' }).click()
  const n = await lines.count()
  await page.waitForTimeout(1500) // no simulado, um erro novo a cada 0,8 s
  expect(await lines.count()).toBe(n)
  const [file] = await Promise.all([page.waitForEvent('download'), logs.getByRole('button', { name: 'Baixar' }).click()])
  expect(file.suggestedFilename()).toMatch(/^projetor-.*\.log$/)
  await logs.getByRole('button', { name: 'Continuar' }).click()
  await expect.poll(() => lines.count()).toBeGreaterThan(n)

  await logs.getByLabel('Filtrar por tag ou texto').fill('não existe')
  await expect(logs.getByText('Nenhuma linha com esses filtros')).toBeVisible()
})

test('Jogos: a lista cabe no cartão e não passa por cima do ranking', async ({ page }) => {
  await ensureLogin(page)
  await page.goto('/')
  await openPage(page, 'Jogos')
  await expect(page.getByTestId('game-item').first()).toBeVisible()
  const over = await page.locator('.g-card').first().evaluate((e) => e.scrollHeight - e.clientHeight)
  expect(over).toBeLessThanOrEqual(1)
})
