package update

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Agentes de mentira: cada um escreve o proprio nome e os argumentos; o bom avisa que subiu.
func trySwap(t *testing.T, novo string) (out string, bin string) {
	t.Helper()
	d := t.TempDir()
	bin = filepath.Join(d, "hy300d")
	for p, s := range map[string]string{bin: novo, bin + ".old": `echo "antigo $*"`} {
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"+s+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	cur := exec.Command("sleep", "0.3") // o agente que esta saindo
	if err := cur.Start(); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(d, "log")
	if err := swap(bin, log, cur.Process.Pid, 2, []string{"-addr", ":8300"}); err != nil {
		t.Fatal(err)
	}
	_ = cur.Wait()
	time.Sleep(5 * time.Second)
	b, _ := os.ReadFile(log)
	return strings.TrimSpace(string(b)), bin
}

func TestTrocaFicaComONovo(t *testing.T) {
	t.Parallel()
	out, bin := trySwap(t, `echo "novo $*"; touch "$0.ok"`)
	if out != "novo -addr :8300" {
		t.Fatalf("log: %q", out)
	}
	if _, err := os.Stat(bin + ".old"); err != nil {
		t.Fatal("o anterior continua guardado", err)
	}
}

func TestTrocaVoltaSeONovoNaoSobe(t *testing.T) {
	t.Parallel()
	out, bin := trySwap(t, `echo "quebrado"; exit 1`)
	if out != "quebrado\nantigo -addr :8300" {
		t.Fatalf("log: %q", out)
	}
	if b, _ := os.ReadFile(bin); !strings.Contains(string(b), "antigo") {
		t.Fatalf("binario: %s", b)
	}
}
