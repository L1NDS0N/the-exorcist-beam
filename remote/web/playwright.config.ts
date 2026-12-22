import { defineConfig, devices } from '@playwright/test'

// PW_PORT: porta do agente simulado (sessoes em paralelo usam portas diferentes)
const PORT = process.env.PW_PORT ?? '8399'
export const LOCAL_PORT = String(Number(PORT) + 1000) // servidor so-local do agente (no projetor: 8301)

// E2E contra o agente Go em modo simulado (-fake-device), com o painel ja embutido (rode `npm run build` antes).
export default defineConfig({
  testDir: 'e2e',
  timeout: 20_000,
  workers: 1, // o agente simulado e um so (estado de login compartilhado)
  // service worker bloqueado: quando ele assume a pagina, os pedidos passam por ele e furam o page.route (so o teste de PWA libera)
  use: { baseURL: `http://127.0.0.1:${PORT}`, channel: process.env.PW_CHANNEL ?? 'msedge', serviceWorkers: 'block' },
  projects: [
    { name: 'celular', use: { ...devices['Pixel 7'], channel: process.env.PW_CHANNEL ?? 'msedge' } },
    { name: 'pc', use: { viewport: { width: 1366, height: 800 } } },
  ],
  webServer: {
    command: `go run ./cmd/hy300d -fake-device -addr 127.0.0.1:${PORT} -local 127.0.0.1:${LOCAL_PORT}`,
    cwd: '../agent',
    url: `http://127.0.0.1:${PORT}/api/health`,
    reuseExistingServer: true,
    timeout: 120_000,
  },
})
