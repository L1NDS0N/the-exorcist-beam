import solid from '@solidjs/vite-plugin'
import { defineConfig } from 'vitest/config'

// O build vai direto para dentro do agente Go, que embute e serve o painel.
export default defineConfig({
  plugins: [solid()],
  build: {
    outDir: '../agent/internal/webui/dist', emptyOutDir: false, target: 'es2022',
    // framework num chunk próprio: muda pouco, fica no cache do navegador/SW entre versões do painel
    rollupOptions: { output: { manualChunks: (id) => (/node_modules[\\/](solid-js|@solidjs)[\\/]/.test(id) ? 'solid' : undefined) } },
  },
  server: { proxy: { '/api': { target: 'http://localhost:8300', ws: true }, '/blob': { target: 'http://localhost:8300' } } },
  test: { include: ['src/**/*.test.ts'] },
})
