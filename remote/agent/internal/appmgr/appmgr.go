// Package appmgr: gerenciar apps instalados (parar, limpar, desinstalar, instalar APK) e a
// loja F-Droid pelo painel. Tudo sob demanda; so admin (checado na API).
package appmgr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/disk"
)

var pkgRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z0-9_]+)+$`)

func Valid(p string) bool { return len(p) <= 150 && pkgRe.MatchString(p) }

// Protected: nunca desinstalar/limpar/desativar pelo painel (quebraria o aparelho ou o proprio painel).
var Protected = map[string]bool{
	"io.hy300.painel": true, "android": true, "com.android.systemui": true, "com.android.settings": true,
	"com.android.tv.settings": true, "com.android.providers.settings": true, "com.android.shell": true,
	"com.android.packageinstaller": true, "com.android.permissioncontroller": true, "com.android.inputmethod.latin": true,
	"com.spocky.projengmenu": true, "com.chiptrip.tvlauncher.rk.zx": true, "com.android.networkstack.inprocess": true,
}

type Runner func(ctx context.Context, name string, args ...string) ([]byte, error)

// App e uma linha da lista de gerenciamento.
type App struct {
	Package string `json:"package"`
	Label   string `json:"label"`
	System  bool   `json:"system"`
	Enabled bool   `json:"enabled"`
	Version string `json:"version,omitempty"`
	Locked  bool   `json:"locked"` // protegido
}

func set(out []byte) map[string]bool {
	m := map[string]bool{}
	for _, l := range strings.Split(string(out), "\n") {
		if p := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "package:")); p != "" {
			m[p] = true
		}
	}
	return m
}

// List: apps do usuario + apps abriveis do sistema (labels = nome amigavel conhecido).
func List(ctx context.Context, run Runner, labels map[string]string) ([]App, error) {
	user, err := run(ctx, "pm", "list", "packages", "-3")
	if err != nil {
		return nil, err
	}
	dis, _ := run(ctx, "pm", "list", "packages", "-d")
	u, d := set(user), set(dis)
	seen := map[string]bool{}
	var out []App
	add := func(p string, system bool) {
		if seen[p] || !Valid(p) {
			return
		}
		seen[p] = true
		l := labels[p]
		if l == "" {
			l = p
		}
		out = append(out, App{Package: p, Label: l, System: system, Enabled: !d[p], Locked: Protected[p]})
	}
	for p := range u {
		add(p, false)
	}
	for p := range labels {
		add(p, !u[p])
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].System != out[j].System {
			return !out[i].System
		}
		return strings.ToLower(out[i].Label) < strings.ToLower(out[j].Label)
	})
	return out, nil
}

var verRe = regexp.MustCompile(`versionName=(\S+)`)

// Version le a versao instalada (dumpsys package).
func Version(ctx context.Context, run Runner, pkg string) string {
	out, _ := run(ctx, "dumpsys", "package", pkg)
	if m := verRe.FindSubmatch(out); m != nil {
		return string(m[1])
	}
	return ""
}

// Action executa uma acao de gerenciamento.
func Action(ctx context.Context, run Runner, pkg, action string, system bool) error {
	if !Valid(pkg) {
		return errors.New("pacote inválido")
	}
	if Protected[pkg] && action != "stop" && action != "cache" {
		return errors.New("este app é protegido (o projetor ou o painel dependem dele)")
	}
	var args []string
	switch action {
	case "stop":
		args = []string{"am", "force-stop", pkg}
	case "cache":
		args = []string{"cmd", "package", "clear", "--cache-only", pkg}
	case "data":
		args = []string{"pm", "clear", pkg}
	case "disable":
		args = []string{"pm", "disable-user", "--user", "0", pkg}
	case "enable":
		args = []string{"pm", "enable", pkg}
	case "uninstall":
		if system {
			args = []string{"pm", "uninstall", "-k", "--user", "0", pkg} // reversivel: cmd package install-existing
		} else {
			args = []string{"pm", "uninstall", pkg}
		}
	default:
		return errors.New("ação desconhecida")
	}
	out, err := run(ctx, args[0], args[1:]...)
	if err != nil {
		return err
	}
	if s := string(out); strings.Contains(s, "Failure") || strings.Contains(s, "Exception") || strings.Contains(s, "Error") {
		return errors.New(strings.TrimSpace(s))
	}
	return nil
}

// MaxAPK: limite de tamanho de APK (upload ou F-Droid).
const MaxAPK = 300 << 20

var (
	errNoRoom = errors.New("sem espaço no projetor para este app; desinstale algum que não usa")
	installMu sync.Mutex // uma instalacao por vez: cada uma precisa de espaco para a copia do Android
)

// roomToInstall confere, ja com a vez de instalar, se a copia do Android ainda cabe.
func roomToInstall(path string) error {
	if st, err := os.Stat(path); err == nil && st.Size() > disk.Room(filepath.Dir(path)) {
		return errNoRoom
	}
	return nil
}

// InstallFile roda pm install no arquivo e apaga em seguida.
func InstallFile(ctx context.Context, run Runner, path string) error {
	defer os.Remove(path)
	installMu.Lock()
	defer installMu.Unlock()
	if err := roomToInstall(path); err != nil {
		return err
	}
	_, err := pmOK(run(ctx, "pm", "install", "-r", path))
	return err
}

// Save grava o corpo em dir (streaming, sem segurar na RAM) com limite de tamanho.
func Save(dir, name string, r io.Reader) (string, error) {
	p := filepath.Join(dir, name)
	f, err := os.Create(p)
	if err != nil {
		return "", err
	}
	// o Android copia o APK para instalar: precisa caber duas vezes
	n, err := disk.Copy(f, r, MaxAPK, func(done, next int64) bool { return done+2*next <= disk.Room(dir) })
	f.Close()
	if errors.Is(err, disk.ErrTooBig) {
		err = fmt.Errorf("APK maior que %d MB", MaxAPK>>20)
	} else if errors.Is(err, disk.ErrFull) {
		err = errNoRoom
	}
	if err == nil && n < 1024 {
		err = errors.New("arquivo vazio ou inválido")
	}
	if err != nil {
		os.Remove(p)
		return "", err
	}
	return p, nil
}

// ---- F-Droid ----

// FDroid fala com f-droid.org (hosts fixos; nada de URL vinda do cliente).
type FDroid struct {
	HTTP   *http.Client
	Search string // https://search.f-droid.org
	API    string // https://f-droid.org
}

func NewFDroid() *FDroid {
	return &FDroid{HTTP: &http.Client{Timeout: 10 * time.Minute}, Search: "https://search.f-droid.org", API: "https://f-droid.org"}
}

type Hit struct {
	Package string `json:"package"`
	Name    string `json:"name"`
	Summary string `json:"summary"`
	Icon    string `json:"icon"`
}

func (f *FDroid) get(ctx context.Context, u string, out any) error {
	req, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
	r, err := f.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return fmt.Errorf("F-Droid respondeu %d", r.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(r.Body, 2<<20)).Decode(out)
}

// Find busca apps (resumo em portugues quando houver).
func (f *FDroid) Find(ctx context.Context, q string) ([]Hit, error) {
	var r struct {
		Apps []struct{ Name, Summary, Icon, URL string } `json:"apps"`
	}
	if err := f.get(ctx, f.Search+"/api/search_apps?lang=pt&q="+url.QueryEscape(q), &r); err != nil {
		return nil, err
	}
	var out []Hit
	for _, a := range r.Apps {
		p := a.URL[strings.LastIndex(a.URL, "/")+1:]
		if Valid(p) && strings.HasPrefix(a.Icon, "https://") {
			out = append(out, Hit{Package: p, Name: a.Name, Summary: a.Summary, Icon: a.Icon})
		}
	}
	return out, nil
}

// Versions: versionCodes da versao sugerida primeiro (varias ABIs = varios codes), depois o resto.
func (f *FDroid) Versions(ctx context.Context, pkg string) (string, []int, error) {
	var r struct {
		Suggested int `json:"suggestedVersionCode"`
		Packages  []struct {
			VersionName string `json:"versionName"`
			VersionCode int    `json:"versionCode"`
		} `json:"packages"`
	}
	if err := f.get(ctx, f.API+"/api/v1/packages/"+pkg, &r); err != nil {
		return "", nil, err
	}
	name := ""
	for _, p := range r.Packages {
		if p.VersionCode == r.Suggested {
			name = p.VersionName
		}
	}
	seen := map[int]bool{}
	var codes []int
	for _, pass := range []bool{true, false} {
		for _, p := range r.Packages {
			if (p.VersionName == name) == pass && !seen[p.VersionCode] {
				seen[p.VersionCode] = true
				codes = append(codes, p.VersionCode)
			}
		}
	}
	sort.SliceStable(codes, func(i, j int) bool { return codes[i] == r.Suggested && codes[j] != r.Suggested })
	return name, codes, nil
}

// Install baixa e instala; se a ABI nao servir (armeabi-v7a), tenta o proximo versionCode.
func (f *FDroid) Install(ctx context.Context, run Runner, dir, pkg string) (string, error) {
	if !Valid(pkg) {
		return "", errors.New("pacote inválido")
	}
	name, codes, err := f.Versions(ctx, pkg)
	if err != nil {
		return "", err
	}
	var last error = errors.New("nenhuma versão disponível")
	for i, c := range codes {
		if i >= 4 {
			break
		}
		req, _ := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/repo/%s_%d.apk", f.API, pkg, c), nil)
		r, err := f.HTTP.Do(req)
		if err != nil {
			return "", err
		}
		if r.StatusCode != 200 {
			r.Body.Close()
			last = fmt.Errorf("download %d", r.StatusCode)
			continue
		}
		p, err := Save(dir, "fdroid-"+pkg+".apk", r.Body)
		r.Body.Close()
		if err != nil {
			return "", err
		}
		if err = InstallFile(ctx, run, p); err == nil {
			return name, nil
		}
		last = err
		if !strings.Contains(err.Error(), "NO_MATCHING_ABIS") {
			break
		}
	}
	return "", last
}
