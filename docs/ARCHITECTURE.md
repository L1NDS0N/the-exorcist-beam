# Arquitetura

Como o The Exorcist Beam funciona hoje. Para instalar, veja o [README](../README.md).

## Princípios

1. **O projetor só serve.** Decodificar vídeo, desenhar gráficos, guardar histórico, falar com a IA e buscar repertório dos jogos ficam no navegador.
2. **Nada roda sem alguém pedir.** Medições, espelho, logs e áudio começam quando a tela abre e param quando fecha. As exceções são leves: as proteções de luz e temperatura (desligáveis em Config), a busca de atualização 1 vez por dia, o contador de quedas do Wi-Fi e a resposta ao mDNS.
3. **Tudo funciona pelo IP.** DuckDNS, certificado válido e mDNS são conveniências; sem eles, o painel continua igual.
4. **Quem vê a tela está na sala.** O QR, os códigos e o "Autorizar" no projetor são a prova de presença para criar contas e entrar.

## Peças

```mermaid
flowchart LR
  subgraph celular["Celular ou PC"]
    painel["Painel web<br/>SolidJS 2 + Vite"]
    beam["App do celular<br/>Java, sem Gradle"]
  end
  subgraph projetor["Projetor HY300, Android 11"]
    agente["Agente hy300d<br/>Go, root"]
    apk["App do projetor<br/>Java, sem Gradle"]
    android["Android<br/>am, pm, input, dumpsys, screenrecord"]
  end
  painel -- "HTTP(S) e WebSocket :8300" --> agente
  beam -- "ticket :8300" --> agente
  beam -- "H.264 + AAC por TCP :8302" --> apk
  painel -- "WebRTC: tela e câmera" --> apk
  agente -- "am start / start-foreground-service" --> apk
  apk -- "127.0.0.1:8301" --> agente
  agente --> android
```

| Pasta | O que é |
|---|---|
| `remote/agent` | Agente `hy300d`: binário ARMv7 estático com o painel embutido |
| `remote/web` | Painel: controle, espelho, mídia, monitor, apps, jogos e configuração |
| `remote/apk` | App do projetor: tudo o que precisa aparecer ou tocar na tela |
| `remote/phone` | App do celular: espelha a tela com som, acha o projetor na rede e liga por infravermelho |
| `data/` | Repertório dos jogos. O navegador do anfitrião busca pelo jsDelivr; não vai no agente |

## Portas

| Porta | Quem escuta | Para quê |
|---|---|---|
| 8300 | Agente, na rede | Painel e API. HTTP e HTTPS na mesma porta; muda no app do projetor |
| 8301 | Agente, só em 127.0.0.1 | Player de mídia, tela compartilhada, fala ao vivo e `/admin`, que só atende o app do projetor |
| 8302 | App do projetor, na rede, só durante o espelho | Recebe vídeo e áudio do celular com uma chave de uso único |

## Agente

`cmd/hy300d/main.go` monta as dependências e `internal/api` expõe tudo por HTTP. Cada pacote de `internal/` cuida de um assunto e não conhece os outros.

| Assunto | Pacotes |
|---|---|
| Entrar e permissões | `auth`, `gauth`, `tlsx`, `acmex` |
| Controlar | `input` (uinput, com `input keyevent` de reserva), `voice`, `schedule` |
| Ver | `preview`, `mirror`, `metrics`, `media`, `logcat` |
| Mandar para a tela | `cast`, `adbwifi`, `sounds` |
| Cuidar do aparelho | `guard`, `appmgr`, `apps`, `exorcism`, `devlogs`, `update` |
| Pessoas | `hub` (presença e chat), `webpush`, `games` |
| Configuração e histórico | `settings`, `stats`, `telemetry`, `logbuf` |

- **Comandos do Android** passam por `device.Runner`, sempre com argumentos separados e sem shell. Com `-fake-device`, um `Fake` responde no lugar do aparelho: é o que os testes E2E usam.
- **Toda requisição a `/api/`** passa por `guard` (`internal/api/authapi.go`): sessão, papel, origem, modo só-leitura e modo convidado. Os dois modos negam por padrão, então uma rota nova que grava já nasce bloqueada. Ficam fora só `/api/health`, `/api/auth/` e as salas de jogo, abertas a quem tem o código.
- **Salas de jogo** ficam em memória. As regras rodam no agente, e o segredo de cada rodada só vai para quem pode ver.

### O que fica no projetor

Em `/data/local/tmp/hy300d-data`:

| Arquivo | Conteúdo | Por que no projetor | Limite |
|---|---|---|---|
| `users.json` | Contas, sessões e aparelhos lembrados (só o hash) e acessos | Login vale para todos os aparelhos | 100 acessos; sessões e aparelhos vencem |
| `settings.json`, `schedule.json` | Configurações e programação em aberto | O agente age sozinho com elas | Tamanho fixo |
| `license.json` | Licença de apoiador e a data do primeiro uso | Vale para todos os aparelhos ([como funciona](licenca-play.md)) | Tamanho fixo |
| `cert.pem`, `acme-*` | Certificado próprio e o do Let's Encrypt, se houver DuckDNS | Necessário para o HTTPS | Tamanho fixo |
| `vapid.pem`, `push-subs.json` | Chave e inscrições das notificações | Quem envia é o agente | 30 inscrições |
| `apps-usage.json` | Peso de uso por app | Ordem dos atalhos igual para todos | App sem uso some em uns 3 meses |
| `apps/` | Nomes e ícones | Só o Android do projetor sabe gerar | Um ícone por app instalado |
| `telemetry.json` | Lote à espera dos navegadores, só com a opção ligada | Ponte até o navegador, que guarda o histórico | 256 KB e 48 h |
| `games.json`, `games-palavras.bin` | Placar da família e palavras já sorteadas (só o hash) | Compartilhado entre as salas | 200 pessoas; 64 baralhos de 2.000 |
| `adbwifi*`, `scrcpy-server.jar` | Chave e celular pareado do espelho sem fio | Quem conecta é o agente | Tamanho fixo |
| `update.json` | Versão entrando sozinha, ou a que não subiu | O agente novo conclui a troca do anterior | Um registro |
| `media/` | Mídia enviada para tocar | O player lê do disco | 50 itens e 300 MB sempre livres; some ao sair da fila e quando o agente sobe |

**Só na RAM:** salas de jogo, histórico curto do chat, logs da aba Logs e a mídia mandada do próprio aparelho (1 minuto, 8 MB no total).

**Só no navegador:** favoritos e recentes, cenas, histórico de telemetria, conversas e chave da IA, repertório dos jogos.

Ao subir, o agente apaga sobras de tarefas cortadas (APKs temporários, avisos já respondidos, `*.tmp`) e cópias `*.corrompido` com mais de 30 dias. Config > Armazenamento e logs mostra quanto cada parte ocupa.

## App do projetor

O agente chama o app quando algo precisa aparecer, e o app consulta o agente em `127.0.0.1:8301`.

- **Avisos** usam sobreposição (`AlertService`), porque o firmware do fabricante encerra o app da frente quando outra tela assume.
- **"Apagar a luz"** é uma tela preta (`BlackActivity`): neste aparelho, a suspensão de verdade às vezes não volta.
- **Subir no boot** depende de uma Home invisível (`HomeActivity`), que liga o agente e passa para o launcher. O fabricante bloqueia o aviso normal de boot.
- **Atualização** baixa a release, confere o `SHA256SUMS` e guarda a versão anterior em `hy300d.old`, para onde o app volta se a nova não subir.
- **Atualização automática** (ligada por padrão, na aba Servidor): o agente procura release ao ligar e 1 vez por dia e instala quando o projetor está parado: 10 min sem toque nem painel aberto, nada tocando, sem sala de jogo, fila de mídia, fala ou espelho do celular. Um script de fora troca o binário e volta para o `hy300d.old` se o novo não abrir a porta em 60 s; essa versão não é tentada de novo. Depois vem o app, com a luz apagada outra vez se já estava, e as notas aparecem quando alguém voltar a usar. O aparelho nunca é reiniciado.

## Caminhos principais

**Espelho do projetor no navegador:** `screenrecord` codifica por hardware, `mirror` divide um único encoder entre todos e o navegador decodifica com WebCodecs. Toques voltam como coordenadas de 0 a 1.

**Tela do PC ou câmera no projetor:** WebRTC direto do navegador para o app. O agente só repassa a sinalização.

**Celular no projetor:** o painel pede um ticket, o app do celular o troca por uma chave e manda o vídeo direto ao app do projetor. Com o celular bloqueado, o agente usa ADB sem fio e scrcpy: [espelho-adb.md](espelho-adb.md).

**Fila de mídia:** no fim de cada vídeo ou música, o player avisa o agente (`POST /player/ended`, só em 127.0.0.1), recebe o próximo e o abre na mesma tela. O agente nunca abre o player por conta própria nessa hora: isso acenderia a luz apagada.

**Assistente de IA:** o modelo roda com a chave da pessoa, a partir do navegador. O agente só aceita uma lista fechada de ferramentas e, para qualquer mudança, pede "Permitir" na tela.

## O que mudou do plano original

- O painel saiu em **SolidJS 2**, não em Preact.
- Os apps saíram em **Java puro**, compilados por `build.sh`, não em Kotlin com Gradle. A exceção é a versão do app do celular para a Google Play: [licenca-play.md](licenca-play.md).
- O espelho sem fio usa um **cliente ADB em Go**, não um `adb` embutido, que teria de 6 a 8 MB e deixaria um servidor sempre ligado.

## Testar

```sh
cd remote/agent && go vet ./... && go test ./...
cd remote/web && npx vitest run && npm run build && npx playwright test
```

O E2E abre o agente simulado, então o painel precisa estar compilado antes. O CI roda tudo isso em cada PR.

## Falta medir no aparelho

Limites de codec, captura de áudio interno, frequências e consumo do espelho em 720p e 1080p: issue #77.

Com o projetor na rede, `adb -s <ip>:5555 shell sh < scripts/medir-hardware.sh > medidas.md` monta a tabela. O script só lê e grava a tela em `/dev/null`; não muda nada no aparelho.
