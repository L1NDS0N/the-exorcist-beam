/* @refresh reload */
import { render } from '@solidjs/web'
import './index.css'
import { Show } from 'solid-js'
import App from './App.tsx'
import { Login } from './pages/Login'
import { registerSW } from './lib/pwa'
import { roomInPath } from './lib/games'
import { Room } from './pages/Room'
import { Tv } from './pages/Tv'

registerSW()
import { me, refreshMe } from './lib/auth'

refreshMe()
render(() => (
  <Show when={me() !== undefined}>
    {location.pathname === '/tv' ? <Tv /> // telão dos jogos
      : roomInPath(location.pathname) !== null ? <Room code={roomInPath(location.pathname)!} /> // aceita convidado sem conta
      : <Show when={me()} fallback={<Login />}><App /></Show>}
  </Show>
), document.getElementById('root')!)
