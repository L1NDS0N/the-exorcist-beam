// Package settings guarda as opcoes do agente (alteradas pelo admin no painel).
package settings

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
)

// Values: tudo que muda o comportamento do agente em segundo plano.
type Values struct {
	// LightHistory: mede a luz acesa a cada 30 s para o historico por dia.
	// Desligado (padrao), nada roda em segundo plano alem do relogio do programador.
	LightHistory bool `json:"lightHistory"`
}

type Store struct {
	path string
	mu   sync.Mutex
	v    Values
	subs []func(Values)
}

func New(path string) (*Store, error) {
	s := &Store{path: path}
	if path == "" {
		return s, nil
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	return s, json.Unmarshal(b, &s.v)
}

func (s *Store) Get() Values { s.mu.Lock(); defer s.mu.Unlock(); return s.v }

// OnChange registra quem reage a mudancas (ex.: laco de observacao).
func (s *Store) OnChange(f func(Values)) { s.mu.Lock(); s.subs = append(s.subs, f); s.mu.Unlock() }

func (s *Store) Set(v Values) error {
	s.mu.Lock()
	s.v = v
	subs := append([]func(Values){}, s.subs...)
	var err error
	if s.path != "" {
		b, _ := json.MarshalIndent(v, "", " ")
		err = os.WriteFile(s.path, b, 0o600)
	}
	s.mu.Unlock()
	for _, f := range subs {
		f(v)
	}
	return err
}
