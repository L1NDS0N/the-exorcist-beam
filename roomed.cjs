const fs=require('fs');const p='pages/Room.tsx';let s=fs.readFileSync(p,'utf8');const crlf=s.includes('\r\n');s=s.replace(/\r\n/g,'\n');
const rep=(a,b)=>{if(!s.includes(a))throw new Error(a);s=s.replace(a,b)};
rep(`import { AIPanel, RoomSocial, useAIPlayer } from '../components/games/Social'`,`import { AIPanel, RoomSocial, useAIPlayer } from '../components/games/Social'
import { GameSheet, HolderPicker, HostJudge, ManualPlayers, SeatSwitcher } from '../components/games/Setup'
import { blocker } from '../lib/setup'`);
rep(`                <Chunk><Show when={ui()} keyed>{(u) => <u.Phone room={st()} link={link} />}</Show></Chunk>`,`                <Chunk><Show when={ui()} keyed>{(u) => (
                  <SeatSwitcher room={st()} link={link}>{(room, l) => <u.Phone room={room} link={l} />}</SeatSwitcher>
                )}</Show></Chunk>
                <HostJudge link={link} />`);
rep(`        <CardHead title="Na sala" icon="users" info="Quem está conectado aparece aqui. O apelido de jogo vale só nas salas; o ranking da família continua pelo nome da conta." />`,`        <CardHead title="Na sala" icon="users" info="Quem está conectado aparece aqui. O apelido de jogo vale só nas salas; o ranking da família continua pelo nome da conta. Quem está sem celular pode ser incluído pelo anfitrião: joga pelo celular de alguém (revezando) ou é marcado pelo anfitrião, conforme o jogo." />`);
rep(`              <Avatar name={x.name} />
              <span>{x.name}{x.id === s().you ? ' (você)' : ''}</span>
              <span class="hint">{x.id === s().host ? '👑 anfitrião' : x.ai ? '🤖 IA' : x.guest ? 'convidado' : ''}{x.muted ? ' · 🔇' : ''}</span>
              <Show when={s().control && x.id !== s().you && !x.ai}>`,`              <Show when={x.manual} fallback={<Avatar name={x.name} />}>
                <span class="avatar g-manual-face" style={{ background: x.color }} aria-hidden="true">{x.emoji || '🙂'}</span>
              </Show>
              <span>{x.name}{x.id === s().you ? ' (você)' : ''}</span>
              <span class="hint">{x.id === s().host ? '👑 anfitrião' : x.ai ? '🤖 IA' : x.manual ? 'sem celular' : x.guest ? 'convidado' : ''}{x.muted ? ' · 🔇' : ''}</span>
              <Show when={s().control && x.manual}><HolderPicker link={p.link} id={x.id} /></Show>
              <Show when={s().control && x.id !== s().you && !x.ai && !x.manual}>`);
rep(`        </ul>
      </section>
      <Show when={s().control} fallback={<section class="card g-card"><p class="muted" style={{ margin: 0 }}>⏳ Esperando o anfitrião escolher o jogo…</p></section>}>
        <GamePicker link={p.link} />
        <AIPanel link={p.link} />
      </Show>`,`        </ul>
        <Show when={s().control}><ManualPlayers link={p.link} /></Show>
      </section>
      <Show when={!s().control}><section class="card g-card"><p class="muted" style={{ margin: 0 }}>⏳ Esperando o anfitrião escolher o jogo… Toque num jogo para ler as regras.</p></section></Show>
      <GamePicker link={p.link} />
      <Show when={s().control}><AIPanel link={p.link} /></Show>`);
const a=s.indexOf('/** Escolha do jogo e das opções (só o anfitrião vê). */');const b=s.indexOf('function Over(');
s=s.slice(0,a)+`/** Jogos da sala (#104): todo cartão abre a ficha; só o anfitrião começa. */
function GamePicker(p: { link: RoomLink }) {
  const [open, setOpen] = createSignal<string | null>(null)
  const s = () => p.link.state()!
  const start = async (g: GameDef, options?: unknown) => {
    const ui = gameUIs[g.id]
    const o = g.options?.length && ui?.prepare ? await ui.prepare(options as Record<string, unknown>) : options
    p.link.send({ type: 'start', game: g.id, options: o })
    setOpen(null)
  }
  const current = () => s().games?.find((g) => g.id === open())
  return (
    <section class="card g-card">
      <CardHead title="Jogos" icon="dice" info="Toque num jogo para ver regras, modos e exemplos. O anfitrião escolhe as opções e começa; quem está sem celular conta no mínimo de jogadores." />
      <div class="g-games">
        <For each={s().games} fallback={<p class="hint" style={{ margin: 0 }}>Nenhum jogo disponível ainda.</p>}>{(g) => (
          <div class="g-game" style={{ '--accent': lookOf(g.id).color }}>
            <button class="opt" data-testid="game-item" onClick={() => setOpen(g.id)}>
              <span class="g-emoji" aria-hidden="true">{lookOf(g.id).emoji}</span>
              <span><b>{g.name}</b><br /><span class="g-about">{blocker(g, s().players) || g.about}</span></span>
            </button>
          </div>
        )}</For>
      </div>
      <Show when={current()} keyed>{(g) => (
        <GameSheet game={g} room={s()} onClose={() => setOpen(null)} start={(o) => start(g, o)}
          custom={gameUIs[g.id]?.Options ? (go) => { const O = gameUIs[g.id].Options!; return <Chunk><O start={go} /></Chunk> } : undefined} />
      )}</Show>
    </section>
  )
}

`+s.slice(b);
fs.writeFileSync(p,crlf?s.replace(/\n/g,'\r\n'):s);
