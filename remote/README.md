# remote/: controle remoto web do HY300

Como as peças se encaixam: [docs/ARCHITECTURE.md](../docs/ARCHITECTURE.md).

| Pasta | Conteúdo |
|---|---|
| `agent/` | Agente Go (`hy300d`), roda no projetor como root |
| `web/` | Painel (TypeScript + SolidJS 2), com os testes E2E em `web/e2e` |
| `apk/` | App do projetor (Java, sem Gradle) |
| `phone/` | App do celular (Java, sem Gradle); a versão da Google Play fica em `phone/play` ([licença de apoiador](../docs/licenca-play.md)) |
| `brand/` | Logo, ícones e banner |

## Agente: dev rápido
```bash
cd agent
go test ./...                                   # unitários (sem hardware)
go run ./cmd/hy300d -fake-device                # local com dados simulados
CGO_ENABLED=0 GOOS=linux GOARCH=arm GOARM=7 go build -trimpath -ldflags="-s -w" -o hy300d ./cmd/hy300d
adb push hy300d /data/local/tmp/ && adb shell '/data/local/tmp/hy300d -addr :8300 &'
```
Medido no aparelho: **6,3 MB de RSS**, binário de 6,4 MB.
