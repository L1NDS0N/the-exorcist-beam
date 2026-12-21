// Gera os PNGs da marca a partir dos SVGs (usa o Edge via Playwright, ja instalado no web/).
import { chromium } from '../web/node_modules/playwright/index.mjs'
import { readFileSync, mkdirSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
const here = dirname(fileURLToPath(import.meta.url))
const out = [
  ['icon.svg', 192, 192, '../web/public/icon-192.png'],
  ['icon.svg', 512, 512, '../web/public/icon-512.png'],
  ['icon.svg', 180, 180, '../web/public/apple-touch-icon.png'],
  ['icon.svg', 96, 96, '../apk/res/mipmap-xhdpi/ic_launcher.png'],
  ['icon.svg', 144, 144, '../apk/res/mipmap-xxhdpi/ic_launcher.png'],
  ['banner.svg', 320, 180, '../apk/res/drawable-xhdpi/banner.png'],
  ['banner.svg', 1280, 720, 'banner-1280.png'],
]
const b = await chromium.launch({ channel: 'msedge' })
const p = await b.newPage()
for (const [svg, w, h, dest] of out) {
  await p.setViewportSize({ width: w, height: h })
  await p.setContent(`<style>html,body{margin:0;background:transparent}svg{width:${w}px;height:${h}px;display:block}</style>${readFileSync(join(here, svg), 'utf8')}`)
  mkdirSync(dirname(join(here, dest)), { recursive: true })
  await p.screenshot({ path: join(here, dest), omitBackground: true })
}
await b.close()
console.log('ok', out.length)
