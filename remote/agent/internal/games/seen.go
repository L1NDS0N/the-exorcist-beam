package games

import (
	"encoding/binary"
	"hash/fnv"
	"os"
	"slices"
	"sync"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/disk"
)

const (
	// maxSeen limita a memoria de cada baralho (categoria) da familia.
	maxSeen = 2000
	// maxDecks limita quantos baralhos a familia lembra (o mais esquecido sai).
	maxDecks = 64
	// Fracao do baralho que fica de fora depois de sair (80%).
	seenNum, seenDen = 8, 10
)

var seenMagic = []byte("SEE2")

// Seen guarda hashes curtos (32 bits) das palavras sorteadas pela familia, por
// baralho (categoria), entre partidas e reinicios. Uma palavra so volta depois que
// saiu ~80% do baralho dela. So o hash vai para o disco: o arquivo nao entrega
// palavra nenhuma.
type Seen struct {
	path  string
	mu    sync.Mutex
	decks map[uint32][]uint32 // baralho -> hashes, do mais antigo ao mais novo
	use   []uint32            // baralhos, do menos ao mais usado
}

func wordHash(w string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(fold(w)))
	return h.Sum32()
}

func loadSeen(path string) *Seen {
	s := &Seen{path: path, decks: map[uint32][]uint32{}}
	if path == "" {
		return s
	}
	b, _ := os.ReadFile(path)
	if len(b) < 4 || string(b[:4]) != string(seenMagic) {
		return s // formato antigo ou estragado: comeca do zero
	}
	b = b[4:]
	for len(b) >= 8 {
		d, n := binary.LittleEndian.Uint32(b), int(binary.LittleEndian.Uint32(b[4:]))
		b = b[8:]
		if n > maxSeen || len(b) < 4*n {
			break
		}
		for i := range n {
			s.push(d, binary.LittleEndian.Uint32(b[4*i:]))
		}
		b = b[4*n:]
	}
	return s
}

func (s *Seen) push(d, h uint32) {
	list := slices.DeleteFunc(s.decks[d], func(x uint32) bool { return x == h })
	list = append(list, h)
	if len(list) > maxSeen {
		list = slices.Clone(list[len(list)-maxSeen:])
	}
	s.decks[d] = list
	s.use = append(slices.DeleteFunc(s.use, func(x uint32) bool { return x == d }), d)
	for len(s.use) > maxDecks {
		delete(s.decks, s.use[0])
		s.use = s.use[1:]
	}
}

// Recent diz se a palavra esta entre as `window` ultimas sorteadas do baralho.
func (s *Seen) Recent(deck, w string, window int) bool {
	if s == nil || window <= 0 {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	list := s.decks[wordHash(deck)]
	return slices.Contains(list[max(0, len(list)-window):], wordHash(w))
}

// Has diz se a palavra ainda esta na memoria do baralho.
func (s *Seen) Has(deck, w string) bool { return s.Recent(deck, w, maxSeen) }

// Add marca a palavra como sorteada no baralho e grava.
func (s *Seen) Add(deck, w string) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.push(wordHash(deck), wordHash(w))
	if s.path == "" {
		return
	}
	b := slices.Clone(seenMagic)
	for _, d := range s.use {
		b = binary.LittleEndian.AppendUint32(b, d)
		b = binary.LittleEndian.AppendUint32(b, uint32(len(s.decks[d])))
		for _, h := range s.decks[d] {
			b = binary.LittleEndian.AppendUint32(b, h)
		}
	}
	_ = disk.Write(s.path, b)
}

// seenWin: quantas palavras recentes do baralho ficam de fora (80% dele).
func seenWin(size int) int { return size * seenNum / seenDen }

func (r *Room) seen() *Seen {
	if r.m == nil {
		return nil
	}
	return r.m.Seen
}
