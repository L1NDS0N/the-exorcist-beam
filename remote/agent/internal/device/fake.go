package device

import (
	"context"
	"strings"
	"sync"
)

// Fake responde com saidas pre-definidas e registra as chamadas.
type Fake struct {
	mu      sync.Mutex
	Outputs map[string][]byte // chave: "nome arg1 arg2" (prefixo)
	Calls   []string
}

func (f *Fake) Run(_ context.Context, name string, args ...string) ([]byte, error) {
	cmd := strings.TrimSpace(name + " " + strings.Join(args, " "))
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls = append(f.Calls, cmd)
	best := ""
	for k := range f.Outputs {
		if strings.HasPrefix(cmd, k) && len(k) > len(best) {
			best = k
		}
	}
	if best == "" {
		return nil, nil
	}
	return f.Outputs[best], nil
}

// History devolve uma copia das chamadas feitas.
func (f *Fake) History() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.Calls...)
}
