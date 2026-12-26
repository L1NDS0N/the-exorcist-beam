package api

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/device"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/input"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/schedule"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/settings"
)

func newTest(t *testing.T) (*Server, *device.Fake, *time.Time) {
	t.Helper()
	now := time.Date(2026, 12, 21, 22, 0, 0, 0, time.UTC)
	f := &device.Fake{Outputs: map[string][]byte{
		"dumpsys window": []byte("mCurrentFocus=Window{1 u0 io.github.aedev.flow/x.Main}"),
	}}
	shots := 0
	s := &Server{
		Version: "test",
		Sys:     fstest.MapFS{"class/thermal/thermal_zone0/type": {Data: []byte("soc-thermal")}, "class/thermal/thermal_zone0/temp": {Data: []byte("82300")}},
		Proc:    fstest.MapFS{"meminfo": {Data: []byte("MemTotal: 1015808 kB\nMemAvailable: 543744 kB\n")}, "uptime": {Data: []byte("100.0 1")}, "stat": {Data: []byte("cpu 1 1 1 1 0\n")}},
		Runner:  f,
		Input:   &input.Injector{Runner: f},
		Sched:   schedule.New("", nil),
		Web:     fstest.MapFS{"index.html": {Data: []byte("<html>painel</html>")}, "assets/app.js": {Data: []byte("js")}},
		Now:     func() time.Time { return now },
		Capture: func(context.Context) ([]byte, error) {
			shots++
			b := make([]byte, 16+4*4*4)
			binary.LittleEndian.PutUint32(b[0:], 4)
			binary.LittleEndian.PutUint32(b[4:], 4)
			return b, nil
		},
		MinPreviewEvery: 10 * time.Second,
	}
	t.Cleanup(func() { _ = shots })
	s.Auth, _ = auth.New("", s.Now)
	s.Config, _ = settings.New("")
	s.Auth.AddUser("ana", "segredo1", auth.Admin, true)
	testTok, _ = s.Auth.Login("ana", "segredo1", "")
	return s, f, &now
}

var testTok string

// do faz a requisicao ja logado (admin "ana").
func do(h http.Handler, method, url, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	req.AddCookie(&http.Cookie{Name: cookieName, Value: testTok})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// anon faz a requisicao sem login.
func anon(h http.Handler, method, url, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, url, strings.NewReader(body)))
	return rec
}

func TestStateSoOQueFoiPedido(t *testing.T) {
	s, f, _ := newTest(t)
	rec := do(s.Handler(), "GET", "/api/state", "")
	var basic stateResp
	json.Unmarshal(rec.Body.Bytes(), &basic)
	if len(basic.Thermal) != 0 || basic.NowPlaying.App != "" || len(f.History()) != 0 {
		t.Fatalf("sem parametros nao deveria ler sensores nem rodar dumpsys: %+v %v", basic, f.History())
	}
	rec = do(s.Handler(), "GET", "/api/state?stats=1&np=1", "")
	var st stateResp
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatal(err)
	}
	if st.Thermal[0].Celsius != 82.3 || st.Mem.AvailableMB != 531 || st.NowPlaying.App != "Flow" || st.UptimeSec != 100 {
		t.Fatalf("got %+v", st)
	}
}

func TestInputKey(t *testing.T) {
	s, f, _ := newTest(t)
	h := s.Handler()
	if rec := do(h, "POST", "/api/input/key", `{"key":"up"}`); rec.Code != 204 {
		t.Fatalf("code %d", rec.Code)
	}
	if rec := do(h, "POST", "/api/input/key", `{"key":"reboot"}`); rec.Code != 400 {
		t.Fatalf("tecla invalida deveria dar 400, got %d", rec.Code)
	}
	if rec := do(h, "POST", "/api/input/text", `{"text":"`+strings.Repeat("a", 501)+`"}`); rec.Code != 400 {
		t.Fatalf("texto longo deveria dar 400, got %d", rec.Code)
	}
	if h := f.History(); h[len(h)-1] != "input keyevent 19" {
		t.Fatalf("got %v", h)
	}
}

func TestScheduleFluxo(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	if rec := do(h, "POST", "/api/schedule", `{"actions":["pause","sleep"],"inSeconds":3600}`); rec.Code != 200 {
		t.Fatalf("code %d %s", rec.Code, rec.Body)
	}
	if rec := do(h, "GET", "/api/schedule", ""); !strings.Contains(rec.Body.String(), `"pause"`) {
		t.Fatalf("got %s", rec.Body)
	}
	if rec := do(h, "POST", "/api/schedule", `{"actions":["pause"],"inSeconds":0}`); rec.Code != 400 {
		t.Fatalf("inSeconds 0 deveria dar 400, got %d", rec.Code)
	}
	if rec := do(h, "DELETE", "/api/schedule", ""); rec.Code != 204 || s.Sched.Get() != nil {
		t.Fatal("nao cancelou")
	}
}

func TestPreviewReaproveitaDentroDoIntervalo(t *testing.T) {
	s, _, now := newTest(t)
	calls := 0
	orig := s.Capture
	s.Capture = func(ctx context.Context) ([]byte, error) { calls++; return orig(ctx) }
	h := s.Handler()
	for i := 0; i < 3; i++ {
		rec := do(h, "GET", "/api/preview", "")
		if rec.Code != 200 || rec.Header().Get("X-Black") != "true" {
			t.Fatalf("code %d black %s", rec.Code, rec.Header().Get("X-Black"))
		}
	}
	*now = now.Add(11 * time.Second)
	do(h, "GET", "/api/preview", "")
	if calls != 2 {
		t.Fatalf("esperava 2 capturas (cache de 10 s), got %d", calls)
	}
}

func TestStaticSPA(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	if rec := do(h, "GET", "/monitor", ""); !strings.Contains(rec.Body.String(), "painel") {
		t.Fatalf("rota SPA deveria servir index: %s", rec.Body)
	}
	if rec := do(h, "GET", "/assets/app.js", ""); !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Fatal("assets deveriam ter cache longo")
	}
}

func TestConfigSoAdminAltera(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	if c := do(h, "PUT", "/api/settings", `{"talk":{"users":true}}`).Code; c != 200 || !s.Config.Get().Talk.Users {
		t.Fatalf("admin: %d", c)
	}
	s.Auth.AddUser("bia", "segredo2", auth.User, true)
	tok, _ := s.Auth.Login("bia", "segredo2", "")
	req := httptest.NewRequest("PUT", "/api/settings", strings.NewReader(`{"talk":{"users":false}}`))
	req.AddCookie(&http.Cookie{Name: cookieName, Value: tok})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != 403 || !s.Config.Get().Talk.Users {
		t.Fatalf("usuario comum alterou: %d", rec.Code)
	}
}

func TestConfigGravaSoOQueVeio(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	if err := s.Config.Update(func(v *settings.Values) {
		v.Idle.Minutes, v.Thermal.DND = 17, true
		v.DuckDNS.Domain, v.DuckDNS.Token = "casa.duckdns.org", "segredo"
		v.Audio = settings.Audio{Profile: "custom", Bands: []float64{1, 2, 3, 4, 5, 6, 7}}
	}); err != nil {
		t.Fatal(err)
	}
	if r := do(h, "PUT", "/api/settings", `{"idle":{"warnSeconds":45},"audio":{"bands":[9,9,9,9,9,9,9]}}`); r.Code != 200 {
		t.Fatal(r.Code, r.Body)
	}
	v := s.Config.Get()
	if v.Idle.WarnSeconds != 45 || v.Idle.Minutes != 17 || !v.Idle.Enabled || !v.Thermal.DND || v.DuckDNS.Token != "segredo" {
		t.Fatalf("mudou o que nao veio: %+v", v)
	}
	if v.Audio.Profile != "custom" || v.Audio.Bands[0] != 1 {
		t.Fatalf("perfil de som mudou por fora do PUT /api/audio: %+v", v.Audio)
	}
	if do(h, "PUT", "/api/settings", `{"duckdns":{"domain":""}}`); s.Config.Get().DuckDNS.HasToken {
		t.Fatal("desligar o DuckDNS tem de esquecer o token")
	}
	for _, bad := range []string{`{"idle":7}`, `[]`, `x`} {
		if c := do(h, "PUT", "/api/settings", bad).Code; c != 400 {
			t.Fatalf("%s: %d", bad, c)
		}
	}
}
