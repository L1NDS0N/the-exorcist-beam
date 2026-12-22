import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'

// Reconhecimento de voz falso: "ouve" a frase guardada em window.__fala.
test.beforeEach(async ({ page }) => {
  await page.addInitScript(() => {
    class FakeSpeech {
      lang = ''; interimResults = false; maxAlternatives = 1
      onresult: ((e: unknown) => void) | null = null
      onend: (() => void) | null = null
      onerror: ((e: unknown) => void) | null = null
      start() {
        setTimeout(() => {
          this.onresult?.({ results: [[{ transcript: (window as unknown as { __fala: string }).__fala }]] })
          this.onend?.()
        }, 50)
      }
      stop() { this.onend?.() }
    }
    // o Chromium novo tem SpeechRecognition sem prefixo, que o painel usa primeiro
    const w = window as unknown as { SpeechRecognition: unknown; webkitSpeechRecognition: unknown }
    w.SpeechRecognition = FakeSpeech
    w.webkitSpeechRecognition = FakeSpeech
  })
  await ensureLogin(page)
  await page.goto('/')
  await expect(page.getByTestId('now-title')).toBeVisible()
})

test('comando de voz pausa o projetor', async ({ page }) => {
  await page.evaluate(() => { (window as unknown as { __fala: string }).__fala = 'pausar' })
  await page.getByRole('button', { name: 'Voz' }).locator('visible=true').first().click()
  await expect(page.getByRole('status')).toContainText('Pausando')
  const calls = (await (await page.request.get('/api/debug/calls')).json()) as string[]
  expect(calls.some((c) => c.includes('keyevent 127'))).toBe(true)
})

test('frase desconhecida mostra o que dá para falar', async ({ page }) => {
  await page.evaluate(() => { (window as unknown as { __fala: string }).__fala = 'qual a previsão do tempo' })
  await page.getByRole('button', { name: 'Voz' }).locator('visible=true').first().click()
  await expect(page.getByRole('status')).toContainText('abrir Prime')
})
