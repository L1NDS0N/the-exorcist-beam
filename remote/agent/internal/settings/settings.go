// Package settings guarda as opcoes do agente (alteradas pelo admin no painel).
package settings

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/disk"
)

// Idle: apagar a luz quando ninguem esta usando (issue #13).
type Idle struct {
	Enabled       bool `json:"enabled"`
	Minutes       int  `json:"minutes"`       // sem uso por este tempo -> aviso
	WarnSeconds   int  `json:"warnSeconds"`   // aviso na tela antes de apagar
	KeepIfPlaying bool `json:"keepIfPlaying"` // video/audio tocando conta como uso
	KeepIfPanel   bool `json:"keepIfPanel"`   // alguem com o painel web aberto conta como uso
}

// Thermal: alerta de superaquecimento na tela (issue #13).
type Thermal struct {
	Enabled        bool    `json:"enabled"`
	LimitC         float64 `json:"limitC"`
	NoReplySeconds int     `json:"noReplySeconds"` // sem resposta -> apaga a luz
	ReAlertDeltaC  float64 `json:"reAlertDeltaC"`  // avisa de novo se subir mais X graus (0 = nao)
	ReAlertMinutes int     `json:"reAlertMinutes"` // avisa de novo depois de X min ainda quente (0 = nao)
	DND            bool    `json:"dnd"`            // "nao perturbe novamente" marcado no aviso
}

// Telemetry: gravacao para o painel de historico (issue #14). O lote fica no projetor so ate
// os navegadores buscarem.
type Telemetry struct {
	Enabled bool `json:"enabled"`
	Seconds int  `json:"seconds"` // intervalo entre amostras: 10, 30 ou 60
	Disk    bool `json:"disk"`    // espelha o lote em disco para sobreviver a desligar
}

// Values: tudo que muda o comportamento do agente em segundo plano.
type Values struct {
	Idle         Idle      `json:"idle"`
	Thermal      Thermal   `json:"thermal"`
	Telemetry    Telemetry `json:"telemetry"`
	// DuckDNS: endereco seguro opcional (certificado valido). Token nunca volta ao painel.
	DuckDNS DuckDNS `json:"duckdns"`
	// Server: so o app do projetor altera (issue #37); o painel web nunca grava aqui.
	Server Server `json:"server"`
	// Talk: falar no projetor ao vivo (#12). Administradores sempre podem; Users libera os demais.
	Talk Talk `json:"talk"`
	// Audio: perfil de som da saida do projetor; so pelo PUT /api/audio.
	Audio Audio `json:"audio"`
}

// Audio: equalizacao global do alto-falante do projetor (efeitos na sessao 0, pelo app).
type Audio struct {
	Profile string    `json:"profile"` // off, voice, movie, music, night, loud, custom
	Bands   []float64 `json:"bands"`   // Personalizado: ganho em dB por banda (AudioBands)
	Pre     float64   `json:"pre"`     // Personalizado: pre-ganho em dB
}

// AudioBands sao as frequencias centrais (Hz) das bandas do Personalizado.
var AudioBands = []int{60, 150, 400, 1000, 2400, 6000, 12000}

// AudioProfiles sao os perfis aceitos.
var AudioProfiles = map[string]bool{"off": true, "voice": true, "movie": true, "music": true, "night": true, "loud": true, "custom": true}

// Validate corrige perfil e ganhos fora da faixa (bandas -12..12 dB, pre -6..9 dB).
func (a *Audio) Validate() {
	if !AudioProfiles[a.Profile] {
		a.Profile = "off"
	}
	b := make([]float64, len(AudioBands))
	for i := range b {
		if i < len(a.Bands) {
			b[i] = min(max(a.Bands[i], -12), 12)
		}
	}
	a.Bands = b
	a.Pre = min(max(a.Pre, -6), 9)
}

// Talk: quem pode falar no projetor pelo painel.
type Talk struct {
	Users bool `json:"users"` // usuarios comuns tambem podem falar
}

// Server: como o painel e servido e o que ele aceita.
type Server struct {
	Port          int    `json:"port"`          // 0 = a da flag -addr
	HTTPS         string `json:"https"`         // "on", "off" ou "" = a flag -tls
	ReadOnly      bool   `json:"readOnly"`      // so o root muda o aparelho pelo painel
	ApproveLogins bool   `json:"approveLogins"` // login por senha espera o Autorizar no projetor
	SelfSignup    bool   `json:"selfSignup"`    // contas novas pelo app/painel, confirmadas no projetor
	DuckDNSOff    bool   `json:"duckdnsOff"`    // acesso externo desligado sem perder dominio e token
	Guest         bool   `json:"guest"`         // modo convidado: quem nao e admin so usa controle e midia
	AutoUpdate    bool   `json:"autoUpdate"`    // instala a release nova sozinho quando o projetor esta parado
	Notify        Notify `json:"notify"`        // avisos na tela do projetor
}

// Notify: o que aparece como aviso na tela do projetor, sem tirar o app da frente.
type Notify struct {
	Connect bool   `json:"connect"` // alguem abriu o painel
	Chat    string `json:"chat"`    // "full" (a mensagem), "who" (so quem mandou) ou "off"
	Updates bool   `json:"updates"` // versao nova disponivel
}

type DuckDNS struct {
	Domain   string `json:"domain"`
	Token    string `json:"token,omitempty"`
	HasToken bool   `json:"hasToken"`
}

// Defaults: protecoes ligadas (pedido do usuario), historico desligado.
func Defaults() Values {
	return Values{
		Idle:      Idle{Enabled: true, Minutes: 5, WarnSeconds: 30, KeepIfPlaying: true, KeepIfPanel: true},
		Thermal:   Thermal{Enabled: true, LimitC: 85, NoReplySeconds: 60, ReAlertDeltaC: 3},
		Server:    Server{ApproveLogins: true, SelfSignup: true, AutoUpdate: true, Notify: Notify{Connect: true, Chat: "who", Updates: true}},
		Telemetry: Telemetry{Seconds: 30},
		Audio:     Audio{Profile: "off", Bands: make([]float64, len(AudioBands))},
	}
}

// Validate corrige valores fora da faixa.
func (v *Values) Validate() {
	v.DuckDNS.Domain = strings.ToLower(strings.TrimSpace(v.DuckDNS.Domain))
	v.DuckDNS.Token = strings.TrimSpace(v.DuckDNS.Token)
	v.DuckDNS.HasToken = v.DuckDNS.Token != ""
	clamp := func(x, lo, hi int) int { return min(max(x, lo), hi) }
	v.Idle.Minutes = clamp(v.Idle.Minutes, 1, 240)
	v.Idle.WarnSeconds = clamp(v.Idle.WarnSeconds, 5, 300)
	v.Thermal.NoReplySeconds = clamp(v.Thermal.NoReplySeconds, 10, 600)
	v.Thermal.ReAlertMinutes = clamp(v.Thermal.ReAlertMinutes, 0, 600)
	v.Thermal.LimitC = min(max(v.Thermal.LimitC, 50), 110)
	if t := &v.Telemetry; t.Seconds != 10 && t.Seconds != 60 {
		t.Seconds = 30
	}
	v.Thermal.ReAlertDeltaC = min(max(v.Thermal.ReAlertDeltaC, 0), 20)
	if v.Server.Port < 0 || v.Server.Port > 65535 {
		v.Server.Port = 0
	}
	if c := v.Server.Notify.Chat; c != "full" && c != "off" {
		v.Server.Notify.Chat = "who"
	}
	if v.Server.HTTPS != "on" && v.Server.HTTPS != "off" {
		v.Server.HTTPS = ""
	}
	v.Audio.Validate()
}

type Store struct {
	path string
	mu   sync.Mutex
	v    Values
	subs []func(Values)
}

func New(path string) (*Store, error) {
	s := &Store{path: path, v: Defaults()}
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
	if err := json.Unmarshal(b, &s.v); err != nil { // campos ausentes ficam com o padrao
		log.Printf("configuracao: %s ilegivel (%v); guardado como .corrompido, usando o padrao", path, err)
		s.v = Defaults()
		return s, disk.Aside(path)
	}
	s.v.Validate()
	return s, nil
}

func (s *Store) Get() Values { s.mu.Lock(); defer s.mu.Unlock(); return s.v }

// OnChange registra quem reage a mudancas (ex.: laco de observacao).
func (s *Store) OnChange(f func(Values)) { s.mu.Lock(); s.subs = append(s.subs, f); s.mu.Unlock() }

// Update aplica uma mudanca sobre o valor atual (evita sobrescrever campos de outros).
func (s *Store) Update(f func(*Values)) error {
	v := s.Get()
	f(&v)
	return s.Set(v)
}

func (s *Store) Set(v Values) error {
	v.Validate()
	s.mu.Lock()
	s.v = v
	subs := append([]func(Values){}, s.subs...)
	var err error
	if s.path != "" {
		b, _ := json.MarshalIndent(v, "", " ")
		err = disk.Write(s.path, b)
	}
	s.mu.Unlock()
	for _, f := range subs {
		f(v)
	}
	return err
}
