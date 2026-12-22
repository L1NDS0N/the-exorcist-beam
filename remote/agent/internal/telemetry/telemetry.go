// Package telemetry grava amostras do projetor num buffer pequeno e temporario (issue #14).
// O projetor nao guarda historico: cada navegador baixa o lote, guarda e confirma; o que
// todos ja receberam sai daqui. Quem some por MaxAge deixa de segurar o lote.
package telemetry

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	// Cap e o tamanho fixo do buffer: 24 h a 30 s, 8 h a 10 s, 48 h a 1 min (~115 KB).
	Cap = 2880
	// MaxAge: amostra que ninguem buscou neste prazo e descartada.
	MaxAge = 48 * time.Hour
	// maxReaders limita os navegadores acompanhados ao mesmo tempo.
	maxReaders = 16
)

// Sample e uma leitura do projetor.
type Sample struct {
	T    int64   `json:"t"`             // unix (s)
	Temp float32 `json:"c"`             // maior temperatura (0 = sem sensor)
	CPU  uint8   `json:"cpu"`           // uso medio desde a amostra anterior (%)
	RAM  uint16  `json:"ram"`           // livre (MB)
	Swap uint16  `json:"swap"`          // usada (MB)
	On   bool    `json:"on"`            // luz acesa
	Play bool    `json:"play"`          // video ou musica tocando
	App  string  `json:"app,omitempty"` // pacote em primeiro plano (so com a luz acesa)
}

type reader struct {
	Ack  uint64    `json:"ack"` // ultima amostra confirmada
	Seen time.Time `json:"seen"`
}

// Buffer e um ring buffer com um cursor por navegador. O cursor e o numero da ultima
// amostra recebida; a numeracao comeca no relogio (ms), entao segue crescendo entre reinicios.
type Buffer struct {
	mu      sync.Mutex
	ring    []Sample // alocado na primeira gravacao
	head, n int
	next    uint64
	readers map[string]*reader
	path    string
	dirty   bool
}

type saved struct {
	Next    uint64             `json:"next"`
	Samples []Sample           `json:"samples"`
	Readers map[string]*reader `json:"readers"`
}

// New recupera o lote espelhado em disco, se houver. path vazio = so memoria.
func New(path string) *Buffer {
	b := &Buffer{readers: map[string]*reader{}, path: path}
	if path == "" {
		return b
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return b
	}
	var s saved
	if json.Unmarshal(raw, &s) != nil || len(s.Samples) > Cap || uint64(len(s.Samples)) > s.Next {
		return b // arquivo cortado por falta de energia: comeca vazio
	}
	b.next = s.Next
	for k, r := range s.Readers {
		if r != nil {
			b.readers[k] = r
		}
	}
	if len(s.Samples) > 0 {
		b.ring = make([]Sample, Cap)
		b.n = copy(b.ring, s.Samples)
	}
	return b
}

// Add grava uma amostra; com o buffer cheio, a mais antiga sai.
func (b *Buffer) Add(s Sample) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.ring == nil {
		b.ring = make([]Sample, Cap)
	}
	if b.next == 0 {
		b.next = uint64(s.T) * 1000
	}
	// o texto vem de um pedaco do dumpsys: copiar evita segurar a saida inteira na memoria
	if last := b.at(b.n - 1); b.n > 0 && last.App == s.App {
		s.App = last.App
	} else {
		s.App = strings.Clone(s.App)
	}
	if b.n == Cap {
		b.drop(1)
	}
	*b.at(b.n) = s
	b.n++
	b.next++
	b.dirty = true
	b.trim(time.Unix(s.T, 0))
}

func (b *Buffer) at(i int) *Sample { return &b.ring[(b.head+i+Cap)%Cap] }

func (b *Buffer) drop(k int) {
	for i := range k {
		*b.at(i) = Sample{}
	}
	b.head = (b.head + k) % Cap
	b.n -= k
	b.dirty = true
}

// trim descarta o que venceu e o que todos os navegadores ja confirmaram.
func (b *Buffer) trim(now time.Time) {
	old := now.Add(-MaxAge)
	for k, r := range b.readers {
		if r.Seen.Before(old) {
			delete(b.readers, k)
		}
	}
	k := 0
	for k < b.n && b.at(k).T < old.Unix() {
		k++
	}
	if len(b.readers) > 0 {
		low := b.next
		for _, r := range b.readers {
			low = min(low, r.Ack)
		}
		if first := b.next - uint64(b.n); low >= first {
			k = max(k, min(b.n, int(low-first)+1))
		}
	}
	if k > 0 {
		b.drop(k)
	}
}

// Expire descarta o que venceu (com a gravacao desligada, Add nao roda).
func (b *Buffer) Expire(now time.Time) { b.mu.Lock(); defer b.mu.Unlock(); b.trim(now) }

func (b *Buffer) reader(id string, now time.Time) *reader {
	r := b.readers[id]
	if r == nil {
		if len(b.readers) >= maxReaders {
			var oldest string
			for k, x := range b.readers {
				if oldest == "" || x.Seen.Before(b.readers[oldest].Seen) {
					oldest = k
				}
			}
			delete(b.readers, oldest)
		}
		r = &reader{}
		b.readers[id] = r
	}
	r.Seen = now
	b.dirty = true
	return r
}

// Read devolve as amostras depois do cursor since e o cursor novo. Nao apaga nada.
func (b *Buffer) Read(id string, since uint64, now time.Time) ([]Sample, uint64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.reader(id, now)
	b.trim(now)
	out := []Sample{}
	if b.next == 0 {
		return out, since
	}
	if since >= b.next {
		since = 0 // cursor de outra vida do agente
	}
	first := b.next - uint64(b.n)
	i := 0
	if since >= first {
		i = int(since-first) + 1
	}
	for ; i < b.n; i++ {
		out = append(out, *b.at(i))
	}
	return out, b.next - 1
}

// Ack confirma que o navegador guardou tudo ate cursor.
func (b *Buffer) Ack(id string, cursor uint64, now time.Time) {
	b.mu.Lock()
	defer b.mu.Unlock()
	r := b.reader(id, now)
	if b.next > 0 {
		r.Ack = max(r.Ack, min(cursor, b.next-1))
	}
	b.trim(now)
}

// Len e quantas amostras esperam entrega.
func (b *Buffer) Len() int { b.mu.Lock(); defer b.mu.Unlock(); return b.n }

// Sync espelha o lote em disco (on) ou garante que nao sobrou arquivo (off).
func (b *Buffer) Sync(on bool) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.path == "" {
		return nil
	}
	if !on {
		b.dirty = true // se religar, grava de novo
		if err := os.Remove(b.path); !errors.Is(err, os.ErrNotExist) {
			return err
		}
		return nil
	}
	if !b.dirty {
		return nil
	}
	s := saved{Next: b.next, Samples: make([]Sample, b.n), Readers: b.readers}
	for i := range b.n {
		s.Samples[i] = *b.at(i)
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	// troca atomica: faltar luz no meio da gravacao nao corrompe o lote anterior
	if err := os.WriteFile(b.path+".tmp", raw, 0o600); err != nil {
		return err
	}
	if err := os.Rename(b.path+".tmp", b.path); err != nil {
		return err
	}
	b.dirty = false
	return nil
}
