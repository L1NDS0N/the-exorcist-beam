# Espelho do celular por ADB sem fio (issue #7)

Objetivo: o projetor pareia com o celular (Android 11+, Depuração sem fio),
sobe o scrcpy-server com `--new-display` (tela virtual que segue com o celular
bloqueado), recebe H.264 + áudio e decodifica no APK.

## Estado deste PR

Pacote `remote/agent/internal/adbwifi` (Go puro, sem dependências novas):

| Parte | Estado | Verificação |
|---|---|---|
| Chave RSA 2048 no formato do adb (`adbkey`/`adbkey.pub`) | pronto | teste compara com o `adbkey.pub` gerado pelo adb oficial: idêntico |
| Texto do QR `WIFI:T:ADB;S:<nome>;P:<senha>;;` + sorteio de nome/senha | pronto | teste unitário |
| Protocolo ADB: CNXN, AUTH (assinatura e chave pública), OPEN/WRTE/OKAY/CLSE, `Shell()` | pronto | adbd falso + adbd real do HY300 (192.168.1.35, `getprop` → `HY300`, 70 ms) |
| STLS: troca para TLS 1.3 com certificado da chave pareada | implementado | **falta testar no celular** (só existe com o celular pareado) |
| Pareamento SPAKE2 + TLS (`_adb-tls-pairing._tcp`) | **não feito** | ver abaixo |
| Descoberta mDNS de `_adb-tls-pairing` / `_adb-tls-connect` | não feito | o pacote `mdns` atual só anuncia; falta o lado de consulta |
| scrcpy-server, decodificação no APK, botão no painel | não feito | plano abaixo |

## Cliente ADB: Go ou binário?

- **Bibliotecas Go:** as conhecidas (`zach-klippenstein/goadb`, `electricbubble/gadb`,
  `prife/goadb`) falam com o *servidor* adb do PC ou fazem só a conexão TCP/AUTH;
  nenhuma madura implementa o pareamento SPAKE2 do Android 11. Por isso a parte de
  conexão foi escrita aqui (≈300 linhas, cobertas por teste).
- **Binário `adb` ARM:** o adb do Termux (`android-tools`) é dinâmico e depende de
  libs do Termux; um estático para arm/arm64 precisa ser compilado (BoringSSL +
  libusb desligado), ≈6–8 MB. Funciona, mas pesa no disco e roda um servidor adb
  residente (contra o princípio "nada em segundo plano").
- **Decisão proposta:** terminar o pareamento em Go. É só uma troca curta:
  1. TLS 1.3 com o celular (certificado autoassinado dos dois lados);
  2. SPAKE2 sobre Ed25519 com os pontos M/N e o derivamento de senha do BoringSSL
     (`crypto/curve25519/spake25519.c`), senha = bytes do QR + *exported keying material*
     do TLS (`adb-label\0`, 64 bytes);
  3. HKDF-SHA256 → AES-128-GCM, envia `PeerInfo` (tipo 0 = chave RSA no formato
     `adbkey.pub`, 8 KB) cifrado e recebe o do celular.
  O risco é o SPAKE2 do BoringSSL não ser o padrão RFC 9382 (escalar "masked" e
  pontos próprios); exige porte cuidadoso e teste contra um celular real, que neste
  momento não estava visível no `adb mdns services`.

## Espelho (próximo passo)

1. `Conn.Open("shell:CLASSPATH=/data/local/tmp/scrcpy-server.jar app_process / com.genymobile.scrcpy.Server 3.x tunnel_forward=true new_display=1280x720/160 video_codec=h264 audio=true audio_codec=raw|opus control=false max_size=1280 video_bit_rate=4000000")`
   após enviar o jar com o serviço `sync:` (falta implementar SEND, ≈60 linhas).
   scrcpy-server é Apache 2.0, ≈90 KB; fica no disco do projetor e é empurrado a cada sessão.
2. `Conn.Open("localabstract:scrcpy_<scid>")` três vezes: vídeo, áudio, controle.
3. Vídeo: cabeçalho de 12 bytes por pacote (pts+flags, tamanho) → NAL Annex B para o
   `MirrorService` do APK (o decoder Rockchip recusa `KEY_LOW_LATENCY`; o fallback já existe).
   Áudio: `raw` (PCM 48 kHz) evita decoder Opus no projetor; ≈1,5 Mbit/s no Wi-Fi.
4. Painel: botão "Espelhar com o celular bloqueado" → mostra QR no projetor (overlay) →
   aguarda pareamento → guarda a chave/celular → próximas vezes só conecta.

## Restrições do projetor

- 1 GB de RAM: o agente Go faz só o transporte (cópia de bytes), sem decodificar.
- Disco: nada novo além do jar do scrcpy (≈90 KB) e da chave (`adbkey`, 2 KB).
- Android 14 (moto g24): `--new-display` exige scrcpy ≥ 3.0 e Android ≥ 10 — ok.
