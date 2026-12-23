// Package webpush: notificacoes Web Push (RFC 8030/8291/8292) so com a biblioteca padrao.
// O agente guarda as inscricoes dos navegadores e envia quando ha algo a avisar
// (superaquecimento, luz apagando…). Nada roda em segundo plano so por causa disso.
package webpush

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/disk"
)

var b64 = base64.RawURLEncoding

// Subscription e o que o navegador entrega em pushManager.subscribe().
type Subscription struct {
	Endpoint string `json:"endpoint"`
	Keys     struct {
		P256dh string `json:"p256dh"`
		Auth   string `json:"auth"`
	} `json:"keys"`
	User string `json:"user,omitempty"`
}

// Valid: endpoint https de um servico de push e chaves com tamanho certo.
func (s Subscription) Valid() bool {
	u, err := url.Parse(s.Endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || len(s.Endpoint) > 1000 {
		return false
	}
	p, err1 := b64.DecodeString(strings.TrimRight(s.Keys.P256dh, "="))
	a, err2 := b64.DecodeString(strings.TrimRight(s.Keys.Auth, "="))
	return err1 == nil && err2 == nil && len(p) == 65 && len(a) == 16
}

// Encrypt cifra o payload para a inscricao (aes128gcm, RFC 8291).
func Encrypt(sub Subscription, payload []byte) ([]byte, error) {
	uaPubRaw, err := b64.DecodeString(strings.TrimRight(sub.Keys.P256dh, "="))
	if err != nil {
		return nil, err
	}
	authSecret, err := b64.DecodeString(strings.TrimRight(sub.Keys.Auth, "="))
	if err != nil {
		return nil, err
	}
	curve := ecdh.P256()
	uaPub, err := curve.NewPublicKey(uaPubRaw)
	if err != nil {
		return nil, err
	}
	as, err := curve.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	shared, err := as.ECDH(uaPub)
	if err != nil {
		return nil, err
	}
	asPub := as.PublicKey().Bytes()
	keyInfo := append(append([]byte("WebPush: info\x00"), uaPubRaw...), asPub...)
	ikm, err := hkdf.Key(sha256.New, shared, authSecret, string(keyInfo), 32)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	cek, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	nonce, _ := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	blk, _ := aes.NewCipher(cek)
	gcm, _ := cipher.NewGCM(blk)
	ct := gcm.Seal(nil, nonce, append(append([]byte{}, payload...), 0x02), nil)
	var h bytes.Buffer
	h.Write(salt)
	binary.Write(&h, binary.BigEndian, uint32(4096))
	h.WriteByte(byte(len(asPub)))
	h.Write(asPub)
	h.Write(ct)
	return h.Bytes(), nil
}

// VAPID identifica este projetor perante os servicos de push.
type VAPID struct{ key *ecdsa.PrivateKey }

// LoadVAPID le (ou cria) a chave em path.
func LoadVAPID(path string) (*VAPID, error) {
	if b, err := os.ReadFile(path); err == nil {
		if blk, _ := pem.Decode(b); blk != nil {
			k, err := x509.ParseECPrivateKey(blk.Bytes)
			if err == nil {
				return &VAPID{k}, nil
			}
		}
	}
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	der, _ := x509.MarshalECPrivateKey(k)
	if path != "" {
		if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}), 0o600); err != nil {
			return nil, err
		}
	}
	return &VAPID{k}, nil
}

// Public: chave publica (applicationServerKey) em base64url.
func (v *VAPID) Public() string {
	pub, _ := v.key.PublicKey.ECDH()
	return b64.EncodeToString(pub.Bytes())
}

// Subject identifica o remetente para os servicos de push (sem dados pessoais).
const Subject = "https://github.com/L1NDS0N/the-exorcist-beam"

func (v *VAPID) jwt(aud string, now time.Time) (string, error) {
	h := b64.EncodeToString([]byte(`{"typ":"JWT","alg":"ES256"}`))
	c, _ := json.Marshal(map[string]any{"aud": aud, "exp": now.Add(12 * time.Hour).Unix(), "sub": Subject})
	in := h + "." + b64.EncodeToString(c)
	d := sha256.Sum256([]byte(in))
	r, s, err := ecdsa.Sign(rand.Reader, v.key, d[:])
	if err != nil {
		return "", err
	}
	sig := make([]byte, 64)
	r.FillBytes(sig[:32])
	s.FillBytes(sig[32:])
	return in + "." + b64.EncodeToString(sig), nil
}

// ErrGone: a inscricao expirou (o navegador cancelou); deve ser apagada.
var ErrGone = errors.New("inscrição expirada")

// Send entrega um payload a uma inscricao.
func (v *VAPID) Send(ctx context.Context, hc *http.Client, sub Subscription, payload []byte, ttl int) error {
	body, err := Encrypt(sub, payload)
	if err != nil {
		return err
	}
	u, _ := url.Parse(sub.Endpoint)
	tok, err := v.jwt(u.Scheme+"://"+u.Host, time.Now())
	if err != nil {
		return err
	}
	req, _ := http.NewRequestWithContext(ctx, "POST", sub.Endpoint, bytes.NewReader(body))
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("TTL", fmt.Sprint(ttl))
	req.Header.Set("Urgency", "high")
	req.Header.Set("Authorization", "vapid t="+tok+", k="+v.Public())
	// O endereco vem do navegador inscrito. Seguir um redirecionamento 307 repetiria este POST onde o
	// outro lado mandasse, inclusive no /admin so-local, que confia no agente por ele ser root.
	c := *hc
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	r, err := c.Do(req)
	if err != nil {
		return err
	}
	io.Copy(io.Discard, io.LimitReader(r.Body, 4096))
	r.Body.Close()
	if r.StatusCode == 404 || r.StatusCode == 410 {
		return ErrGone
	}
	if r.StatusCode >= 300 {
		return fmt.Errorf("serviço de push respondeu %d", r.StatusCode)
	}
	return nil
}

// Store guarda as inscricoes (push-subs.json).
type Store struct {
	path string
	mu   sync.Mutex
	subs []Subscription
}

func NewStore(path string) *Store {
	s := &Store{path: path}
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &s.subs)
	}
	return s
}

func (s *Store) save() {
	if s.path != "" {
		b, _ := json.Marshal(s.subs)
		_ = disk.Write(s.path, b)
	}
}

// Add inclui (ou atualiza) uma inscricao; limite de 30.
func (s *Store) Add(sub Subscription) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := s.subs[:0]
	for _, x := range s.subs {
		if x.Endpoint != sub.Endpoint {
			out = append(out, x)
		}
	}
	s.subs = append(out, sub)
	if len(s.subs) > 30 {
		s.subs = s.subs[len(s.subs)-30:]
	}
	s.save()
}

func (s *Store) Remove(endpoint string) {
	s.removeIf(func(x Subscription) bool { return x.Endpoint == endpoint })
}

// RemoveUser apaga os aparelhos inscritos por uma conta.
func (s *Store) RemoveUser(name string) {
	s.removeIf(func(x Subscription) bool { return x.User == name })
}

func (s *Store) removeIf(gone func(Subscription) bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.subs)
	s.subs = slices.DeleteFunc(s.subs, gone)
	if len(s.subs) != n {
		s.save()
	}
}

func (s *Store) All() []Subscription {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Subscription(nil), s.subs...)
}

// Notification e o que o service worker mostra.
type Notification struct {
	Title   string   `json:"title"`
	Body    string   `json:"body"`
	Tag     string   `json:"tag,omitempty"`
	Actions []Action `json:"actions,omitempty"`
}

// Action vira um botao na notificacao; Key e a tecla enviada ao projetor ao tocar.
type Action struct {
	Action string `json:"action"`
	Title  string `json:"title"`
}

// Broadcast envia para todas as inscricoes (apaga as expiradas). Devolve quantas receberam.
// skip (opcional) pula as contas que nao devem receber agora, sem perder a inscricao delas.
func Broadcast(ctx context.Context, v *VAPID, st *Store, hc *http.Client, n Notification, skip func(user string) bool) int {
	b, _ := json.Marshal(n)
	ok := 0
	for _, sub := range st.All() {
		if skip != nil && skip(sub.User) {
			continue
		}
		err := v.Send(ctx, hc, sub, b, 3600)
		if errors.Is(err, ErrGone) {
			st.Remove(sub.Endpoint)
		} else if err == nil {
			ok++
		}
	}
	return ok
}

