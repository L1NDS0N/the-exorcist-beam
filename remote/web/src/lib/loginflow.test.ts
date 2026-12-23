import { describe, expect, it } from 'vitest'
import { entryOptions, loginResult } from './auth'

describe('entryOptions', () => {
  it('so lista as contas deste aparelho, e sempre oferece outra conta', () => {
    expect(entryOptions([])).toEqual([{ kind: 'other' }])
    const k = entryOptions([{ name: 'bia' }, { name: 'root' }]).map((o) => o.kind === 'account' ? o.account.name : o.kind)
    expect(k).toEqual(['bia', 'root', 'other'])
  })
})

describe('loginResult', () => {
  it('204 entra, 202 espera o projetor, 428 pede o QR', async () => {
    expect(await loginResult(new Response(null, { status: 204 }))).toEqual({ kind: 'ok' })
    expect(await loginResult(new Response('{"id":"x"}', { status: 202 }))).toEqual({ kind: 'approval', id: 'x' })
    expect(await loginResult(new Response('{"need":"pair"}', { status: 428 }))).toEqual({ kind: 'pair' })
  })
  it('erro generico vira mensagem, sem dizer se a conta existe', async () => {
    await expect(loginResult(new Response('nome, senha ou código incorretos\n', { status: 401 }))).rejects.toThrow('nome, senha ou código incorretos')
  })
})
