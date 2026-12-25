// Package blobs guarda por instantes, so na RAM, a imagem ou o som que alguem mandou do proprio
// aparelho (#113). Nada vai para o disco: passou o prazo, some.
package blobs

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"image"
	_ "image/gif" // so o cabecalho, para conferir tipo e tamanho
	_ "image/jpeg"
	_ "image/png"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	Prefix   = "/blob/"
	MaxBytes = 2 << 20
	TTL      = time.Minute
	maxLive  = 4                // com 2 MB cada, no maximo 8 MB de RAM
	minKeep  = 15 * time.Second // tempo para todas as telas buscarem antes de dar lugar a outro
	burst    = 2                // a mensagem na tela manda imagem e som juntos
	window   = 6 * time.Second  // no maximo burst envios da mesma pessoa neste intervalo
	maxSide  = 1024
	maxSound = 16 // segundos (o navegador corta em 15)
)

var (
	ErrBusy = errors.New("muita gente enviando agora; tente de novo em alguns segundos")
	ErrWait = errors.New("espere uns segundos antes de mandar outro")
	ErrType = errors.New("arquivo não aceito: use uma imagem, um GIF ou um áudio curto")
	ErrBig  = errors.New("arquivo grande demais (máx. 2 MB)")
)

// Blob e um arquivo guardado. Kind: "img" ou "sound".
type Blob struct {
	Kind, Mime string
	Data       []byte
	id         string
	at         time.Time
}

type Store struct {
	Now func() time.Time

	mu   sync.Mutex
	live []*Blob // do mais antigo para o mais novo
	busy map[string]bool
	last map[string][]time.Time // envios recentes por pessoa
}

// Begin reserva a vez de owner antes de ler o corpo; chame done ao terminar.
func (s *Store) Begin(owner string) (done func(), err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now()
	if s.busy == nil {
		s.busy, s.last = map[string]bool{}, map[string][]time.Time{}
	}
	for k, l := range s.last {
		if l = slices.DeleteFunc(l, func(t time.Time) bool { return now.Sub(t) >= window }); len(l) == 0 {
			delete(s.last, k)
		} else {
			s.last[k] = l
		}
	}
	if len(s.last[owner]) >= burst || s.busy[owner] {
		return nil, ErrWait
	}
	s.pruneLocked(now)
	if len(s.busy) >= maxLive || len(s.live) >= maxLive && now.Sub(s.live[0].at) < minKeep {
		return nil, ErrBusy
	}
	s.busy[owner] = true
	return func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.busy, owner)
	}, nil
}

// Put confere o conteudo de verdade (nao o nome) e devolve o caminho temporario.
func (s *Store) Put(owner string, data []byte) (path, kind string, err error) {
	if len(data) > MaxBytes {
		return "", "", ErrBig
	}
	kind, mime := sniff(data)
	if kind == "" {
		return "", "", ErrType
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", "", err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.Now()
	s.pruneLocked(now)
	if len(s.live) >= maxLive {
		if now.Sub(s.live[0].at) < minKeep {
			return "", "", ErrBusy
		}
		s.dropLocked()
	}
	b := &Blob{Kind: kind, Mime: mime, Data: data, id: hex.EncodeToString(raw[:]), at: now}
	s.live = append(s.live, b)
	if s.last != nil {
		s.last[owner] = append(s.last[owner], now)
	}
	time.AfterFunc(TTL, s.Prune) // devolve a RAM mesmo sem ninguem pedir mais nada
	return Prefix + b.id, kind, nil
}

// Get devolve o arquivo se ainda vale.
func (s *Store) Get(id string) *Blob {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(s.Now())
	for _, b := range s.live {
		if b.id == id {
			return b
		}
	}
	return nil
}

// OK diz se u aponta para um arquivo vivo daquele tipo.
func (s *Store) OK(kind, u string) bool {
	id, ok := strings.CutPrefix(u, Prefix)
	if !ok {
		return false
	}
	b := s.Get(id)
	return b != nil && b.Kind == kind
}

func (s *Store) Prune() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pruneLocked(s.Now())
}

func (s *Store) pruneLocked(now time.Time) {
	for len(s.live) > 0 && now.Sub(s.live[0].at) >= TTL {
		s.dropLocked()
	}
}

func (s *Store) dropLocked() {
	s.live[0] = nil // solta os bytes ja, sem esperar o slice crescer
	s.live = s.live[1:]
}

func sniff(b []byte) (kind, mime string) {
	if wavOK(b) {
		return "sound", "audio/wav"
	}
	w, h := 0, 0
	if x, y, ok := webpSize(b); ok {
		w, h, mime = x, y, "image/webp"
	} else if c, f, err := image.DecodeConfig(bytes.NewReader(b)); err == nil {
		w, h, mime = c.Width, c.Height, "image/"+f
	}
	if w < 1 || h < 1 || w > maxSide || h > maxSide {
		return "", ""
	}
	return "img", mime
}

// wavOK: PCM de 16 bits, curto. O navegador ja manda assim, seja qual for o formato original.
func wavOK(b []byte) bool {
	if len(b) < 45 || string(b[:4]) != "RIFF" || string(b[8:16]) != "WAVEfmt " || string(b[36:40]) != "data" {
		return false
	}
	le := binary.LittleEndian
	ch, rate, per := le.Uint16(b[22:]), le.Uint32(b[24:]), le.Uint32(b[28:])
	return le.Uint32(b[16:]) == 16 && le.Uint16(b[20:]) == 1 && le.Uint16(b[34:]) == 16 &&
		(ch == 1 || ch == 2) && rate >= 8000 && rate <= 48000 && per == rate*uint32(ch)*2 &&
		uint64(le.Uint32(b[40:])) == uint64(len(b)-44) && uint32(len(b)-44) <= per*maxSound
}

func webpSize(b []byte) (w, h int, ok bool) {
	if len(b) < 30 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WEBP" {
		return 0, 0, false
	}
	le := binary.LittleEndian
	switch string(b[12:16]) {
	case "VP8 ":
		return int(le.Uint16(b[26:]) & 0x3fff), int(le.Uint16(b[28:]) & 0x3fff), string(b[23:26]) == "\x9d\x01\x2a"
	case "VP8L":
		v := le.Uint32(b[21:])
		return int(v&0x3fff) + 1, int(v>>14&0x3fff) + 1, b[20] == 0x2f
	case "VP8X":
		u24 := func(i int) int { return int(b[i]) | int(b[i+1])<<8 | int(b[i+2])<<16 }
		return u24(24) + 1, u24(27) + 1, true
	}
	return 0, 0, false
}
