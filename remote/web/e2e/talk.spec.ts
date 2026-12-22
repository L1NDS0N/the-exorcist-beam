import { expect, test } from '@playwright/test'
import http from 'node:http'
import { ensureLogin } from './login'

// Microfone falso do Chromium (tom de teste) e permissao concedida, sem dialogo.
test.use({
  launchOptions: { args: ['--use-fake-device-for-media-stream', '--use-fake-ui-for-media-stream'] },
  permissions: ['microphone'],
})

const LOCAL = `http://127.0.0.1:${Number(process.env.PW_PORT ?? '8399') + 1000}`

type Got = { type: number; lagMs: number }

/** Faz o papel do app do projetor: le o fluxo local e mede o atraso de cada quadro (relogio do quadro x chegada). */
function projector(): { frames: Got[]; stop(): void; ready: Promise<number> } {
  const frames: Got[] = []
  let req: http.ClientRequest
  const ready = new Promise<number>((done) => {
    req = http.get(`${LOCAL}/talk/stream`, (res) => {
      done(res.statusCode ?? 0)
      let buf = Buffer.alloc(0)
      res.on('data', (c: Buffer) => {
        const now = Date.now()
        buf = Buffer.concat([buf, c])
        while (buf.length >= 2 && buf.length >= 2 + buf.readUInt16BE(0)) {
          const n = buf.readUInt16BE(0)
          const f = buf.subarray(2, 2 + n)
          buf = buf.subarray(2 + n)
          frames.push({ type: f[0], lagMs: (now >>> 0) - f.readUInt32BE(3) })
        }
      })
    })
    req.on('error', () => done(0))
  })
  return { frames, ready, stop: () => req.destroy() }
}

test('segurar para falar: quadros chegam ao projetor com baixa latencia', async ({ page, browserName }, info) => {
  test.skip(browserName !== 'chromium', 'microfone falso so no Chromium')
  await ensureLogin(page)
  await page.goto('/')
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Espelho' }).click()
  await page.getByRole('button', { name: 'Enviar mídia' }).click()
  const btn = page.getByTestId('talk-hold')
  await expect(btn).toBeVisible()

  // primeira pressao abre microfone e conexao (o agente "abre" o TalkService)
  const box = (await btn.boundingBox())!
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2)
  await page.mouse.down()
  await expect(btn).toHaveAttribute('aria-pressed', 'true')
  await page.mouse.up()
  const calls = (await (await page.request.get('/api/debug/calls')).json()) as string[]
  expect(calls.some((c) => c.includes('TalkService'))).toBe(true)

  const tv = projector()
  expect(await tv.ready).toBe(200)
  await page.mouse.down()
  await expect(btn).toHaveAttribute('aria-pressed', 'true')
  await page.waitForTimeout(3000)
  await page.mouse.up()
  await expect(btn).toHaveAttribute('aria-pressed', 'false')
  await expect.poll(() => tv.frames.some((f) => f.type === 4)).toBe(true)
  tv.stop()

  const audio = tv.frames.filter((f) => f.type === 1 || f.type === 2)
  expect(tv.frames[0].type).toBe(3) // inicio (abaixa a midia)
  expect(audio.length).toBeGreaterThan(50) // ~150 quadros de 20 ms em 3 s (DTX pode cortar silencio)
  const lags = audio.map((f) => f.lagMs).sort((a, b) => a - b)
  const p50 = lags[Math.floor(lags.length / 2)], p95 = lags[Math.floor(lags.length * 0.95)]
  const kind = audio[0].type === 1 ? 'Opus' : 'PCM'
  info.annotations.push({ type: 'latencia', description: `${kind}: ${audio.length} quadros, p50 ${p50} ms, p95 ${p95} ms, max ${lags[lags.length - 1]} ms` })
  console.log(`latencia painel->agente->projetor (${kind}): quadros=${audio.length} p50=${p50}ms p95=${p95}ms max=${lags[lags.length - 1]}ms`)
  expect(p95).toBeLessThan(150)
})
