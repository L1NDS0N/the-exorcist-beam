package api

import "strings"

// adminRoute diz se a rota e so para administradores. O guard confere aqui, antes de chegar ao
// handler, para que nenhuma tela de gerencia dependa so de esconder o botao no painel.
// Usuario comum fica com: controle, apps (abrir), espelho/midia, jogos, chat, a propria conta,
// leitura das configuracoes publicas e o resumo /api/summary.
func adminRoute(method, p string) bool {
	for _, pre := range adminPrefixes {
		if strings.HasPrefix(p, pre) {
			return true
		}
	}
	switch {
	case p == "/api/procs", // lista de processos (Monitor completo)
		p == "/api/logs", p == "/api/logs/clear", // logs do agente
		p == "/api/apps/manage", p == "/api/apps/upload", // gerenciar e instalar apps
		strings.HasPrefix(p, "/api/apps/") && (strings.HasSuffix(p, "/do") || strings.HasSuffix(p, "/version")),
		p == "/api/exorcism",
		p == "/api/cert", p == "/api/cert/renew", // DuckDNS / HTTPS
		p == "/api/settings" && method != "GET", // configuracoes: todos leem, so admin altera
		p == "/api/audio" && method != "GET": // perfil de som
		return true
	}
	return false
}

var adminPrefixes = []string{"/api/users", "/api/admin/", "/api/telemetry", "/api/store/", "/api/assistant/"}
