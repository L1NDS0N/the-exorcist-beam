<p align="center">
  <img src="remote/brand/banner-1280.png" alt="The Exorcist Beam" width="720">
</p>

<h1 align="center">The Exorcist Beam 👻🔦</h1>

<p align="center"><b>Seu projetor chinês veio com fantasmas. A gente expulsa.</b><br>
<i>Casting out the malware from your projector.</i></p>

<p align="center">
  <img alt="Android 11" src="https://img.shields.io/badge/Android-11-3DDC84?logo=android&logoColor=white">
  <img alt="Go" src="https://img.shields.io/badge/agente-Go-00ADD8?logo=go&logoColor=white">
  <img alt="SolidJS" src="https://img.shields.io/badge/painel-SolidJS-2C4F7C?logo=solid&logoColor=white">
  <img alt="RAM" src="https://img.shields.io/badge/RAM-~9%20MB-CECBF6">
  <img alt="APK" src="https://img.shields.io/badge/APK-37%20KB-F6D58E">
</p>

---

> 🇺🇸 **The Exorcist Beam** is a lightweight, self-hosted **web remote control for the Magcubic HY300 Android projector** (Rockchip RK3326, Android 11). Control it from any phone or PC browser: D-pad and keyboard, **live screen mirroring** (H.264 + WebCodecs), app launcher, overheating protection, **Google sign-in via device code**, and a safe path to **remove preinstalled malware and debloat** the projector. No cloud, ~9 MB RAM.

Projetores baratos como o **Magcubic HY300** chegam com um launcher cheio de apps suspeitos, controle remoto ruim e zero transparência. O **The Exorcist Beam** transforma o seu celular (ou PC) no **controle remoto mais completo que esse projetor já teve**, sem instalar nada no celular, sem nuvem e sem gastar a memória do aparelho.

Abriu o navegador, apontou para o projetor, pronto. ✨

## 🎮 Um controle remoto de verdade, no seu bolso
- **Direcional, OK, voltar, home, play e volume em destaque**, do jeito que o dedo espera
- **Teclado de verdade:** digite a busca do filme no celular, sem caçar letra com a setinha
- **Touchpad** para apps que não foram feitos para TV
- **Atalhos que você escolhe:** HDMI, Wi-Fi, Bluetooth, configurações, mudo, programar…
- **Seus apps favoritos a um toque:** ele aprende quais você mais usa e coloca na frente

## 📺 Veja a tela do projetor de qualquer lugar da casa
- **Tela ao vivo** com um toque, em H.264 decodificado no seu navegador (o projetor só transmite)
- **Toque e arraste na tela espelhada** para controlar direto
- **Card "Tocando agora"** com prévia e um fundo ambiente que pega as cores do que está passando
- Três qualidades: Leve, Normal e Nítida

## 👻 Exorcismo com um toque
- A tela **Exorcismo** examina o projetor e mostra os **malwares conhecidos** ainda ativos (Adups FOTA, System Ad Player, instalador silencioso…)
- Um toque desativa tudo, **sem root e sem IA**, e **dá para reverter** na mesma tela
- Os opcionais pesados (Google Play Services, ~280 MB de RAM) ficam desmarcados: você decide
- Sem instalar nada? Use os scripts avulsos em [`remote/tools`](remote/tools) (Windows e Linux)

## 🛡️ Protege o projetor (e a lâmpada)
- **Apaga a luz sozinho** quando ninguém está usando, com aviso na tela antes
- **Alerta de superaquecimento** com um recado simpático e a opção de "não perturbe"
- **Programador:** pausar, apagar a luz ou desligar daqui a X minutos

## 🔐 Entrar é fácil, invadir não
- **QR na tela do projetor:** aponte a câmera e pronto
- **Login com Google** pelo código em `google.com/device`, com **foto e nome na tela do projetor** para você Autorizar, Bloquear ou Cancelar
- Senha, vários usuários, administrador e sessões de 90 dias
- HTTPS sempre; certificado **válido de verdade** opcional com DuckDNS + Let's Encrypt, renovado sozinho

## 🪶 Leve como um fantasma
- O agente usa **~9 MB de RAM**; o app Android tem **37 KB**
- **Nada roda em segundo plano sem você pedir:** estatísticas, tela ao vivo e histórico só existem enquanto você olha
- Estatísticas para nerds com **gráficos de temperatura, CPU e RAM**, feitos à mão, sem biblioteca
- **Histórico só seu:** ligando "Gravar telemetria", o projetor guarda um lote pequeno (~115 KB) até o seu navegador buscar; temperatura, memória, luz e uso por app ficam no navegador, com exportação em CSV e JSON

## 🚀 Instalar em 1 minuto
Baixe a **[última release](../../releases/latest)**: `hy300d` (o agente) e `the-exorcist-beam.apk`. Com o ADB conectado ao projetor:

```sh
adb install -r the-exorcist-beam.apk
adb push hy300d /data/local/tmp/hy300d
adb shell 'chmod 755 /data/local/tmp/hy300d; setsid /data/local/tmp/hy300d > /data/local/tmp/hy300d.log 2>&1 < /dev/null &'
```

Abra **`https://<ip-do-projetor>:8300`** no celular. No primeiro acesso, o QR aparece no projetor para criar o administrador.

## 🎲 E mais
- **Jogos no telão:** mais de 30 jogos em que cada celular é um controle, com ranking da família e **Noite de Jogos** com campeão geral
- **Fila de mídia:** envie fotos, músicas, vídeos e links; vídeos e músicas tocam em sequência
- **Chat, recados na tela e falar no projetor** pelo microfone do celular
- **Loja F-Droid**, espelho do celular, notificações e um assistente de IA que só muda algo com confirmação na tela

## 🧑‍💻 Para desenvolvedores
| Pasta | O quê |
|---|---|
| `remote/agent` | Agente em Go, binário estático ARMv7, com o painel embutido |
| `remote/web` | Painel em SolidJS 2 + Vite |
| `remote/apk` | App Android mínimo, compilado sem Gradle |
| `remote/phone` | App do celular: espelho com som, busca do projetor e infravermelho |
| `remote/brand` | Logo, ícones e banner (`node render.mjs` gera os PNGs) |

```sh
cd remote/agent && go run ./cmd/hy300d -fake-device -addr 127.0.0.1:8300   # projetor simulado
cd remote/web && npm ci && npm run dev                                      # painel
npx playwright test                                                         # E2E (celular + PC)
```

Como as peças se encaixam: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md). Releases saem pelo GitHub Actions a cada tag `v*`.

## 🔎 Palavras-chave
<sub>HY300 · Magcubic HY300 · HY300 Pro · projetor HY300 · projetor chinês · projetor Android · Rockchip RK3326 · Android 11 · controle remoto web · controle remoto pelo celular · espelhar tela do projetor · screen mirroring · remover malware · remover vírus do projetor · debloat Android TV · ADB sem fio · root ADB · HY300 remote control · HY300 malware · HY300 debloat · projector web remote · Android TV remote app · self-hosted · open source</sub>

<p align="center"><sub>Feito com 💜 e um pouco de água benta.</sub></p>

## Créditos de arte

- Arte dos cartões de jogos e emojis animados: [Noto Emoji](https://github.com/googlefonts/noto-emoji), Google, licença [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
- Ícones: [Tabler Icons](https://tabler.io/icons), licença MIT.
