// Package logbuf guarda as ultimas linhas do log do agente em memoria, para a aba Logs do
// app do projetor (issue #37). O logcat do Android e outra coisa (issue #6).
package logbuf

import (
	"strings"
	"sync"
)

// Buffer e um io.Writer com tamanho fixo em linhas. O pacote log faz um Write por mensagem.
type Buffer struct {
	Max   int
	mu    sync.Mutex
	lines []string
}

func (b *Buffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, l := range strings.Split(strings.TrimRight(string(p), "\n"), "\n") {
		if len(l) > 500 {
			l = l[:500] + "…"
		}
		b.lines = append(b.lines, l)
	}
	if n := len(b.lines) - b.Max; n > 0 {
		b.lines = append([]string(nil), b.lines[n:]...)
	}
	return len(p), nil
}

// Lines devolve as linhas, da mais recente a mais antiga.
func (b *Buffer) Lines() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]string, len(b.lines))
	for i, l := range b.lines {
		out[len(b.lines)-1-i] = l
	}
	return out
}
