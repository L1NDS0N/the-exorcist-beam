package hub

import (
	"encoding/json"
	"sync"
	"time"
)

// queueSize limita o que espera por um cliente lento (alguns KB por conexao).
const queueSize = 32

// Peer e a ponta de envio de uma conexao, com fila limitada.
type Peer struct {
	out  chan []byte
	done chan struct{}
	once sync.Once
}

func NewPeer() *Peer { return &Peer{out: make(chan []byte, queueSize), done: make(chan struct{})} }

// Send enfileira sem bloquear. Fila cheia = cliente lento: desconecta, sem segurar RAM.
func (p *Peer) Send(b []byte) {
	select {
	case p.out <- b:
	default:
		p.Close()
	}
}

// SendJSON e o Send de um valor.
func (p *Peer) SendJSON(v any) {
	b, err := json.Marshal(v)
	if err == nil {
		p.Send(b)
	}
}

// Drain devolve o que esta na fila sem esperar (testes de quem usa o Peer).
func (p *Peer) Drain() [][]byte {
	var out [][]byte
	for {
		select {
		case b := <-p.out:
			out = append(out, b)
		default:
			return out
		}
	}
}

// Close encerra a conexao deste lado.
func (p *Peer) Close() { p.once.Do(func() { close(p.done) }) }

// Timing controla o sinal de vida. Zero = padrao.
type Timing struct {
	Ping    time.Duration // de quanto em quanto tempo cutucar o navegador (10 s)
	Timeout time.Duration // sem sinal por este tempo = saiu (30 s)
}

// Run atende a conexao ate ela cair. alive (opcional) e conferido a cada ping:
// sessao encerrada derruba o WebSocket. on recebe cada mensagem do navegador.
func Run(s *Socket, p *Peer, t Timing, alive func() bool, on func([]byte)) {
	if t.Ping == 0 {
		t.Ping = 10 * time.Second
	}
	if t.Timeout == 0 {
		t.Timeout = 30 * time.Second
	}
	defer s.Close()
	defer p.Close()
	go func() {
		defer s.Close() // solta o Read abaixo
		tick := time.NewTicker(t.Ping)
		defer tick.Stop()
		for {
			var err error
			select {
			case b := <-p.out:
				err = s.WriteText(b)
			case <-tick.C:
				if alive != nil && !alive() {
					return
				}
				err = s.Ping()
			case <-p.done:
				return
			}
			if err != nil {
				return
			}
		}
	}()
	for {
		b, err := s.Read(t.Timeout)
		if err != nil {
			return
		}
		on(b)
	}
}
