package api

import (
	"context"
	"errors"
	"fmt"
	"hash/crc32"
	"log"
	"net/http"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/apps"
)

// listApps: instalados, mais usados primeiro.
func (s *Server) listApps(w http.ResponseWriter, r *http.Request) {
	l, err := s.Apps.List(r.Context())
	if err != nil {
		log.Printf("apps: listar: %v (lista em memoria: %d)", err, len(l))
	}
	if err != nil && l == nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	writeJSON(w, s.Usage.Rank(l, s.Now()))
}

func (s *Server) appIcon(w http.ResponseWriter, r *http.Request) {
	b, err := s.Apps.Icon(r.Context(), r.PathValue("pkg"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	etag := fmt.Sprintf(`"%08x"`, crc32.ChecksumIEEE(b))
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, max-age=604800")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Write(b)
}

// openApp abre um app instalado (o mesmo jeito que o launcher de TV abre).
// Nao depende da lista do catalogo: ela pode estar vazia ou desatualizada (o APK nao
// respondeu, a lista ainda esta sendo regenerada) enquanto o painel mostra a lista guardada
// no navegador. Quem diz se da para abrir e o proprio Android (resolve-activity).
func (s *Server) openApp(w http.ResponseWriter, r *http.Request) {
	pkg := r.PathValue("pkg")
	if !apps.ValidPackage(pkg) {
		http.Error(w, "pacote inválido", http.StatusBadRequest)
		return
	}
	if err := s.launch(r.Context(), pkg); err != nil {
		log.Printf("apps: abrir %s: %v", pkg, err)
		code := http.StatusInternalServerError
		if errors.Is(err, errNoLauncher) {
			code = http.StatusNotFound
		}
		http.Error(w, err.Error(), code)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var errNoLauncher = errors.New("app não instalado ou sem tela inicial")

var launcherCats = []string{"android.intent.category.LEANBACK_LAUNCHER", "android.intent.category.LAUNCHER"}

// component: "pacote/atividade" na saida do resolve-activity --brief.
var component = regexp.MustCompile(`(?m)^([A-Za-z0-9_.]+/[A-Za-z0-9_.$]+)\s*$`)

// resolveLauncher acha a atividade inicial (TV primeiro, depois a comum) e guarda por pacote.
func (s *Server) resolveLauncher(ctx context.Context, pkg string) (string, error) {
	s.launchMu.Lock()
	c, ok := s.launchers[pkg]
	s.launchMu.Unlock()
	if ok {
		return c, nil
	}
	var lastErr error
	for _, cat := range launcherCats {
		out, err := s.Runner.Run(ctx, "cmd", "package", "resolve-activity", "--brief", "-a", "android.intent.action.MAIN", "-c", cat, pkg)
		if err != nil {
			lastErr = fmt.Errorf("resolve-activity: %w", cmdErr(err, out))
			continue
		}
		if m := component.FindStringSubmatch(string(out)); m != nil && strings.HasPrefix(m[1], pkg+"/") {
			s.launchMu.Lock()
			if s.launchers == nil {
				s.launchers = map[string]string{}
			}
			s.launchers[pkg] = m[1]
			s.launchMu.Unlock()
			return m[1], nil
		}
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", errNoLauncher
}

func (s *Server) forgetLauncher(pkg string) {
	s.launchMu.Lock()
	delete(s.launchers, pkg)
	s.launchMu.Unlock()
}

// launch abre um app (pela atividade inicial resolvida, com am start -n) e conta o uso.
// Se o resolve-activity nem roda, cai no monkey (mais lento, mas abre).
func (s *Server) launch(ctx context.Context, pkg string) error {
	comp, err := s.resolveLauncher(ctx, pkg)
	switch {
	case errors.Is(err, errNoLauncher):
		return err
	case err != nil:
		if merr := s.monkey(ctx, pkg); merr != nil {
			return fmt.Errorf("%v; monkey: %v", err, merr)
		}
	default:
		if err := s.am(ctx, "start", "-a", "android.intent.action.MAIN", "-f", "0x10200000", "-n", comp); err != nil {
			s.forgetLauncher(pkg) // pode ter sido atualizado/desinstalado: resolve de novo na proxima
			return err
		}
	}
	if s.Usage != nil {
		s.Usage.Record(pkg, 1, s.Now(), 0)
	}
	return nil
}

func (s *Server) monkey(ctx context.Context, pkg string) error {
	var err error
	for _, cat := range launcherCats {
		out, e := s.Runner.Run(ctx, "monkey", "-p", pkg, "-c", cat, "1")
		if e == nil && !containsAny(string(out), "No activities found", "aborted") {
			return nil
		}
		err = cmdErr(e, out)
	}
	return err
}

// am roda o activity manager. Ele sai com 0 mesmo quando falha ("Error: Activity class ...
// does not exist"), entao a saida tambem e conferida.
func (s *Server) am(ctx context.Context, args ...string) error {
	out, err := s.Runner.Run(ctx, "am", args...)
	if err != nil {
		return fmt.Errorf("am %s: %w", args[0], cmdErr(err, out))
	}
	if i := strings.Index(string(out), "Error"); i >= 0 {
		return fmt.Errorf("am %s: %s", args[0], firstLine(string(out)[i:]))
	}
	return nil
}

// cmdErr junta o motivo (stderr ou saida) ao erro do comando.
func cmdErr(err error, out []byte) error {
	msg := ""
	var ee *exec.ExitError
	if errors.As(err, &ee) && len(ee.Stderr) > 0 {
		msg = firstLine(string(ee.Stderr))
	} else if len(out) > 0 {
		msg = firstLine(string(out))
	}
	switch {
	case err == nil && msg == "":
		return errors.New("falhou")
	case err == nil:
		return errors.New(msg)
	case msg == "":
		return err
	}
	return fmt.Errorf("%v: %s", err, msg)
}

func firstLine(s string) string {
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return ""
}

// actions: atalhos que abrem telas do sistema.
var actions = map[string][]string{
	"settings":  {"start", "-a", "android.settings.SETTINGS"},
	"wifi":      {"start", "-a", "android.settings.WIFI_SETTINGS"},
	"bluetooth": {"start", "-a", "android.settings.BLUETOOTH_SETTINGS"},
	"hdmi":      {"start", "-n", "com.android.rockchip.camera2/.RockchipCamera2"}, // entrada HDMI (rk628) do HY300
}

func (s *Server) action(w http.ResponseWriter, r *http.Request) {
	var b struct{ Name string }
	if !readJSON(w, r, &b) {
		return
	}
	args, ok := actions[b.Name]
	if !ok {
		http.Error(w, "ação desconhecida", http.StatusBadRequest)
		return
	}
	if err := s.am(r.Context(), args...); err != nil {
		log.Printf("apps: atalho %s: %v", b.Name, err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func containsAny(s string, subs ...string) bool {
	for _, x := range subs {
		if strings.Contains(s, x) {
			return true
		}
	}
	return false
}

// observedMinGap: app em tela visto pelo painel conta no maximo a cada 5 min.
const observedMinGap = 5 * time.Minute
