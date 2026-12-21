# remote/: controle remoto web do HY300

Arquitetura e roadmap: issue #1. Projetor = servidor Go leve; navegador = trabalho pesado.

| Pasta | Conteúdo |
|---|---|
| `agent/` | Agente Go (`hy300d`), roda no projetor como root |
| `web/` | Painel (TypeScript + Preact), em breve |
| `android/` | APK mínimo (liga/desliga, acesso, QR), em breve |
| `e2e/` | Testes Playwright, em breve |
| `docs/` | Arquitetura e ADRs |

## Agente: dev rápido
```bash
cd agent
go test ./...                                   # unitários (sem hardware)
go run ./cmd/hy300d -fake-device                # local com dados simulados
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags="-s -w" -o hy300d ./cmd/hy300d
adb push hy300d /data/local/tmp/ && adb shell '/data/local/tmp/hy300d -addr :8300 &'
```
Medido no aparelho: **6,3 MB de RSS**, binário de 6,4 MB.
