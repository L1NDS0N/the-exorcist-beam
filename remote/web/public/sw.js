// The Exorcist Beam - service worker: abre offline (casca do painel) e mostra notificacoes push.
// Nunca guarda respostas da API: dados sempre ao vivo do projetor.
const CACHE = 'exorcist-v1'
const SHELL = ['/', '/favicon.svg', '/manifest.webmanifest', '/icon-192.png']

self.addEventListener('install', (e) => {
  e.waitUntil(caches.open(CACHE).then((c) => c.addAll(SHELL)).then(() => self.skipWaiting()))
})

self.addEventListener('activate', (e) => {
  e.waitUntil(caches.keys().then((ks) => Promise.all(ks.filter((k) => k !== CACHE).map((k) => caches.delete(k)))).then(() => self.clients.claim()))
})

self.addEventListener('fetch', (e) => {
  const u = new URL(e.request.url)
  if (e.request.method !== 'GET' || u.origin !== location.origin || u.pathname.startsWith('/api/')) return
  if (e.request.mode === 'navigate') {
    // pagina: rede primeiro (versao nova), cache se o projetor estiver fora do ar
    e.respondWith(fetch(e.request).then((r) => { const c = r.clone(); caches.open(CACHE).then((x) => x.put('/', c)); return r }).catch(() => caches.match('/')))
    return
  }
  if (u.pathname.startsWith('/assets/') || SHELL.includes(u.pathname)) {
    // arquivos com hash no nome: cache primeiro
    e.respondWith(caches.match(e.request).then((hit) => hit || fetch(e.request).then((r) => { const c = r.clone(); caches.open(CACHE).then((x) => x.put(e.request, c)); return r })))
  }
})

self.addEventListener('push', (e) => {
  let n = { title: 'The Exorcist Beam', body: '' }
  try { n = e.data.json() } catch { /* texto simples */ }
  e.waitUntil(self.registration.showNotification(n.title, {
    body: n.body, tag: n.tag, icon: '/icon-192.png', badge: '/icon-192.png', actions: n.actions || [], requireInteraction: !!n.actions?.length,
  }))
})

self.addEventListener('notificationclick', (e) => {
  e.notification.close()
  if (e.action === 'sleep') {
    e.waitUntil(fetch('/api/input/key', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ key: 'sleep' }) }))
    return
  }
  e.waitUntil(self.clients.matchAll({ type: 'window' }).then((ws) => ws.length ? ws[0].focus() : self.clients.openWindow('/')))
})
