import { chromium } from '@playwright/test'
import { pathToFileURL } from 'node:url'
import path from 'node:path'
const dir = path.resolve(process.argv[2])
const b = await chromium.launch({ channel: 'msedge' })
const p = await b.newPage({ deviceScaleFactor: 2, viewport: { width: 1400, height: 900 } })
for (const n of ['player', 'inicio', 'config', 'usuarios']) {
  await p.goto(pathToFileURL(path.join(dir, n + '.html')).href); await p.waitForTimeout(300)
  await p.locator('.cmp').screenshot({ path: path.join(dir, '..', 'img', `proposta-${n}.png`) })
}
await b.close()
