package hub

import (
	"fmt"
	"testing"
)

func TestChatPrivadoSoParaOsDois(t *testing.T) {
	h, _ := newHub()
	h.Exists = func(n string) bool { return n != "fantasma" }
	a, a2, b, c := NewPeer(), NewPeer(), NewPeer(), NewPeer()
	h.Join(a, Online{Name: "ana", Device: "pc"})
	h.Join(a2, Online{Name: "ana", Device: "celular"})
	h.Join(b, Online{Name: "bia"})
	h.Join(c, Online{Name: "caio"})
	for _, p := range []*Peer{a, a2, b, c} {
		drain(p)
	}
	h.Handle(a, []byte(`{"type":"chat","text":"segredo","to":"bia"}`))
	for _, p := range []*Peer{a, a2, b} {
		ev := drain(p)
		if len(ev) != 1 || ev[0].To != "bia" || ev[0].From != "ana" || ev[0].ID == 0 {
			t.Fatalf("participante deveria receber: %+v", ev)
		}
	}
	if ev := drain(c); len(ev) != 0 {
		t.Fatalf("terceiro nao pode ver DM: %+v", ev)
	}
	// historico: caio nao ve, bia ve ao reconectar
	c2, b2 := NewPeer(), NewPeer()
	h.Join(c2, Online{Name: "caio"})
	if ev := drainAll(c2); len(ev[0].Msgs) != 0 {
		t.Fatalf("historico vazou para terceiro: %+v", ev[0])
	}
	h.Join(b2, Online{Name: "bia"})
	if ev := drainAll(b2); len(ev[0].Msgs) != 1 || ev[0].Msgs[0].To != "bia" {
		t.Fatalf("bia deveria ver o DM: %+v", ev[0])
	}
}

func TestChatPrivadoDestinoInvalido(t *testing.T) {
	h, _ := newHub()
	h.Exists = func(n string) bool { return n != "fantasma" }
	a := NewPeer()
	h.Join(a, Online{Name: "ana"})
	drain(a)
	for _, to := range []string{"ana", "fantasma"} {
		h.Handle(a, []byte(`{"type":"chat","text":"oi","to":"`+to+`"}`))
		if ev := drain(a); len(ev) != 1 || ev[0].Type != "error" {
			t.Fatalf("para %s: %+v", to, ev)
		}
	}
}

func TestRingBufferGuardaSoAsUltimas(t *testing.T) {
	var r ring
	for i := 1; i <= historyKeep+7; i++ {
		r.push(Msg{ID: int64(i)})
	}
	l := r.list()
	if len(l) != historyKeep || l[0].ID != 8 || l[len(l)-1].ID != historyKeep+7 {
		t.Fatalf("got %d itens, %d..%d", len(l), l[0].ID, l[len(l)-1].ID)
	}
}

func TestLimiteDeConversasEForget(t *testing.T) {
	h, c := newHub()
	for i := 0; i < maxConvs+5; i++ {
		c.t = c.t.Add(1e9)
		h.storeLocked(Msg{From: "ana", To: fmt.Sprintf("u%03d", i), At: c.t})
	}
	if len(h.convs) != maxConvs {
		t.Fatalf("conversas: %d", len(h.convs))
	}
	if _, ok := h.convs[convKey("ana", "u000")]; ok {
		t.Fatal("a mais antiga deveria sair")
	}
	h.Forget("ana")
	if len(h.convs) != 0 {
		t.Fatalf("Forget deixou %d", len(h.convs))
	}
}
