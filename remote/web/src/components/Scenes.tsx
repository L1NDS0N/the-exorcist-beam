import { For, Show, createSignal } from 'solid-js'
import { api, type AppInfo } from '../lib/api'
import { guest, me } from '../lib/auth'
import { notify, setState } from '../lib/store'
import { useSWR } from '../lib/swr'
import { EMOJIS, MAX_NAME, MAX_SCENES, OFF_TIMES, SOUNDS, defaultScenes, describe, runScene, saveScenes, scenes, type Scene } from '../lib/scenes'
import { AsyncButton } from './AsyncButton'
import { CardHead } from './CardHead'
import { Empty } from './Empty'
import { Icon } from './Icon'
import { Sheet } from './Sheet'

const admin = () => me()?.role === 'admin'

/** Cenas no Início: um toque aplica; o lápis abre a edição. */
export function Scenes() {
  const [editing, setEditing] = createSignal(false)
  const run = async (s: Scene) => {
    const failed = await runScene(s, admin())
    if (s.off) api.state().then((st) => setState((o) => (o ? { ...o, schedule: st.schedule } : o))).catch(() => {})
    notify(failed.length ? `${s.name}: não deu certo ${failed.join(', ')}` : `${s.emoji} ${s.name} ✔`)
  }
  return (
    <Show when={!guest()}>
      <section class="card scenes" data-testid="scenes">
        <CardHead title="Cenas" info="Um toque ajusta volume, som, app, aviso na tela e a hora de apagar a luz. Ficam salvas só neste navegador.">
          <button class="scene-edit" data-tip="Editar cenas" aria-label="Editar cenas" onClick={() => setEditing(true)}><Icon name="settings" /></button>
        </CardHead>
        <Show when={scenes().length} fallback={<Empty icon="sparkles" text="Nenhuma cena"><button onClick={() => setEditing(true)}>Criar cena</button></Empty>}>
          <div class="scene-row">
            <For each={scenes()}>{(s) => (
              <AsyncButton run={() => run(s)} testid={`scene-${s.id}`} tip={describe(s, admin()) || 'Cena vazia: edite para escolher o que ela faz'}><span class="scene-emoji" aria-hidden="true">{s.emoji}</span>{s.name}</AsyncButton>
            )}</For>
          </div>
        </Show>
      </section>
      <Show when={editing()}><ScenesSheet onClose={() => setEditing(false)} /></Show>
    </Show>
  )
}

function ScenesSheet(p: { onClose: () => void }) {
  const [cur, setCur] = createSignal<Scene | null>(null)
  const isNew = () => !scenes().some((s) => s.id === cur()?.id)
  const add = () => setCur({ id: `c${Date.now().toString(36)}`, name: '', emoji: '✨' })
  const save = () => {
    const s = { ...cur()!, name: cur()!.name.trim() }
    if (!s.name) return notify('Dê um nome para a cena')
    saveScenes(isNew() ? [...scenes(), s] : scenes().map((x) => (x.id === s.id ? s : x)))
    setCur(null)
  }
  const remove = () => { saveScenes(scenes().filter((x) => x.id !== cur()!.id)); setCur(null) }
  return (
    <Sheet title={cur() ? (isNew() ? 'Nova cena' : 'Editar cena') : 'Cenas'} onClose={p.onClose}>
      <Show when={cur()} fallback={
        <>
          <div class="opts">
            <For each={scenes()}>{(s) => (
              <button class="opt" onClick={() => setCur(s)}>
                <span class="scene-emoji" aria-hidden="true">{s.emoji}</span>
                <span class="scene-text"><b>{s.name}</b><small class="muted">{describe(s, admin()) || 'Não faz nada ainda'}</small></span>
              </button>
            )}</For>
          </div>
          <button class="primary" disabled={scenes().length >= MAX_SCENES} onClick={add}>Nova cena</button>
          <button onClick={() => saveScenes(defaultScenes())}>Restaurar as prontas</button>
        </>
      }>
        <SceneForm value={cur()!} set={(patch) => setCur((c) => ({ ...c!, ...patch }))} />
        <button class="primary" onClick={save}>Salvar</button>
        <div class="scene-foot">
          <button onClick={() => setCur(null)}>Voltar</button>
          <Show when={!isNew()}><button class="danger" onClick={remove}>Apagar cena</button></Show>
        </div>
      </Show>
    </Sheet>
  )
}

function SceneForm(p: { value: Scene; set: (patch: Partial<Scene>) => void }) {
  const apps = useSWR('apps', api.apps, { persist: true })
  // o app escolhido pode não estar mais na lista: continua aparecendo
  const list = (): Pick<AppInfo, 'package' | 'label'>[] => {
    const l = apps.data() ?? []
    const a = p.value.app
    return a && !l.some((x) => x.package === a.package) ? [a, ...l] : l
  }
  return (
    <>
      <label class="field">Nome
        <input value={p.value.name} maxlength={MAX_NAME} placeholder="Tarde de jogos" onInput={(e) => p.set({ name: e.currentTarget.value })} />
      </label>
      <div class="scene-emojis" role="group" aria-label="Símbolo da cena">
        <For each={EMOJIS}>{(e) => <button aria-label={e} aria-pressed={p.value.emoji === e ? 'true' : 'false'} onClick={() => p.set({ emoji: e })}>{e}</button>}</For>
      </div>
      <label class="switch">Ajustar o volume
        <input type="checkbox" checked={p.value.volume !== undefined} onChange={(e) => p.set({ volume: e.currentTarget.checked ? 50 : undefined })} />
      </label>
      <Show when={p.value.volume !== undefined}>
        <label class="field">Volume {p.value.volume}%
          <input type="range" min="0" max="100" step="5" value={p.value.volume} onInput={(e) => p.set({ volume: Number(e.currentTarget.value) })} />
        </label>
      </Show>
      <Show when={admin()}>
        <label class="field">Perfil de som
          <select onChange={(e) => p.set({ sound: (e.currentTarget.value || undefined) as Scene['sound'] })}>
            <option value="" selected={!p.value.sound}>Não mexer</option>
            <For each={SOUNDS}>{(x) => <option value={x.id} selected={p.value.sound === x.id}>{x.label}</option>}</For>
          </select>
        </label>
      </Show>
      <label class="field">Abrir app
        <select onChange={(e) => { const a = list().find((x) => x.package === e.currentTarget.value); p.set({ app: a && { package: a.package, label: a.label } }) }}>
          <option value="" selected={!p.value.app}>Nenhum</option>
          <For each={list()}>{(x) => <option value={x.package} selected={p.value.app?.package === x.package}>{x.label}</option>}</For>
        </select>
      </label>
      <label class="field">Aviso na tela
        <input value={p.value.message ?? ''} maxlength={120} placeholder="Sem aviso" onInput={(e) => p.set({ message: e.currentTarget.value || undefined })} />
      </label>
      <label class="field">Pausar e apagar a luz
        <select onChange={(e) => p.set({ off: Number(e.currentTarget.value) || undefined })}>
          <option value="" selected={!p.value.off}>Não programar</option>
          <For each={OFF_TIMES}>{(m) => <option value={String(m)} selected={p.value.off === m}>{m < 60 ? `Em ${m} min` : `Em ${m / 60} h`.replace('.', ',')}</option>}</For>
        </select>
      </label>
      <Show when={p.value.off}><p class="hint">Troca a programação que estiver ativa. O aparelho continua ligado.</p></Show>
    </>
  )
}
