package auth

import (
	"net/url"
	"strings"
)

// SetPicture guarda o endereco da foto do Google. So aceita os servidores de foto
// do Google, porque o navegador de todos os usuarios vai abrir esse endereco.
func (s *Store) SetPicture(name, pic string) error {
	u, err := url.Parse(pic)
	if err != nil || u.Scheme != "https" || !strings.HasSuffix(u.Host, ".googleusercontent.com") {
		pic = ""
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.acc[name]
	if !ok {
		return ErrNotFound
	}
	if a.Picture == pic {
		return nil
	}
	a.Picture = pic
	return s.saveLocked()
}

// Picture devolve o endereco da foto ("" = sem foto).
func (s *Store) Picture(name string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if a, ok := s.acc[name]; ok {
		return a.picture()
	}
	return ""
}
