# The Exorcist Beam (APK)

App mínimo, sem dependências, que roda no projetor.

- **Tela inicial** (`MainActivity`): aparece na grade de apps (LAUNCHER e LEANBACK_LAUNCHER). Mostra um QR grande com o link do painel, o link em texto e "host · porta". Os dados vêm de `GET /access` no agente local (127.0.0.1:8301). Se o agente não responder, a tela sobe o `AgentService` e tenta de novo a cada 3 s (#29).
- **Administração** (abas Usuários, Servidor, Root e Logs, #37): fala com `/admin/*` no agente local, que só atende o APK. Quem entra com senha espera o **Autorizar** no aviso da tela; sem resposta, o pedido fica 24 h em Usuários. Porta e HTTPS valem depois que o agente reinicia; se a porta escolhida não abrir, ele volta para a 8300. A atualização baixa o `hy300d` da última release, confere o `SHA256SUMS` e guarda o anterior em `hy300d.old`; se o novo não subir, o app volta ao anterior; em seguida vem o APK da mesma release. Com a atualização automática ligada, isso acontece sozinho quando ninguém está usando.
- **Pareamento** (`PairActivity`): o agente (`hy300d`) a abre com `am start` para mostrar o QR e o código de login (#10).
- As activities internas (`PairActivity`, `AlertActivity`, `ShareActivity`, `BlackActivity`, `PlayerActivity`...) são exportadas, mas protegidas pela permissão `DUMP`. O `shell` (onde o agente roda) tem essa permissão; apps de terceiros não conseguem obtê-la. Só a `MainActivity` é pública.

## Build (sem Gradle)
Requer JDK 17 e Android SDK (platform 30, build-tools 34):

```bash
ANDROID_HOME=... ./build.sh   # gera build/hy300-painel.apk
adb install -r build/hy300-painel.apk
```

A chave de assinatura é criada em `~/.hy300-painel.jks` no primeiro build. **Guarde-a**: atualizações precisam da mesma chave.
