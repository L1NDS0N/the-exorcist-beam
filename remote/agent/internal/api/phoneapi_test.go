package api

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestEspelhoCelularTicketUnico(t *testing.T) {
	s, f, now := newTest(t)
	f.Outputs["pm list packages --show-versioncode"] = []byte("package:io.hy300.painel versionCode:21\n")
	h := s.Handler()
	if rec := anon(h, "POST", "/api/phone/ticket", ""); rec.Code != 401 {
		t.Fatalf("ticket sem login: %d", rec.Code)
	}
	rec := do(h, "POST", "/api/phone/ticket", "")
	var tk struct{ Ticket string }
	json.Unmarshal(rec.Body.Bytes(), &tk)
	if rec.Code != 200 || len(tk.Ticket) != 32 {
		t.Fatalf("ticket: %d %s", rec.Code, rec.Body)
	}
	rec = anon(h, "POST", "/api/auth/phone/claim", `{"ticket":"`+tk.Ticket+`"}`)
	var cl struct {
		Port int
		Key  string
		User string
		Enc  bool
	}
	json.Unmarshal(rec.Body.Bytes(), &cl)
	if rec.Code != 200 || cl.Port != PhonePort || len(cl.Key) != 32 || cl.User != "ana" || !cl.Enc {
		t.Fatalf("claim: %d %s", rec.Code, rec.Body)
	}
	found := false
	for _, c := range f.History() {
		if strings.HasPrefix(c, "am start-foreground-service -n "+PhoneMirrorService) && strings.Contains(c, cl.Key) && strings.Contains(c, "--es from 192.0.2.1") {
			found = true
		}
	}
	if !found {
		t.Fatalf("receptor nao aberto: %v", f.History())
	}
	if rec := anon(h, "POST", "/api/auth/phone/claim", `{"ticket":"`+tk.Ticket+`"}`); rec.Code != 401 {
		t.Fatalf("ticket reutilizado: %d", rec.Code)
	}
	rec = do(h, "POST", "/api/phone/ticket", "")
	json.Unmarshal(rec.Body.Bytes(), &tk)
	*now = now.Add(3 * time.Minute)
	if rec := anon(h, "POST", "/api/auth/phone/claim", `{"ticket":"`+tk.Ticket+`"}`); rec.Code != 401 {
		t.Fatalf("ticket expirado aceito: %d", rec.Code)
	}
}
