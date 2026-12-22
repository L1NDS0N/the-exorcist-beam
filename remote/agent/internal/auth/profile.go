package auth

// Perfil do proprio usuario (nome de exibicao, foto por URL, conta Google ligada).

import (
	"errors"
	"net/url"
	"strings"
	"unicode"
)

const (
	MaxDisplay  = 40
	MaxPhotoURL = 1000
)

var (
	ErrBadDisplay   = errors.New("nome de exibição: até 40 caracteres, sem caracteres de controle")
	ErrBadPhoto     = errors.New("foto: use um endereço https:// de imagem (até 1000 caracteres)")
	ErrGoogleTaken  = errors.New("esta conta Google já está ligada a outro usuário")
	ErrNeedPassword = errors.New("defina uma senha antes de desligar o Google (senão a conta fica sem acesso)")
)

func (a *account) picture() string {
	if a.Photo != "" {
		return a.Photo
	}
	return a.Picture
}

func (a *account) info() UserInfo {
	return UserInfo{Name: a.Name, Role: a.Role, QR: a.QR, Email: a.Email,
		Display: a.Display, Picture: a.picture(), Google: a.Google != "", Password: a.Hash != ""}
}

// Me devolve a conta (com perfil).
func (s *Store) Me(name string) (UserInfo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.acc[name]
	if !ok {
		return UserInfo{}, false
	}
	return a.info(), true
}

// CleanPhoto valida a URL da foto: so https (o navegador de todos vai abrir), sem
// credenciais embutidas. "" = sem foto. O servidor nunca baixa a imagem.
func CleanPhoto(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", nil
	}
	if len(raw) > MaxPhotoURL {
		return "", ErrBadPhoto
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil {
		return "", ErrBadPhoto
	}
	return u.String(), nil
}

// SetProfile troca nome de exibicao e foto (so a URL fica guardada).
func (s *Store) SetProfile(name, display, photo string) error {
	display = strings.TrimSpace(display)
	if len([]rune(display)) > MaxDisplay || strings.ContainsFunc(display, unicode.IsControl) {
		return ErrBadDisplay
	}
	photo, err := CleanPhoto(photo)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.acc[name]
	if !ok {
		return ErrNotFound
	}
	a.Display, a.Photo = display, photo
	return s.saveLocked()
}

// LinkGoogle liga uma conta Google (sub) a um usuario ja logado.
func (s *Store) LinkGoogle(name, sub, email string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.acc[name]
	if !ok {
		return ErrNotFound
	}
	for _, o := range s.acc {
		if o != a && o.Google == sub {
			return ErrGoogleTaken
		}
	}
	a.Google, a.Email = sub, email
	return s.saveLocked()
}

// UnlinkGoogle desliga o Google. Conta sem senha nao pode (ficaria sem acesso).
func (s *Store) UnlinkGoogle(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.acc[name]
	if !ok {
		return ErrNotFound
	}
	if a.Hash == "" {
		return ErrNeedPassword
	}
	a.Google, a.Email, a.Picture = "", "", ""
	return s.saveLocked()
}

// Exists diz se o usuario existe (chat privado so para contas reais).
func (s *Store) Exists(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.acc[name]
	return ok
}

// Person e o que qualquer usuario logado ve dos outros (para iniciar conversa).
type Person struct {
	Name    string `json:"name"`
	Display string `json:"display,omitempty"`
	Picture string `json:"picture,omitempty"`
}

// People lista as contas para o chat, sem dados sensiveis.
func (s *Store) People() []Person {
	out := []Person{}
	for _, u := range s.Users() {
		out = append(out, Person{Name: u.Name, Display: u.Display, Picture: u.Picture})
	}
	return out
}
