package api

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/tlsx"
)

const (
	cookieName = "hy300_s"
	// Com o HTTPS desligado o cookie tem outro nome: o navegador nao deixa uma pagina http
	// substituir o cookie Secure que ficou de quando o HTTPS estava ligado.
	plainCookie = "hy300_sp"
)

type ctxKey struct{}

// hits guarda os horarios recentes de cada chave (IP, conta), com um total maximo de chaves.
type hits map[string][]time.Time

const maxHits = 2048

// prune tira os horarios vencidos e as chaves que ficaram vazias.
func (h hits) prune(now time.Time, window time.Duration) {
	for k, ts := range h {
		ts = slices.DeleteFunc(ts, func(t time.Time) bool { return now.Sub(t) >= window })
		if len(ts) == 0 {
			delete(h, k)
		} else {
			h[k] = ts
		}
	}
}

// room diz se a chave cabe. Cheio, sai a mais antiga que ainda nao chegou ao limite; quem ja esta
// bloqueado fica, e se so restar bloqueado a chave nova nao entra.
func (h hits) room(key string, now time.Time, window time.Duration, limit int) bool {
	if _, ok := h[key]; ok || len(h) < maxHits {
		return true
	}
	h.prune(now, window)
	if len(h) < maxHits {
		return true
	}
	old := ""
	var at time.Time
	for k, ts := range h {
		if last := ts[len(ts)-1]; len(ts) < limit && (old == "" || last.Before(at)) {
			old, at = k, last
		}
	}
	if old == "" {
		return false
	}
	delete(h, old)
	return true
}

const (
	failWindow = 5 * time.Minute
	failLimit  = 5
)

// limiter: falhas de login por IP (5 por 5 min) e intervalo minimo entre QRs.
type limiter struct {
	mu       sync.Mutex
	fails    hits
	swept    time.Time // ultima limpeza das chaves vencidas
	lastPair time.Time
}

func (l *limiter) blocked(ip string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now.Sub(l.swept) >= time.Minute {
		l.swept = now
		l.fails.prune(now, failWindow)
	}
	keep := l.fails[ip][:0]
	for _, t := range l.fails[ip] {
		if now.Sub(t) < failWindow {
			keep = append(keep, t)
		}
	}
	if len(keep) == 0 {
		delete(l.fails, ip) // nao guarda para sempre cada IP que ja errou
	} else {
		l.fails[ip] = keep
	}
	return len(keep) >= failLimit
}

// attempt reserva a tentativa antes de conferir a senha (~0,3 s no RK3326). Contando so depois do
// erro, dezenas de pedidos ao mesmo tempo passariam todos pelo limite. Senha certa: devolva com ok.
func (l *limiter) attempt(ip string, now time.Time) bool {
	if l.blocked(ip, now) {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.fails[ip]) >= failLimit || !l.fails.room(ip, now, failWindow, failLimit) {
		return false
	}
	l.fails[ip] = append(l.fails[ip], now)
	return true
}

func (l *limiter) ok(ip string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if i := slices.IndexFunc(l.fails[ip], now.Equal); i >= 0 {
		if l.fails[ip] = slices.Delete(l.fails[ip], i, i+1); len(l.fails[ip]) == 0 {
			delete(l.fails, ip)
		}
	}
}

func (l *limiter) reset(key string) {
	l.mu.Lock()
	delete(l.fails, key)
	l.mu.Unlock()
}

func (l *limiter) fail(ip string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.fails.room(ip, now, failWindow, failLimit) {
		l.fails[ip] = append(l.fails[ip], now)
	}
}

func clientIP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

// pinQuery leva no QR a impressao do certificado: quem leu da tela ja sabe qual e o projetor certo.
// 128 bits bastam e deixam o QR legivel de longe; o navegador ignora.
func (s *Server) pinQuery() string {
	if !s.TLS || len(s.CertPin) < 32 {
		return ""
	}
	return "?pin=" + s.CertPin[:32]
}

func userFrom(r *http.Request) auth.UserInfo {
	u, _ := r.Context().Value(ctxKey{}).(auth.UserInfo)
	return u
}

// guard exige sessao em /api/* (exceto health e auth) e admin em /api/users.
// Tambem barra requisicoes de escrita vindas de outra origem (CSRF).
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if o := r.Header.Get("Origin"); o != "" {
				if u, err := url.Parse(o); err != nil || u.Host != r.Host {
					http.Error(w, "origem não permitida", http.StatusForbidden)
					return
				}
			}
		}
		if !strings.HasPrefix(p, "/api/") || p == "/api/health" || strings.HasPrefix(p, "/api/auth/") || strings.HasPrefix(p, "/api/debug/") || strings.HasPrefix(p, guestPrefix) {
			next.ServeHTTP(w, r)
			return
		}
		u, ok := s.Auth.Check(s.token(r))
		if !ok {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write([]byte(`{"error":"login necessário"}`))
			return
		}
		s.panelSeen.Store(s.Now().UnixMilli())
		// o historico consulta sozinho de minuto em minuto: isso nao e "usar" o projetor
		if !strings.HasPrefix(p, "/api/telemetry") {
			if a := s.active.Load(); a == nil || a.name != u.Name || s.Now().Unix() != a.at {
				s.active.Store(&activeUser{name: u.Name, at: s.Now().Unix()})
			}
		}
		if s.Cert != nil && !s.serverCfg().DuckDNSOff {
			d := s.Config.Get().DuckDNS
			s.Cert.Kick(d.Domain, d.Token, false)
		}
		if adminRoute(r.Method, p) && u.Role != auth.Admin {
			http.Error(w, "só administradores", http.StatusForbidden)
			return
		}
		if s.readOnlyBlocks(r, u) {
			http.Error(w, readOnlyMsg, http.StatusForbidden)
			return
		}
		if s.guestBlocks(r, u) {
			http.Error(w, guestMsg, http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, u)))
	})
}

// stillAllowed confere de novo, nas conexoes longas, se quem abriu ainda pode estar ali: sair da
// conta, ser bloqueado ou desconectado no projetor corta tambem a tela, a fala e o espelho.
func (s *Server) stillAllowed(r *http.Request) func() bool {
	tok := s.token(r)
	return func() bool {
		u, ok := s.Auth.Check(tok)
		return ok && !s.readOnlyBlocks(r, u) && !s.guestBlocks(r, u)
	}
}

func (s *Server) authRoutes(m *http.ServeMux) {
	m.HandleFunc("GET /api/auth/me", s.me)
	m.HandleFunc("POST /api/auth/login", s.login)
	m.HandleFunc("GET /api/auth/login/{id}", s.loginStatus)
	m.HandleFunc("POST /api/auth/logout", s.logout)
	m.HandleFunc("POST /api/auth/pair/start", s.pairStart)
	m.HandleFunc("GET /api/auth/device", s.deviceAccounts)
	m.HandleFunc("DELETE /api/auth/device/{name}", s.forgetDevice)
	m.HandleFunc("POST /api/auth/pair/claim", s.pairClaim)
	m.HandleFunc("POST /api/auth/phone/claim", s.phoneClaim)
	if s.Google != nil && s.Ask != nil {
		m.HandleFunc("POST /api/auth/google/start", s.googleStart)
		m.HandleFunc("GET /api/auth/google/{id}", s.googleStatus)
		m.HandleFunc("POST /api/auth/google/{id}/pair", s.googlePair)
	}
	m.HandleFunc("GET /api/users", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.Auth.Users()) })
	m.HandleFunc("POST /api/users", s.addUser)
	m.HandleFunc("PATCH /api/users/{name}", s.updateUser)
	m.HandleFunc("DELETE /api/users/{name}", s.deleteUser)
	m.HandleFunc("POST /api/me/password", s.changePassword)
	m.HandleFunc("GET /api/me/devices", s.myDevices)
	m.HandleFunc("DELETE /api/me/devices/{id}", s.revokeDevice)
}

// token le a sessao do cookie do modo atual (HTTPS ou nao).
func (s *Server) token(r *http.Request) string {
	if !s.TLS {
		if c, _ := r.Cookie(plainCookie); c != nil {
			return c.Value
		}
	}
	if c, _ := r.Cookie(cookieName); c != nil {
		return c.Value // sem HTTPS: sessao aberta antes de existir o plainCookie
	}
	return ""
}

func (s *Server) setCookie(w http.ResponseWriter, tok string, maxAge int) {
	name := cookieName
	if !s.TLS {
		name = plainCookie
	}
	http.SetCookie(w, &http.Cookie{Name: name, Value: tok, Path: "/", MaxAge: maxAge, HttpOnly: true, Secure: s.TLS, SameSite: http.SameSiteStrictMode})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	if u, ok := s.Auth.Check(s.token(r)); ok {
		writeJSON(w, map[string]any{"user": u, "guest": s.guestLimited(u), "talk": s.canTalk(u)})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	writeJSONBody(w, map[string]any{"setup": s.Auth.NeedsSetup(), "pairing": s.Auth.PairingActive(), "google": s.Google != nil && s.Ask != nil, "signup": s.signupEnabled()})
}

// login: nome + senha, depois a prova de presenca (QR ou codigo da tela do projetor). Os dois
// fatores podem vir juntos (QR lido antes) ou em duas idas: sem o QR, e se este aparelho ainda nao
// conhece a conta, responde 428 e o painel pede o codigo. Erros nunca dizem se a conta existe.
func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var b pairBody
	if !readJSON(w, r, &b) {
		return
	}
	s.passLogin(w, r, b)
}

func (s *Server) passLogin(w http.ResponseWriter, r *http.Request, b pairBody) {
	ip, now := clientIP(r), s.Now()
	acct := "conta:" + strings.ToLower(b.Name[:min(len(b.Name), 64)]) // nome valido tem no maximo 32
	if !s.lim.attempt(ip, now) {
		http.Error(w, "muitas tentativas; aguarde alguns minutos", http.StatusTooManyRequests)
		return
	}
	hasPair := b.Secret != "" || b.Code != ""
	// O limite por conta segura quem tenta a senha de varios IPs, mas nao pode trancar o dono: aparelho
	// ja lembrado passa, e os outros passam com o codigo que esta na tela (sem conferir a senha antes).
	counted := s.lim.attempt(acct, now)
	passed := func() { // senha certa: devolve so o que esta tentativa reservou
		s.lim.ok(ip, now)
		if counted {
			s.lim.ok(acct, now)
		}
	}
	if !counted && !s.Auth.DeviceHas(s.deviceToken(r), b.Name) {
		log.Printf("auth: conta=%q com muitas tentativas ip=%s", b.Name, ip)
		if !hasPair {
			s.lim.ok(ip, now)
			needPair(w)
			return
		}
		if !s.Auth.PeekPair(b.Secret, b.Code) {
			http.Error(w, auth.ErrLogin.Error(), http.StatusUnauthorized)
			return
		}
	}
	if s.Auth.NeedsSetup() { // primeiro uso: so quem ve a tela cria o administrador
		tok, err := s.Auth.ClaimPairing(b.Secret, b.Code, b.Name, b.Password, r.UserAgent())
		if err != nil {
			code := http.StatusBadRequest
			if errors.Is(err, auth.ErrPairing) {
				code = http.StatusUnauthorized
			}
			http.Error(w, err.Error(), code)
			return
		}
		passed()
		s.loggedIn(w, r, tok, "primeiro acesso")
		return
	}
	if err := s.Auth.Authenticate(b.Name, b.Password); err != nil {
		log.Printf("auth: senha recusada conta=%q ip=%s", b.Name, ip)
		if errors.Is(err, auth.ErrBlocked) {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		http.Error(w, auth.ErrLogin.Error(), http.StatusUnauthorized)
		return
	}
	if hasPair {
		if !s.Auth.CheckPair(b.Secret, b.Code) {
			log.Printf("auth: senha certa, codigo do projetor errado conta=%q ip=%s", b.Name, ip)
			http.Error(w, auth.ErrLogin.Error(), http.StatusUnauthorized)
			return
		}
		passed()
		s.hidePairing()
		tok, err := s.Auth.SessionBy(b.Name, r.UserAgent(), "qr")
		if err != nil {
			http.Error(w, auth.ErrLogin.Error(), http.StatusUnauthorized)
			return
		}
		s.loggedIn(w, r, tok, "senha + QR")
		return
	}
	passed()
	if !s.Auth.DeviceHas(s.deviceToken(r), b.Name) { // aparelho novo para esta conta: falta o QR
		needPair(w)
		return
	}
	if s.needsApproval() {
		s.loginAsk(w, r, b.Name)
		return
	}
	tok, err := s.Auth.SessionBy(b.Name, r.UserAgent(), "senha")
	if err != nil {
		http.Error(w, auth.ErrLogin.Error(), http.StatusUnauthorized)
		return
	}
	s.loggedIn(w, r, tok, "senha (aparelho lembrado)")
}

// needPair pede ao painel o QR ou codigo do projetor.
func needPair(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusPreconditionRequired)
	writeJSONBody(w, map[string]string{"need": "pair"})
}

// loggedIn grava a sessao, lembra a conta neste aparelho e registra no log de auditoria.
func (s *Server) loggedIn(w http.ResponseWriter, r *http.Request, tok, how string) {
	u, _ := s.Auth.Check(tok)
	log.Printf("auth: login conta=%q papel=%s via=%s ip=%s aparelho=%q", u.Name, u.Role, how, clientIP(r), r.UserAgent())
	s.lim.reset("qr:" + clientIP(r))
	s.setCookie(w, tok, int(auth.SessionTTL.Seconds()))
	s.remember(w, r, u.Name)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	s.Auth.Logout(s.token(r))
	s.setCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

// pairStart mostra QR e codigo na tela do projetor (acende a luz se preciso). Quem pede ainda nao tem
// sessao: o codigo valido e mantido (nao da para troca-lo enquanto alguem digita) e cada IP tem um limite.
func (s *Server) pairStart(w http.ResponseWriter, r *http.Request) {
	now := s.Now()
	if s.PairEvery > 0 && !s.lim.attempt("qr:"+clientIP(r), now) {
		http.Error(w, "muitos pedidos de código; aguarde alguns minutos", http.StatusTooManyRequests)
		return
	}
	p, active := s.Auth.CurrentPairing(30 * time.Second)
	s.lim.mu.Lock()
	tooSoon := now.Sub(s.lim.lastPair) < s.PairEvery
	if !tooSoon {
		s.lim.lastPair = now
	}
	s.lim.mu.Unlock()
	if tooSoon {
		if active { // acabou de aparecer na tela
			writeJSON(w, map[string]any{"expiresAt": p.Expires})
			return
		}
		http.Error(w, "aguarde alguns segundos", http.StatusTooManyRequests)
		return
	}
	if !active {
		p = s.Auth.StartPairing()
	}
	scheme := "http://"
	if s.TLS {
		scheme = "https://"
	}
	host := s.qrHost(r.Host, tlsx.LocalIPs())
	link := scheme + host + "/" + s.pinQuery() + "#pair=" + p.Secret
	rows, err := qrRows(link)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	_ = s.Input.Key(ctx, "wakeup")
	err = s.showPairQR(ctx, "--es", "qr", rows, "--es", "code", p.Code,
		"--es", "host", host, "--ei", "ttl", strconv.Itoa(int(p.Expires.Sub(now).Seconds())))
	if err != nil {
		http.Error(w, "não deu para mostrar o QR no projetor (o app The Exorcist Beam está instalado?)", http.StatusBadGateway)
		return
	}
	writeJSON(w, map[string]any{"expiresAt": p.Expires})
}

// PairService desenha o QR numa sobreposicao (sem trocar de activity: o firmware do HY300 mata o
// app em primeiro plano quando outra activity assume a tela). PairActivity so para APKs antigos.
const (
	PairService  = "io.hy300.painel/.PairService"
	PairActivity = "io.hy300.painel/.PairActivity"
)

// showPairQR abre o QR no overlay; se o APK ainda nao tem o PairService, cai para a PairActivity.
func (s *Server) showPairQR(ctx context.Context, extras ...string) error {
	out, err := s.Runner.Run(ctx, "am", append([]string{"start-foreground-service", "-n", PairService}, extras...)...)
	if err == nil && !strings.Contains(string(out), "Error") {
		return nil
	}
	_, err = s.Runner.Run(ctx, "am", append([]string{"start", "-n", PairActivity}, extras...)...)
	return err
}

// qrHost e o endereco que vai no QR mostrado na tela. O Host vem de quem pediu, sem login: com um
// inventado, o projetor mostraria um QR legitimo apontando para o site de outra pessoa, que ficaria
// com o segredo de quem lesse. So valem os enderecos do proprio projetor; o resto vira o IP da rede.
func (s *Server) qrHost(host string, ips []net.IP) string {
	h, _, err := net.SplitHostPort(host)
	if err != nil {
		h = host
	}
	h = strings.ToLower(h)
	ip := net.ParseIP(h)
	if h == "localhost" || h == mdnsHost || ip != nil && (ip.IsLoopback() || slices.ContainsFunc(ips, ip.Equal)) {
		return host
	}
	a, _ := s.access(ips)
	if h == a.Host { // DuckDNS ligado
		return host
	}
	if len(ips) == 0 {
		return net.JoinHostPort(a.Host, a.Port)
	}
	return net.JoinHostPort(ips[0].String(), a.Port)
}

// mdnsHost e o nome anunciado na rede local (ver mdns.Info em main.go).
const mdnsHost = "hy300.local"

func (s *Server) hidePairing() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// so o servico: "am start" na activity para fechar abriria uma tela por cima do app da frente
	_, _ = s.Runner.Run(ctx, "am", "start-foreground-service", "-n", PairService, "--ez", "close", "true")
}

type pairBody struct {
	Secret, Code, Name, Password string
}

// pairClaim: mesmo login, com o QR/codigo junto (e o primeiro acesso, que cria o administrador).
func (s *Server) pairClaim(w http.ResponseWriter, r *http.Request) {
	var b pairBody
	if !readJSON(w, r, &b) {
		return
	}
	if b.Secret == "" && b.Code == "" {
		http.Error(w, auth.ErrLogin.Error(), http.StatusUnauthorized)
		return
	}
	s.passLogin(w, r, b)
}

// deviceAccounts: so as contas que ja passaram pelo QR neste aparelho (nunca as outras).
func (s *Server) deviceAccounts(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.Auth.DeviceUsers(s.deviceToken(r)))
}

// forgetDevice: "Esquecer neste aparelho" na tela de entrada.
func (s *Server) forgetDevice(w http.ResponseWriter, r *http.Request) {
	s.Auth.ForgetOnDevice(s.deviceToken(r), r.PathValue("name"))
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) addUser(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Name, Password string
		Role           auth.Role
		QR             bool
	}
	if !readJSON(w, r, &b) {
		return
	}
	if err := s.Auth.AddUser(b.Name, b.Password, b.Role, b.QR); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Role auth.Role
		QR   bool
	}
	if !readJSON(w, r, &b) {
		return
	}
	if err := s.Auth.Update(r.PathValue("name"), b.Role, b.QR); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) {
	if err := s.Auth.DeleteUser(r.PathValue("name")); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.forgetUser(r.PathValue("name"))
	w.WriteHeader(http.StatusNoContent)
}

// forgetUser: uma conta nova com o mesmo nome nao herda as conversas privadas, e os
// aparelhos da conta apagada param de receber notificacoes.
func (s *Server) forgetUser(name string) {
	s.Hub.Forget(name)
	if s.Push != nil {
		s.Push.Subs.RemoveUser(name)
	}
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	var b struct{ Current, Password string }
	if !readJSON(w, r, &b) {
		return
	}
	u, ip, now := userFrom(r), clientIP(r), s.Now()
	if !s.lim.attempt(ip, now) {
		http.Error(w, "muitas tentativas; aguarde alguns minutos", http.StatusTooManyRequests)
		return
	}
	if !s.Auth.Verify(u.Name, b.Current) {
		http.Error(w, "senha atual incorreta", http.StatusUnauthorized)
		return
	}
	s.lim.ok(ip, now)
	if err := s.Auth.SetPassword(u.Name, b.Password, s.token(r)); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.appr.drop(u.Name)
	w.WriteHeader(http.StatusNoContent)
}

// deviceCookie: "lembrar este aparelho". O QR lido aqui volta direto para a mesma conta.
const deviceCookie = "hy300_d"

func (s *Server) deviceName() string {
	if s.TLS {
		return deviceCookie
	}
	return deviceCookie + "p" // mesmo motivo do plainCookie
}

func (s *Server) deviceToken(r *http.Request) string {
	if c, _ := r.Cookie(s.deviceName()); c != nil {
		return c.Value
	}
	return ""
}

// remember junta a conta que acabou de passar pelos dois fatores as contas deste aparelho.
// Sair da conta nao esquece: a lista serve para trocar de conta sem refazer o QR.
func (s *Server) remember(w http.ResponseWriter, r *http.Request, name string) {
	tok, err := s.Auth.RememberDevice(s.deviceToken(r), name, r.UserAgent())
	if err != nil {
		return
	}
	http.SetCookie(w, &http.Cookie{Name: s.deviceName(), Value: tok, Path: "/api/auth/", MaxAge: int(auth.DeviceTTL.Seconds()), HttpOnly: true, Secure: s.TLS, SameSite: http.SameSiteStrictMode})
}

func (s *Server) myDevices(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.Auth.Devices(userFrom(r).Name))
}

func (s *Server) revokeDevice(w http.ResponseWriter, r *http.Request) {
	if err := s.Auth.RevokeDevice(userFrom(r).Name, r.PathValue("id")); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
