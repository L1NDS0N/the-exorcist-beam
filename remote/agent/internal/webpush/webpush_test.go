package webpush

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

// decrypt faz o papel do navegador (RFC 8291) para conferir a cifra.
func decrypt(t *testing.T, ua *ecdh.PrivateKey, auth, body []byte) []byte {
	salt, rs, idlen := body[:16], binary.BigEndian.Uint32(body[16:20]), int(body[20])
	if rs != 4096 || idlen != 65 {
		t.Fatal("cabecalho")
	}
	asPub, _ := ecdh.P256().NewPublicKey(body[21 : 21+idlen])
	shared, _ := ua.ECDH(asPub)
	info := append(append([]byte("WebPush: info\x00"), ua.PublicKey().Bytes()...), asPub.Bytes()...)
	ikm, _ := hkdf.Key(sha256.New, shared, auth, string(info), 32)
	cek, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	blk, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(blk)
	pt, err := gcm.Open(nil, nonce, body[21+idlen:], nil)
	if err != nil {
		t.Fatal(err)
	}
	if pt[len(pt)-1] != 0x02 {
		t.Fatal("delimitador")
	}
	return pt[:len(pt)-1]
}

func TestEnviaCifradoComVAPIDEApagaExpirada(t *testing.T) {
	ua, _ := ecdh.P256().GenerateKey(rand.Reader)
	auth := make([]byte, 16)
	rand.Read(auth)
	var got []byte
	var authz string
	gone := false
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if gone {
			w.WriteHeader(410)
			return
		}
		got, _ = io.ReadAll(r.Body)
		authz = r.Header.Get("Authorization")
		if r.Header.Get("Content-Encoding") != "aes128gcm" {
			t.Error("content-encoding")
		}
		w.WriteHeader(201)
	}))
	defer srv.Close()
	var sub Subscription
	sub.Endpoint = srv.URL + "/push/abc"
	sub.Keys.P256dh = b64.EncodeToString(ua.PublicKey().Bytes())
	sub.Keys.Auth = b64.EncodeToString(auth)
	if !sub.Valid() {
		t.Fatal("inscricao valida recusada")
	}
	v, err := LoadVAPID(filepath.Join(t.TempDir(), "vapid.pem"))
	if err != nil {
		t.Fatal(err)
	}
	st := NewStore(filepath.Join(t.TempDir(), "subs.json"))
	st.Add(sub)
	n := Broadcast(context.Background(), v, st, srv.Client(), Notification{Title: "Quente", Body: "86 °C"}, nil)
	if n != 1 || !strings.Contains(string(decrypt(t, ua, auth, got)), `"title":"Quente"`) {
		t.Fatal("nao decifrou", n)
	}
	if !strings.HasPrefix(authz, "vapid t=") || !strings.Contains(authz, "k="+v.Public()) {
		t.Fatal(authz)
	}
	got = nil
	sub.User = "bia"
	st.Add(sub)
	if n := Broadcast(context.Background(), v, st, srv.Client(), Notification{Title: "x"}, func(u string) bool { return u == "bia" }); n != 0 || got != nil || len(st.All()) != 1 {
		t.Fatal("conta bloqueada nao recebe, mas segue inscrita", n)
	}
	gone = true
	Broadcast(context.Background(), v, st, srv.Client(), Notification{Title: "x"}, nil)
	if len(st.All()) != 0 {
		t.Fatal("inscricao expirada deveria ser apagada")
	}
}

func TestInscricaoInvalida(t *testing.T) {
	var s Subscription
	s.Endpoint = "http://inseguro/x"
	if s.Valid() {
		t.Fatal("aceitou http")
	}
}

// O servico inscrito nao pode redirecionar o POST do agente (307) para o /admin so-local.
func TestNaoSegueRedirecionamento(t *testing.T) {
	hit := false
	local := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit = true }))
	defer local.Close()
	srv := httptest.NewTLSServer(http.RedirectHandler(local.URL+"/admin/root/regenerate", http.StatusTemporaryRedirect))
	defer srv.Close()
	ua, _ := ecdh.P256().GenerateKey(rand.Reader)
	var sub Subscription
	sub.Endpoint = srv.URL
	sub.Keys.P256dh = b64.EncodeToString(ua.PublicKey().Bytes())
	sub.Keys.Auth = b64.EncodeToString(make([]byte, 16))
	v, err := LoadVAPID("")
	if err != nil {
		t.Fatal(err)
	}
	if err := v.Send(context.Background(), srv.Client(), sub, []byte("{}"), 60); err == nil || hit {
		t.Fatalf("seguiu o redirecionamento: %v, chegou no local: %v", err, hit)
	}
}

func TestRemoveUserTiraSoOsAparelhosDaConta(t *testing.T) {
	s := NewStore("")
	s.Add(Subscription{Endpoint: "https://a/1", User: "ana"})
	s.Add(Subscription{Endpoint: "https://a/2", User: "bia"})
	s.Add(Subscription{Endpoint: "https://a/3", User: "ana"})
	s.RemoveUser("ana")
	if l := s.All(); len(l) != 1 || l[0].User != "bia" {
		t.Fatal(l)
	}
}
