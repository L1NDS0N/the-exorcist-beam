package disk

import (
	"os"
	"path/filepath"
	"time"
)

// Leftover sao arquivos que so existem durante uma tarefa. Se o projetor foi tirado da tomada no
// meio, eles ficam para tras. Old > 0: so os mais velhos que isso.
type Leftover struct {
	Dir      string
	Patterns []string // nomes exatos ou com *, nunca subpastas
	Old      time.Duration
}

// Sweep apaga as sobras ao ligar o agente, antes de qualquer tarefa nova. Devolve quantas.
func Sweep(now time.Time, list ...Leftover) int {
	n := 0
	for _, l := range list {
		if l.Dir == "" {
			continue
		}
		ents, _ := os.ReadDir(l.Dir)
		for _, e := range ents {
			hit := false
			for _, p := range l.Patterns {
				ok, _ := filepath.Match(p, e.Name())
				hit = hit || ok
			}
			if !hit {
				continue
			}
			if l.Old > 0 {
				if i, err := e.Info(); err != nil || now.Sub(i.ModTime()) < l.Old {
					continue
				}
			}
			if os.RemoveAll(filepath.Join(l.Dir, e.Name())) == nil {
				n++
			}
		}
	}
	return n
}
