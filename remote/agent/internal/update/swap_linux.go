package update

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

// swapScript espera o agente atual sair, sobe o binario novo e, se ele nao disser que esta no ar
// (Up) dentro do prazo, volta para o .old. Roda fora do agente, porque e ele que esta sendo trocado.
const swapScript = `bin=$1 log=$2 pid=$3 wait=$4; shift 4
cd "$(dirname "$bin")" || exit 1
i=0; while kill -0 "$pid" 2>/dev/null; do i=$((i+1)); [ $i -gt 20 ] && exit 1; sleep 1; done
"$bin" "$@" >>"$log" 2>&1 </dev/null & new=$!
i=0; while [ $i -lt "$wait" ]; do [ -f "$bin.ok" ] && { rm -f "$bin.ok"; exit 0; }; i=$((i+1)); sleep 1; done
kill "$new" 2>/dev/null; sleep 1
[ -f "$bin.old" ] && mv -f "$bin.old" "$bin"
"$bin" "$@" >>"$log" 2>&1 </dev/null &
`

// Swap deixa pronta a troca do agente pid pelo binario que Install gravou. Quem chama sai em seguida.
func Swap(bin, log string, pid int, args []string) error { return swap(bin, log, pid, 60, args) }

func swap(bin, log string, pid, wait int, args []string) error {
	_ = os.Remove(bin + ".ok") // sobra de uma troca anterior diria "no ar" cedo demais
	c := exec.Command("sh", append([]string{"-c", swapScript, "swap", bin, log, strconv.Itoa(pid), strconv.Itoa(wait)}, args...)...)
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return c.Start()
}

// Up avisa a troca em curso que esta versao abriu a porta e esta atendendo.
func Up(bin string) error { return os.WriteFile(bin+".ok", nil, 0o600) }
