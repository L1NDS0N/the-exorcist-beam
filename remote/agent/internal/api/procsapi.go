package api

import (
	"context"
	"io/fs"
	"net/http"
	"os"
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Processos que nunca podem ser encerrados pelo painel: o sistema cai ou o
// projetor reinicia. Comparado com o nome do processo (cmdline ou comm).
var protectedProcs = map[string]bool{
	"init": true, "zygote": true, "zygote64": true, "system_server": true,
	"surfaceflinger": true, "servicemanager": true, "hwservicemanager": true,
	"vndservicemanager": true, "vold": true, "logd": true, "lmkd": true,
	"adbd": true, "netd": true, "hy300d": true, "io.hy300.painel": true,
	"com.android.systemui": true, "ueventd": true, "kthreadd": true,
}

var pkgRe = regexp.MustCompile(`^[A-Za-z][\w]*(\.[A-Za-z_][\w]*)+$`)

// procBase tira o caminho e o sufixo ":servico" do nome do processo.
func procBase(name string) string {
	if name = strings.TrimSpace(name); name == "" {
		return ""
	}
	name = path.Base(name)
	base, _, _ := strings.Cut(name, ":")
	return base
}

// protectReason diz por que o processo e protegido ("" = pode encerrar).
// self e parent sao o pid do agente e do seu pai.
func protectReason(pid int, name string, self, parent int) string {
	switch {
	case pid <= 1:
		return "Processo init: encerrar derruba o sistema"
	case pid == self || pid == parent:
		return "É o próprio agente do painel"
	}
	b := procBase(name)
	if b == "" {
		return "Processo sem nome (do kernel)"
	}
	if protectedProcs[b] || strings.HasPrefix(b, "zygote") || strings.HasPrefix(b, "io.hy300.") {
		return "Processo essencial do sistema ou do painel"
	}
	if strings.Contains(strings.ToLower(b), "launcher") {
		return "Tela inicial do projetor"
	}
	return ""
}

// procName le o nome do processo em /proc/<pid>.
func procName(fsys fs.FS, pid int) (string, bool) {
	d := strconv.Itoa(pid)
	if c, err := fs.ReadFile(fsys, path.Join(d, "cmdline")); err == nil {
		if n, _, _ := strings.Cut(string(c), "\x00"); n != "" {
			return n, true
		}
	}
	if c, err := fs.ReadFile(fsys, path.Join(d, "comm")); err == nil {
		return strings.TrimSpace(string(c)), true
	}
	return "", false
}

func (s *Server) selfPids() (int, int) { return os.Getpid(), os.Getppid() }

// killProc encerra um processo (so admin, rota /api/admin/). App: am force-stop;
// outro: SIGTERM e SIGKILL depois de 2 s. Nunca toca em energia do projetor.
func (s *Server) killProc(w http.ResponseWriter, r *http.Request) {
	pid, err := strconv.Atoi(r.PathValue("pid"))
	if err != nil || pid < 1 {
		http.Error(w, "pid invalido", http.StatusBadRequest)
		return
	}
	name, ok := procName(s.Proc, pid)
	if !ok {
		http.Error(w, "processo nao encontrado", http.StatusNotFound)
		return
	}
	self, parent := s.selfPids()
	if why := protectReason(pid, name, self, parent); why != "" {
		http.Error(w, "protegido: "+why, http.StatusForbidden)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	if pkg := procBase(name); pkgRe.MatchString(pkg) {
		if _, err := s.Runner.Run(ctx, "am", "force-stop", pkg); err == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	p := strconv.Itoa(pid)
	if _, err := s.Runner.Run(ctx, "kill", "-15", p); err != nil {
		http.Error(w, "falha ao encerrar: "+err.Error(), http.StatusBadGateway)
		return
	}
	select {
	case <-time.After(s.killWait()):
	case <-ctx.Done():
	}
	if _, alive := procName(s.Proc, pid); alive {
		s.Runner.Run(ctx, "kill", "-9", p)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) killWait() time.Duration {
	if s.KillWait > 0 {
		return s.KillWait
	}
	return 2 * time.Second
}
