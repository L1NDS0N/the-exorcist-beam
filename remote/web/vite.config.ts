import solid from '@solidjs/vite-plugin'
import { defineConfig } from 'vitest/config'

// O build vai direto para dentro do agente Go, que embute e serve o painel.
export default defineConfig({
  plugins: [solid()],
  build: { outDir: '../agent/internal/webui/dist', emptyOutDir: false, target: 'es2022' },
  server: { proxy: { '/api': 'http://localhost:8300' } },
  test: { include: ['src/**/*.test.ts'] },
})
