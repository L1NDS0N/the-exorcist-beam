package gauth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func tok(claims map[string]any) string {
	b, _ := json.Marshal(claims)
	return "x." + base64.RawURLEncoding.EncodeToString(b) + ".y"
}

func TestFluxoCompleto(t *testing.T) {
	polls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		switch r.URL.Path {
		case "/device":
			if r.Form.Get("client_id") != "id1" || r.Form.Get("scope") != "openid email profile" {
				t.Error("pedido errado", r.Form)
			}
			w.Write([]byte(`{"device_code":"dc","user_code":"ABCD-EFGH","verification_url":"https://www.google.com/device","expires_in":1800,"interval":5}`))
		case "/token":
			polls++
			if r.Form.Get("client_secret") != "sec" || r.Form.Get("device_code") != "dc" {
				t.Error("token sem segredo/codigo")
			}
			if polls == 1 {
				w.WriteHeader(428)
				w.Write([]byte(`{"error":"authorization_pending"}`))
				return
			}
			json.NewEncoder(w).Encode(map[string]string{"id_token": tok(map[string]any{"sub": "123", "email": "ana@gmail.com", "email_verified": true, "name": "Ana", "picture": "https://lh3.googleusercontent.com/a/x=s96-c", "aud": "id1", "iss": "https://accounts.google.com"})})
		}
	}))
	defer srv.Close()
	c := New("id1", "sec")
	c.deviceURL, c.tokenURL = srv.URL+"/device", srv.URL+"/token"
	d, err := c.Start(context.Background())
	if err != nil || d.UserCode != "ABCD-EFGH" {
		t.Fatal(d, err)
	}
	if _, err := c.Poll(context.Background(), d.DeviceCode); err != ErrPending {
		t.Fatal("esperava pendente", err)
	}
	id, err := c.Poll(context.Background(), d.DeviceCode)
	if err != nil || id.Name != "Ana" || id.Sub != "123" {
		t.Fatal(id, err)
	}
	if BigPicture(id.Picture) != "https://lh3.googleusercontent.com/a/x=s512-c" {
		t.Fatal(BigPicture(id.Picture))
	}
}

func TestRecusaTokenDeOutroApp(t *testing.T) {
	c := New("id1", "sec")
	if _, err := c.Parse(tok(map[string]any{"sub": "1", "aud": "outro", "iss": "https://accounts.google.com"})); err == nil {
		t.Fatal("aceitou aud errado")
	}
	if _, err := c.Parse(tok(map[string]any{"sub": "1", "aud": "id1", "iss": "https://malicioso"})); err == nil {
		t.Fatal("aceitou iss errado")
	}
}
