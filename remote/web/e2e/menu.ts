import type { Page } from '@playwright/test'

/** Abre uma tela pelo menu: lateral no PC, barra de baixo no celular (direto ou pelo "Mais"). */
export async function openPage(page: Page, name: string) {
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  const direct = nav.getByRole('button', { name, exact: true })
  await nav.getByRole('button').first().waitFor()
  if (await direct.count()) return direct.click()
  await nav.getByRole('button', { name: 'Mais' }).click()
  await page.getByRole('dialog', { name: 'Mais' }).getByRole('button', { name, exact: true }).click()
}
