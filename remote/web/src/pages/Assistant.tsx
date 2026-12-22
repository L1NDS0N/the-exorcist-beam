import { For, Show, createSignal } from 'solid-js'
import { CardHead } from '../components/CardHead'
import { api } from '../lib/api'
import { me } from '../lib/auth'
import { loadConfig, references, runTurn, type Msg, type ToolDef } from '../lib/assistant'
import { AssistantSettings } from '../components/AssistantSettings'
import { Icon } from '../components/Icon'

type Line = { kind: 'user' | 'ai' | 'tool' | 'error'; text: string }

const toolLabel: Record<string, string> = {
  listar_pacotes: 'Listando pacotes', memoria: 'Lendo a memória', processos: 'Vendo processos', temperatura: 'Lendo a temperatura',
  estado_exorcismo: 'Conferindo malwares conhecidos', desativar_pacote: 'Desativar pacote', reativar_pacote: 'Reativar pacote',
  forcar_parada: 'Forçar parada', otimizar: 'Otimizar',
}

/** Assistente de IA: diagnostica o projetor e propoe acoes; mudancas so com "Permitir" no projetor. */
export function Assistant() {
  const [cfg, setCfg] = createSignal(loadConfig())
  const [lines, setLines] = createSignal<Line[]>([])
  const [input, setInput] = createSignal('')
  const [busy, setBusy] = createSignal(false)
  const [waiting, setWaiting] = createSignal(false)
  let history: Msg[] = []
  let tools: ToolDef[] | null = null
  const add = (l: Line) => setLines((x) => [...x, l])
  const admin = () => me()?.role === 'admin'

  const send = async (text: string) => {
    const c = loadConfig()
    setCfg(c)
    if (!c || !text.trim() || busy()) return
    setInput('')
    add({ kind: 'user', text })
    setBusy(true)
    try {
      tools ??= await api.assistantTools()
      history = await runTurn({
        cfg: c, tools, history: [...history, { role: 'user', content: text }],
        callTool: async (name, args) => {
          const mut = tools!.find((t) => t.name === name)?.mutating
          if (mut) setWaiting(true)
          try { return await api.assistantTool(name, args) } finally { setWaiting(false) }
        },
        events: {
          onAssistant: (t) => add({ kind: 'ai', text: t }),
          onTool: (name, args, mutating) => {
            let a = ''
            try { const o = JSON.parse(args || '{}'); a = o.pacote ?? o.opcao ?? o.filtro ?? '' } catch { /* argumento ruim: o agente recusa */ }
            add({ kind: 'tool', text: `${mutating ? '🛡️' : '🔎'} ${toolLabel[name] ?? name}${a ? `: ${a}` : ''}${mutating ? ' (confirme na tela do projetor)' : ''}` })
          },
          onToolResult: (_n, r) => { if (!r.ok) add({ kind: 'tool', text: r.denied ? '🚫 Negado no projetor' : `⚠️ ${r.error ?? 'falhou'}` }) },
        },
      })
    } catch (e) {
      add({ kind: 'error', text: (e as Error).message })
    } finally { setBusy(false) }
  }

  return (
    <Show when={admin()} fallback={<section class="card"><h2>Assistente de IA</h2><p class="muted">Só administradores podem usar o assistente.</p></section>}>
      <Show when={cfg()} fallback={<><section class="card"><h2><Icon name="sparkles" /> Assistente de IA</h2><p>Para começar, escolha o provedor e cole sua chave de API (Gemini tem plano gratuito).</p></section><AssistantSettings /><button data-tip="Continuar" class="primary" onClick={() => setCfg(loadConfig())}>Continuar</button></>}>
        <section class="card ai-chat">
          <CardHead title='Assistente de IA' icon="sparkles" info='Diagnostica o projetor e propõe ações. Nada muda sem você apertar Permitir na tela do projetor. Modelo: {cfg()!.model}' />
          <div class="ai-log" data-testid="ai-log" aria-live="polite">
            <For each={lines()}>{(l) => <div class={`ai-line ai-${l.kind}`}>{l.text}</div>}</For>
            <Show when={waiting()}><div class="ai-line ai-tool" data-testid="ai-waiting">⏳ Aguardando confirmação no projetor…</div></Show>
            <Show when={busy() && !waiting()}><div class="ai-line ai-tool">Pensando…</div></Show>
          </div>
          <Show when={!lines().length}>
            <div class="ai-suggest">
              <button data-tip="Pedir à IA um diagnóstico de malware, memória e temperatura" onClick={() => send('Faça um diagnóstico completo: malware, memória e temperatura.')}>Diagnóstico completo</button>
              <button data-tip="Pedir à IA que procure apps suspeitos" onClick={() => send('Procure malware e apps suspeitos e proponha o que desativar.')}>Caçar malware</button>
              <button data-tip="Pedir à IA dicas para liberar memória" onClick={() => send('Como libero memória neste projetor?')}>Liberar memória</button>
            </div>
          </Show>
          <form class="ai-form" onSubmit={(e) => { e.preventDefault(); send(input()) }}>
            <input value={input()} onInput={(e) => setInput(e.currentTarget.value)} placeholder="Pergunte ao assistente…" aria-label="Mensagem para o assistente" disabled={busy()} />
            <button data-tip="Enviar" class="primary" type="submit" disabled={busy() || !input().trim()}>Enviar</button>
          </form>
        </section>
        <section class="card">
          <h2>Referências</h2>
          <ul class="ai-refs">
            <For each={references}>{(r) => <li><a href={r.url} target="_blank" rel="noopener noreferrer">{r.label}</a></li>}</For>
          </ul>
        </section>
      </Show>
    </Show>
  )
}
