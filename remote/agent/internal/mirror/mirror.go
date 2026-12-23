// Package mirror transmite a tela do projetor em H.264 (Annex B) para o navegador (issue #5).
//
// Um unico encoder (screenrecord, H.264 por hardware) e compartilhado entre os
// espectadores. Quem entra reinicia o encoder para receber SPS/PPS + quadro-chave na hora.
// Sem espectadores, o encoder para (poupa CPU e temperatura).
package mirror

import (
	"bytes"
	"context"
	"io"
	"log"
	"strconv"
	"sync"
	"time"
)

// Quality e um perfil de transmissao.
type Quality struct {
	Width, Height int
	Bitrate       int // bits/s
}

var Presets = map[string]Quality{
	"baixa": {640, 376, 1_000_000},
	"media": {1024, 600, 2_500_000},
	"alta":  {1024, 600, 5_000_000},
}

// Start abre o encoder e devolve o fluxo H.264.
type Start func(ctx context.Context, args ...string) (io.ReadCloser, error)

type Hub struct {
	start Start
	mu    sync.Mutex
	subs  map[chan []byte]struct{}
	q     Quality
	stop  context.CancelFunc
	gen   int
}

func New(start Start) *Hub { return &Hub{start: start, subs: map[chan []byte]struct{}{}} }

// Args monta a linha do screenrecord (limite de 180 s no Android 11; o hub reinicia).
func Args(q Quality) []string {
	return []string{"--output-format=h264", "--size", strconv.Itoa(q.Width) + "x" + strconv.Itoa(q.Height),
		"--bit-rate", strconv.Itoa(q.Bitrate), "--time-limit", "180", "-"}
}

// Subscribe entra como espectador. Devolve o canal de pedacos e a funcao de saida.
// Canal fechado = espectador lento demais ou hub parou; o cliente reconecta.
func (h *Hub) Subscribe(q Quality) (<-chan []byte, func()) {
	ch := make(chan []byte, 256)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	h.q = q // o ultimo a entrar define a qualidade
	h.restartLocked()
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if _, ok := h.subs[ch]; ok {
			delete(h.subs, ch)
			close(ch)
		}
		if len(h.subs) == 0 && h.stop != nil {
			h.stop()
			h.stop = nil
		}
	}
}

// Viewers diz quantos estao assistindo.
func (h *Hub) Viewers() int { h.mu.Lock(); defer h.mu.Unlock(); return len(h.subs) }

func (h *Hub) restartLocked() {
	if h.stop != nil {
		h.stop()
	}
	ctx, cancel := context.WithCancel(context.Background())
	h.stop = cancel
	h.gen++
	go h.run(ctx, h.gen, h.q)
}

func (h *Hub) run(ctx context.Context, gen int, q Quality) {
	for ctx.Err() == nil {
		r, err := h.start(ctx, Args(q)...)
		if err != nil {
			log.Printf("espelho: %v", err)
			select {
			case <-ctx.Done():
			case <-time.After(2 * time.Second):
			}
			continue
		}
		h.pump(ctx, gen, r)
		r.Close()
	}
}

func (h *Hub) pump(ctx context.Context, gen int, r io.Reader) {
	buf := make([]byte, 32*1024)
	for ctx.Err() == nil {
		n, err := r.Read(buf)
		if n > 0 {
			h.broadcast(gen, bytes.Clone(buf[:n])) // so o que chegou: a fila do espectador guarda ate 256 pedacos
		}
		if err != nil {
			return
		}
	}
}

func (h *Hub) broadcast(gen int, b []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if gen != h.gen {
		return // encoder antigo ainda drenando
	}
	for ch := range h.subs {
		select {
		case ch <- b:
		default: // espectador lento: desconecta em vez de acumular RAM
			delete(h.subs, ch)
			close(ch)
		}
	}
}
