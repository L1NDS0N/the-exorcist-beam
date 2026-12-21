import { expect, type Browser, type BrowserContextOptions, type Page } from '@playwright/test'

/** Navegador sem conta: convidado ou telão. */
export async function stranger(browser: Browser, options: BrowserContextOptions, url: string) {
  const page = await (await browser.newContext(options)).newPage()
  page.on('dialog', (d) => d.accept())
  await page.goto(url)
  return page
}

/** Sala com o anfitrião em `page`, um convidado por apelido e o telão, cada um no seu navegador. */
export async function openTable(page: Page, browser: Browser, options: BrowserContextOptions, nicks: string[]) {
  page.on('dialog', (d) => d.accept())
  const { code } = await (await page.request.post('/api/games/rooms')).json()
  await page.goto(`/sala/${code}`)
  const tv = await stranger(browser, { viewport: { width: 1024, height: 600 }, isMobile: false }, `/tv?sala=${code}`)
  const guests: Page[] = []
  for (const nick of nicks) {
    const g = await stranger(browser, options, `/sala/${code}`)
    await g.getByLabel('Seu apelido').fill(nick)
    await g.getByRole('button', { name: 'Entrar no jogo' }).click()
    await expect(page.getByTestId('players')).toContainText(nick)
    guests.push(g)
  }
  const end = async () => {
    await page.getByRole('button', { name: 'Jogar outra' }).click()
    await page.getByRole('button', { name: 'Encerrar a sala' }).click()
    await expect(page.getByText('A sala foi encerrada.')).toBeVisible()
    for (const p of [tv, ...guests]) await p.context().close()
  }
  return { tv, guests, end }
}
