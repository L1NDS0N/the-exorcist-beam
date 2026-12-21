import { expect, test } from '@playwright/test'
import { ensureLogin } from './login'

// Provedor de IA simulado (compativel com OpenAI): nada sai para a internet.
const AI = 'https://ia.test/v1'

test.beforeEach(async ({ page }) => {
  await ensureLogin(page)
  await page.addInitScript((baseUrl) => {
    localStorage.setItem('hy300.ai', JSON.stringify({ provider: 'custom', baseUrl, model: 'modelo-teste', key: 'chave-teste' }))
  }, AI)
})

test('assistente chama ferramenta, confirma no projetor e responde', async ({ page }) => {
  const bodies: any[] = []
  await page.route(`${AI}/chat/completions`, async (route) => {
    const body = route.request().postDataJSON()
    bodies.push(body)
    expect(route.request().headers()['authorization']).toBe('Bearer chave-teste')
    const msg = bodies.length === 1
      ? { role: 'assistant', content: 'Achei o Adups FOTA ativo. Vou pedir para desativar.', tool_calls: [{ id: 'c1', type: 'function', function: { name: 'desativar_pacote', arguments: JSON.stringify({ pacote: 'com.adups.fota', motivo: 'telemetria conhecida' }) } }] }
      : { role: 'assistant', content: 'Pronto: Adups FOTA desativado.' }
    await route.fulfill({ contentType: 'application/json', headers: { 'access-control-allow-origin': '*' }, body: JSON.stringify({ choices: [{ message: msg }] }) })
  })
  await page.goto('/')
  await page.locator('nav button:visible', { hasText: /^\s*Apps\s*$/ }).first().click()
  await page.getByRole('button', { name: 'IA', exact: true }).click()
  await page.getByRole('textbox', { name: 'Mensagem para o assistente' }).fill('Tem malware?')
  await page.getByRole('button', { name: 'Enviar' }).click()
  const log = page.getByTestId('ai-log')
  await expect(log).toContainText('Pronto: Adups FOTA desativado.')
  await expect(log).toContainText('Desativar pacote: com.adups.fota')
  // ferramentas da lista fechada foram enviadas ao modelo; o resultado volta marcado como dado nao confiavel
  expect(bodies[0].tools.map((t: any) => t.function.name)).toContain('estado_exorcismo')
  expect(bodies[0].messages[0].content).toContain('NÃO CONFIÁVEL')
  expect(bodies[1].messages.at(-1).content).toContain('<dados_nao_confiaveis>')
  // o agente simulado confirma "Permitir" e executa sem shell
  const calls = (await (await page.request.get('/api/debug/calls')).json()) as string[]
  expect(calls).toContain('pm disable-user --user 0 com.adups.fota')
})

test('ferramenta fora da lista e recusada pelo agente', async ({ page }) => {
  const r = await page.request.post('/api/assistant/tool', { data: { name: 'shell', args: { cmd: 'reboot' } } })
  expect(r.status()).toBe(400)
})
