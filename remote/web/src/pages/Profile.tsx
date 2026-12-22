import { For, Match, Show, Switch, createSignal, onCleanup } from 'solid-js'
import { AsyncButton } from '../components/AsyncButton'
import { Avatar } from '../components/Avatar'
import { CardHead } from '../components/CardHead'
import { Icon } from '../components/Icon'
import { authApi, refreshMe } from '../lib/auth'
import { dicebear, diceStyles, giphyKey, photoError, profileApi, randomSeeds, searchGiphy, setGiphyKey } from '../lib/profile'
import { notify } from '../lib/store'
import { useSWR } from '../lib/swr'

type Tab = 'dados' | 'foto' | 'seguranca'

/** Perfil do próprio usuário: nome de exibição, foto por URL, conta Google e senha. */
export function Profile() {
  const prof = useSWR('profile', profileApi.get)
  const [tab, setTab] = createSignal<Tab>('dados')
  const u = () => prof.data()?.user
  const [display, setDisplay] = createSignal<string | undefined>(undefined)
  const [photo, setPhoto] = createSignal<string | undefined>(undefined)
  const curDisplay = () => display() ?? u()?.display ?? ''
  const curPhoto = () => photo() ?? u()?.picture ?? ''
  const err = () => photoError(curPhoto())

  const save = async () => {
    if (err()) { notify(err()!); return }
    try {
      const r = await profileApi.save(curDisplay(), curPhoto())
      prof.mutate(r)
      setDisplay(undefined); setPhoto(undefined)
      await refreshMe()
      notify('Perfil salvo')
    } catch (e) { notify((e as Error).message) }
  }
  const dirty = () => display() !== undefined || photo() !== undefined

  return (
    <div class="profile" data-testid="profile">
      <section class="card">
        <CardHead title="Perfil" icon="user" info="Seu nome de exibição e sua foto aparecem para os outros no chat e em quem está online. O projetor guarda só o endereço da foto, nunca a imagem." />
        <Show when={u()} fallback={<div class="skeleton profile-head"><span class="sk sk-ic" /><span class="sk sk-line" /></div>}>
          <div class="profile-head">
            <span class="avatar-lg"><Avatar name={curDisplay() || u()!.name} picture={err() ? undefined : curPhoto()} /></span>
            <span><b>{curDisplay() || u()!.name}</b><span class="hint">@{u()!.name} · {u()!.role === 'admin' ? 'administrador' : 'usuário'}</span></span>
          </div>
        </Show>
        <div class="seg seg3" role="tablist" aria-label="Seções do perfil">
          <button role="tab" aria-selected={(tab() === 'dados') ? "true" : "false"} onClick={() => setTab('dados')}>Dados</button>
          <button role="tab" aria-selected={(tab() === 'foto') ? "true" : "false"} onClick={() => setTab('foto')}>Foto</button>
          <button role="tab" aria-selected={(tab() === 'seguranca') ? "true" : "false"} onClick={() => setTab('seguranca')}>Segurança</button>
        </div>
        <div class="tab-body">
          <Switch>
            <Match when={tab() === 'dados'}>
              <Show when={u()} fallback={<div class="skeleton"><span class="sk sk-line" /><span class="sk sk-line short" /></div>}>
                <div class="form-cols">
                  <label class="field">Nome de exibição
                    <input data-testid="display" maxlength={40} placeholder={u()!.name} value={curDisplay()} onInput={(e) => setDisplay(e.currentTarget.value)} />
                  </label>
                  <label class="field">Usuário (para entrar)
                    <input value={u()!.name} disabled aria-label="Usuário" />
                  </label>
                </div>
              </Show>
            </Match>
            <Match when={tab() === 'foto'}>
              <PhotoPicker value={curPhoto()} error={err()} onChange={setPhoto} name={curDisplay() || u()?.name || '?'} />
            </Match>
            <Match when={tab() === 'seguranca'}>
              <Show when={u()} fallback={<div class="skeleton"><span class="sk sk-line" /></div>}>
                <div class="form-cols">
                  <GoogleLink linked={!!u()!.google} email={u()!.email} hasPassword={!!u()!.password} available={!!prof.data()?.google} onChange={() => prof.revalidate().then(refreshMe)} />
                  <PasswordForm hasPassword={!!u()!.password} />
                </div>
              </Show>
            </Match>
          </Switch>
        </div>
        <Show when={tab() !== 'seguranca'}>
          <div style={{ display: 'flex', gap: '8px', 'justify-content': 'flex-end' }}>
            <Show when={dirty()}><button onClick={() => { setDisplay(undefined); setPhoto(undefined) }}>Descartar</button></Show>
            <AsyncButton class="primary" tip="Salvar nome e foto no projetor" testid="save-profile" disabled={!dirty() || !!err()} run={save}>Salvar</AsyncButton>
          </div>
        </Show>
      </section>
    </div>
  )
}

/** Foto por URL (qualquer formato que o navegador abre) + fontes gratuitas, tudo pelo navegador. */
function PhotoPicker(p: { value: string; error: string | null; onChange: (v: string) => void; name: string }) {
  const [src, setSrc] = createSignal<'url' | 'avatar' | 'gif'>('url')
  const [style, setStyle] = createSignal<string>(diceStyles[0])
  const [seeds, setSeeds] = createSignal(randomSeeds(8))
  const [key, setKey] = createSignal(giphyKey())
  const [q, setQ] = createSignal('')
  const [gifs, setGifs] = createSignal<{ id: string; title: string; thumb: string; url: string }[]>([])
  const [broken, setBroken] = createSignal(false)
  return (
    <div class="opts">
      <div class="seg seg3" role="tablist" aria-label="Origem da foto">
        <button role="tab" aria-selected={(src() === 'url') ? "true" : "false"} onClick={() => setSrc('url')}>Link</button>
        <button role="tab" aria-selected={(src() === 'avatar') ? "true" : "false"} onClick={() => setSrc('avatar')}>Avatares</button>
        <button role="tab" aria-selected={(src() === 'gif') ? "true" : "false"} onClick={() => setSrc('gif')}>GIFs</button>
      </div>
      <Switch>
        <Match when={src() === 'url'}>
          <div class="form-cols">
            <label class="field">Endereço da imagem (gif, webp, jpg, png, svg…)
              <input data-testid="photo-url" type="url" inputmode="url" placeholder="https://…" value={p.value}
                onInput={(e) => { setBroken(false); p.onChange(e.currentTarget.value) }} />
              <Show when={p.error}><span class="error" data-testid="photo-error">{p.error}</span></Show>
              <Show when={!p.error && broken()}><span class="hint">Não deu para abrir a imagem; os outros vão ver suas iniciais.</span></Show>
            </label>
            <div class="photo-preview">
              <Show when={p.value && !p.error} fallback={<span class="avatar-lg"><Avatar name={p.name} /></span>}>
                <img src={p.value} alt="Prévia da foto" referrerpolicy="no-referrer" onError={() => setBroken(true)} onLoad={() => setBroken(false)} />
              </Show>
              <Show when={p.value}><button class="with-icon" onClick={() => p.onChange('')}><Icon name="close" /> Remover foto</button></Show>
            </div>
          </div>
        </Match>
        <Match when={src() === 'avatar'}>
          <div class="form-cols">
            <label class="field">Estilo (DiceBear, grátis)
              <select value={style()} onChange={(e) => setStyle(e.currentTarget.value)} aria-label="Estilo do avatar">
                <For each={diceStyles}>{(s) => <option value={s}>{s}</option>}</For>
              </select>
            </label>
            <button class="with-icon" style={{ 'align-self': 'end' }} onClick={() => setSeeds(randomSeeds(8))}><Icon name="refresh" /> Outros</button>
          </div>
          <div class="pick-grid" role="listbox" aria-label="Avatares">
            <For each={seeds()}>{(s) => {
              const url = () => dicebear(style(), s)
              return (
                <button role="option" class="pick" aria-selected={(p.value === url()) ? "true" : "false"} data-tip="Usar este avatar" aria-label={`Avatar ${s}`} onClick={() => p.onChange(url())}>
                  <img src={url()} alt="" loading="lazy" />
                </button>
              )
            }}</For>
          </div>
        </Match>
        <Match when={src() === 'gif'}>
          <p class="hint" style={{ margin: 0 }}>Nenhum serviço grande de GIF tem busca grátis sem chave. Crie uma chave grátis em developers.giphy.com e cole aqui: ela fica só neste navegador, nunca vai para o projetor. Ou cole o link de qualquer GIF/WebP na aba Link.</p>
          <div class="form-cols">
            <label class="field">Chave do GIPHY (opcional)
              <input type="password" autocomplete="off" value={key()} onInput={(e) => setKey(e.currentTarget.value)} onChange={(e) => setGiphyKey(e.currentTarget.value)} aria-label="Chave do GIPHY" />
            </label>
            <form class="field" onSubmit={(e) => e.preventDefault()}>Buscar
              <div style={{ display: 'flex', gap: '8px' }}>
                <input value={q()} onInput={(e) => setQ(e.currentTarget.value)} placeholder="gato, ghost…" aria-label="Buscar GIF" style={{ flex: 1, 'min-width': 0 }} />
                <AsyncButton tip="Buscar GIFs" disabled={!key() || !q().trim()} run={async () => {
                  try { setGifs(await searchGiphy(q(), key())) } catch (e) { notify((e as Error).message) }
                }}><Icon name="search" /></AsyncButton>
              </div>
            </form>
          </div>
          <div class="pick-grid" role="listbox" aria-label="GIFs">
            <For each={gifs()}>{(g) => (
              <button role="option" class="pick" aria-selected={(p.value === g.url) ? "true" : "false"} data-tip="Usar este GIF" aria-label={g.title || 'GIF'} onClick={() => p.onChange(g.url)}>
                <img src={g.thumb} alt="" loading="lazy" referrerpolicy="no-referrer" />
              </button>
            )}</For>
          </div>
        </Match>
      </Switch>
    </div>
  )
}

function GoogleLink(p: { linked: boolean; email?: string; hasPassword: boolean; available: boolean; onChange: () => void }) {
  const [flow, setFlow] = createSignal<{ code: string; url: string; msg?: string } | null>(null)
  let timer: number | undefined
  onCleanup(() => clearTimeout(timer))
  const poll = async (id: string) => {
    try {
      const s = await profileApi.googleStatus(id)
      if (s.status === 'ok') { setFlow(null); notify('Conta Google vinculada'); p.onChange(); return }
      if (s.status === 'pending' || s.status === 'approval') { timer = window.setTimeout(() => poll(id), 2000); return }
      setFlow((f) => (f ? { ...f, msg: s.message || 'Não deu certo.' } : f))
    } catch (e) { setFlow((f) => (f ? { ...f, msg: (e as Error).message } : f)) }
  }
  const start = async () => {
    try {
      const c = await profileApi.googleStart()
      setFlow({ code: c.code, url: c.url })
      timer = window.setTimeout(() => poll(c.id), 2000)
    } catch (e) { notify((e as Error).message) }
  }
  return (
    <div class="opts" data-testid="google-link">
      <CardHead title="Conta Google" icon="google" info="Com a conta Google vinculada, você entra no painel com o Google, sem senha. Para desvincular, sua conta precisa ter uma senha." />
      <Switch>
        <Match when={p.linked}>
          <p style={{ margin: 0 }}>Vinculada{p.email ? <> a <b>{p.email}</b></> : null}.</p>
          <AsyncButton class="danger" tip="Desvincular a conta Google" disabled={!p.hasPassword} run={async () => {
            if (!confirm('Desvincular a conta Google?')) return
            try { await profileApi.googleUnlink(); notify('Conta Google desvinculada'); p.onChange() } catch (e) { notify((e as Error).message) }
          }}>Desvincular</AsyncButton>
          <Show when={!p.hasPassword}><span class="hint">Defina uma senha ao lado antes de desvincular.</span></Show>
        </Match>
        <Match when={!p.available}><p class="hint" style={{ margin: 0 }}>O login com Google não está configurado neste projetor.</p></Match>
        <Match when={flow()}>
          <p style={{ margin: 0 }}>1. Abra <a href={flow()!.url} target="_blank" rel="noreferrer"><b>{flow()!.url.replace('https://', '')}</b></a></p>
          <p style={{ margin: 0 }}>2. Digite o código: <b class="gcode" data-testid="link-code">{flow()!.code}</b></p>
          <Show when={flow()!.msg} fallback={<p class="hint" style={{ margin: 0 }}>Aguardando a confirmação no Google…</p>}><p class="error">{flow()!.msg}</p></Show>
          <button onClick={() => { clearTimeout(timer); setFlow(null) }}>Cancelar</button>
        </Match>
        <Match when={true}>
          <AsyncButton tip="Vincular sua conta Google" run={start}><Icon name="google" /> Vincular conta Google</AsyncButton>
        </Match>
      </Switch>
    </div>
  )
}

function PasswordForm(p: { hasPassword: boolean }) {
  let cur!: HTMLInputElement, nw!: HTMLInputElement
  return (
    <form class="opts" onSubmit={(e) => e.preventDefault()}>
      <CardHead title="Senha" icon="lock" info="Trocar a senha encerra suas outras sessões abertas (em outros aparelhos)." />
      <input ref={cur} type="password" placeholder="Senha atual" aria-label="Senha atual" autocomplete="current-password" />
      <input ref={nw} type="password" placeholder="Nova senha (mín. 6)" aria-label="Nova senha" autocomplete="new-password" />
      <AsyncButton tip="Salvar a nova senha" testid="change-password" run={async () => {
        try { await authApi.changePassword(cur.value, nw.value); cur.value = nw.value = ''; notify('Senha alterada') } catch (e) { notify((e as Error).message) }
      }}>Trocar senha</AsyncButton>
      <Show when={!p.hasPassword}><span class="hint">Sua conta entra só pelo Google; peça a um administrador para definir uma senha.</span></Show>
    </form>
  )
}

