import { createSignal } from 'solid-js'

const wideQuery = window.matchMedia('(min-width: 960px)')
const [isWide, setWide] = createSignal(wideQuery.matches)
wideQuery.addEventListener('change', () => setWide(wideQuery.matches))
/** PC ou tela larga: menu lateral e coluna do controle. */
export const wide = isWide

/** No celular, a Config é uma lista de seções; aberta = dentro de uma delas. O menu volta para a lista. */
export const [configOpen, setConfigOpen] = createSignal(false)

export type ScreenTab = 'mirror' | 'media' | 'msg'

/** Aba aberta no menu Espelho (fora da página para a miniatura da prévia poder levar direto ao "Ao vivo"). */
const [tab, setTab] = createSignal<ScreenTab>((['media', 'msg'].includes(localStorage.getItem('hy300.screenTab') ?? '') ? localStorage.getItem('hy300.screenTab') : 'mirror') as ScreenTab)
export const screenTab = tab
export const setScreenTab = (t: ScreenTab) => { localStorage.setItem('hy300.screenTab', t); setTab(t) }
