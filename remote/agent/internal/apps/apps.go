// Package apps: lista de apps do projetor (com icones, via APK) e "mais usados" (issue #31).
// Cache stale-while-revalidate (10 min); a lista so e regenerada quando o painel pede
// e o uso e contado nas aberturas pelo painel e quando o painel ja consulta o app em tela.
package apps

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/disk"
)

// Dir e onde o APK (AppsReceiver) grava apps.json e icons/<pacote>.png.
const Dir = "/sdcard/Android/data/io.hy300.painel/files/apps"

// HalfLife: o peso de um uso cai pela metade a cada 14 dias.
const HalfLife = 14 * 24 * time.Hour

var pkgRe = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z0-9_]+)+$`)

// ValidPackage barra nomes que nao sao pacotes Android (evita injecao em comandos).
func ValidPackage(p string) bool { return len(p) <= 150 && pkgRe.MatchString(p) }

// Defaults: ordem sugerida antes de haver historico (so entram os instalados).
var Defaults = []string{
	"io.github.aedev.flow", "com.liskovsoft.smarttubetv.beta", "com.liskovsoft.smarttubetv",
	"com.google.android.youtube.tv", "com.netflix.ninja", "com.amazon.amazonvideo.livingroom",
	"com.disney.disneyplus", "com.globo.globotv", "com.wbd.stream", "com.hbo.hbonow",
	"com.spotify.tv.android", "com.android.vending", "org.fdroid.fdroid", "org.chromium.chrome",
	"com.android.chrome", "org.mozilla.tv.firefox", "com.cloudmosa.puffinTV",
}

// hidden nao aparecem na fileira (o proprio painel, configuracoes tem atalho proprio).
var hidden = map[string]bool{"io.hy300.painel": true, "com.android.tv.settings": true, "com.android.settings": true}

// App e o que o painel mostra.
type App struct {
	Package string  `json:"package"`
	Label   string  `json:"label"`
	Score   float64 `json:"score"`
	Hidden  Flag    `json:"h,omitempty"` // instalado mas sem icone no launcher (so para nome/icone)
}

// Flag aceita true/false e tambem 1/0: o APK grava "h":1, e com um bool puro o
// json.Unmarshal da lista inteira falhava (a fileira de apps do inicio nunca carregava).
type Flag bool

func (f *Flag) UnmarshalJSON(b []byte) error {
	switch string(b) {
	case "true", `"true"`, `"1"`:
		*f = true
	case "false", "null", `"false"`, `"0"`, `""`:
		*f = false
	default:
		var n float64
		if err := json.Unmarshal(b, &n); err != nil {
			return err
		}
		*f = n != 0
	}
	return nil
}

// forgotten: um uso isolado chega aqui depois de uns 3 meses.
const forgotten = 0.01

type use struct {
	Score float64   `json:"score"`
	At    time.Time `json:"at"`
}

// Usage guarda o peso de uso por app.
type Usage struct {
	path string
	mu   sync.Mutex
	m    map[string]use
}

func NewUsage(path string) *Usage {
	u := &Usage{path: path, m: map[string]use{}}
	if path != "" {
		if b, err := os.ReadFile(path); err == nil {
			_ = json.Unmarshal(b, &u.m)
		}
	}
	return u
}

func decay(s float64, from, to time.Time) float64 {
	if to.Before(from) {
		return s
	}
	return s * math.Pow(0.5, float64(to.Sub(from))/float64(HalfLife))
}

// Record soma um uso (abrir pelo painel = 1; visto em tela = menos).
// minGap evita contar a mesma observacao varias vezes seguidas.
func (u *Usage) Record(pkg string, w float64, now time.Time, minGap time.Duration) {
	if !ValidPackage(pkg) || hidden[pkg] {
		return
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	cur := u.m[pkg]
	if minGap > 0 && now.Sub(cur.At) < minGap {
		return
	}
	u.m[pkg] = use{Score: decay(cur.Score, cur.At, now) + w, At: now}
	for k, v := range u.m { // app esquecido ou desinstalado nao fica no arquivo para sempre
		if decay(v.Score, v.At, now) < forgotten {
			delete(u.m, k)
		}
	}
	if u.path != "" {
		b, _ := json.Marshal(u.m)
		_ = disk.Write(u.path, b)
	}
}

// Rank ordena: mais usados (com decaimento) primeiro; empate pela lista padrao; depois pelo nome.
func (u *Usage) Rank(list []App, now time.Time) []App {
	u.mu.Lock()
	out := make([]App, 0, len(list))
	for _, a := range list {
		if hidden[a.Package] {
			continue
		}
		c := u.m[a.Package]
		a.Score = math.Round(decay(c.Score, c.At, now)*100) / 100
		out = append(out, a)
	}
	u.mu.Unlock()
	order := map[string]int{}
	for i, p := range Defaults {
		order[p] = i + 1
	}
	rank := func(p string) int {
		if r := order[p]; r > 0 {
			return r
		}
		return len(Defaults) + 1
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		if rank(a.Package) != rank(b.Package) {
			return rank(a.Package) < rank(b.Package)
		}
		return a.Label < b.Label
	})
	return out
}

// Runner executa comandos no aparelho.
type Runner func(ctx context.Context, name string, args ...string) ([]byte, error)

// Catalog pede ao APK a lista de apps instalados (com nomes e icones).
// Stale-while-revalidate: responde sempre na hora com a ultima lista conhecida (inclusive a
// gravada em disco antes de o agente reiniciar) e, passados 10 min, regenera em segundo plano.
// Nunca roda mais de uma regeneracao ao mesmo tempo (single-flight).
type Catalog struct {
	// Out: pasta do agente onde o APK grava a lista quando roda via app_process (vazio = so broadcast).
	Out  string
	dir  string // de onde veio a ultima lista (Out ou Dir)
	run  Runner
	now  func() time.Time
	mu   sync.Mutex
	at   time.Time
	list []App
	all  []App
	// single-flight
	done    chan struct{} // fechado quando a regeneracao em curso termina (nil = nenhuma)
	lastErr error
	invalid bool // Invalidate: a proxima consulta espera uma lista nova
	gen     int  // conta Invalidate; regeneracao iniciada antes dela nao limpa o invalid
}

const maxAge = 10 * time.Minute

func NewCatalog(run Runner, now func() time.Time) *Catalog { return &Catalog{run: run, now: now} }

// dumpDirect roda io.hy300.painel.AppsReceiver.main a partir do base.apk instalado.
func (c *Catalog) dumpDirect(ctx context.Context) ([]byte, error) {
	if c.Out == "" || !safeDir.MatchString(c.Out) {
		return nil, errors.New("sem pasta")
	}
	return c.run(ctx, "sh", "-c", "CLASSPATH=$(pm path io.hy300.painel | head -n1 | cut -d: -f2) "+
		"exec app_process /system/bin io.hy300.painel.AppsReceiver "+c.Out)
}

var safeDir = regexp.MustCompile(`^/[A-Za-z0-9_./-]+$`)

type dump struct {
	Generated int64 `json:"generated"` // unix ms
	Apps      []App `json:"apps"`
}

// LoadCached le o ultimo apps.json gravado (qualquer idade) para a primeira consulta
// apos reiniciar o agente responder na hora. A lista entra como vencida: a proxima
// consulta a devolve e regenera em segundo plano.
func (c *Catalog) LoadCached(ctx context.Context) bool {
	dirs := []string{Dir}
	if c.Out != "" && safeDir.MatchString(c.Out) {
		dirs = []string{c.Out, Dir}
	}
	for _, dir := range dirs {
		out, err := c.run(ctx, "cat", dir+"/apps.json")
		var d dump
		if err != nil || json.Unmarshal(out, &d) != nil || len(d.Apps) == 0 {
			continue
		}
		keep, all := split(d)
		c.mu.Lock()
		if c.list == nil {
			c.list, c.all, c.dir, c.at = keep, all, dir, time.Time{}
		}
		c.mu.Unlock()
		return true
	}
	return false
}

func split(d dump) (keep, all []App) {
	for _, a := range d.Apps {
		if ValidPackage(a.Package) {
			all = append(all, a)
			if !a.Hidden {
				keep = append(keep, a)
			}
		}
	}
	if keep == nil {
		keep = []App{}
	}
	return keep, all
}

// startLocked inicia a regeneracao em segundo plano (se ainda nao ha uma). Chamar com mu travado.
func (c *Catalog) startLocked() chan struct{} {
	if c.done != nil {
		return c.done
	}
	ch := make(chan struct{})
	c.done = ch
	gen := c.gen
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
		defer cancel()
		keep, all, dir, at, err := c.fetch(ctx)
		c.mu.Lock()
		if keep != nil {
			c.list, c.all, c.dir, c.at = keep, all, dir, at
		} else if c.list != nil {
			c.at = c.now().Add(-maxAge + time.Minute) // falhou: tenta de novo em 1 min
		}
		if gen == c.gen {
			c.invalid = false
		}
		c.lastErr = err
		c.done = nil
		c.mu.Unlock()
		close(ch)
	}()
	return ch
}

// List devolve os apps instalados (sem ordenar). Com lista em memoria responde na hora;
// so espera quando nao ha nenhuma ou apos Invalidate.
func (c *Catalog) List(ctx context.Context) ([]App, error) {
	for i := 0; i < 3; i++ {
		c.mu.Lock()
		if c.list != nil && !c.invalid {
			if c.now().Sub(c.at) >= maxAge {
				c.startLocked()
			}
			l := c.list
			c.mu.Unlock()
			return l, nil
		}
		ch := c.startLocked()
		c.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			c.mu.Lock()
			l := c.list
			c.mu.Unlock()
			return l, ctx.Err()
		}
		c.mu.Lock()
		l, err, inv := c.list, c.lastErr, c.invalid
		c.mu.Unlock()
		if l == nil {
			return nil, err
		}
		if !inv {
			return l, nil
		}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.list, nil
}

// fetch regenera a lista pelo APK (lento: ate ~15 s). Nao segura mu.
func (c *Catalog) fetch(ctx context.Context) (keep, all []App, dir string, at time.Time, err error) {
	start := c.now().UnixMilli()
	dir = Dir
	// 1o: roda o codigo do APK direto (app_process, com o uid do agente). Nao depende do processo
	// do app, que o firmware pode marcar como "bad" e entao ignorar o broadcast.
	if out, e := c.dumpDirect(ctx); e == nil && strings.Contains(string(out), "ok") {
		dir = c.Out
	} else if _, e := c.run(ctx, "am", "broadcast", "-f", "0x20", "-n", "io.hy300.painel/.AppsReceiver"); e != nil {
		return nil, nil, dir, at, e
	}
	var stale dump
	for i := 0; i < 75; i++ { // 1a vez desenha ~150 icones: pode levar alguns segundos
		out, _ := c.run(ctx, "cat", dir+"/apps.json")
		var d dump
		if json.Unmarshal(out, &d) == nil {
			if d.Generated >= start-2000 {
				keep, all = split(d)
				return keep, all, dir, c.now(), nil
			}
			stale = d
		}
		select {
		case <-ctx.Done():
			return nil, nil, dir, at, ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	// o APK nao gerou de novo: usa a ultima lista gravada (nomes nao somem) e tenta de novo em 1 min
	if len(stale.Apps) > 0 {
		keep, all = split(stale)
		return keep, all, dir, c.now().Add(-maxAge + time.Minute), nil
	}
	return nil, nil, dir, at, errors.New("o app The Exorcist Beam nao respondeu (versao 0.3+ instalada?)")
}

// All: todos os instalados (abriveis ou nao), para nomes e icones na tela de gerenciar.
func (c *Catalog) All(ctx context.Context) []App {
	c.List(ctx)
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.all
}

// Invalidate forca reler a lista na proxima consulta (apos instalar/desinstalar).
func (c *Catalog) Invalidate() {
	c.mu.Lock()
	c.invalid = true
	c.gen++ // uma regeneracao ja em curso leu a lista antiga: nao vale como nova
	c.mu.Unlock()
}

// Installed diz se o pacote esta na lista (para validar "abrir app").
func (c *Catalog) Installed(ctx context.Context, pkg string) bool {
	l, _ := c.List(ctx)
	for _, a := range l {
		if a.Package == pkg {
			return true
		}
	}
	return false
}

// Icon le o PNG exportado pelo APK.
func (c *Catalog) Icon(ctx context.Context, pkg string) ([]byte, error) {
	if !ValidPackage(pkg) {
		return nil, errors.New("pacote invalido")
	}
	c.mu.Lock()
	dir := c.dir
	c.mu.Unlock()
	if dir == "" {
		dir = Dir
	}
	out, err := c.run(ctx, "cat", dir+"/icons/"+pkg+".png")
	if err != nil || len(out) < 8 || string(out[1:4]) != "PNG" {
		return nil, errors.New("icone indisponivel")
	}
	return out, nil
}
