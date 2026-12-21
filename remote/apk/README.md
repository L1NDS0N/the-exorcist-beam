# The Exorcist Beam (APK)

App mínimo (~13 KB, sem dependências) que roda no projetor. Por enquanto só tem a tela de **pareamento**: o agente (`hy300d`) a abre com `am start` para mostrar o QR e o código de login (#10).

- A `PairActivity` é exportada, mas protegida pela permissão `DUMP`. O `shell` (onde o agente roda) tem essa permissão; apps de terceiros não conseguem obtê-la.
- Não aparece no launcher.

## Build (sem Gradle)
Requer JDK 17 e Android SDK (platform 30, build-tools 34):

```bash
ANDROID_HOME=... ./build.sh   # gera build/hy300-painel.apk
adb install -r build/hy300-painel.apk
```

A chave de assinatura é criada em `~/.hy300-painel.jks` no primeiro build. **Guarde-a**: atualizações precisam da mesma chave.
