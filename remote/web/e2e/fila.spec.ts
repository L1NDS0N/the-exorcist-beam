import { expect, test } from '@playwright/test'
import { LOCAL_PORT } from '../playwright.config'
import { ensureLogin } from './login'

test('a fila passa para o próximo quando a mídia acaba, se "Tocar em sequência" estiver ligado', async ({ page }) => {
  await ensureLogin(page)
  type Cast = { queue: { id: string }[]; current: number; auto: boolean }
  const cast = async () => (await (await page.request.get('/api/cast')).json()) as Cast
  for (const it of (await cast()).queue) await page.request.delete(`/api/cast/${it.id}`)
  const ids: string[] = []
  for (const n of ['um', 'dois', 'tres']) {
    const r = await page.request.post('/api/cast/link', { data: { url: `https://exemplo.com/${n}.mp4`, play: n === 'um' } })
    ids.push((await r.json()).id)
  }
  const ended = (id: string) => page.request.post(`http://127.0.0.1:${LOCAL_PORT}/player/ended`, { data: { id } })
  const calls = async () => ((await (await page.request.get('/api/debug/calls')).json()) as string[]).filter((c) => c.includes('PlayerActivity')).length

  await page.goto('/')
  await page.getByRole('navigation', { name: 'Seções' }).locator('visible=true').getByRole('button', { name: 'Espelho' }).click()
  await page.getByRole('button', { name: 'Enviar mídia' }).click()
  const now = page.locator('.q-item.current')
  const auto = page.getByTestId('cast-auto')
  await expect(now).toContainText('um.mp4')
  await expect(auto).toBeChecked()

  const opened = await calls()
  expect((await (await ended(ids[0])).json()).title).toBe('dois.mp4')
  await expect(now).toContainText('dois.mp4')
  expect(await calls()).toBe(opened) // o agente não abre tela nenhuma: a luz apagada continua apagada

  await auto.uncheck()
  await expect.poll(async () => (await cast()).auto).toBe(false)
  expect((await ended(ids[1])).status()).toBe(204)
  expect((await cast()).current).toBe(1)
  await expect(auto).not.toBeChecked()

  await auto.check()
  await expect.poll(async () => (await cast()).auto).toBe(true)
  for (const id of ids) await page.request.delete(`/api/cast/${id}`)
})
