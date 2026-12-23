import { deflateSync } from 'node:zlib'
import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'
import { openTable } from './sala'

/** WAV de `secs` segundos (estéreo, 44,1 kHz) com um tom, como sairia de um gravador. */
function tone(secs: number): Buffer {
  const n = 44100 * secs, b = Buffer.alloc(44 + n * 4)
  b.write('RIFF', 0); b.writeUInt32LE(36 + n * 4, 4); b.write('WAVEfmt ', 8); b.writeUInt32LE(16, 16)
  b.writeUInt16LE(1, 20); b.writeUInt16LE(2, 22); b.writeUInt32LE(44100, 24); b.writeUInt32LE(176400, 28)
  b.writeUInt16LE(4, 32); b.writeUInt16LE(16, 34); b.write('data', 36); b.writeUInt32LE(n * 4, 40)
  for (let i = 0; i < n; i++) { const v = Math.round(Math.sin(i / 16) * 9000); b.writeInt16LE(v, 44 + i * 4); b.writeInt16LE(v, 46 + i * 4) }
  return b
}
/** PNG lilás de w x h, maior que o limite de lado do projetor. */
function png(w: number, h: number): Buffer {
  const crc = (d: Buffer) => { let c = ~0; for (const x of d) { c ^= x; for (let k = 0; k < 8; k++) c = c & 1 ? (c >>> 1) ^ 0xedb88320 : c >>> 1 } return ~c >>> 0 }
  const chunk = (t: string, d: Buffer) => { const o = Buffer.alloc(12 + d.length); o.writeUInt32BE(d.length); o.write(t, 4); d.copy(o, 8); o.writeUInt32BE(crc(o.subarray(4, 8 + d.length)), 8 + d.length); return o }
  const ih = Buffer.alloc(13); ih.writeUInt32BE(w); ih.writeUInt32BE(h, 4); ih[8] = 8; ih[9] = 2
  const row = Buffer.concat([Buffer.from([0]), Buffer.from(Array.from({ length: w }, () => [157, 123, 255]).flat())])
  return Buffer.concat([Buffer.from('89504e470d0a1a0a', 'hex'), chunk('IHDR', ih), chunk('IDAT', deflateSync(Buffer.concat(Array.from({ length: h }, () => row)))), chunk('IEND', Buffer.alloc(0))])
}

test('convidado manda a própria foto e o próprio áudio para o telão', async ({ page, browser, contextOptions }) => {
  test.setTimeout(60_000)
  await ensureLogin(page)
  const { tv, guests: [bia] } = await openTable(page, browser, contextOptions, ['Bia'])
  const open = async () => {
    await bia.getByRole('button', { name: /Reagir/ }).first().click()
    await bia.getByRole('button', { name: 'Do meu aparelho' }).click()
  }
  await open()
  await bia.getByTestId('own-img').setInputFiles({ name: 'foto.png', mimeType: 'image/png', buffer: png(1600, 1200) })
  await expect(bia.getByTestId('own-preview').locator('img')).toBeVisible()
  await bia.screenshot({ path: test.info().outputPath('aparelho.png') })
  await bia.getByTestId('own-send').click()
  const img = tv.locator('.tv-toast-img')
  await expect(img).toBeVisible()
  expect(await img.evaluate(async (i: HTMLImageElement) => { await i.decode(); return [i.naturalWidth, i.naturalHeight] })).toEqual([512, 384])
  await tv.screenshot({ path: test.info().outputPath('aparelho-tv.png') })

  await bia.waitForTimeout(3200) // intervalo entre envios da mesma pessoa
  await open()
  await bia.getByTestId('own-sound').setInputFiles({ name: 'voz.wav', mimeType: 'audio/wav', buffer: tone(17) })
  await expect(bia.getByText('Vão só os primeiros 15 segundos.')).toBeVisible()
  const played = tv.waitForResponse((r) => r.url().includes('/blob/') && r.headers()['content-type'] === 'audio/wav')
  await bia.getByTestId('own-send').click()
  expect((await played).ok()).toBe(true)
})
