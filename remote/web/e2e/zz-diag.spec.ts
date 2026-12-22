import { test } from '@playwright/test'
import { ensureLogin } from './login'
import { openTable } from './sala'
test('diag', async ({ page, browser, contextOptions }) => {
  test.setTimeout(60_000)
  await ensureLogin(page)
  await openTable(page, browser, contextOptions, ['Bia'])
  await page.getByTestId('game-item').filter({ hasText: 'Megasenha' }).click()
  await page.getByLabel('Tema').selectOption('meu')
  await page.getByLabel('Voltas').selectOption('1')
  await page.getByLabel(/^Palavras/).fill('Girassol\nMaçã\nCachoeira\nTrovão\nDominó')
  const b = page.getByRole('button', { name: 'Começar' })
  const look = (el: Element) => {
    const d = document.scrollingElement!, r = el.getBoundingClientRect(), vv = visualViewport!
    const path: string[] = []
    for (let e = el.parentElement; e; e = e.parentElement) { const c = getComputedStyle(e); if (/auto|scroll|hidden/.test(c.overflowY + c.overflowX) || c.position !== 'static') path.push(`${e.tagName}.${e.className}:${c.position}/${c.overflowX}/${c.overflowY}`) }
    const at = document.elementFromPoint(r.x + r.width / 2, r.y + r.height / 2)
    return JSON.stringify({ r: [r.x, r.y, r.width, r.height].map(Math.round), top: Math.round(d.scrollTop), sh: d.scrollHeight, sw: d.scrollWidth, cw: d.clientWidth, ih: innerHeight, iw: innerWidth,
      vv: [vv.width, vv.height, vv.offsetTop, vv.pageTop, vv.scale].map((n) => +n.toFixed(2)), at: at?.outerHTML.slice(0, 80), path,
      wide: [...document.querySelectorAll('main *')].filter((e) => e.getBoundingClientRect().right > innerWidth + 1).slice(0, 5).map((e) => `${e.tagName}.${e.className} ${Math.round(e.getBoundingClientRect().right)}`) })
  }
  console.log('DIAG agora', await b.evaluate(look))
  for (const block of ['nearest', 'end', 'center', 'start'] as const) {
    await b.evaluate((e, block) => e.scrollIntoView({ block }), block)
    console.log('DIAG', block, await b.evaluate(look))
    await page.waitForTimeout(400)
    console.log('DIAG +400ms', block, await b.evaluate(look))
  }
  await b.click({ timeout: 8000 }).catch((e) => console.log('DIAG clique', String(e).slice(0, 2500)))
})
