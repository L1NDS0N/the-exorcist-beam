// Package license guarda e confere a licenca de apoiador (#16), comprada uma vez no Google Play
// pelo app do celular. O Google assina a compra; o agente so confere a assinatura com a chave
// publica do app, sem servidor nosso nem internet. E uma doacao com lembrete, nao um DRM: nada
// no painel depende dela, e um reembolso nao chega ate aqui.
package license

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/disk"
)

const (
	pkg     = "io.exorcist.beam" // app do celular
	Product = "apoiador"         // id do produto no Play Console
	Snooze  = 30 * 24 * time.Hour

	pending = 4 // purchaseState de compra ainda nao paga (ex.: boleto)
)

var (
	ErrInvalid = errors.New("o Google Play não confirmou esta compra")
	ErrPending = errors.New("o pagamento ainda não foi concluído")
)

// Purchase e a compra como o Google Play entrega: o JSON original e a assinatura dele (base64).
type Purchase struct {
	Data      string `json:"data"`
	Signature string `json:"signature"`
}

type file struct {
	Since  time.Time `json:"since"`  // primeira vez que o painel perguntou: conta os dias de uso
	Snooze time.Time `json:"snooze"` // administrador adiou o aviso
	Purchase
}

// Status e o que o painel precisa saber.
type Status struct {
	Enabled   bool `json:"enabled"` // ha loja configurada nesta versao
	Supporter bool `json:"supporter"`
	Days      int  `json:"days"`
	Snoozed   bool `json:"snoozed"`
}

type Store struct {
	path string
	key  *rsa.PublicKey

	mu sync.Mutex
	f  file
	ok bool // compra guardada confere
}

// New le a licenca guardada. key e a chave publica do app no Play Console (base64); vazia ou
// ilegivel = nil, e o painel nao mostra nada sobre licenca. path "" = so memoria.
func New(path, key string) *Store {
	if key == "" {
		return nil
	}
	k, err := parseKey(key)
	if err != nil {
		log.Printf("licenca desligada: chave do Google Play invalida: %v", err)
		return nil
	}
	s := &Store{path: path, key: k}
	if path == "" {
		return s
	}
	if b, err := os.ReadFile(path); err == nil {
		if json.Unmarshal(b, &s.f) != nil {
			_ = disk.Aside(path)
			s.f = file{}
		}
		s.ok = s.f.Data != "" && verify(k, s.f.Purchase) == nil
	}
	return s
}

func parseKey(b64 string) (*rsa.PublicKey, error) {
	der, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, err
	}
	k, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, err
	}
	r, ok := k.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("nao e RSA")
	}
	return r, nil
}

// verify confere a assinatura do Google e se a compra e a nossa.
func verify(k *rsa.PublicKey, p Purchase) error {
	sig, err := base64.StdEncoding.DecodeString(p.Signature)
	if err != nil {
		return ErrInvalid
	}
	h := sha1.Sum([]byte(p.Data)) // SHA-1 e o que o Play usa nas compras (SHA1withRSA)
	if rsa.VerifyPKCS1v15(k, crypto.SHA1, h[:], sig) != nil {
		return ErrInvalid
	}
	var d struct {
		PackageName   string   `json:"packageName"`
		ProductID     string   `json:"productId"`
		ProductIDs    []string `json:"productIds"`
		PurchaseState int      `json:"purchaseState"`
	}
	if json.Unmarshal([]byte(p.Data), &d) != nil || d.PackageName != pkg ||
		d.ProductID != Product && !slices.Contains(d.ProductIDs, Product) {
		return ErrInvalid
	}
	if d.PurchaseState == pending {
		return ErrPending
	}
	return nil
}

// Add confere e guarda a compra. Repetir a mesma compra nao e erro.
func (s *Store) Add(p Purchase) error {
	if err := verify(s.key, p); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ok {
		return nil
	}
	f := s.f
	f.Purchase = p
	if err := s.save(f); err != nil {
		return err
	}
	s.ok = true
	return nil
}

// Postpone adia o aviso para todos.
func (s *Store) Postpone(now time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.f
	f.Snooze = now.Add(Snooze)
	return s.save(f)
}

// Status devolve a situacao e, na primeira vez, comeca a contar os dias.
func (s *Store) Status(now time.Time) Status {
	if s == nil {
		return Status{}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.f.Since.IsZero() && now.Year() >= 2026 { // sem internet o projetor liga com o relogio em 1970/2021
		f := s.f
		f.Since = now
		if err := s.save(f); err != nil {
			log.Printf("licenca: %v", err)
		}
	}
	st := Status{Enabled: true, Supporter: s.ok, Snoozed: now.Before(s.f.Snooze)}
	if !s.f.Since.IsZero() {
		st.Days = max(0, int(now.Sub(s.f.Since).Hours()/24))
	}
	return st
}

// save grava e so entao passa a valer.
func (s *Store) save(f file) error {
	if s.path != "" {
		b, err := json.Marshal(f)
		if err != nil {
			return err
		}
		if err := disk.Write(s.path, b); err != nil {
			return err
		}
	}
	s.f = f
	return nil
}
