#!/usr/bin/env bash
# The Exorcist Beam - exorcismo avulso (Linux/macOS/Termux).
# Desativa (REVERSIVEL) o malware/adware ja documentado do HY300. Nao precisa de root nem de IA.
#   uso:  ./exorcismo.sh [--tudo] [--reverter]     (ADB ja conectado: adb connect IP:PORTA)
#   --tudo      inclui tambem os opcionais pesados (Google Play Services, YouTube, Chrome…)
#   --reverter  reativa tudo desta lista
set -u
ADB="${ADB:-adb}"
MALWARE="com.adups.fota com.android.fungo com.android.toofifi com.fotas.wanapp com.xintu.systemadplayer com.chiptrip.xapkinstall"
VENDOR="android.rockchip.update.service com.DeviceTest"
OPTIONAL="com.rockchips.mediacenter com.android.egg com.google.android.gms com.google.android.gsf com.google.android.youtube.tv com.android.chrome"

LIST="$MALWARE $VENDOR"; MODE=disable
for a in "$@"; do
  case "$a" in
    --tudo) LIST="$LIST $OPTIONAL" ;;
    --reverter) MODE=enable; LIST="$MALWARE $VENDOR $OPTIONAL" ;;
    *) echo "opcao desconhecida: $a"; exit 1 ;;
  esac
done

"$ADB" get-state >/dev/null 2>&1 || { echo "ADB sem aparelho. Conecte: adb connect IP:PORTA"; exit 1; }
INSTALLED=$("$ADB" shell pm list packages | tr -d '\r')
n=0
for p in $LIST; do
  echo "$INSTALLED" | grep -qx "package:$p" || continue
  if [ "$MODE" = disable ]; then
    echo "👻 desativando $p"; "$ADB" shell pm disable-user --user 0 "$p" >/dev/null && "$ADB" shell am force-stop "$p" >/dev/null 2>&1
  else
    echo "↩  reativando $p"; "$ADB" shell pm enable "$p" >/dev/null
  fi
  n=$((n+1))
done
echo "Pronto: $n pacote(s). Reinicie o projetor para liberar a memoria. Para desfazer: $0 --reverter"
