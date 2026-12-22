package api

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestPerfilGuardaSoAURL(t *testing.T) {
	s, _, _ := newTest(t)
	h := s.Handler()
	rec := do(h, "PUT", "/api/me/profile", `{"display":"Ana Clara","picture":"https://api.dicebear.com/9.x/bottts/svg?seed=x"}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"display":"Ana Clara"`) {
		t.Fatal(rec.Code, rec.Body.String())
	}
	for _, bad := range []string{"javascript:alert(1)", "http://x/a.png", "https://u:p@x/a.gif", "data:image/png;base64,AA"} {
		if rec := do(h, "PUT", "/api/me/profile", `{"display":"a","picture":"`+bad+`"}`); rec.Code != 400 {
			t.Fatalf("%s aceito: %d", bad, rec.Code)
		}
	}
	if rec := do(h, "GET", "/api/people", ""); !strings.Contains(rec.Body.String(), `"picture":"https://api.dicebear.com`) || strings.Contains(rec.Body.String(), "role") {
		t.Fatal("people", rec.Body.String())
	}
	if rec := anon(h, "GET", "/api/people", ""); rec.Code != 401 {
		t.Fatal("people sem login", rec.Code)
	}
}

func TestVincularEDesvincularGoogle(t *testing.T) {
	s, _, _ := newTest(t)
	s.Google = fakeG{sub: "g-ana"}
	h := s.Handler()
	rec := do(h, "POST", "/api/me/google/start", "")
	var st struct{ ID string }
	json.Unmarshal(rec.Body.Bytes(), &st)
	if st.ID == "" {
		t.Fatal(rec.Code, rec.Body.String())
	}
	if r := anon(h, "GET", "/api/me/google/"+st.ID, ""); r.Code != 401 {
		t.Fatal("status exige login", r.Code)
	}
	var status string
	for i := 0; i < 50 && status != gOK; i++ {
		time.Sleep(20 * time.Millisecond)
		r := do(h, "GET", "/api/me/google/"+st.ID, "")
		if len(r.Result().Cookies()) > 0 {
			t.Fatal("vincular nao abre sessao nova")
		}
		var b struct{ Status string }
		json.Unmarshal(r.Body.Bytes(), &b)
		status = b.Status
	}
	if n, ok := s.Auth.GoogleUser("g-ana"); !ok || n != "ana" {
		t.Fatal("nao vinculou", status)
	}
	if r := do(h, "DELETE", "/api/me/google", ""); r.Code != 204 {
		t.Fatal("desvincular", r.Code, r.Body.String())
	}
	if _, ok := s.Auth.GoogleUser("g-ana"); ok {
		t.Fatal("continua vinculado")
	}
}
