import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'
import { openTable } from './sala'

test('Sala: chat ao vivo, reações e sons no telão, silenciar e IA (#68)', async ({ page, browser, contextOptions }) => {
  test.setTimeout(60_000)
  await ensureLogin(page)
  // IA falsa, compatível com OpenAI, configurada neste navegador (a chave nunca vai ao agente)
  await page.addInitScript(() => localStorage.setItem('hy300.ai', JSON.stringify({ provider: 'custom', baseUrl: 'https://ia.test/v1', model: 'falsa', key: 'k' })))
  let aiCalls = 0
  await page.route('https://ia.test/v1/chat/completions', (r) => {
    aiCalls++
    const calls = aiCalls === 1 ? [{ id: 'a', type: 'function', function: { name: 'falar', arguments: '{"texto":"Cheguei pra ganhar 😎"}' } }] : []
    return r.fulfill({ contentType: 'application/json', body: JSON.stringify({ choices: [{ message: { content: null, tool_calls: calls } }] }) })
  })
  const { tv, guests: [bia] } = await openTable(page, browser, contextOptions, ['Bia'])
  await tv.route('https://www.myinstants.com/**', (r) => r.fulfill({ status: 404 }))

  // chat: do celular para o telão
  await bia.getByTestId('chat-input').fill('boa noite, família!')
  await bia.getByTestId('chat-input').press('Enter')
  await expect(tv.getByTestId('tv-chat')).toContainText('Bia boa noite, família!')
  await expect(page.getByTestId('room-chat')).toContainText('boa noite')

  // reação com emoji: toast no telão com o nome
  await bia.getByTestId('react-open').click()
  await bia.getByTestId('react-emoji').first().click()
  await expect(tv.getByTestId('tv-toast').first()).toContainText('Bia reagiu')

  // som: busca (simulada), prévia e envio
  await bia.route('**/sounds?q=*', (r) => r.fulfill({ contentType: 'application/json', body: JSON.stringify({ sounds: [{ title: 'BRUH', url: 'https://www.myinstants.com/media/sounds/movie_1.mp3' }] }) }))
  await bia.route('https://www.myinstants.com/**', (r) => r.fulfill({ status: 404 }))
  await page.waitForTimeout(3100) // antiflood de reações: uma a cada 3 s
  await bia.getByTestId('react-open').click()
  await bia.getByRole('button', { name: 'Sons · MyInstants' }).click()
  await expect(bia.getByTestId('sound-list')).toContainText('BRUH')
  await bia.getByRole('button', { name: 'Ouvir a prévia' }).first().click()
  await bia.getByTestId('sound-send').first().click()
  await expect(tv.getByTestId('tv-toasts')).toContainText('Bia tocou 🔊 BRUH')

  // anfitrião silencia a Bia
  await page.getByRole('button', { name: 'Silenciar Bia' }).click()
  await expect(bia.getByTestId('chat-input')).toBeDisabled()
  await page.getByRole('button', { name: 'Deixar Bia falar' }).click()
  await expect(bia.getByTestId('chat-input')).toBeEnabled()

  // IA: entra como jogadora e fala pelo chat (chamada sai do navegador do anfitrião)
  await page.getByTestId('ai-toggle').check()
  await expect(page.getByTestId('players')).toContainText('🤖 IA')
  await expect(tv.getByTestId('tv-chat')).toContainText('IA Cheguei pra ganhar 😎', { timeout: 15_000 })
  expect(aiCalls).toBeGreaterThan(0)

  await page.getByRole('button', { name: 'Encerrar a sala' }).click()
  await expect(page.getByText('A sala foi encerrada.')).toBeVisible()
  for (const p of [tv, bia]) await p.context().close()
})
