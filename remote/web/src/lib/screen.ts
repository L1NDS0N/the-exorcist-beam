import { createSignal } from 'solid-js'

export type ScreenTab = 'mirror' | 'media' | 'msg'

/** Aba aberta no menu Espelho (fora da página para a miniatura da prévia poder levar direto ao "Ao vivo"). */
const [tab, setTab] = createSignal<ScreenTab>((['media', 'msg'].includes(localStorage.getItem('hy300.screenTab') ?? '') ? localStorage.getItem('hy300.screenTab') : 'mirror') as ScreenTab)
export const screenTab = tab
export const setScreenTab = (t: ScreenTab) => { localStorage.setItem('hy300.screenTab', t); setTab(t) }
