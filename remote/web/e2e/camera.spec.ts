import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'

// Camera falsa: um canvas animado no lugar do getUserMedia. facingMode fica registrado para conferir a troca.
test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    const w = window as unknown as { __facing: string[] }
    w.__facing = []
    navigator.mediaDevices.getUserMedia = async (c?: MediaStreamConstraints) => {
      const v = c?.video as MediaTrackConstraints
      w.__facing.push(String((v?.facingMode as { ideal?: string })?.ideal ?? ''))
      const cv = document.createElement('canvas'); cv.width = 320; cv.height = 180
      const g = cv.getContext('2d')!; let n = 0
      setInterval(() => { g.fillStyle = `hsl(${n++ % 360},80%,50%)`; g.fillRect(0, 0, 320, 180) }, 50)
      return cv.captureStream(20)
    }
  })
  await ensureLogin(page)
  await page.goto('/')
  await expect(page.getByTestId('now-title')).toBeVisible()
})

test('camera ao vivo chega ao projetor e troca de camera sem reconectar', async ({ page, context }) => {
  const calls = async () => (await (await page.request.get('/api/debug/calls')).json()) as string[]
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Espelho' }).click()
  await page.getByRole('button', { name: 'Enviar mídia' }).click()
  await page.getByTestId('camera-start').click()
  await expect.poll(async () => (await calls()).some((c) => c.includes('ShareActivity'))).toBe(true)
  const tv = await context.newPage()
  await tv.goto(`http://127.0.0.1:${Number(process.env.PW_PORT ?? '8399') + 1000}/share`)
  await expect.poll(() => tv.evaluate(() => (document.querySelector('video') as HTMLVideoElement).videoWidth), { timeout: 15000 }).toBeGreaterThan(0)
  await expect(page.getByText('Câmera ao vivo no projetor')).toBeVisible()
  await page.getByTestId('camera-flip').click()
  await expect(page.getByTestId('camera-flip')).toContainText('Usar a traseira')
  expect(await page.evaluate(() => (window as unknown as { __facing: string[] }).__facing)).toEqual(['environment', 'user'])
  await expect(page.getByText('Câmera ao vivo no projetor')).toBeVisible() // mesma conexao
  await page.getByTestId('camera-stop').click()
  await expect(tv.getByText('Compartilhamento encerrado')).toBeVisible()
  await page.evaluate(() => localStorage.removeItem('hy300.screenTab'))
})
