package api

import (
	"context"
	"testing"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/guard"
)

func TestScreenMessage(t *testing.T) {
	s, _, _ := newTest(t)
	var got []Popup
	s.Popup = func(_ context.Context, p Popup) error { got = append(got, p); return nil }
	var closed string
	s.Dismiss = func(id string) { closed = id }
	now := time.Unix(1000, 0)
	s.Now = func() time.Time { return now }
	h := s.Handler()
	for body, want := range map[string]int{
		`{}`:                                  400,
		`{"text":"oi","ttl":7}`:               400,
		`{"image":"https://evil.com/a.webp"}`: 400,
		`{"sound":"https://x.com/a.mp3"}`:     400,
		`{"text":"a\u0007b"}`:                 400,
		`{"text":"oi","style":"popup"}`:       400,
	} {
		if rec := do(h, "POST", "/api/screen/message", body); rec.Code != want {
			t.Fatalf("%s: code %d, quer %d", body, rec.Code, want)
		}
	}
	ok := `{"text":"jantar!","image":"https://fonts.gstatic.com/s/e/notoemoji/latest/1f600/512.webp","sound":"https://www.myinstants.com/media/sounds/bruh.mp3","ttl":10,"big":true}`
	if rec := do(h, "POST", "/api/screen/message", ok); rec.Code != 200 {
		t.Fatalf("code %d %s", rec.Code, rec.Body)
	}
	if got[0].Style != "" {
		t.Fatalf("padrao deve ser modal: %+v", got[0])
	}
	if len(got) != 1 || got[0].Text != "jantar!" || got[0].TTL != 10 || !got[0].Big || got[0].From == "" {
		t.Fatalf("got %+v", got)
	}
	if rec := do(h, "POST", "/api/screen/message", `{"text":"de novo"}`); rec.Code != 429 {
		t.Fatalf("antiflood: code %d", rec.Code)
	}
	now = now.Add(4 * time.Second)
	if rec := do(h, "POST", "/api/screen/message", `{"text":"de novo"}`); rec.Code != 200 {
		t.Fatalf("code %d", rec.Code)
	}
	if rec := do(h, "DELETE", "/api/screen/message", ""); rec.Code != 204 || closed != got[1].ID {
		t.Fatalf("fechar: %d %q", rec.Code, closed)
	}
}

func TestScreenMessageToast(t *testing.T) {
	s, _, _ := newTest(t)
	var got []Popup
	s.Popup = func(_ context.Context, p Popup) error { got = append(got, p); return nil }
	if rec := do(s.Handler(), "POST", "/api/screen/message", `{"image":"https://fonts.gstatic.com/s/e/notoemoji/latest/1f600/512.webp","ttl":5,"style":"toast"}`); rec.Code != 200 {
		t.Fatalf("code %d %s", rec.Code, rec.Body)
	}
	if len(got) != 1 || got[0].Style != guard.StyleToast {
		t.Fatalf("got %+v", got)
	}
}

// Avisos so informativos viram toast: sem foco, somem sozinhos.
func TestNoticeAlertIsToast(t *testing.T) {
	a := NoticeAlert("n1", "Alguém conectou", "Ana abriu o painel")
	if a.Style != guard.StyleToast || !a.NoFocus || a.TTL <= 0 || a.TTL > 6 {
		t.Fatalf("aviso informativo deveria ser toast: %+v", a)
	}
}
