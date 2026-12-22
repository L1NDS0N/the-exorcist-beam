import { For, Show, createSignal } from 'solid-js'
import { CardHead } from './CardHead'
import { Spinner } from './AsyncButton'
import { api } from '../lib/api'
import { useSWR } from '../lib/swr'
import { notify } from '../lib/store'
import { PROFILES, dbLabel, fitBands, hzLabel, type AudioProfile, type AudioProfileId } from '../lib/audio'

/** Perfis de som do projetor: aplica na hora, no alto-falante, para todos os apps. */
export function SoundProfile(p: { admin: boolean }) {
  const res = useSWR('audio', api.audio)
  const [busy, setBusy] = createSignal<AudioProfileId | ''>('')
  const cur = () => res.data()?.audio
  const hz = () => res.data()?.bands ?? []
  const apply = async (a: AudioProfile) => {
    if (busy()) return
    setBusy(a.profile)
    try {
      res.mutate(await api.setAudio(a))
      notify(a.profile === 'off' ? 'Som original' : `Perfil ${PROFILES.find((x) => x.id === a.profile)?.label}`)
    } catch (e) {
      notify((e as Error).message || 'Não deu para aplicar')
      res.revalidate()
    } finally { setBusy('') }
  }
  const pick = (id: AudioProfileId) => {
    const c = cur()!
    apply({ profile: id, bands: fitBands(c.bands, hz().length), pre: c.pre })
  }
  const setBand = (i: number, v: number) => {
    const c = cur()!
    const bands = fitBands(c.bands, hz().length)
    bands[i] = v
    apply({ profile: 'custom', bands, pre: c.pre })
  }
  return (
    <section class="card">
      <CardHead title="Som do projetor" info="Equaliza a saída do alto-falante do projetor para todos os apps. Os perfis evitam grave profundo, que só distorce num alto-falante pequeno. Desligado, nada fica rodando. Depende do sistema do projetor aceitar efeitos globais: se não mudar nada, o firmware ignora." />
      <Show when={cur()} fallback={
        <div class="eq-grid skeleton" aria-busy="true" aria-label="Carregando perfis">
          <For each={PROFILES}>{() => <span class="sk eq-sk" />}</For>
        </div>
      }>
        <div class="eq-grid" role="group" aria-label="Perfil de som">
          <For each={PROFILES}>{(x) => (
            <button aria-pressed={cur()!.profile === x.id ? 'true' : 'false'} data-tip={x.tip} data-testid={`eq-${x.id}`}
              disabled={!p.admin || !!busy()} onClick={() => pick(x.id)} class="with-icon">
              {busy() === x.id ? <Spinner /> : null}{x.label}
            </button>
          )}</For>
        </div>
        <Show when={cur()!.profile === 'custom'}>
          <div class="eq-sliders">
            <label class="field">Pré-ganho <b>{dbLabel(cur()!.pre)}</b>
              <input type="range" min="-6" max="9" step="0.5" value={cur()!.pre} disabled={!p.admin || !!busy()} data-testid="eq-pre"
                onChange={(e) => apply({ ...cur()!, profile: 'custom', bands: fitBands(cur()!.bands, hz().length), pre: Number(e.currentTarget.value) })} />
            </label>
            <For each={hz()}>{(f, i) => (
              <label class="field">{hzLabel(f)} <b>{dbLabel(fitBands(cur()!.bands, hz().length)[i()])}</b>
                <input type="range" min="-12" max="12" step="0.5" value={fitBands(cur()!.bands, hz().length)[i()]} disabled={!p.admin || !!busy()}
                  data-testid="eq-band" onChange={(e) => setBand(i(), Number(e.currentTarget.value))} />
              </label>
            )}</For>
          </div>
        </Show>
      </Show>
    </section>
  )
}
