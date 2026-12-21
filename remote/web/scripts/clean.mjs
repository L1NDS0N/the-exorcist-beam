// Limpa o build anterior dentro do agente, preservando o .keep (necessario para o go:embed).
import { readdirSync, rmSync } from 'node:fs'
const dir = new URL('../../agent/internal/webui/dist/', import.meta.url)
for (const f of readdirSync(dir)) if (f !== '.keep') rmSync(new URL(f, dir), { recursive: true, force: true })
