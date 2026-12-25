#!/system/bin/sh
# Mede as capacidades do projetor para a tabela da issue #77. Só lê e grava a tela em /dev/null:
# não instala, não muda configuração, não reinicia nem suspende.
#
# No PC, com o projetor na rede e um vídeo parado na tela inicial:
#   adb -s <ip>:5555 shell sh < scripts/medir-hardware.sh > medidas.md

{ # o bloco faz o sh ler o arquivo inteiro antes de rodar
row() { echo "| $1 | $2 |"; }
prop() { getprop "$1" 2>/dev/null; }

echo "# Capacidades medidas ($(date +%F))"
echo
echo "| Item | Valor |"
echo "|---|---|"
row "Modelo" "$(prop ro.product.model), $(prop ro.board.platform), Android $(prop ro.build.version.release)"
row "RAM total" "$(awk '/MemTotal/ {printf "%d MB", $2/1024}' /proc/meminfo)"
for p in /sys/devices/system/cpu/cpufreq/policy*; do
  [ -d "$p" ] || continue
  row "Frequências ($(cat "$p/related_cpus" 2>/dev/null))" "$(cat "$p/scaling_available_frequencies" 2>/dev/null) kHz; agora $(cat "$p/scaling_cur_freq" 2>/dev/null); $(cat "$p/scaling_governor" 2>/dev/null)"
done
for z in /sys/class/thermal/thermal_zone*; do
  [ -r "$z/temp" ] || continue
  row "Temperatura: $(cat "$z/type")" "$(awk '{printf "%.1f °C", $1/1000}' "$z/temp")"
done

echo
echo "## Codecs de vídeo por hardware"
echo
echo "| Codec | Tipo | Limites |"
echo "|---|---|---|"
for f in /vendor/etc/media_codecs*.xml /odm/etc/media_codecs*.xml /system/etc/media_codecs*.xml; do
  [ -r "$f" ] || continue
  # um MediaCodec por linha, com os Limit que vierem dentro dele
  awk '
    function attr(s, k,   m) { if (match(s, k "=\"[^\"]*\"")) { m = substr(s, RSTART + length(k) + 2, RLENGTH - length(k) - 3); return m } return "" }
    /<MediaCodec / { name = attr($0, "name"); type = attr($0, "type"); lim = "" }
    /<Type / && type == "" { type = attr($0, "name") }
    /<Limit / { v = attr($0, "max"); if (v == "") v = attr($0, "range"); lim = lim attr($0, "name") " " v "; " }
    (/<\/MediaCodec>/ || /<MediaCodec [^>]*\/>/) && name != "" { if (type ~ /^video/ && name !~ /google|android/) print "| " name " | " type " | " lim " |"; name = ""; type = "" }
  ' "$f"
done | sort -u

echo
echo "## Captura de áudio interno"
echo
echo "| Item | Valor |"
echo "|---|---|"
row "REMOTE_SUBMIX" "$(dumpsys audio 2>/dev/null | grep -ci submix) menção(ões) no dumpsys audio"
row "API de captura (Android 10+)" "$([ "$(prop ro.build.version.sdk)" -ge 29 ] 2>/dev/null && echo sim || echo não)"

# CPU ocupada (%) em N segundos, por /proc/stat
cpu() {
  a=$(awk '/^cpu / {print $2+$3+$4+$6+$7+$8, $5}' /proc/stat); sleep "$1"
  b=$(awk '/^cpu / {print $2+$3+$4+$6+$7+$8, $5}' /proc/stat)
  echo "$a $b" | awk '{u=$3-$1; i=$4-$2; if (u+i > 0) printf "%d%%", 100*u/(u+i); else print "?"}'
}
free_mb() { awk '/MemAvailable/ {printf "%d MB", $2/1024}' /proc/meminfo; }

echo
echo "## Espelho (screenrecord por hardware, 10 s cada)"
echo
echo "| Cenário | CPU | RAM livre |"
echo "|---|---|---|"
echo "| Parado | $(cpu 5) | $(free_mb) |"
for s in "1280x720 4000000" "1920x1080 8000000"; do
  set -- $s
  if command -v screenrecord >/dev/null 2>&1; then
    screenrecord --output-format=h264 --size "$1" --bit-rate "$2" --time-limit 10 - >/dev/null 2>/dev/null </dev/null &
    pid=$!; sleep 2
    if kill -0 "$pid" 2>/dev/null; then echo "| $1 a $(($2 / 1000000)) Mbps | $(cpu 6) | $(free_mb) |"; else echo "| $1 | não aceitou esta resolução | |"; fi
    wait "$pid"
  fi
done
}
