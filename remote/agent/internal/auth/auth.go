// Package auth: usuarios com senha, sessoes por cookie e pareamento por QR/codigo (issue #10).
//
// Modelo de confianca: quem ve a tela do projetor esta na sala. O QR e o codigo
// de 6 digitos so aparecem no projetor, valem 2 minutos e uma unica vez.
package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/big"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/disk"
)

const (
	iterations  = 120_000 // ~0,3 s no RK3326; caro para forca bruta offline
	SessionTTL  = 90 * 24 * time.Hour
	PairTTL     = 2 * time.Minute
	DeviceTTL   = 180 * 24 * time.Hour // "lembrar este aparelho"
	maxCodeTry  = 5
	MinPassword = 6
)

var (
	ErrBadLogin   = errors.New("usuário ou senha incorretos")
	ErrExists     = errors.New("usuário já existe")
	ErrNotFound   = errors.New("usuário não encontrado")
	ErrBadName    = errors.New("nome: 2 a 32 letras, números, ponto, hífen ou _")
	ErrWeakPass   = fmt.Errorf("senha precisa de ao menos %d caracteres", MinPassword)
	ErrPairing    = errors.New("QR ou código inválido ou expirado")
	ErrLastAdmin  = errors.New("não é possível remover o último administrador")
	ErrRoot       = errors.New("o root não pode ser excluído nem rebaixado")
	ErrNeedsSetup = errors.New("crie o primeiro administrador")
	ErrLogin      = errors.New("nome, senha ou código incorretos")
	nameRe        = regexp.MustCompile(`^[\p{L}\p{N}._-]{2,32}$`)
)

type Role string

const (
	Admin Role = "admin"
	User  Role = "user"
)

type account struct {
	Name    string    `json:"name"`
	Role    Role      `json:"role"`
	QR      bool      `json:"qr"` // pode entrar pelo QR sem senha
	Salt    string    `json:"salt"`
	Hash    string    `json:"hash"`
	Created time.Time `json:"created"`
	Google  string    `json:"google,omitempty"` // sub da conta Google ligada (sem senha)
	Email   string    `json:"email,omitempty"`
	Picture string    `json:"picture,omitempty"` // foto do Google (so o endereco)
	Blocked bool      `json:"blocked,omitempty"`
	Display string    `json:"display,omitempty"` // nome de exibicao escolhido no perfil
	Photo   string    `json:"photo,omitempty"`   // foto escolhida no perfil (so a URL)
}

// Session e o que o cookie representa.
type Session struct {
	User     string    `json:"user"`
	Created  time.Time `json:"created"`
	LastSeen time.Time `json:"lastSeen"`
	Agent    string    `json:"agent"`
}

// UserInfo e a versao publica de uma conta.
type UserInfo struct {
	Name  string `json:"name"`
	Role  Role   `json:"role"`
	QR    bool   `json:"qr"`
	Email string `json:"email,omitempty"` // conta Google
	// Perfil (preenchidos por info()).
	Display  string `json:"display,omitempty"`
	Picture  string `json:"picture,omitempty"`
	Google   bool   `json:"google,omitempty"`   // conta Google ligada
	Password bool   `json:"password,omitempty"` // tem senha (pode desligar o Google)
}

// Pairing e um QR/codigo ativo na tela.
type Pairing struct {
	Secret  string
	Code    string
	Expires time.Time
	tries   int
}

type Store struct {
	path string
	now  func() time.Time
	mu   sync.Mutex
	acc  map[string]*account
	ses  map[string]*Session // chave: sha256 do token
	pair *Pairing
	blk  map[string]string // sub Google bloqueado -> e-mail
	hist []Access
	dev  map[string]*Device // chave: sha256 do token do aparelho
}

// Device e um aparelho lembrado: o QR lido nele volta direto para a mesma conta.
type Device struct {
	User     string    `json:"user"`
	Agent    string    `json:"agent"`
	Created  time.Time `json:"created"`
	LastSeen time.Time `json:"lastSeen"`
}

// DeviceInfo e a versao publica (ID = prefixo do hash, para revogar).
type DeviceInfo struct {
	ID       string    `json:"id"`
	Agent    string    `json:"agent"`
	Created  time.Time `json:"created"`
	LastSeen time.Time `json:"lastSeen"`
}

type fileData struct {
	Users    []*account          `json:"users"`
	Sessions map[string]*Session `json:"sessions"`
	Blocked  map[string]string   `json:"blocked,omitempty"`
	History  []Access            `json:"history,omitempty"`
	Devices  map[string]*Device  `json:"devices,omitempty"`
}

// New carrega (ou cria) o arquivo de usuarios. path vazio = so memoria.
func New(path string, now func() time.Time) (*Store, error) {
	s := &Store{path: path, now: now, acc: map[string]*account{}, ses: map[string]*Session{}, blk: map[string]string{}, dev: map[string]*Device{}}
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
	var d fileData
	if err := json.Unmarshal(b, &d); err != nil {
		// parar aqui deixaria o projetor sem painel nenhum. Volta ao primeiro acesso, que so quem ve
		// a tela consegue concluir, e guarda o arquivo para recuperar na mao
		log.Printf("contas: %s ilegivel (%v); guardado como .corrompido, comecando do primeiro acesso", path, err)
		return s, disk.Aside(path)
	}
	migrated := false
	for _, a := range d.Users {
		s.acc[a.Name] = a
		if a.QR { // o QR virou 2o fator: ninguem mais entra so com ele
			a.QR = false
			migrated = true
			log.Printf("auth: entrar so pelo QR desligado para %q (agora e senha + QR)", a.Name)
		}
	}
	for k, v := range d.Devices {
		if s.now().Sub(v.LastSeen) < DeviceTTL {
			s.dev[k] = v
		}
	}
	s.hist = d.History
	for k, v := range d.Blocked {
		s.blk[k] = v
	}
	for k, v := range d.Sessions {
		if s.now().Sub(v.LastSeen) < SessionTTL {
			s.ses[k] = v
		}
	}
	if migrated {
		if err := s.saveLocked(); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	d := fileData{Sessions: s.ses, Blocked: s.blk, History: s.hist, Devices: s.dev}
	for _, a := range s.acc {
		d.Users = append(d.Users, a)
	}
	b, _ := json.MarshalIndent(d, "", " ")
	return disk.Write(s.path, b)
}

func hashPass(pass, salt string) string {
	k, _ := pbkdf2.Key(sha256.New, pass, []byte(salt), iterations, 32)
	return hex.EncodeToString(k)
}

func randToken(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func tokenKey(tok string) string {
	h := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(h[:])
}

// NeedsSetup: ainda nao ha nenhum usuario.
func (s *Store) NeedsSetup() bool { s.mu.Lock(); defer s.mu.Unlock(); return len(s.acc) == 0 }

// AddUser cria uma conta.
func (s *Store) AddUser(name, pass string, role Role, qr bool) error {
	if !nameRe.MatchString(name) {
		return ErrBadName
	}
	if len([]rune(pass)) < MinPassword {
		return ErrWeakPass
	}
	if role != Admin && role != User {
		return errors.New("papel inválido")
	}
	salt := randToken(16)
	h := hashPass(pass, salt)
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.acc[name]; ok {
		return ErrExists
	}
	s.acc[name] = &account{Name: name, Role: role, QR: false, Salt: salt, Hash: h, Created: s.now()}
	return s.saveLocked()
}

// SetPassword troca a senha e derruba as outras sessoes do usuario (exceto keepToken).
func (s *Store) SetPassword(name, pass, keepToken string) error {
	if len([]rune(pass)) < MinPassword {
		return ErrWeakPass
	}
	salt := randToken(16)
	h := hashPass(pass, salt)
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.acc[name]
	if !ok {
		return ErrNotFound
	}
	a.Salt, a.Hash = salt, h
	keep := tokenKey(keepToken)
	for k, v := range s.ses {
		if v.User == name && k != keep {
			delete(s.ses, k)
		}
	}
	s.dropDevicesLocked(name)
	return s.saveLocked()
}

// Update muda papel e permissao de QR.
func (s *Store) Update(name string, role Role, qr bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.acc[name]
	if !ok {
		return ErrNotFound
	}
	if a.Role == Admin && role != Admin && s.adminsLocked() == 1 {
		return ErrLastAdmin
	}
	if role != Admin && a == s.rootLocked() {
		return ErrRoot
	}
	if role != Admin && role != User {
		return errors.New("papel inválido")
	}
	a.Role, a.QR = role, false
	return s.saveLocked()
}

func (s *Store) adminsLocked() int {
	n := 0
	for _, a := range s.acc {
		if a.Role == Admin {
			n++
		}
	}
	return n
}

// DeleteUser remove a conta e suas sessoes.
func (s *Store) DeleteUser(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.acc[name]
	if !ok {
		return ErrNotFound
	}
	if a.Role == Admin && s.adminsLocked() == 1 {
		return ErrLastAdmin
	}
	if a == s.rootLocked() {
		return ErrRoot // sem isto, outro administrador apagaria o root e herdaria o lugar dele
	}
	delete(s.acc, name)
	s.dropDevicesLocked(name)
	for k, v := range s.ses {
		if v.User == name {
			delete(s.ses, k)
		}
	}
	return s.saveLocked()
}

// Users lista as contas (ordem alfabetica).
func (s *Store) Users() []UserInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]UserInfo, 0, len(s.acc))
	for _, a := range s.acc {
		out = append(out, a.info())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Login confere a senha e abre sessao.
func (s *Store) Login(name, pass, agent string) (string, error) {
	if err := s.Authenticate(name, pass); err != nil {
		return "", err
	}
	return s.newSession(name, agent, "senha")
}

// Authenticate confere a senha (tempo constante) e o bloqueio, sem abrir sessao.
func (s *Store) Authenticate(name, pass string) error {
	s.mu.Lock()
	a, ok := s.acc[name]
	var salt, want string
	var blocked bool
	if ok {
		salt, want, blocked = a.Salt, a.Hash, a.Blocked
	} else {
		salt, want = "x", "" // gasta o mesmo tempo para nao revelar se o usuario existe
	}
	s.mu.Unlock()
	got := hashPass(pass, salt)
	if !ok || subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
		return ErrBadLogin
	}
	if blocked {
		return ErrBlocked
	}
	return nil
}

func (s *Store) newSession(name, agent, method string) (string, error) {
	if len(agent) > 120 {
		agent = agent[:120]
	}
	tok := randToken(32)
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if a := s.acc[name]; a != nil && a.Blocked {
		return "", ErrBlocked
	}
	s.ses[tokenKey(tok)] = &Session{User: name, Created: now, LastSeen: now, Agent: agent}
	s.record(name, agent, method)
	return tok, s.saveLocked()
}

// Check valida o token do cookie e devolve o usuario.
func (s *Store) Check(tok string) (UserInfo, bool) {
	if tok == "" {
		return UserInfo{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	k := tokenKey(tok)
	v, ok := s.ses[k]
	if !ok {
		return UserInfo{}, false
	}
	now := s.now()
	if now.Sub(v.LastSeen) > SessionTTL {
		delete(s.ses, k)
		return UserInfo{}, false
	}
	a, ok := s.acc[v.User]
	if !ok || a.Blocked {
		delete(s.ses, k)
		return UserInfo{}, false
	}
	if now.Sub(v.LastSeen) > time.Hour { // evita gravar a cada requisicao
		v.LastSeen = now
		_ = s.saveLocked()
	}
	return a.info(), true
}

// Logout encerra a sessao.
func (s *Store) Logout(tok string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.ses, tokenKey(tok))
	_ = s.saveLocked()
}

// StartPairing gera um novo QR/codigo (substitui o anterior).
func (s *Store) StartPairing() Pairing {
	n, _ := rand.Int(rand.Reader, big.NewInt(1_000_000))
	p := &Pairing{Secret: randToken(24), Code: fmt.Sprintf("%06d", n.Int64()), Expires: s.now().Add(PairTTL)}
	s.mu.Lock()
	s.pair = p
	s.mu.Unlock()
	return *p
}

// CurrentPairing devolve o QR ativo, se ainda vale por pelo menos min.
func (s *Store) CurrentPairing(min time.Duration) (Pairing, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pair == nil || s.pair.Expires.Sub(s.now()) < min {
		return Pairing{}, false
	}
	return *s.pair, true
}

// PeekPair confere o QR/codigo sem consumir nem gastar tentativa (quem chama limita por IP).
func (s *Store) PeekPair(secret, code string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.pair
	if p == nil || !s.now().Before(p.Expires) {
		return false
	}
	if secret != "" {
		return subtle.ConstantTimeCompare([]byte(secret), []byte(p.Secret)) == 1
	}
	return subtle.ConstantTimeCompare([]byte(code), []byte(p.Code)) == 1
}

// PairingActive diz se ha um QR valido na tela.
func (s *Store) PairingActive() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pair != nil && s.now().Before(s.pair.Expires)
}

// CancelPairing apaga o QR.
func (s *Store) CancelPairing() { s.mu.Lock(); s.pair = nil; s.mu.Unlock() }

// checkPairLocked valida segredo do QR ou codigo digitado. Codigo errado gasta tentativa.
func (s *Store) checkPairLocked(secret, code string) bool {
	p := s.pair
	if p == nil || !s.now().Before(p.Expires) {
		return false
	}
	if secret != "" {
		return subtle.ConstantTimeCompare([]byte(secret), []byte(p.Secret)) == 1
	}
	if subtle.ConstantTimeCompare([]byte(code), []byte(p.Code)) == 1 {
		return true
	}
	p.tries++
	if p.tries >= maxCodeTry {
		s.pair = nil
	}
	return false
}

// CheckPair consome o QR/codigo da tela: e a prova de presenca (2o fator). Codigo errado gasta tentativa.
func (s *Store) CheckPair(secret, code string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.checkPairLocked(secret, code) {
		return false
	}
	s.pair = nil
	return true
}

// ClaimPairing: senha + QR/codigo -> sessao. Sem usuarios (primeiro uso), cria o administrador
// com pass. O QR sozinho nunca abre sessao (#2FA): sempre pede a senha da conta. Qualquer falha
// devolve o mesmo ErrLogin, para nao revelar se a conta existe.
func (s *Store) ClaimPairing(secret, code, name, pass, agent string) (string, error) {
	if s.NeedsSetup() {
		s.mu.Lock()
		ok := s.checkPairLocked(secret, code) // senha fraca nao gasta o QR
		s.mu.Unlock()
		if !ok {
			return "", ErrPairing
		}
		if err := s.AddUser(name, pass, Admin, false); err != nil {
			return "", err
		}
		s.CancelPairing()
		return s.newSession(name, agent, "qr")
	}
	if err := s.Authenticate(name, pass); err != nil {
		if errors.Is(err, ErrBlocked) {
			return "", err
		}
		return "", ErrLogin
	}
	if !s.CheckPair(secret, code) {
		return "", ErrLogin
	}
	return s.newSession(name, agent, "qr")
}

// deviceKey: um aparelho (token no cookie) guarda varias contas, uma entrada por conta.
func deviceKey(tok, name string) string { return tokenKey(tok) + "|" + name }

// RememberDevice lembra a conta neste aparelho (que ja passou pelo QR). tok vazio cria um aparelho novo.
func (s *Store) RememberDevice(tok, name, agent string) (string, error) {
	if len(agent) > 120 {
		agent = agent[:120]
	}
	if tok == "" {
		tok = randToken(32)
	}
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.acc[name] == nil {
		return "", ErrNotFound
	}
	k := deviceKey(tok, name)
	if d := s.dev[k]; d != nil {
		d.LastSeen = now
	} else {
		s.dev[k] = &Device{User: name, Agent: agent, Created: now, LastSeen: now}
	}
	return tok, s.saveLocked()
}

// DeviceHas diz se a conta ja passou pelo QR neste aparelho (nos ultimos 180 dias).
func (s *Store) DeviceHas(tok, name string) bool {
	if tok == "" || name == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	k := deviceKey(tok, name)
	d := s.dev[k]
	if d == nil {
		return false
	}
	if s.now().Sub(d.LastSeen) > DeviceTTL || s.acc[name] == nil {
		delete(s.dev, k)
		return false
	}
	return true
}

// DeviceUsers lista so as contas lembradas neste aparelho ("contas deste aparelho").
func (s *Store) DeviceUsers(tok string) []UserInfo {
	out := []UserInfo{}
	if tok == "" {
		return out
	}
	pre := tokenKey(tok) + "|"
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, d := range s.dev {
		if !strings.HasPrefix(k, pre) {
			continue
		}
		a := s.acc[d.User]
		if a == nil || a.Blocked || s.now().Sub(d.LastSeen) > DeviceTTL {
			continue
		}
		i := a.info()
		out = append(out, UserInfo{Name: i.Name, Display: i.Display, Picture: i.Picture, Google: i.Google, Password: i.Password})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// ForgetOnDevice tira a conta da lista deste aparelho.
func (s *Store) ForgetOnDevice(tok, name string) {
	if tok == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.dev[deviceKey(tok, name)]; ok {
		delete(s.dev, deviceKey(tok, name))
		_ = s.saveLocked()
	}
}

// Devices lista os aparelhos lembrados da conta (mais recente primeiro).
func (s *Store) Devices(name string) []DeviceInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := []DeviceInfo{}
	for k, d := range s.dev {
		if d.User == name {
			out = append(out, DeviceInfo{ID: k[:16], Agent: d.Agent, Created: d.Created, LastSeen: d.LastSeen})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LastSeen.After(out[j].LastSeen) })
	return out
}

// RevokeDevice esquece um aparelho da conta.
func (s *Store) RevokeDevice(name, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, d := range s.dev {
		if d.User == name && len(id) == 16 && k[:16] == id {
			delete(s.dev, k)
			return s.saveLocked()
		}
	}
	return ErrNotFound
}

func (s *Store) dropDevicesLocked(name string) {
	for k, d := range s.dev {
		if d.User == name {
			delete(s.dev, k)
		}
	}
}

// Verify confere a senha sem abrir sessao (ex.: trocar a propria senha).
func (s *Store) Verify(name, pass string) bool {
	s.mu.Lock()
	var salt, want string
	a, ok := s.acc[name]
	if ok {
		salt, want = a.Salt, a.Hash
	}
	s.mu.Unlock()
	if !ok {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(hashPass(pass, salt)), []byte(want)) == 1
}

// GoogleUser devolve a conta ligada a esta conta Google (sub), se houver.
func (s *Store) GoogleUser(sub string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, a := range s.acc {
		if a.Google != "" && a.Google == sub {
			return a.Name, true
		}
	}
	return "", false
}

// GoogleBlocked: esta conta Google foi bloqueada no projetor.
func (s *Store) GoogleBlocked(sub string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.blk[sub]
	return ok
}

// BlockGoogle impede novos pedidos desta conta Google.
func (s *Store) BlockGoogle(sub, email string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.blk[sub] = email
	return s.saveLocked()
}

// AddGoogle cria uma conta sem senha ligada ao Google. Nome vem do e-mail; o primeiro usuario vira admin.
func (s *Store) AddGoogle(sub, email, display string) (string, error) {
	base := strings.ToLower(strings.SplitN(email, "@", 2)[0])
	base = regexp.MustCompile(`[^a-z0-9._-]`).ReplaceAllString(base, "")
	if len(base) < 2 {
		base = "google"
	}
	if len(base) > 28 {
		base = base[:28]
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	name := base
	for i := 2; s.acc[name] != nil; i++ {
		name = fmt.Sprintf("%s%d", base, i)
	}
	role := User
	if len(s.acc) == 0 {
		role = Admin
	}
	s.acc[name] = &account{Name: name, Role: role, Google: sub, Email: email, Created: s.now()}
	return name, s.saveLocked()
}

// SessionFor abre sessao para um usuario ja autenticado por outro meio (Google).
func (s *Store) SessionFor(name, agent string) (string, error) {
	return s.SessionBy(name, agent, "google")
}

// SessionBy abre sessao para um usuario ja conferido, com o metodo que vai no historico.
func (s *Store) SessionBy(name, agent, method string) (string, error) {
	s.mu.Lock()
	_, ok := s.acc[name]
	s.mu.Unlock()
	if !ok {
		return "", ErrBadLogin
	}
	return s.newSession(name, agent, method)
}

// CheckNew confere nome e senha de uma conta nova sem cria-la (autocadastro).
func (s *Store) CheckNew(name, pass string) error {
	if !nameRe.MatchString(name) {
		return ErrBadName
	}
	if len([]rune(pass)) < MinPassword {
		return ErrWeakPass
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.acc[name]; ok {
		return ErrExists
	}
	return nil
}
