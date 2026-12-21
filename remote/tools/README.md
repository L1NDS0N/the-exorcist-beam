# Exorcismo avulso 👻

Para quem quer limpar o HY300 **sem instalar o app**: desativa (de forma **reversível**) o malware e o adware já documentados neste modelo. Não precisa de root nem de IA. O app faz o mesmo pela tela **Exorcismo** do painel.

| Sistema | Comando |
|---|---|
| Windows | `.\exorcismo.ps1` (opções `-Tudo`, `-Reverter`) |
| Linux, macOS, Termux | `./exorcismo.sh` (opções `--tudo`, `--reverter`) |

Antes: `adb connect <ip-do-projetor>:<porta>`.

- **Padrão:** malware (Adups FOTA, fungo, toofifi, wanapp, System Ad Player, XAPK Install) + OTA e teste de fábrica
- **`--tudo`:** também os pesados opcionais (Google Play Services ~280 MB de RAM, YouTube TV, Chrome…). Sem o Play Services, a Play Store para
- **`--reverter`:** reativa tudo

A lista é a mesma do app (`remote/agent/internal/exorcism`); um teste garante que os dois não fiquem diferentes.
