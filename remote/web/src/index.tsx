/* @refresh reload */
import { render } from '@solidjs/web'
import './index.css'
import { Show } from 'solid-js'
import App from './App.tsx'
import { Login } from './pages/Login'
import { registerSW } from './lib/pwa'

registerSW()
import { me, refreshMe } from './lib/auth'

refreshMe()
render(() => (
  <Show when={me() !== undefined}>
    <Show when={me()} fallback={<Login />}><App /></Show>
  </Show>
), document.getElementById('root')!)
