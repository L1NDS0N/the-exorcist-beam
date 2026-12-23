import { For, Show, createSignal, onSettled } from 'solid-js'
import { AsyncButton } from '../components/AsyncButton'
import { CardHead } from '../components/CardHead'
import { Skeleton } from '../components/Skeleton'
import { api, type Threat } from '../lib/api'
import { me } from '../lib/auth'
import { notify } from '../lib/store'

const kinds: { id: Threat['kind']; title: string; hint: string }[] = [
  { id: 'malware', title: 'Malware e adware', hint: 'Coletam dados, mostram propaganda ou instalam apps sem pedir.' },
  { id: 'vendor', title: 'Do fabricante', hint: 'Atualizações e apps de fábrica que podem trazer o lixo de volta.' },
  { id: 'optional', title: 'Opcionais (pesados, mas legítimos)', hint: 'Ganham muita memória, mas alguns apps dependem deles. Você decide.' },
]

/** Exorcismo: desativa (reversivel) o malware/bloat ja documentado do HY300, sem IA e sem root. */
export function Exorcism() {
  const [list, setList] = createSignal<Threat[] | null>(null)
  const [pick, setPick] = createSignal<Set<string>>(new Set())
  const [busy, setBusy] = createSignal(false)
  const admin = () => me()?.role === 'admin'
  const load = async () => {
    try {
      const l = await api.exorcism()
      setList(l)
      setPick(new Set(l.filter((t) => t.active && t.default).map((t) => t.package)))
    } catch { notify('Não deu para examinar o projetor') }
  }
  onSettled(() => { load() })
  const toggle = (p: string) => { const s = new Set(pick()); s.has(p) ? s.delete(p) : s.add(p); setPick(s) }
  const active = () => (list() ?? []).filter((t) => t.active)
  const apply = async (packages: string[], disable: boolean) => {
    if (!packages.length) return
    if (disable && !confirm(`Desativar ${packages.length} app(s)? Dá para reverter aqui mesmo depois.`)) return
    setBusy(true)
    try {
      const r = await api.exorcise(packages, disable)
      setList(r.status)
      setPick(new Set<string>())
      notify(r.failed.length ? `Falhou em: ${r.failed.join(', ')}` : disable ? '👻 Exorcizado! Reinicie o projetor para liberar a memória.' : 'Reativado.')
    } catch (e) { notify((e as Error).message) } finally { setBusy(false) }
  }
  return (
    <>
      <section class="card exo-head">
        <CardHead title='Exorcismo' icon="ghost" info='Desativa (não apaga) apps documentados como malware no HY300. Tudo é reversível e não precisa de IA nem root.' />
        <Show when={list()} fallback={<Skeleton n={2} />}>
          <p data-testid="exo-summary">
            {active().filter((t) => t.kind === 'malware').length
              ? <>⚠️ <b>{active().filter((t) => t.kind === 'malware').length}</b> fantasma(s) ativo(s) neste projetor.</>
              : <>✅ Nenhum malware conhecido ativo.</>}
          </p>
        </Show>
      </section>
      <For each={kinds}>{(k) => (
        <Show when={(list() ?? []).some((t) => t.kind === k.id && t.installed)}>
          <section class="card">
            <h2>{k.title}</h2>
            <span class="hint">{k.hint}</span>
            <For each={(list() ?? []).filter((t) => t.kind === k.id && t.installed)}>{(t) => (
              <div class="exo-item" data-testid="exo-item">
                <Show when={t.active} fallback={<span class="exo-off" data-tip="Desativado">✔</span>}>
                  <input type="checkbox" checked={pick().has(t.package)} disabled={!admin()} onChange={() => toggle(t.package)} aria-label={t.name} />
                </Show>
                <div class="grow">
                  <b>{t.name}</b> <span class="muted" style={{ 'font-size': '12px' }}>{t.package}</span>
                  <div class="hint">{t.why}</div>
                </div>
                <Show when={!t.active && admin()}>
                  <AsyncButton disabled={busy()} run={() => apply([t.package], false)}>Reativar</AsyncButton>
                </Show>
              </div>
            )}</For>
          </section>
        </Show>
      )}</For>
      <Show when={admin()} fallback={<p class="muted">Só administradores podem exorcizar.</p>}>
        <AsyncButton class="primary exo-go" tip="Desativar os apps marcados (dá para reativar)" disabled={busy() || pick().size === 0} run={() => apply([...pick()], true)} testid="exo-go">
          👻 Exorcizar {pick().size ? `(${pick().size})` : ''}
        </AsyncButton>
      </Show>
    </>
  )
}
