package update

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Troca com o hy300d compilado de verdade (simulado), do jeito que acontece no projetor.
type troca struct {
	*testing.T
	bin, log, addr string
	args           []string
	velho          *exec.Cmd
}

func (x *troca) compila(version string) {
	x.Helper()
	c := exec.Command("go", "build", "-ldflags", "-X main.version="+version, "-o", x.bin, "../../cmd/hy300d")
	if b, err := c.CombinedOutput(); err != nil {
		x.Fatalf("go build: %v\n%s", err, b)
	}
}

func portaLivre(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return ln.Addr().String()
}

// novaTroca deixa a versao v1.0.0 no ar, como esta antes de atualizar.
func novaTroca(t *testing.T) *troca {
	t.Helper()
	if testing.Short() {
		t.Skip("compila o agente")
	}
	t.Parallel()
	d := t.TempDir()
	x := &troca{T: t, bin: filepath.Join(d, "hy300d"), log: filepath.Join(d, "log"), addr: portaLivre(t)}
	x.args = []string{"-fake-device", "-addr", x.addr, "-local", portaLivre(t), "-data", filepath.Join(d, "data")}
	t.Cleanup(func() {
		if t.Failed() {
			b, _ := os.ReadFile(x.log)
			t.Logf("log do agente:\n%s", b)
		}
		encerra(d)
	})
	x.compila("v1.0.0")
	x.velho = exec.Command(x.bin, x.args...)
	if err := x.velho.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = x.velho.Process.Kill(); _ = x.velho.Wait() })
	x.espera("v1.0.0")
	return x
}

// encerra mata o que a troca deixou rodando: o script e os agentes tem a pasta do teste na linha de comando.
func encerra(dir string) {
	ps, _ := filepath.Glob("/proc/[0-9]*/cmdline")
	for _, p := range ps {
		if b, _ := os.ReadFile(p); strings.Contains(string(b), dir) {
			pid, _ := strconv.Atoi(filepath.Base(filepath.Dir(p)))
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	}
	time.Sleep(200 * time.Millisecond) // param de escrever antes de a pasta ser apagada
}

// versao diz quem responde na porta do painel ("" = ninguem).
func (x *troca) versao() string {
	c := http.Client{Timeout: time.Second, Transport: &http.Transport{DisableKeepAlives: true}}
	r, err := c.Get("http://" + x.addr + "/api/health")
	if err != nil {
		return ""
	}
	defer r.Body.Close()
	var j struct{ Version string }
	_ = json.NewDecoder(r.Body).Decode(&j)
	return j.Version
}

func (x *troca) ate(oque string, ok func() bool) {
	x.Helper()
	for fim := time.Now().Add(30 * time.Second); !ok(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(fim) {
			x.Fatalf("nao aconteceu: %s", oque)
		}
	}
}

func (x *troca) espera(version string) {
	x.Helper()
	x.ate(version+" no ar", func() bool { return x.versao() == version })
}

func (x *troca) existe(suf string) bool {
	_, err := os.Stat(x.bin + suf)
	return err == nil
}

// troca grava a versao nova como o Install faz e tira a antiga do ar. O script so segue depois do
// Wait (ate la o processo e zumbi e kill -0 ainda o acha); antes roda nesse intervalo.
func (x *troca) troca(wait int, nova, antes func()) {
	x.Helper()
	if err := os.Rename(x.bin, x.bin+".old"); err != nil {
		x.Fatal(err)
	}
	nova()
	if err := swap(x.bin, x.log, x.velho.Process.Pid, wait, x.args); err != nil {
		x.Fatal(err)
	}
	_ = x.velho.Process.Kill()
	if antes != nil {
		antes()
	}
	_ = x.velho.Wait()
}

func (x *troca) voltou() {
	x.Helper()
	x.espera("v1.0.0")
	if x.existe(".old") {
		x.Fatal("o anterior devia ter voltado para o lugar")
	}
}

func TestTrocaRealFicaComANova(t *testing.T) {
	x := novaTroca(t)
	const wait = 10
	x.troca(wait, func() { x.compila("v1.1.0") }, nil)
	x.espera("v1.1.0")
	x.ate("a troca ler o aviso .ok", func() bool { return !x.existe(".ok") })
	time.Sleep((wait + 2) * time.Second) // passou do prazo de voltar atras
	if v := x.versao(); v != "v1.1.0" {
		t.Fatalf("no ar: %q", v)
	}
	if !x.existe(".old") {
		t.Fatal("o anterior devia continuar guardado")
	}
}

// A nova e o agente de verdade, mas a porta esta ocupada: ela sai sem avisar que subiu.
func TestTrocaRealVoltaSeAPortaNaoAbre(t *testing.T) {
	x := novaTroca(t)
	var ln net.Listener
	x.troca(10, func() { x.compila("v1.1.0") }, func() {
		x.ate("a porta ficar livre", func() (ok bool) {
			var err error
			ln, err = net.Listen("tcp", x.addr)
			return err == nil
		})
	})
	defer ln.Close()
	x.ate("a nova tentar a porta", func() bool {
		b, _ := os.ReadFile(x.log)
		return strings.Contains(string(b), x.addr+": bind: address already in use")
	})
	if x.existe(".ok") {
		t.Fatal("avisou que subiu sem abrir a porta")
	}
	ln.Close()
	x.voltou()
}

func TestTrocaRealVoltaSeANovaTrava(t *testing.T) {
	x := novaTroca(t)
	x.troca(2, func() {
		if err := os.WriteFile(x.bin, []byte("#!/bin/sh\nexec sleep 300\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}, nil)
	x.voltou()
}
