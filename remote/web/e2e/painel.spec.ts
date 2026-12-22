import { crc32 } from 'node:zlib'
import { expect, test, type Page } from '@playwright/test'
import { ensureLogin } from './login'

/** Comandos que o agente simulado executou (so existe com -fake-device). */
async function calls(page: Page): Promise<string[]> {
  const r = await page.request.get('/api/debug/calls')
  return (await r.json()) as string[]
}
const sentKey = async (page: Page, code: number) =>
  expect.poll(async () => (await calls(page)).some((c) => c.includes(`keyevent ${code}`) || c.includes(`key ${code}`))).toBe(true)

/** Abre uma aba da Config. */
const configTab = (page: Page, name: string) =>
  page.getByRole('group', { name: 'Seção da configuração' }).getByRole('button', { name, exact: true }).click()

test.beforeEach(async ({ page }) => {
  await ensureLogin(page)
  await page.request.delete('/api/schedule')
  await page.goto('/')
  await expect(page.getByTestId('now-title')).toBeVisible() // painel carregado (atalhos ativos)
})

test('mostra estado e tocando agora', async ({ page }) => {
  await expect(page.getByTestId('now-title')).toHaveText('Pôr do sol na praia')
  await expect(page.getByTestId('tile-temp')).toHaveCount(0) // recolhido por padrao
  await page.getByTestId('stats-toggle').locator('visible=true').first().click()
  await expect(page.getByTestId('tile-temp').locator('visible=true').first()).toContainText('84°')
  await expect(page.getByTestId('preview-thumb').locator('img')).toBeVisible()
})

test('botao OK envia tecla ao projetor', async ({ page }) => {
  await page.getByRole('button', { name: 'OK', exact: true }).first().click()
  await sentKey(page, 23)
})

test('programar pausar + apagar luz em 30 min mostra contagem e cancela', async ({ page, isMobile }) => {
  if (isMobile) await page.getByRole('button', { name: 'Programar' }).first().click()
  else await page.getByRole('navigation', { name: 'Seções' }).first().getByRole('button', { name: 'Programar' }).click()
  const dlg = page.getByRole('dialog', { name: 'Programar' })
  await dlg.getByRole('button', { name: '30 min' }).click()
  await dlg.getByRole('button', { name: /Programar para/ }).click()
  const pill = page.getByTestId('schedule-pill')
  await expect(pill).toContainText(/(29|30):\d\d/)
  const job = await (await page.request.get('/api/schedule')).json()
  expect(job.actions).toEqual(['pause', 'sleep'])
  await pill.getByRole('button', { name: 'Cancelar programação' }).click()
  await expect(pill).toBeHidden()
})

test('digitar texto envia para o projetor', async ({ page, isMobile }) => {
  if (isMobile) await page.getByRole('button', { name: 'Teclado' }).first().click()
  else await page.keyboard.press('t')
  const box = page.getByLabel('Texto para o projetor')
  await box.fill('the boys')
  await box.press('Enter')
  await expect.poll(async () => (await calls(page)).some((c) => c.includes('text the%sboys'))).toBe(true)
})

test('monitor lista temperatura e apps', async ({ page, isMobile }) => {
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Monitor' }).click()
  await expect(page.getByText('soc-thermal')).toHaveCount(0) // nada medido antes de abrir
  await page.getByRole('main').getByTestId('stats-toggle').click()
  await expect(page.getByText('soc-thermal')).toBeVisible()
  await expect(page.getByText(/flow/i).first()).toBeVisible()
  void isMobile
})

test('monitor mostra os núcleos e ordena os apps por memória', async ({ page }) => {
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Monitor' }).click()
  await page.getByRole('main').getByTestId('stats-toggle').click()
  const cores = page.getByTestId('nucleos')
  await expect(cores).toContainText('Núcleo 1')
  await expect(cores).toContainText('1,51 GHz')
  await expect(cores).toContainText('desligado')
  const table = page.getByTestId('processos')
  const first = table.locator('tbody tr').first()
  await expect(first).toContainText('110 MB') // maior PSS primeiro
  await table.getByRole('button', { name: 'Total' }).click()
  await expect(first).toContainText('162 MB')
  await expect(table.getByRole('columnheader', { name: 'Total' })).toHaveAttribute('aria-sort', 'descending')
})

test('envia um APKM e instala só as partes do aparelho', async ({ page }) => {
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Apps' }).click()
  const before = (await calls(page)).length // o agente simulado e o mesmo nos dois navegadores
  // zip minimo (sem compressao) com base.apk e dois processadores
  await page.getByTestId('apk-upload').setInputFiles({ name: 'app.apkm', mimeType: 'application/octet-stream',
    buffer: storedZip(['base.apk', 'split_config.armeabi_v7a.apk', 'split_config.arm64_v8a.apk']) })
  await expect(page.getByText('app.apkm instalado ✔')).toBeVisible()
  const c = (await calls(page)).slice(before)
  expect(c.filter((x) => x.startsWith('pm install-write'))).toHaveLength(2)
  expect(c.some((x) => x.startsWith('pm install-commit'))).toBe(true)
})

test('config de intervalo dos prints persiste', async ({ page }) => {
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Config' }).click()
  await configTab(page, 'Painel')
  await page.getByLabel('Intervalo dos prints').selectOption('300')
  await page.reload()
  await nav.getByRole('button', { name: 'Config' }).click()
  await expect(page.getByLabel('Intervalo dos prints')).toHaveValue('300')
})

test.describe('celular', () => {
  test.skip(({ isMobile }) => !isMobile)
  test('gaveta com touchpad: toque = OK', async ({ page }) => {
    // na Inicio o controle ja esta na tela: o botao flutuante so existe nas outras
    await expect(page.getByRole('button', { name: 'Abrir controle' })).toHaveCount(0)
    await page.getByRole('navigation', { name: 'Seções' }).locator('visible=true').getByRole('button', { name: 'Monitor' }).click()
    const fab = (await page.getByRole('button', { name: 'Abrir controle' }).boundingBox())!
    const menu = (await page.getByRole('navigation', { name: 'Seções' }).locator('visible=true').boundingBox())!
    expect(fab.y + fab.height).toBeLessThanOrEqual(menu.y) // flutua acima do menu, sem cobrir o Início
    expect(fab.x).toBeGreaterThan(menu.width / 2)
    await page.getByRole('button', { name: 'Abrir controle' }).click()
    await page.getByRole('group', { name: 'Modo do controle' }).getByRole('button', { name: 'Touchpad' }).click()
    await page.getByTestId('touchpad').click()
    await sentKey(page, 23)
  })
})

test.describe('pc', () => {
  test.skip(({ isMobile }) => !!isMobile)
  test('atalhos: seta para cima e ? abre ajuda', async ({ page }) => {
    await page.keyboard.press('ArrowUp')
    await sentKey(page, 19)
    await page.keyboard.press('?')
    await expect(page.getByRole('dialog', { name: 'Atalhos de teclado' })).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(page.getByRole('dialog')).toBeHidden()
  })
})

test('inicio: controle no centro, miniatura pequena e apps sem rolar para o lado', async ({ page }) => {
  await expect(page.getByRole('complementary', { name: 'Controle' })).toHaveCount(0)
  await expect(page.getByTestId('app').first()).toBeVisible()
  const view = page.viewportSize()!
  const main = (await page.getByRole('main').boundingBox())!
  const pad = (await page.getByRole('group', { name: 'Direcional' }).boundingBox())!
  const thumb = (await page.getByTestId('preview-thumb').boundingBox())!
  expect(Math.abs(pad.x + pad.width / 2 - (main.x + main.width / 2))).toBeLessThan(12)
  expect(pad.y + pad.height).toBeLessThan(view.height) // aparece inteiro sem rolar
  expect(thumb.width).toBeLessThan(view.width / 2)
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(view.width)
  for (const app of await page.getByTestId('app').all()) {
    const b = (await app.boundingBox())!
    expect(Math.min(b.width, b.height)).toBeGreaterThanOrEqual(64)
    expect(b.x + b.width).toBeLessThanOrEqual(view.width)
  }
})

test('miniatura da previa leva ao Espelho ao vivo, na Inicio e no controle lateral', async ({ page, isMobile }) => {
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await page.getByTestId('preview-thumb').click()
  await expect(page.getByTestId('mirror-start')).toBeVisible()
  await expect(page.getByTestId('preview-thumb')).toHaveCount(0) // a tela grande ja esta aberta
  if (isMobile) return
  await page.getByRole('button', { name: 'Enviar mídia' }).click()
  const side = page.getByRole('complementary', { name: 'Controle' })
  await side.getByTestId('preview-thumb').click()
  await expect(page.getByTestId('mirror-start')).toBeVisible()
  await nav.getByRole('button', { name: 'Monitor' }).click()
  await expect(side.getByTestId('preview-thumb')).toBeVisible()
})

test('celular nao pede print fora da Inicio e trocar de tela reaproveita o ultimo', async ({ page, isMobile }) => {
  await expect(page.getByTestId('preview-thumb').locator('img')).toBeVisible()
  const shots: string[] = []
  page.on('request', (r) => { if (r.url().includes('/api/preview')) shots.push(r.url()) })
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Monitor' }).click()
  await expect(page.getByTestId('preview-thumb')).toHaveCount(isMobile ? 0 : 1)
  await nav.getByRole('button', { name: 'Início' }).click()
  await expect(page.getByTestId('preview-thumb').locator('img')).toBeVisible()
  await page.waitForTimeout(300)
  expect(shots).toHaveLength(0)
})

test('intervalo dos prints muda na propria Inicio', async ({ page }) => {
  const every = page.getByLabel('Intervalo dos prints')
  await expect(every).toHaveValue('60')
  await every.selectOption('0')
  await page.reload()
  await expect(every).toHaveValue('0')
  await every.selectOption('60')
})

test('estatisticas abertas valem para as outras telas e persistem', async ({ page }) => {
  await page.getByTestId('stats-toggle').locator('visible=true').first().click()
  await page.reload()
  await expect(page.getByTestId('tile-temp').locator('visible=true').first()).toBeVisible()
  const ram = page.getByTestId('tile-ram').locator('visible=true').first()
  await expect(ram).toContainText('CPU / RAM')
  await expect(ram).toContainText(/\d+% \/ \d+%/)
  // grafico ganha linha a partir da 2a amostra (3 s)
  await expect.poll(async () => (await ram.locator('polyline').first().getAttribute('points')) ?? '', { timeout: 10000 }).not.toBe('')
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Monitor' }).click()
  await expect(page.getByText('soc-thermal')).toBeVisible()
})

test('espelho so transmite depois do toque e para ao sair', async ({ page }) => {
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Espelho' }).click()
  await expect(page.getByTestId('mirror-canvas')).toHaveCount(0)
  const mirrorReqs: string[] = []
  page.on('request', (r) => { if (r.url().includes('/api/mirror')) mirrorReqs.push(r.url()) })
  await page.waitForTimeout(500)
  expect(mirrorReqs).toHaveLength(0)
  await page.getByTestId('mirror-start').click()
  await expect(page.getByTestId('mirror-canvas')).toBeVisible()
  await expect.poll(() => mirrorReqs.length).toBeGreaterThan(0)
  await page.getByRole('button', { name: 'Parar' }).click()
  await expect(page.getByTestId('mirror-start')).toBeVisible()
})

test('admin liga o historico de luz em Config', async ({ page }) => {
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Config' }).click()
  await configTab(page, 'Projetor')
  const box = page.getByTestId('light-history')
  await expect(box).toBeEnabled()
  const before = await box.isChecked()
  await box.click()
  await expect.poll(async () => (await (await page.request.get('/api/settings')).json()).lightHistory).toBe(!before)
  await box.click() // volta como estava
  await expect.poll(async () => (await (await page.request.get('/api/settings')).json()).lightHistory).toBe(before)
})

test('admin ajusta o timer de luz e a protecao termica', async ({ page }) => {
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Config' }).click()
  await configTab(page, 'Projetor')
  const min = page.getByTestId('idle-minutes')
  await expect(min).toHaveValue(/\d+/)
  await min.fill('12')
  await min.blur()
  await expect.poll(async () => (await (await page.request.get('/api/settings')).json()).idle.minutes).toBe(12)
  await min.fill('5')
  await min.blur()
  await expect.poll(async () => (await (await page.request.get('/api/settings')).json()).idle.minutes).toBe(5)
})

test('fileira de apps abre o app e atalhos secundarios sao configuraveis', async ({ page }) => {
  const app = page.getByTestId('app').locator('visible=true').first()
  await expect(app).toContainText('Flow') // sem historico: ordem padrao (Flow primeiro)
  await app.click()
  await expect.poll(async () => (await (await page.request.get('/api/debug/calls')).json()).some((c: string) => c.startsWith('monkey -p io.github.aedev.flow'))).toBe(true)

  await page.getByRole('button', { name: 'HDMI' }).locator('visible=true').first().click()
  await expect.poll(async () => (await (await page.request.get('/api/debug/calls')).json()).some((c: string) => c.includes('RockchipCamera2'))).toBe(true)

  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Config' }).click()
  await page.getByTestId('shortcuts-config').getByRole('checkbox', { name: 'HDMI' }).uncheck()
  await nav.getByRole('button', { name: 'Início' }).click()
  await expect(page.getByRole('button', { name: 'HDMI' }).locator('visible=true')).toHaveCount(0)
  await page.evaluate(() => localStorage.removeItem('hy300.shortcuts'))
})

test('endereco seguro opcional: token salvo nunca volta ao painel', async ({ page }) => {
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Config' }).click()
  await configTab(page, 'Rede')
  await page.getByTestId('duck-domain').fill('meuprojetor')
  await page.getByTestId('duck-token').fill('segredo-123')
  await page.getByRole('button', { name: 'Salvar e emitir' }).click()
  await expect.poll(async () => (await (await page.request.get('/api/settings')).json()).duckdns).toEqual({ domain: 'meuprojetor.duckdns.org', hasToken: true })
  await page.getByRole('button', { name: 'Desligar' }).click()
  await expect.poll(async () => (await (await page.request.get('/api/settings')).json()).duckdns.domain).toBe('')
})

test('espelho: toggle de toque/mouse liga e desliga os cliques na tela', async ({ page }) => {
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Espelho' }).click()
  await page.getByTestId('mirror-start').click()
  const canvas = page.getByTestId('mirror-canvas')
  await expect(canvas).toBeVisible()
  const taps = async () => (await (await page.request.get('/api/debug/calls')).json()).filter((c: string) => c.startsWith('input tap')).length
  const toggle = page.getByTestId('mirror-touch')
  if ((await toggle.getAttribute('aria-pressed')) === 'true') await toggle.click()
  await expect(toggle).toHaveAttribute('aria-pressed', 'false')
  const before = await taps()
  await canvas.click({ position: { x: 50, y: 50 } })
  await page.waitForTimeout(500)
  expect(await taps()).toBe(before)
  await toggle.click()
  await expect(toggle).toHaveAttribute('aria-pressed', 'true')
  await canvas.click({ position: { x: 50, y: 50 } })
  await expect.poll(taps).toBeGreaterThan(before)
  await page.getByRole('button', { name: 'Parar' }).click()
})

test('exorcismo: detecta malware conhecido e desativa so os escolhidos', async ({ page }) => {
  page.on('dialog', (d) => d.accept())
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Apps' }).click()
  await page.getByRole('button', { name: 'Exorcismo' }).click()
  await expect(page.getByTestId('exo-summary')).toContainText('3') // adups, fungo, systemadplayer (toofifi ja desativado)
  await expect(page.getByRole('checkbox', { name: 'Google Play Services' })).not.toBeChecked() // opcional: desmarcado
  await expect(page.getByRole('checkbox', { name: 'Adups FOTA' })).toBeChecked()
  await page.getByTestId('exo-go').click()
  await expect.poll(async () => {
    const c: string[] = await (await page.request.get('/api/debug/calls')).json()
    return [...new Set(c.filter((x) => x.startsWith('pm disable-user')).map((x) => x.split(' ').pop()))].sort().join(',')
  }).toBe('com.adups.fota,com.android.fungo,com.xintu.systemadplayer')
})

test('apps: gerenciar (limpar cache, desinstalar) e instalar do F-Droid', async ({ page }) => {
  page.on('dialog', (d) => d.accept())
  const calls = async () => (await (await page.request.get('/api/debug/calls')).json()) as string[]
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Apps' }).click()
  await page.getByRole('button', { name: 'Instalados' }).click()
  await page.getByTestId('managed-app').filter({ hasText: 'org.fdroid.fdroid' }).click()
  await page.getByRole('button', { name: 'Limpar cache' }).click()
  await expect.poll(async () => (await calls()).includes('cmd package clear --cache-only org.fdroid.fdroid')).toBe(true)
  await page.getByRole('button', { name: 'Desinstalar' }).click()
  await expect.poll(async () => (await calls()).includes('pm uninstall org.fdroid.fdroid')).toBe(true)
  // o proprio painel e protegido: sem botao de desinstalar
  await page.getByTestId('managed-app').filter({ hasText: 'io.hy300.painel' }).click()
  await expect(page.locator('.app-detail')).toContainText('protegido')
  await expect(page.locator('.app-detail').getByRole('button', { name: 'Desinstalar' })).toHaveCount(0)

  await page.getByRole('button', { name: 'Loja F-Droid' }).click()
  await page.getByTestId('store-q').fill('newpipe')
  await page.getByTestId('store-q').press('Enter')
  await expect(page.getByTestId('store-hit').first()).toContainText('NewPipe')
  await page.getByTestId('store-hit').first().getByRole('button', { name: 'Instalar' }).click()
  await expect.poll(async () => (await calls()).some((c) => c.startsWith('pm install -r /data/local/tmp/fdroid-org.schabi.newpipe'))).toBe(true)
  await page.evaluate(() => localStorage.removeItem('hy300.appsTab'))
})

test.describe('PWA', () => {
  test.use({ serviceWorkers: 'allow' })
  test('PWA: service worker ativo, manifest e inscricao de push recusa dados invalidos', async ({ page }) => {
    await expect.poll(() => page.evaluate(async () => !!(await navigator.serviceWorker.getRegistration('/'))?.active)).toBe(true)
    const m = await (await page.request.get('/manifest.webmanifest')).json()
    expect(m.name).toBe('The Exorcist Beam')
    expect((await page.request.get('/api/push/key')).ok()).toBe(true)
    expect((await page.request.post('/api/push/subscribe', { data: { endpoint: 'http://inseguro/x', keys: { p256dh: 'x', auth: 'y' } } })).status()).toBe(400)
    const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
    await nav.getByRole('button', { name: 'Config' }).click()
    await configTab(page, 'Painel')
    await expect(page.getByTestId('pwa-config')).toBeVisible()
  })
})

test('midia: envia arquivo e link, toca no player do projetor e controla', async ({ page }) => {
  const calls = async () => (await (await page.request.get('/api/debug/calls')).json()) as string[]
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Espelho' }).click()
  await page.getByRole('button', { name: 'Enviar mídia' }).click()
  await page.getByTestId('cast-file').setInputFiles({ name: 'ferias.mp4', mimeType: 'video/mp4', buffer: Buffer.alloc(2048, 1) })
  await expect(page.getByTestId('cast-item').filter({ hasText: 'ferias.mp4' }).first()).toBeVisible()
  await page.getByTestId('cast-link').fill('https://exemplo.com/live/canal.m3u8')
  await page.getByRole('button', { name: 'Tocar', exact: true }).first().click()
  await expect.poll(async () => (await calls()).some((c) => c.includes('PlayerActivity') && c.includes('canal.m3u8'))).toBe(true)
  expect((await page.request.post('/api/cast/link', { data: { url: 'file:///etc/passwd' } })).status()).toBe(400)
  expect((await page.request.post('/api/cast/control', { data: { cmd: 'speed', v: '1.5' } })).status()).toBe(204)
  expect((await calls()).some((c) => c.includes('--es cmd speed --es v 1.5'))).toBe(true)
  await page.evaluate(() => localStorage.removeItem('hy300.screenTab'))
})

test('player: barra na largura do card, velocidade no botao e volume extra em rampa', async ({ page }) => {
  const status = { title: 'Férias', kind: 'video', playing: true, position: 30_000, duration: 120_000, speed: 1, boost: 0, eq: -1, presets: ['Rock', 'Jazz'] }
  const sent: string[] = []
  await page.route('**/api/cast', (r) => r.fulfill({ json: { queue: [], current: 0, status } }))
  await page.route('**/api/cast/control', (r) => {
    const { cmd, v } = r.request().postDataJSON() as { cmd: 'speed' | 'boost'; v: string }
    sent.push(`${cmd} ${v}`)
    if (cmd in status) status[cmd] = +v // o projetor passa a informar o valor novo
    return r.fulfill({ status: 204 })
  })
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Espelho' }).click()
  await page.getByRole('button', { name: 'Enviar mídia' }).click()
  const card = page.getByTestId('cast-player')
  await expect(card).toBeVisible()
  const box = async (l: ReturnType<Page['locator']>) => (await l.boundingBox())!

  // a barra ocupa o card (descontado o respiro de 14px) e a velocidade fica na mesma linha do play
  const seek = card.getByRole('slider', { name: 'Posição' })
  expect((await box(seek)).width).toBeGreaterThan((await box(card)).width - 32)
  const speed = card.getByRole('combobox', { name: 'Velocidade' })
  const [sb, pb] = [await box(speed), await box(card.getByRole('button', { name: 'Pausar' }))]
  expect(Math.abs(sb.y + sb.height / 2 - (pb.y + pb.height / 2))).toBeLessThan(2)
  expect(await card.evaluate((el) => el.scrollWidth <= el.clientWidth)).toBe(true)

  await speed.selectOption('1.5')
  const boost = card.getByRole('slider', { name: 'Volume extra' })
  await boost.press('ArrowRight')
  await expect(card.getByText('+1 dB')).toBeVisible()
  await boost.press('End')
  await expect(card.getByText('+12 dB')).toBeVisible()
  await seek.press('End')
  await expect.poll(() => sent).toEqual(['speed 1.5', 'boost 100', 'boost 1200', 'seek 120000'])
  await expect(speed).toHaveValue('1.5') // continua depois da leitura seguinte
  await page.evaluate(() => localStorage.removeItem('hy300.screenTab'))
})

test('compartilhar tela: abre a tela no projetor e o video chega por WebRTC', async ({ page, context, isMobile }) => {
  test.skip(!!isMobile, 'celulares nao tem getDisplayMedia')
  // no lugar da escolha de tela: um canvas animado
  await page.addInitScript(() => {
    navigator.mediaDevices.getDisplayMedia = async () => {
      const c = document.createElement('canvas'); c.width = 320; c.height = 180
      const g = c.getContext('2d')!; let n = 0
      setInterval(() => { g.fillStyle = `hsl(${n++ % 360},80%,50%)`; g.fillRect(0, 0, 320, 180) }, 50)
      return c.captureStream(20)
    }
  })
  await page.reload()
  const calls = async () => (await (await page.request.get('/api/debug/calls')).json()) as string[]
  const nav = page.getByRole('navigation', { name: 'Seções' }).locator('visible=true')
  await nav.getByRole('button', { name: 'Espelho' }).click()
  await page.getByRole('button', { name: 'Enviar mídia' }).click()
  await page.getByTestId('share-start').click()
  await expect.poll(async () => (await calls()).some((c) => c.includes('ShareActivity'))).toBe(true)
  // o "projetor": a pagina local que o ShareActivity abre
  const tv = await context.newPage()
  await tv.goto(`http://127.0.0.1:${Number(process.env.PW_PORT ?? '8399') + 1000}/share`)
  await expect.poll(() => tv.evaluate(() => (document.querySelector('video') as HTMLVideoElement).videoWidth), { timeout: 15000 }).toBeGreaterThan(0)
  await expect(page.getByText('Ao vivo no projetor')).toBeVisible()
  await page.getByTestId('share-stop').click()
  await expect(tv.getByText('Compartilhamento encerrado')).toBeVisible()
  await page.evaluate(() => localStorage.removeItem('hy300.screenTab'))
})

/** Zip sem compressao: cada arquivo tem 1 KB de zeros (o agente recusa envio menor que isso). */
function storedZip(names: string[]): Buffer {
  const data = Buffer.alloc(1024), crc = crc32(data)
  const local: Buffer[] = [], central: Buffer[] = []
  let at = 0
  for (const n of names) {
    const name = Buffer.from(n)
    const h = Buffer.alloc(30)
    h.writeUInt32LE(0x04034b50, 0); h.writeUInt16LE(20, 4); h.writeUInt32LE(crc, 14)
    h.writeUInt32LE(data.length, 18); h.writeUInt32LE(data.length, 22); h.writeUInt16LE(name.length, 26)
    const c = Buffer.alloc(46)
    c.writeUInt32LE(0x02014b50, 0); c.writeUInt16LE(20, 4); c.writeUInt16LE(20, 6); c.writeUInt32LE(crc, 16)
    c.writeUInt32LE(data.length, 20); c.writeUInt32LE(data.length, 24); c.writeUInt16LE(name.length, 28); c.writeUInt32LE(at, 42)
    local.push(h, name, data); central.push(c, name)
    at += h.length + name.length + data.length
  }
  const dir = Buffer.concat(central), end = Buffer.alloc(22)
  end.writeUInt32LE(0x06054b50, 0); end.writeUInt16LE(names.length, 8); end.writeUInt16LE(names.length, 10)
  end.writeUInt32LE(dir.length, 12); end.writeUInt32LE(at, 16)
  return Buffer.concat([...local, dir, end])
}
