package settings

import "path/filepath"

// Dir e a pasta de dados do agente ("" = so memoria, como nos testes).
func (s *Store) Dir() string {
	if s.path == "" {
		return ""
	}
	return filepath.Dir(s.path)
}
