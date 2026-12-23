// Package devlogs mede e apaga os logs que ocupam o /data do projetor.
package devlogs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
)

// Group: uma pasta de logs. Match escolhe os arquivos (nil = todos). Keep: arquivo que fica
// aberto por alguem e por isso e zerado no lugar em vez de apagado.
type Group struct {
	ID    string                 `json:"id"`
	Label string                 `json:"label"`
	Dir   string                 `json:"-"`
	Match func(name string) bool `json:"-"`
	Keep  string                 `json:"-"`
	// AfterClear roda depois de apagar (ex.: logcat -c). Erro e ignorado.
	AfterClear func(ctx context.Context) `json:"-"`
}

// Size: tamanho de um grupo.
type Size struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Bytes int64  `json:"bytes"`
}

// Report: o que /api/logs devolve.
type Report struct {
	Groups    []Size `json:"groups"`
	Total     int64  `json:"total"`
	App       []Size `json:"app"` // o que o proprio painel guarda: so informa, nao se apaga por aqui
	DataFree  int64  `json:"dataFree"`
	DataTotal int64  `json:"dataTotal"`
}

// Store: os grupos e a particao onde estao.
type Store struct {
	Groups   []Group
	App      func() []Size // dados do painel; nil = nao mede
	DataPath string        // para o espaco livre; "" = nao mede
}

// AgentLog: o log do proprio agente (stdout redirecionado pelo APK).
const AgentLog = "/data/local/tmp/hy300d.log"

// Android: os grupos do aparelho. logcatClear roda `logcat -c`.
func Android(logcatClear func(ctx context.Context)) *Store {
	return &Store{DataPath: "/data", Groups: []Group{
		{ID: "logd", Label: "Logs persistentes do Android", Dir: "/data/misc/logd",
			Match: func(n string) bool { return strings.HasPrefix(n, "logcat") }, AfterClear: logcatClear},
		{ID: "agent", Label: "Log do agente", Dir: filepath.Dir(AgentLog),
			Match: func(n string) bool { return strings.HasPrefix(n, filepath.Base(AgentLog)) }, Keep: filepath.Base(AgentLog)},
		{ID: "tombstones", Label: "Tombstones (travamentos nativos)", Dir: "/data/tombstones"},
		{ID: "anr", Label: "ANR (apps que congelaram)", Dir: "/data/anr"},
		{ID: "dropbox", Label: "Dropbox do sistema", Dir: "/data/system/dropbox"},
	}}
}

// AppData mede a pasta de dados do agente, separando o que e grande do resto.
func AppData(dir string) []Size {
	icons, media := treeSize(filepath.Join(dir, "apps")), treeSize(filepath.Join(dir, "media"))
	return []Size{
		{ID: "data", Label: "Contas, ajustes, placar e certificados", Bytes: max(0, treeSize(dir)-icons-media)},
		{ID: "icons", Label: "Nomes e ícones dos apps", Bytes: icons},
		{ID: "media", Label: "Arquivos na fila de mídia", Bytes: media},
	}
}

// files: arquivos regulares do grupo (so o primeiro nivel; subpastas entram inteiras na soma).
func (g Group) walk(fn func(path string, d os.DirEntry, size int64)) {
	ents, err := os.ReadDir(g.Dir)
	if err != nil {
		return
	}
	for _, e := range ents {
		if g.Match != nil && !g.Match(e.Name()) {
			continue
		}
		p := filepath.Join(g.Dir, e.Name())
		fn(p, e, treeSize(p))
	}
}

func treeSize(p string) int64 {
	var n int64
	_ = filepath.WalkDir(p, func(_ string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if i, err := d.Info(); err == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return n
}

// Sizes mede todos os grupos. Pasta que nao existe conta 0.
func (s *Store) Sizes() Report {
	r := Report{Groups: []Size{}, App: []Size{}}
	for _, g := range s.Groups {
		var n int64
		g.walk(func(_ string, _ os.DirEntry, size int64) { n += size })
		r.Groups = append(r.Groups, Size{ID: g.ID, Label: g.Label, Bytes: n})
		r.Total += n
	}
	if s.App != nil {
		r.App = s.App()
	}
	if s.DataPath != "" {
		r.DataFree, r.DataTotal = diskSpace(s.DataPath)
	}
	return r
}

// Known diz se o id e de um grupo.
func (s *Store) Known(id string) bool {
	for _, g := range s.Groups {
		if g.ID == id {
			return true
		}
	}
	return false
}

// Clear apaga o conteudo dos grupos pedidos; as pastas ficam. Devolve as medidas novas.
func (s *Store) Clear(ctx context.Context, ids []string) Report {
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	for _, g := range s.Groups {
		if !want[g.ID] {
			continue
		}
		g.walk(func(p string, d os.DirEntry, _ int64) {
			if g.Keep != "" && d.Name() == g.Keep {
				_ = os.Truncate(p, 0)
				return
			}
			_ = os.RemoveAll(p)
		})
		if g.AfterClear != nil {
			g.AfterClear(ctx)
		}
	}
	return s.Sizes()
}

// Cap zera o arquivo quando passa de max bytes. Devolve se zerou.
func Cap(path string, max int64) bool {
	i, err := os.Stat(path)
	if err != nil || i.Size() <= max {
		return false
	}
	return os.Truncate(path, 0) == nil
}
