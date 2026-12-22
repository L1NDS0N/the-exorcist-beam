import { For, Match, Show, Switch, createSignal, onCleanup } from 'solid-js'
import { AsyncButton } from '../components/AsyncButton'
import { Avatar } from '../components/Avatar'
import { CardHead } from '../components/CardHead'
import { Icon } from '../components/Icon'
import { authApi, refreshMe } from '../lib/auth'
import { dicebear, diceStyles, photoError, profileApi, randomSeeds } from '../lib/profile'
import { LazyAnim } from '../components/LazyAnim'
import { NOTO_CREDIT, NOTO_LICENSE, emojiCats, findEmojis, notoStill, notoUrl } from '../lib/emoji'
import { MEMEGEN_CREDIT, MEMEGEN_LICENSE, fetchMemes, findMemes, memeUrl } from '../lib/memes'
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
            <span class="avatar-lg"><Avatar name={curDisplay() || u()!.name} picture={err() ? undefined : curPhoto()} animate /></span>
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
            <AsyncButton class="primary" testid="save-profile" disabled={!dirty() || !!err()} run={save}>Salvar</AsyncButton>
          </div>
        </Show>
      </section>
    </div>
  )
}

/** Foto por URL (qualquer formato que o navegador abre) + fontes gratuitas, tudo pelo navegador. */
function PhotoPicker(p: { value: string; error: string | null; onChange: (v: string) => void; name: string }) {
  const [src, setSrc] = createSignal<'url' | 'avatar' | 'emoji' | 'meme'>('url')
  const [style, setStyle] = createSignal<string>(diceStyles[0])
  const [seeds, setSeeds] = createSignal(randomSeeds(8))
  const [cat, setCat] = createSignal(emojiCats[0])
  const [q, setQ] = createSignal('')
  const [broken, setBroken] = createSignal(false)
  return (
    <div class="opts">
      <div class="seg seg4" role="tablist" aria-label="Origem da foto">
        <button role="tab" aria-selected={(src() === 'url') ? "true" : "false"} onClick={() => setSrc('url')}>Link</button>
        <button role="tab" aria-selected={(src() === 'avatar') ? "true" : "false"} onClick={() => setSrc('avatar')}>Avatares</button>
        <button role="tab" aria-selected={(src() === 'emoji') ? "true" : "false"} onClick={() => setSrc('emoji')}>Emojis animados</button>
        <button role="tab" aria-selected={(src() === 'meme') ? "true" : "false"} onClick={() => setSrc('meme')}>Memes</button>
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
        <Match when={src() === 'emoji'}>
          <div class="form-cols">
            <label class="field">Buscar
              <input value={q()} onInput={(e) => setQ(e.currentTarget.value)} placeholder="fantasma, festa, gato…" aria-label="Buscar emoji" data-testid="emoji-search" />
            </label>
            <label class="field">Categoria
              <select value={cat()} disabled={!!q().trim()} onChange={(e) => setCat(e.currentTarget.value)} aria-label="Categoria de emoji">
                <For each={emojiCats}>{(c) => <option value={c}>{c}</option>}</For>
              </select>
            </label>
          </div>
          <div class="pick-grid emoji-grid" role="listbox" aria-label="Emojis animados" data-testid="emoji-grid">
            <Paged items={findEmojis(q(), cat())} empty="Nenhum emoji com esse nome.">{(e) => (
              <button role="option" class="pick" aria-selected={(p.value === notoUrl(e.cp)) ? "true" : "false"} data-tip={e.name.split(' ')[0]} aria-label={e.name} onClick={() => p.onChange(notoUrl(e.cp))}>
                <LazyAnim still={notoStill(e.cp)} anim={notoUrl(e.cp)} active={p.value === notoUrl(e.cp)} size={96} />
              </button>
            )}</Paged>
          </div>
          <p class="hint credit" style={{ margin: 0 }}><a href={NOTO_LICENSE} target="_blank" rel="noreferrer">{NOTO_CREDIT}</a></p>
        </Match>
        <Match when={src() === 'meme'}>
          <MemePicker value={p.value} onChange={p.onChange} />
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
          <AsyncButton class="danger" disabled={!p.hasPassword} run={async () => {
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
          <AsyncButton run={start}><Icon name="google" /> Vincular conta Google</AsyncButton>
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
      <AsyncButton testid="change-password" run={async () => {
        try { await authApi.changePassword(cur.value, nw.value); cur.value = nw.value = ''; notify('Senha alterada') } catch (e) { notify((e as Error).message) }
      }}>Trocar senha</AsyncButton>
      <Show when={!p.hasPassword}><span class="hint">Sua conta entra só pelo Google; peça a um administrador para definir uma senha.</span></Show>
    </form>
  )
}


/** Render incremental (#60): mostra aos poucos e carrega mais quando o fim da grade aparece. */
function Paged<T>(p: { items: T[]; empty: string; step?: number; children: (it: T) => any }) {
  const step = p.step ?? 48
  const [n, setN] = createSignal(step)
  let io: IntersectionObserver | undefined
  const watch = (el: HTMLDivElement) => {
    io?.disconnect()
    if (typeof IntersectionObserver !== 'function') return
    io = new IntersectionObserver(([e]) => { if (e.isIntersecting) setN((v) => v + step) })
    io.observe(el)
  }
  onCleanup(() => io?.disconnect())
  return (
    <>
      <For each={p.items.slice(0, n())} fallback={<p class="hint">{p.empty}</p>}>{(it) => p.children(it)}</For>
      <Show when={p.items.length > n()}><div ref={watch} class="pick-more" aria-hidden="true" /></Show>
    </>
  )
}

/** memegen.link: modelo + texto em cima e embaixo; guarda só a URL do WebP (#62). */
function MemePicker(p: { value: string; onChange: (v: string) => void }) {
  const memes = useSWR('memegen', fetchMemes)
  const [q, setQ] = createSignal('')
  const [top, setTop] = createSignal('')
  const [bottom, setBottom] = createSignal('')
  const [pick, setPick] = createSignal<string | null>(null)
  const apply = (id: string) => { setPick(id); p.onChange(memeUrl(id, top(), bottom())) }
  return (
    <>
      <div class="form-cols">
        <label class="field">Buscar modelo
          <input value={q()} onInput={(e) => setQ(e.currentTarget.value)} placeholder="cat, doge, drake…" aria-label="Buscar meme" data-testid="meme-search" />
        </label>
        <label class="field">Texto de cima
          <input value={top()} maxlength={60} onInput={(e) => { setTop(e.currentTarget.value); if (pick()) apply(pick()!) }} aria-label="Texto de cima" />
        </label>
        <label class="field">Texto de baixo
          <input value={bottom()} maxlength={60} onInput={(e) => { setBottom(e.currentTarget.value); if (pick()) apply(pick()!) }} aria-label="Texto de baixo" />
        </label>
      </div>
      <Show when={memes.data()} fallback={
        <Show when={memes.error()} fallback={<div class="pick-grid skeleton" data-testid="meme-skeleton"><For each={[1, 2, 3, 4, 5, 6, 7, 8]}>{() => <span class="sk pick" />}</For></div>}>
          <p class="error">Não deu para carregar os modelos do memegen.link.</p>
        </Show>}>
        <div class="pick-grid emoji-grid" role="listbox" aria-label="Memes" data-testid="meme-grid">
          <Paged items={findMemes(memes.data()!, q())} empty="Nenhum modelo com esse nome." step={36}>{(m) => (
            <button role="option" class="pick" aria-selected={(pick() === m.id || p.value.startsWith(memeUrl(m.id).replace('.webp', ''))) ? "true" : "false"} data-tip={m.name} aria-label={m.name} onClick={() => apply(m.id)}>
              <LazyAnim still={memeUrl(m.id, '', '', 128).replace('.webp', '.jpg')} anim={memeUrl(m.id, '', '', 128)} active={m.animated && pick() === m.id} size={96} />
            </button>
          )}</Paged>
        </div>
      </Show>
      <p class="hint credit" style={{ margin: 0 }}><a href={MEMEGEN_LICENSE} target="_blank" rel="noreferrer">{MEMEGEN_CREDIT}</a></p>
    </>
  )
}
