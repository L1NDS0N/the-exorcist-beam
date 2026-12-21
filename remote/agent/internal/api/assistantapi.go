package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/assistant"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/guard"
)

// assistantTools: a lista fechada, para o navegador montar o "tools" do modelo.
func (s *Server) assistantTools(w http.ResponseWriter, r *http.Request) {
	if userFrom(r).Role != auth.Admin {
		http.Error(w, "só administradores", http.StatusForbidden)
		return
	}
	writeJSON(w, assistant.Tools)
}

// assistantTool valida e executa uma ferramenta pedida pelo modelo (via navegador).
// Mutacoes so rodam com "Permitir" na tela do projetor; Negar e o padrao, sem resposta = negado.
func (s *Server) assistantTool(w http.ResponseWriter, r *http.Request) {
	u := userFrom(r)
	if u.Role != auth.Admin {
		http.Error(w, "só administradores", http.StatusForbidden)
		return
	}
	var b struct {
		Name string          `json:"name"`
		Args json.RawMessage `json:"args"`
	}
	if !readJSON(w, r, &b) {
		return
	}
	c, err := assistant.Validate(b.Name, b.Args)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if c.Tool.Mutating {
		if s.Ask == nil {
			writeJSON(w, map[string]any{"ok": false, "denied": true, "error": "confirmação no projetor indisponível"})
			return
		}
		id := make([]byte, 6)
		rand.Read(id)
		ctx, cancel := context.WithTimeout(r.Context(), 75*time.Second)
		res, err := s.Ask(ctx, guard.Alert{
			ID:      "ia" + hex.EncodeToString(id),
			Title:   "O assistente de IA quer:",
			Message: c.Describe() + "\nMotivo: " + c.Reason + "\nPedido por: " + u.Name + " (painel)",
			Buttons: []string{"Negar", "Permitir"}, TTL: 60,
		}, nil)
		cancel()
		if err != nil || res.Button != 1 {
			writeJSON(w, map[string]any{"ok": false, "denied": true, "error": "negado na tela do projetor (ou sem resposta)"})
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	out, err := assistant.Exec(ctx, assistant.Deps{Run: assistant.Runner(s.run(r)), Proc: s.Proc, Sys: s.Sys}, c)
	if err != nil {
		writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, map[string]any{"ok": true, "data": out})
}
