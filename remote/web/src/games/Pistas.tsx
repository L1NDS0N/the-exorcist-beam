import { For, Show, createEffect, createSignal } from 'solid-js'
import type { RoomState } from '../lib/games'
import type { RoomLink } from '../lib/room'
import type { GameUI } from '.'
import { Face, Spot, Tarja, useAnswered } from '../components/games/Telao'
import { AsyncButton } from '../components/AsyncButton'
import { loadConfig } from '../lib/assistant'
import { tripsFor, type Level } from '../lib/pistas'

type Guess = { team: number; player: string; text: string; clue: number; steal?: boolean }
type View = {
  phase: 'teams' | 'guess' | 'final' | 'voice' | 'reveal'
  round: number
  rounds: number
  teams: string[][]
  score: number[]
  reps: string[]
  turn: number
  clue: number
  clues: string[]
  values: [number, number, number]
  worth: number
  cat?: string
  guesses: Guess[]
  powers: boolean
  used?: Record<string, boolean>[]
  double?: boolean[]
  peek?: string
  final: 'digitar' | 'voz'
  answered?: string[]
  mine?: string
  ranking?: { player: string; text: string; score: number }[]
  word?: string
  winTeam: number
  winner?: string
  gained?: Record<string, number>
}
type P = { room: RoomState; link: RoomLink }
const view = (p: P) => p.room.view as View
const nameOf = (p: P, id?: string) => p.room.players.find((x) => x.id === id)?.name ?? ''
export const teamNames = ['Time Vermelho', 'Time Azul', 'Time Verde', 'Time Amarelo']
const teamColors = ['#ff5f5f', '#5ac8fa', '#6fdc6f', '#ffd23f']
const powerList: [string, string, string][] = [['steal', '🦹', 'Roubar a vez'], ['peek', '🔎', 'Pista extra'], ['double', '✖️2', 'Dobro']]

const SAVED = 'hy300.pistas.opts'
const defaults = { mode: 'banco' as 'banco' | 'ia', level: '' as Level, rounds: 8, teams: 2, seconds: 30, final: 'digitar', powers: false }

function Options(p: { start: (o: unknown) => void }) {
  const hasAI = !!loadConfig()
  let saved = { ...defaults, mode: hasAI ? 'ia' : 'banco' } as typeof defaults
  try { saved = { ...saved, ...JSON.parse(localStorage.getItem(SAVED) ?? '{}') } } catch { /* padrão */ }
  if (!hasAI) saved.mode = 'banco'
  const [o, setO] = createSignal(saved)
  const [note, setNote] = createSignal('')
  const pick = (label: string, key: keyof typeof defaults, list: [string | number, string][]) => (
    <label class="field">{label}
      <select value={String(saved[key])} onChange={(e) => setO((x) => ({ ...x, [key]: typeof defaults[key] === 'number' ? Number(e.currentTarget.value) : e.currentTarget.value }))}>
        <For each={list}>{(x) => <option value={String(x[0])}>{x[1]}</option>}</For>
      </select>
    </label>
  )
  const go = async () => {
    localStorage.setItem(SAVED, JSON.stringify(o()))
    const { mode, ...rest } = o()
    const { trios, ai } = await tripsFor(mode, rest.level, rest.rounds)
    if (mode === 'ia' && !ai) setNote('A IA não respondeu; usando o banco de pistas.')
    p.start({ ...rest, trios })
  }
  return (
    <div class="g-options">
      <div class="g-two">
        {pick('Pistas', 'mode', hasAI ? [['ia', 'Pistas da IA'], ['banco', 'Banco de pistas']] : [['banco', 'Banco de pistas (sem chave de IA)']])}
        {pick('Dificuldade', 'level', [['', 'Misto'], ['facil', 'Fácil'], ['medio', 'Médio'], ['dificil', 'Difícil']])}
        {pick('Rodadas', 'rounds', [4, 6, 8, 10, 12, 16].map((n) => [n, `${n} palavras`]))}
        {pick('Times', 'teams', [2, 3, 4].map((n) => [n, `${n} times`]))}
        {pick('Tempo por chute', 'seconds', [[0, 'Sem tempo'], [20, '20 s'], [30, '30 s'], [45, '45 s'], [60, '60 s']])}
        {pick('Se ninguém acertar', 'final', [['digitar', 'Todos digitam; o mais perto ganha'], ['voz', 'Por voz; o anfitrião escolhe']])}
      </div>
      <label class="check"><input type="checkbox" checked={saved.powers} onChange={(e) => setO((x) => ({ ...x, powers: e.currentTarget.checked }))} /> Power-ups (Roubar a vez, Pista extra, Dobro: um de cada por time)</label>
      <Show when={note()}><p class="hint">{note()}</p></Show>
      <AsyncButton class="primary" run={go}>Começar</AsyncButton>
    </div>
  )
}

function Teams(p: P & { tv?: boolean }) {
  const v = () => view(p)
  return (
    <div class="ps-teams" data-testid="ps-teams">
      <For each={v().teams}>{(t, i) => (
        <section class={`ps-team ${v().phase === 'guess' && v().turn === i() ? 'on' : ''}`} style={{ '--team': teamColors[i()] }}>
          <header><b>{teamNames[i()]}</b> <strong>{v().score[i()] ?? 0}</strong></header>
          <ul>
            <For each={t}>{(id) => (
              <li class={v().reps[i()] === id && v().phase !== 'teams' ? 'rep' : ''}>
                <Show when={p.tv}><Face player={p.room.players.find((x) => x.id === id) ?? { name: '?' }} /></Show>{nameOf(p, id)}
              </li>
            )}</For>
          </ul>
          <Show when={v().powers && v().used}>
            <p class="ps-powers">
              <For each={powerList}>{([k, e, label]) => <span class={v().used![i()]?.[k] ? 'gone' : ''} data-tip={label}>{e}</span>}</For>
              <Show when={v().double?.[i()]}><em> dobro ligado</em></Show>
            </p>
          </Show>
        </section>
      )}</For>
    </div>
  )
}

function Clues(p: P) {
  const v = () => view(p)
  return (
    <ol class="ps-clues" data-testid="ps-clues">
      <For each={[0, 1, 2]}>{(i) => (
        <li class={i < v().clues.length ? 'open' : 'shut'}>
          <span class="ps-val">{v().values[i]}</span>
          <span>{v().clues[i] ?? '???'}</span>
        </li>
      )}</For>
    </ol>
  )
}

function Guesses(p: P) {
  const v = () => view(p)
  return (
    <ul class="ps-guesses">
      <For each={v().guesses}>{(g) => (
        <li style={{ '--team': teamColors[g.team] }}><b>{nameOf(p, g.player)}</b> <s>{g.text || 'tempo esgotado'}</s>{g.steal ? ' 🦹' : ''}</li>
      )}</For>
    </ul>
  )
}

function Ranking(p: P) {
  const v = () => view(p)
  return (
    <Show when={v().ranking?.length}>
      <ol class="ps-rank" data-testid="ps-rank">
        <For each={v().ranking}>{(r) => <li><b>{nameOf(p, r.player)}</b> {r.text} <small>{r.score}%</small></li>}</For>
      </ol>
    </Show>
  )
}

function Phone(p: P) {
  const v = () => view(p)
  const me = () => p.room.you ?? ''
  const myTeam = () => v().teams.findIndex((t) => t.includes(me()))
  const rep = () => myTeam() >= 0 && v().reps[myTeam()] === me()
  const myTurn = () => rep() && v().turn === myTeam()
  let box: HTMLInputElement | undefined
  createEffect(() => v().guesses.length + v().clue + v().round, () => { if (box) box.value = '' })
  const send = (kind: string) => (e?: Event) => { e?.preventDefault(); if (box?.value.trim()) p.link.act(kind, box.value) }
  const canPower = (k: string) => v().powers && myTeam() >= 0 && !v().used?.[myTeam()]?.[k]
  return (
    <>
      <Show when={v().phase === 'teams'}>
        <Teams {...p} />
        <Show when={p.room.control} fallback={<p class="muted">Esperando o anfitrião começar…</p>}>
          <div class="row">
            <button onClick={() => p.link.act('shuffle')}>Embaralhar times</button>
            <button class="primary" onClick={() => p.link.act('go')}>Começar</button>
          </div>
        </Show>
      </Show>
      <Show when={v().phase === 'guess'}>
        <p class="muted" style={{ margin: 0 }}>Rodada {v().round} de {v().rounds}{v().cat ? ` · ${v().cat}` : ''} · vez do <b>{teamNames[v().turn]}</b> ({nameOf(p, v().reps[v().turn])})</p>
        <Clues {...p} />
        <Show when={v().peek}><p class="card">🔎 Pista extra do seu time: <b>{v().peek}</b></p></Show>
        <Show when={rep()} fallback={<p class="hint">Nesta rodada quem chuta pelo seu time é {nameOf(p, v().reps[myTeam()])}. Ajude falando baixinho!</p>}>
          <form class="g-say" onSubmit={send(myTurn() ? 'guess' : 'steal')}>
            <input ref={(el) => { box = el }} aria-label="Seu palpite" placeholder={myTurn() ? `Seu palpite (vale ${v().worth})` : 'Espere a vez do seu time'} maxlength={30} autocomplete="off" enterkeyhint="send" disabled={!myTurn() && !canPower('steal')} />
            <Show when={myTurn()} fallback={<Show when={canPower('steal')}><button type="submit">🦹 Roubar a vez</button></Show>}>
              <button class="primary" type="submit">Chutar</button>
            </Show>
          </form>
        </Show>
        <Show when={v().powers}>
          <div class="row">
            <Show when={canPower('peek') && v().clue < 2}><button onClick={() => p.link.act('peek')}>🔎 Pista extra</button></Show>
            <Show when={canPower('double')}><button onClick={() => p.link.act('double')}>✖️2 Dobro</button></Show>
          </div>
        </Show>
        <Guesses {...p} />
      </Show>
      <Show when={v().phase === 'final'}>
        <Clues {...p} />
        <p><b>Rodada final da sala!</b> Todo mundo chuta: o palpite mais perto ganha bônus.</p>
        <form class="g-say" onSubmit={send('final')}>
          <input ref={(el) => { box = el }} aria-label="Seu palpite" placeholder={v().mine ? `Você chutou: ${v().mine}` : 'Seu palpite'} maxlength={30} autocomplete="off" enterkeyhint="send" />
          <button class="primary" type="submit">{v().mine ? 'Trocar' : 'Chutar'}</button>
        </form>
      </Show>
      <Show when={v().phase === 'voice'}>
        <Clues {...p} />
        <p><b>Rodada final por voz!</b> Falem a resposta em voz alta.</p>
        <Show when={p.room.control}>
          <p class="hint">Quem acertou primeiro?</p>
          <div class="row wrap">
            <For each={p.room.players}>{(x) => <button onClick={() => p.link.act('pick', x.id)}>{x.name}</button>}</For>
            <button onClick={() => p.link.act('pick', '')}>Ninguém</button>
          </div>
        </Show>
      </Show>
      <Show when={v().phase === 'reveal'}>
        <div class="g-big">
          <p class="muted">A palavra era</p>
          <strong class="g-word">{v().word}</strong>
          <Show when={v().gained?.[me()]}>{(n) => <strong class="g-plus">+{n()}</strong>}</Show>
        </div>
        <Ranking {...p} />
      </Show>
    </>
  )
}

function Tv(p: P) {
  const v = () => view(p)
  useAnswered(() => (v().phase === 'final' ? v().answered : undefined))
  return (
    <div class="tv-center ps-tv">
      <div class="tv-ms-head">
        <p><Show when={v().phase !== 'teams'} fallback={<b>Os times</b>}>Rodada {v().round} de {v().rounds}{v().cat ? ` · ${v().cat}` : ''}</Show></p>
      </div>
      <Show when={v().phase === 'guess'}>
        <Spot room={p.room} id={v().reps[v().turn]} caption={`${teamNames[v().turn]} · valendo ${v().worth}`} />
      </Show>
      <Show when={v().phase === 'final'}><Tarja emoji="📢" text="Rodada final da sala: todo mundo chuta!" /></Show>
      <Show when={v().phase === 'voice'}><Tarja emoji="🗣️" text="Falem a resposta! O anfitrião escolhe quem acertou" /></Show>
      <Show when={v().phase === 'reveal'}>
        <Tarja emoji={v().winTeam >= 0 || v().winner ? '🎉' : '😬'} text={v().winTeam >= 0 ? `${nameOf(p, v().winner)} acertou pelo ${teamNames[v().winTeam]}!` : v().winner ? `${nameOf(p, v().winner)} chegou mais perto!` : 'Ninguém acertou! Era…'} />
        <strong class="tv-word" data-testid="tv-word">{v().word}</strong>
      </Show>
      <Show when={v().phase !== 'teams'}><Clues {...p} /></Show>
      <Show when={v().phase === 'guess'}><Guesses {...p} /></Show>
      <Show when={v().phase === 'reveal'}><Ranking {...p} /></Show>
      <Teams {...p} tv />
    </div>
  )
}

export const pistas: GameUI = { Phone, Tv, Options }
