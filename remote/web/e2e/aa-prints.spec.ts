import { test, type Page } from '@playwright/test'
import { ensureLogin } from './login'
const shot = async (page: Page, n: string) => {
  await page.waitForTimeout(700)
  const b = (await page.screenshot({ type: 'jpeg', quality: 45, scale: 'css' })).toString('base64')
  for (let i = 0; i * 3000 < b.length; i++) console.log(`@@${n}@@${b.slice(i * 3000, (i + 1) * 3000)}`)
}
const go = (page: Page, n: string) => page.getByRole('navigation', { name: 'Seções' }).locator('visible=true').getByRole('button', { name: n }).click({ timeout: 4000 })
test.only('prints temporarios', async ({ page, isMobile }) => {
  await ensureLogin(page)
  await page.goto('/')
  await page.getByTestId('app').first().waitFor()
  await shot(page, isMobile ? 'cel-inicio' : 'pc-inicio')
  if (isMobile) return
  await go(page, 'Monitor'); await shot(page, 'pc-monitor')
  await page.setViewportSize({ width: 1024, height: 768 }); await go(page, 'Início'); await shot(page, 'pc-1024')
})
for (const [name, wait] of [['espera', 1500], ['rapido', 0]] as const) {
  test.only(`trava ${name}`, async ({ page, isMobile }) => {
    const log = (...a: unknown[]) => console.log('##', isMobile ? 'cel' : 'pc', name, ...a)
    page.on('pageerror', (e) => log('pageerror', e.message.slice(0, 300)))
    page.on('console', (m) => log('console', m.text().slice(0, 300)))
    await ensureLogin(page)
    await page.goto('/')
    await page.getByTestId('preview-thumb').locator('img').waitFor()
    const cdp = await page.context().newCDPSession(page)
    const src = new Map<string, string>()
    cdp.on('Debugger.scriptParsed', (s) => src.set(s.scriptId, s.url))
    await cdp.send('Debugger.enable')
    log('antes')
    await go(page, 'Monitor').catch((e) => log('monitor', String(e).slice(0, 200)))
    log('monitor ok')
    await page.waitForTimeout(wait)
    await go(page, 'Início').catch((e) => log('inicio', String(e).slice(0, 900)))
    log('inicio clicado')
    const alive = await Promise.race([page.evaluate(() => document.querySelector('.main')!.innerHTML.slice(0, 200)), new Promise((r) => setTimeout(() => r('TRAVADO'), 3000))])
    log('vivo?', alive)
    if (alive !== 'TRAVADO') return
    for (let i = 0; i < 3; i++) {
      const p = new Promise<any>((r) => cdp.once('Debugger.paused', r))
      cdp.send('Debugger.pause').catch(() => {})
      const ev = await Promise.race([p, new Promise((r) => setTimeout(() => r(null), 2000))]) as any
      if (!ev) { log('sem pausa'); break }
      for (const f of ev.callFrames.slice(0, 14)) {
        const { scriptSource } = await cdp.send('Debugger.getScriptSource', { scriptId: f.location.scriptId })
        const line = scriptSource.split('\n')[f.location.lineNumber] ?? ''
        log(i, src.get(f.location.scriptId)?.split('/').pop(), f.functionName, line.slice(Math.max(0, f.location.columnNumber! - 120), f.location.columnNumber! + 80))
      }
      await cdp.send('Debugger.resume').catch(() => {})
      await new Promise((r) => setTimeout(r, 200))
    }
  })
}
