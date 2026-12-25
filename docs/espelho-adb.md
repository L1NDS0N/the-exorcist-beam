# Espelho do celular por ADB sem fio (issue #7)

O projetor pareia com a Depuração por Wi-Fi do Android 11+ (QR na tela), conecta como
cliente ADB, sobe o scrcpy-server oficial numa **tela virtual** (`new_display`, que segue
funcionando com o celular bloqueado) e repassa H.264 + AAC ao receptor que já existe no
APK (`MirrorService`). Nada é instalado no celular: o jar vai para `/data/local/tmp` e o
servidor é encerrado (`cleanup=true`) quando o espelho para.

## Peças

| Peça | Onde | Verificação |
|---|---|---|
| Chave RSA 2048 no formato do adb | `adbwifi/key.go` | igual ao `adbkey.pub` do adb oficial |
| QR `WIFI:T:ADB;S:<nome>;P:<senha>;;` | `adbwifi/qr.go` | teste |
| SPAKE2 portado do BoringSSL (`spake25519.cc`), com o *password scalar hack* | `adbwifi/spake2.go` | testes portados de `spake25519_test.cc` (SPAKE2, OldAlice, OldBob, senha errada, nomes errados, cada bit corrompido); M e N conferidos contra o `genpoint()` do BoringSSL |
| Pareamento: TLS 1.3 → SPAKE2(senha + exporter `adb-label\0`, 64 B) → HKDF-SHA256 → AES-128-GCM → troca de `PeerInfo` (8 KB) | `adbwifi/pair.go` | adbd falso que segue `pairing_connection.cpp` (senha certa e errada) |
| Protocolo ADB: CNXN, STLS (TLS 1.3), AUTH, streams, `Shell` | `adbwifi/conn.go` | adbd real do HY300 (`getprop` → `HY300`) |
| `sync:` SEND/DATA/DONE | `adbwifi/sync.go` | só com aparelho real (falta testar) |
| scrcpy-server 5.2 (Apache 2.0, 735 KB), baixado na 1ª vez e conferido pelo SHA-256 da release (`24c077cb…7e56`) | `adbwifi/scrcpy.go` | hash conferido com `SHA256SUMS.txt`; leitor do protocolo 5.x testado |
| Descoberta mDNS `_adb-tls-pairing._tcp` / `_adb-tls-connect._tcp` (consulta legada, sem disputar a 5353) | `mdns/browse.go` | achou o `_adb._tcp` real do projetor |
| Orquestrador + ponte BEAM1 → `MirrorService` (sinal de vida a cada 5 s) | `adbwifi/manager.go` | receptor falso |
| API `GET/POST /api/adbmirror[/pair|/start|/app|/stop]`, `DELETE /api/adbmirror/phone` | `api/adbmirrorapi.go` | build/vet |
| Card "Celular bloqueado no projetor" (Espelho › Ao vivo) | `web/src/pages/AdbMirrorCard.tsx` | tsc/build |
| QR na `PairActivity` com texto próprio (extra `caption`) | APK | build |

## Por que Go e não um binário `adb`

Nenhuma biblioteca Go madura implementa o pareamento SPAKE2 (goadb/gadb falam com o servidor
adb do PC ou só fazem TCP+AUTH). Um `adb` estático para ARM teria 6–8 MB e deixaria um servidor
residente. O porte em Go ficou em ~1.000 linhas e uma dependência nova (`filippo.io/edwards25519`, BSD-3).

## scrcpy 5.2: protocolo usado

Argumentos: `tunnel_forward=true video_codec=h264 new_display=1280x720/160 audio_codec=aac
control=false send_device_meta=false send_dummy_byte=false cleanup=true`.
Cada socket (`localabstract:scrcpy_<scid>`, vídeo e depois áudio) começa com o id do codec
(u32; 0 = desativado, 1 = erro). Depois: metas de sessão de 12 bytes (bit 63) e pacotes
`[pts|flags u64][tam u32][dados]`, com bit 62 = configuração (SPS/PPS ou AudioSpecificConfig)
e bit 61 = quadro-chave. Viram os tipos 1/2 (vídeo) e 3/4 (áudio) do `MirrorService`.

## Restrições do projetor

- RAM: o agente só copia bytes. Decodificação por hardware no APK, como no app emissor.
- Disco: jar (735 KB, baixado só quando usado), chave (2 KB), `adbwifi-phone.json`.
- Nada roda sem pareamento ou espelho em andamento.

## Falta testar com o celular (moto g24, Android 14)

1. Parear: Espelho › Ao vivo › Parear celular → ler o QR no celular.
2. Espelhar: ligar a Depuração por Wi-Fi → Espelhar com o celular bloqueado → bloquear o celular.
3. Conferir: som, latência e se o decoder Rockchip aceita o H.264 do celular.
4. Escolher um app na lista "Abrir um app do celular" e ver se ele abre no projetor.

A escolha do app usa `am start --display <id>` pelo próprio adb, com o número da tela virtual
lido do log do scrcpy (`adbwifi/apps.go`). O canal de controle do scrcpy continua desligado, então
o espelho não muda para quem não escolhe nada. Se o log mudar de formato, a lista só não aparece.
