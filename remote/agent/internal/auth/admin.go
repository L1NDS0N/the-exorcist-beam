package auth

// Administracao pelo app do projetor (issue #37): sessoes, bloqueio, historico e conta root.

import (
	"crypto/rand"
	"errors"
	"math/big"
	"sort"
	"time"
)

var ErrBlocked = errors.New("usuário bloqueado")

const historyMax = 100

// Access e uma entrada do historico de acessos.
type Access struct {
	User   string    `json:"user"`
	Time   time.Time `json:"time"`
	Agent  string    `json:"agent"`
	Method string    `json:"method"` // senha, qr, google
}

// SessionInfo e uma sessao aberta, sem o token (ID = inicio do hash).
type SessionInfo struct {
	ID       string    `json:"id"`
	User     string    `json:"user"`
	Created  time.Time `json:"created"`
	LastSeen time.Time `json:"lastSeen"`
	Agent    string    `json:"agent"`
}

// AdminUser e a visao do app do projetor sobre uma conta.
type AdminUser struct {
	UserInfo
	Blocked  bool      `json:"blocked"`
	Root     bool      `json:"root"`
	Sessions int       `json:"sessions"`
	Created  time.Time `json:"created"`
}

// rootLocked: o root e o administrador mais antigo (o criado no primeiro acesso).
func (s *Store) rootLocked() *account {
	var r *account
	for _, a := range s.acc {
		if a.Role == Admin && (r == nil || a.Created.Before(r.Created) || (a.Created.Equal(r.Created) && a.Name < r.Name)) {
			r = a
		}
	}
	return r
}

// Root devolve o nome da conta root ("" sem usuarios).
func (s *Store) Root() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r := s.rootLocked(); r != nil {
		return r.Name
	}
	return ""
}

func (s *Store) record(name, agent, method string) {
	if len(agent) > 120 {
		agent = agent[:120]
	}
	s.hist = append(s.hist, Access{User: name, Time: s.now(), Agent: agent, Method: method})
	if len(s.hist) > historyMax {
		s.hist = s.hist[len(s.hist)-historyMax:]
	}
}

// History devolve os ultimos acessos, do mais recente ao mais antigo.
func (s *Store) History() []Access {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Access, len(s.hist))
	for i, h := range s.hist {
		out[len(s.hist)-1-i] = h
	}
	return out
}

// AdminUsers lista as contas com bloqueio, root e numero de sessoes.
func (s *Store) AdminUsers() []AdminUser {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := map[string]int{}
	for _, v := range s.ses {
		n[v.User]++
	}
	r := s.rootLocked()
	out := make([]AdminUser, 0, len(s.acc))
	for _, a := range s.acc {
		out = append(out, AdminUser{UserInfo: a.info(),
			Blocked: a.Blocked, Root: a == r, Sessions: n[a.Name], Created: a.Created})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Sessions lista as sessoes abertas (mais recentes primeiro).
func (s *Store) Sessions() []SessionInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]SessionInfo, 0, len(s.ses))
	for k, v := range s.ses {
		out = append(out, SessionInfo{ID: k[:12], User: v.User, Created: v.Created, LastSeen: v.LastSeen, Agent: v.Agent})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].LastSeen.After(out[j].LastSeen) })
	return out
}

// RevokeSession encerra uma sessao pelo ID de Sessions.
func (s *Store) RevokeSession(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k := range s.ses {
		if len(id) == 12 && k[:12] == id {
			delete(s.ses, k)
			return s.saveLocked()
		}
	}
	return ErrNotFound
}

// RevokeUser encerra todas as sessoes de um usuario (desconectar).
func (s *Store) RevokeUser(name string) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.acc[name]; !ok {
		return 0, ErrNotFound
	}
	n := 0
	for k, v := range s.ses {
		if v.User == name {
			delete(s.ses, k)
			n++
		}
	}
	return n, s.saveLocked()
}

// RevokeAll encerra todas as sessoes de todos.
func (s *Store) RevokeAll() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := len(s.ses)
	s.ses = map[string]*Session{}
	_ = s.saveLocked()
	return n
}

// SetBlocked bloqueia (e desconecta) ou desbloqueia um usuario. O root nao pode ser bloqueado.
func (s *Store) SetBlocked(name string, v bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.acc[name]
	if !ok {
		return ErrNotFound
	}
	if v && a == s.rootLocked() {
		return errors.New("o root não pode ser bloqueado")
	}
	a.Blocked = v
	if v {
		for k, x := range s.ses {
			if x.User == name {
				delete(s.ses, k)
			}
		}
	}
	return s.saveLocked()
}

// IsBlocked: a conta existe e esta bloqueada.
func (s *Store) IsBlocked(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.acc[name]
	return a != nil && a.Blocked
}

// SetRootPassword troca a senha do root e encerra as sessoes dele.
func (s *Store) SetRootPassword(pass string) (string, error) {
	name := s.Root()
	if name == "" {
		return "", ErrNeedsSetup
	}
	return name, s.SetPassword(name, pass, "")
}

const passChars = "abcdefghjkmnpqrstuvwxyzABCDEFGHJKMNPQRSTUVWXYZ23456789"

// RandomPassword gera uma senha legivel (sem 0/O, 1/l/I).
func RandomPassword(n int) string {
	b := make([]byte, n)
	for i := range b {
		x, _ := rand.Int(rand.Reader, big.NewInt(int64(len(passChars))))
		b[i] = passChars[x.Int64()]
	}
	return string(b)
}

// RegenerateRoot da ao root uma senha aleatoria nova (devolvida uma unica vez).
func (s *Store) RegenerateRoot() (name, pass string, err error) {
	pass = RandomPassword(12)
	name, err = s.SetRootPassword(pass)
	return name, pass, err
}
