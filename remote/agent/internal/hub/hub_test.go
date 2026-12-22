package hub

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

type clock struct{ t time.Time }

func newHub() (*Hub, *clock) {
	c := &clock{time.Date(2026, 12, 21, 22, 0, 0, 0, time.UTC)}
	return New(func() time.Time { return c.t }), c
}

// drain devolve o que chegou na fila de p (sem o historico enviado ao entrar).
func drain(p *Peer) []event {
	var out []event
	for _, e := range drainAll(p) {
		if e.Type != "history" {
			out = append(out, e)
		}
	}
	return out
}

func drainAll(p *Peer) []event {
	var out []event
	for _, b := range p.Drain() {
		var e event
		json.Unmarshal(b, &e)
		out = append(out, e)
	}
	return out
}

func names(e event) string {
	var s []string
	for _, u := range e.Users {
		s = append(s, u.Name+"/"+u.Device)
	}
	return strings.Join(s, " ")
}

func TestPresencaEntraESai(t *testing.T) {
	h, c := newHub()
	a, b, a2 := NewPeer(), NewPeer(), NewPeer()
	h.Join(a, Online{Name: "ana", Device: "pc"})
	c.t = c.t.Add(time.Second)
	h.Join(b, Online{Name: "bia", Device: "celular"})
	h.Join(a2, Online{Name: "ana", Device: "pc"}) // outra aba do mesmo aparelho: uma linha so
	ev := drain(a)
	if len(ev) != 3 || names(ev[2]) != "ana/pc bia/celular" {
		t.Fatalf("got %+v", ev)
	}
	h.Leave(b)
	h.Leave(b) // sair duas vezes nao avisa de novo
	if ev = drain(a); len(ev) != 1 || names(ev[0]) != "ana/pc" {
		t.Fatalf("saida: %+v", ev)
	}
}

func TestRepasseParaTodosComHistoricoCurto(t *testing.T) {
	h, _ := newHub()
	a, b := NewPeer(), NewPeer()
	h.Join(a, Online{Name: "ana"})
	h.Join(b, Online{Name: "bia"})
	drain(a)
	drain(b)
	h.Handle(a, []byte(`{"type":"chat","text":"  oi\u0007 gente ","from":"bia"}`))
	h.Handle(b, []byte(`{"type":"reaction","text":"👍"}`))
	for _, p := range []*Peer{a, b} {
		ev := drain(p)
		if len(ev) != 2 || ev[0].From != "ana" || ev[0].Text != "oi gente" || ev[1].Type != "reaction" || ev[1].From != "bia" {
			t.Fatalf("got %+v", ev)
		}
	}
	n := NewPeer()
	h.Join(n, Online{Name: "caio"})
	ev := drainAll(n)
	if ev[0].Type != "history" || len(ev[0].Msgs) != 1 || ev[0].Msgs[0].Text != "oi gente" {
		t.Fatalf("quem chega ve o historico do global (sem reacoes): %+v", ev[0])
	}
}

func TestRecusaMensagensInvalidas(t *testing.T) {
	h, _ := newHub()
	a, b := NewPeer(), NewPeer()
	h.Join(a, Online{Name: "ana"})
	h.Join(b, Online{Name: "bia"})
	drain(a)
	drain(b)
	for _, m := range []string{`{`, `{"type":"chat","text":"   "}`, `{"type":"reaction","text":"<b>"}`, `{"type":"presence"}`,
		fmt.Sprintf(`{"type":"chat","text":%q}`, strings.Repeat("ã", MaxText+1))} {
		h.Handle(a, []byte(m))
	}
	if ev := drain(b); len(ev) != 0 {
		t.Fatalf("repassou: %+v", ev)
	}
	if ev := drain(a); len(ev) != 1 || ev[0].Type != "error" {
		t.Fatalf("so a longa deveria avisar: %+v", ev)
	}
	h.Handle(NewPeer(), []byte(`{"type":"chat","text":"oi"}`)) // conexao que nao entrou
	if ev := drain(b); len(ev) != 0 {
		t.Fatalf("estranho falou: %+v", ev)
	}
}

func TestLimiteDeTaxaPorUsuario(t *testing.T) {
	h, c := newHub()
	a, a2, b := NewPeer(), NewPeer(), NewPeer()
	h.Join(a, Online{Name: "ana", Device: "pc"})
	h.Join(a2, Online{Name: "ana", Device: "celular"})
	h.Join(b, Online{Name: "bia"})
	drain(b)
	for i := range 8 {
		h.Handle([]*Peer{a, a2}[i%2], []byte(`{"type":"chat","text":"oi"}`))
	}
	if ev := drain(b); len(ev) != perSecond {
		t.Fatalf("passaram %d, esperava %d", len(ev), perSecond)
	}
	c.t = c.t.Add(time.Second)
	h.Handle(a, []byte(`{"type":"chat","text":"oi"}`))
	if ev := drain(b); len(ev) != 1 {
		t.Fatalf("depois de 1 s deveria voltar: %+v", ev)
	}
}

func TestClienteLentoEDesconectado(t *testing.T) {
	p := NewPeer()
	for range queueSize {
		p.Send([]byte("x"))
	}
	select {
	case <-p.done:
		t.Fatal("cedo demais")
	default:
	}
	p.Send([]byte("x"))
	select {
	case <-p.done:
	default:
		t.Fatal("fila cheia deveria desconectar")
	}
}

func TestLotacao(t *testing.T) {
	h, _ := newHub()
	for range maxPeers {
		if !h.Join(NewPeer(), Online{Name: "ana"}) {
			t.Fatal("recusou cedo")
		}
	}
	if h.Join(NewPeer(), Online{Name: "bia"}) {
		t.Fatal("deveria estar lotado")
	}
}

func TestDevice(t *testing.T) {
	for ua, want := range map[string]string{
		"Mozilla/5.0 (Linux; Android 14; Pixel 7) Mobile Safari": "celular",
		"Mozilla/5.0 (iPad; CPU OS 17_0)":                        "celular",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64)":              "pc",
	} {
		if got := Device(ua); got != want {
			t.Errorf("%s: %s", ua, got)
		}
	}
}
