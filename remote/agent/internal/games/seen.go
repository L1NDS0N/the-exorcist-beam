package games

import (
	"encoding/binary"
	"hash/fnv"
	"os"
	"sync"
)

// maxSeen limita a memoria de palavras ja sorteadas pela familia (LRU).
const maxSeen = 5000

// Seen guarda hashes curtos (32 bits) das palavras sorteadas, entre partidas e
// reinicios, para nao repetir palavra ate esgotar a categoria. So o hash vai para
// o disco: o arquivo nao entrega palavra nenhuma.
type Seen struct {
	path  string
	mu    sync.Mutex
	order []uint32       // do mais antigo ao mais novo
	at    map[uint32]int // hash -> geracao (posicao logica em order)
	gen   int            // geracao do order[0]
}

func wordHash(w string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(fold(w)))
	return h.Sum32()
}

func loadSeen(path string) *Seen {
	s := &Seen{path: path, at: map[uint32]int{}}
	if path == "" {
		return s
	}
	b, _ := os.ReadFile(path)
	for i := 0; i+4 <= len(b); i += 4 {
		s.push(binary.LittleEndian.Uint32(b[i:]))
	}
	return s
}

func (s *Seen) push(h uint32) {
	if g, ok := s.at[h]; ok {
		s.order[g-s.gen] = 0 // vaga morta; o hash vai para o fim
		delete(s.at, h)
	}
	s.at[h] = s.gen + len(s.order)
	s.order = append(s.order, h)
	for len(s.at) > maxSeen || len(s.order) > 2*maxSeen {
		old := s.order[0]
		if g, ok := s.at[old]; ok && g == s.gen {
			delete(s.at, old)
		}
		s.order, s.gen = s.order[1:], s.gen+1
	}
}

// Has diz se a palavra saiu ha pouco tempo.
func (s *Seen) Has(w string) bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.at[wordHash(w)]
	return ok
}

// Add marca a palavra como sorteada e grava.
func (s *Seen) Add(w string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.push(wordHash(w))
	if s.path == "" {
		return
	}
	b := make([]byte, 0, 4*len(s.at))
	for i, h := range s.order {
		if g, ok := s.at[h]; ok && g == s.gen+i {
			b = binary.LittleEndian.AppendUint32(b, h)
		}
	}
	if os.WriteFile(s.path+".tmp", b, 0o600) == nil {
		_ = os.Rename(s.path+".tmp", s.path)
	}
}

func (r *Room) seen() *Seen {
	if r.m == nil {
		return nil
	}
	return r.m.Seen
}
