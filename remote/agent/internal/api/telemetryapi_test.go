package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/telemetry"
)

func TestTelemetria(t *testing.T) {
	s, _, now := newTest(t)
	s.Telemetry = telemetry.New("")
	h := s.Handler()
	for i := range 3 {
		s.Telemetry.Add(telemetry.Sample{T: now.Unix() - int64(60-i*30), Temp: 70, App: "a.b"})
	}

	rec := do(h, "GET", "/api/telemetry?client=pc&since=0", "")
	var b struct {
		Samples []telemetry.Sample `json:"samples"`
		Cursor  uint64             `json:"cursor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil || len(b.Samples) != 3 || b.Samples[0].App != "a.b" {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := do(h, "POST", "/api/telemetry/ack", fmt.Sprintf(`{"client":"pc","cursor":%d}`, b.Cursor)); rec.Code != 204 {
		t.Fatalf("ack: %d %s", rec.Code, rec.Body)
	}
	if n := s.Telemetry.Len(); n != 0 {
		t.Fatalf("o projetor ainda guarda %d amostras", n)
	}

	for _, u := range []string{"/api/telemetry?since=0", "/api/telemetry?client=pc", "/api/telemetry?client=pc&since=-1"} {
		if rec := do(h, "GET", u, ""); rec.Code != 400 {
			t.Errorf("%s: %d", u, rec.Code)
		}
	}
	if rec := anon(h, "GET", "/api/telemetry?client=pc&since=0", ""); rec.Code != 401 {
		t.Errorf("sem login: %d", rec.Code)
	}
	// uso por app revela habitos: usuario comum nao ve
	s.Auth.AddUser("bia", "segredo2", auth.User, false)
	tok, _ := s.Auth.Login("bia", "segredo2", "")
	req := httptest.NewRequest("GET", "/api/telemetry?client=pc&since=0", nil)
	req.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if w.Code != 403 {
		t.Errorf("usuario comum: %d", w.Code)
	}
}

func TestTelemetriaDesligadaPorPadrao(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	if v := s.Config.Get().Telemetry; v.Enabled || v.Disk || v.Seconds != 30 {
		t.Fatalf("%+v", v)
	}
	do(h, "PUT", "/api/settings", `{"telemetry":{"enabled":true,"seconds":7}}`)
	if v := s.Config.Get().Telemetry; !v.Enabled || v.Seconds != 30 {
		t.Fatalf("intervalo fora da lista: %+v", v)
	}
	do(h, "PUT", "/api/settings", `{"telemetry":{"enabled":true,"seconds":10}}`)
	if v := s.Config.Get().Telemetry; v.Seconds != 10 {
		t.Fatalf("%+v", v)
	}
}
