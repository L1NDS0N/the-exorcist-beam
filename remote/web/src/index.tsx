/* @refresh reload */
import { render } from '@solidjs/web'
import './index.css'
import { Show, lazy } from 'solid-js'
import App from './App.tsx'
import { registerSW } from './lib/pwa'
import { startTooltips } from './lib/tooltip'
import { roomInPath } from './lib/roompath'
import { Chunk, PageSkeleton } from './components/Lazy'

// Cada uma só aparece num caminho/estado: baixa sob demanda.
const Login = lazy(() => import('./pages/Login'), { export: 'Login' })
const Room = lazy(() => import('./pages/Room'), { export: 'Room' })
const Tv = lazy(() => import('./pages/Tv'), { export: 'Tv' })

registerSW()
startTooltips()
import { me, refreshMe } from './lib/auth'

refreshMe()
render(() => (
  <Show when={me() !== undefined}>
    <Chunk fallback={<div class="app"><main class="main"><PageSkeleton /></main></div>}>{location.pathname === '/tv' ? <Tv /> // telão dos jogos
      : roomInPath(location.pathname) !== null ? (me() ? <App room={roomInPath(location.pathname)!} /> // logado: a sala fica dentro do painel
        : <Room code={roomInPath(location.pathname)!} />) // convidado sem conta: tela própria
      : <Show when={me()} fallback={<Login />}><App /></Show>}</Chunk>
  </Show>
), document.getElementById('root')!)
