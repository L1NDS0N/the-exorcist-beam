// Package api expoe o agente por HTTP e serve o painel web.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/cast"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/devlogs"
	"io"
	"io/fs"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/acmex"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/adbwifi"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/apps"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/blobs"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/device"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/games"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/sounds"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/hub"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/input"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/license"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/logbuf"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/media"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/metrics"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/mirror"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/preview"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/schedule"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/settings"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/telemetry"
)

// Server reune as dependencias. Todas sao injetaveis para testes.
type Server struct {
	Version   string
	Addr      string // endereco de escuta do painel (flag -addr), para a tela inicial do APK
	Sys       fs.FS  // /sys
	Proc      fs.FS  // /proc
	Runner    device.Runner
	launchMu  sync.Mutex
	launchers map[string]string // pacote -> atividade inicial (resolvida uma vez)
	Input     *input.Injector
	Mouse     *input.Mouse
	Auth      *auth.Store
	Mirror    *mirror.Hub
	Config    *settings.Store
	Apps      *apps.Catalog
	Cert      *acmex.Manager
	blobs     blobs.Store // midia mandada do aparelho, so na RAM (#113)
	LocalAddr string      // servidor so-local, de onde o APK busca
	CertPin   string      // SHA-256 (hex) do certificado autoassinado: o WebView do telao so confia nele
	Google    GoogleAuth  // login com Google (fluxo de dispositivo); nil = desligado
	Ask       Asker       // confirmacao na tela do projetor
	Popup     PopupFunc   // mensagem na tela (#57); nil = desligado
	popup     popupState
	HTTP      *http.Client // saida para a internet (foto do Google)
	gflows    googleFlows
	appr      approvals               // logins esperando o Autorizar no projetor
	signup    signups                 // autocadastro confirmado no projetor (#69)
	Dismiss   func(id string)         // fecha um aviso aberto no projetor; nil = deixa expirar
	Toast     func(title, msg string) // aviso rapido na tela sem roubar o foco; nil = desligado
	avail     *UpdateInfo             // versao nova achada pela verificacao automatica
	Logs      *logbuf.Buffer          // ultimas linhas do log do agente
	Update    Updater                 // atualizacao pela release do GitHub
	Auto      *AutoUpdate             // instalar sozinho com o projetor parado; nil = so avisa
	Store     Store                   // loja F-Droid; nil = desligada
	TmpDir    string                  // onde gravar APKs antes do pm install
	fcache    findCache
	uploading sync.Mutex // instalacao de APK enviado em andamento
	Push      *Push      // notificacoes Web Push; nil = desligado
	Cast      *cast.Caster
	Sleep     func(context.Context) error // "apagar a luz" (tela preta); nil = tecla SLEEP
	share     shareRelay
	talk      talkRelay
	phone     phoneTickets
	AdbMirror *adbwifi.Manager // espelho por ADB sem fio (#7); nil = desligado
	Usage     *apps.Usage
	Hub       *hub.Hub       // quem esta online e chat; nil = criado no Handler
	WSTiming  hub.Timing     // sinal de vida do WebSocket; zero = padrao
	Games     *games.Manager // salas de jogos; nil = criado no Handler
	Sounds    *sounds.Finder // sons de meme do MyInstants (#68); nil = criado no Handler
	roomLim   limiter        // codigos de sala errados, por IP
	// TLS: servido por HTTPS (cookie Secure, link do QR em https)
	TLS bool
	// Resolucao da tela do projetor, para toques vindos do espelho.
	ScreenW, ScreenH int
	Sched            *schedule.Scheduler
	Telemetry        *telemetry.Buffer // lote de telemetria; nil = desligada
	Web              fs.FS             // painel compilado
	Now              func() time.Time
	Capture          func(ctx context.Context) ([]byte, error)                        // saida crua do screencap
	DevLogs          *devlogs.Store                                                   // logs do aparelho (tamanho/apagar); nil = desligado
	Logcat           func(ctx context.Context, args ...string) (io.ReadCloser, error) // logcat ao vivo; nil = desligado
	Debug            func() []string                                                  // so no modo simulado
	License          *license.Store                                                   // licenca de apoiador (#16); nil = sem loja configurada
	DebugPurchase    func() license.Purchase                                          // compra simulada; so no modo simulado
	Started          time.Time                                                        // inicio do agente (tempo ligado)
	Exit             func()                                                           // desligar o agente; nil = os.Exit(0)
	LocalPeer        func(*http.Request) bool                                         // so o APK em /admin; nil = sem conferencia

	// MinPreviewEvery protege o aparelho: prints mais frequentes reaproveitam o ultimo.
	MinPreviewEvery time.Duration
	// KillWait: espera entre SIGTERM e SIGKILL; 0 = 2 s.
	KillWait time.Duration
	// PairEvery e o intervalo minimo entre QRs na tela (anti-spam). 0 = sem limite (simulado).
	PairEvery time.Duration

	logViewers atomic.Int32 // telas de logs abertas
	lim        limiter
	active     atomic.Pointer[activeUser] // quem usou o painel por ultimo (telemetria #14)
	panelSeen  atomic.Int64               // unix ms do ultimo acesso autenticado ao painel
	cpu        metrics.CPU
	cores      metrics.Cores
	pss        metrics.PSS
	mu         sync.Mutex
	npMu       sync.Mutex // leitura de "tocando agora" em curso + campos abaixo
	npAt       time.Time
	np         media.NowPlaying
	shotMu     sync.Mutex // print em curso + campos abaixo
	lastShot   time.Time
	lastW      int
	lastFrame  preview.Frame
}

// Handler monta as rotas.
func (s *Server) Handler() http.Handler {
	s.lim.fails = map[string][]time.Time{}
	m := http.NewServeMux()
	s.authRoutes(m)
	s.signupRoutes(m)
	s.webAdminRoutes(m)
	s.wsRoutes(m)
	s.profileRoutes(m)
	s.screenRoutes(m)
	s.audioRoutes(m)
	s.gamesRoutes(m)
	s.blobRoutes(m)
	s.licenseRoutes(m)
	m.HandleFunc("GET /api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"status": "ok", "version": s.Version})
	})
	m.HandleFunc("GET /api/state", s.state)
	m.HandleFunc("GET /api/procs", s.procs)
	m.HandleFunc("POST /api/admin/procs/{pid}/kill", s.killProc)
	m.HandleFunc("GET /api/summary", s.summary)
	if s.Logcat != nil {
		m.HandleFunc("GET /api/admin/logs", s.logs)
	}
	if s.DevLogs != nil {
		m.HandleFunc("GET /api/logs", s.devLogs)
		m.HandleFunc("POST /api/logs/clear", s.devLogsClear)
	}
	if s.Telemetry != nil {
		m.HandleFunc("GET /api/telemetry", s.telemetryBatch)
		m.HandleFunc("POST /api/telemetry/ack", s.telemetryAck)
	}
	m.HandleFunc("GET /api/preview", s.preview)
	m.HandleFunc("POST /api/input/key", s.key)
	m.HandleFunc("POST /api/input/text", s.text)
	m.HandleFunc("POST /api/input/tap", s.tap)
	m.HandleFunc("POST /api/input/mouse", s.mouse)
	m.HandleFunc("POST /api/voice", s.voice)
	if s.Apps != nil {
		m.HandleFunc("GET /api/apps", s.listApps)
		m.HandleFunc("GET /api/apps/{pkg}/icon", s.appIcon)
		m.HandleFunc("POST /api/apps/{pkg}/open", s.openApp)
	}
	m.HandleFunc("POST /api/action", s.action)
	m.HandleFunc("GET /api/apps/manage", s.manageList)
	m.HandleFunc("GET /api/apps/{pkg}/version", s.appVersion)
	m.HandleFunc("POST /api/apps/{pkg}/do", s.appDo)
	m.HandleFunc("POST /api/apps/upload", s.appUpload)
	if s.Store != nil {
		m.HandleFunc("GET /api/store/search", s.storeFind)
		m.HandleFunc("POST /api/store/install", s.storeInstall)
	}
	s.pushRoutes(m)
	s.castRoutes(m)
	m.HandleFunc("GET /api/share/ws", s.shareSender)
	m.HandleFunc("GET /api/talk/ws", s.talkSender)
	m.HandleFunc("POST /api/phone/ticket", s.phoneTicket)
	s.adbMirrorRoutes(m)
	m.HandleFunc("GET /api/exorcism", s.exorcismScan)
	m.HandleFunc("POST /api/exorcism", s.exorcismApply)
	m.HandleFunc("GET /api/assistant/tools", s.assistantTools)
	m.HandleFunc("POST /api/assistant/tool", s.assistantTool)
	m.HandleFunc("POST /api/ai/relay", s.aiRelay)
	m.HandleFunc("GET /api/settings", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, public(s.Config.Get())) })
	m.HandleFunc("GET /api/cert", s.certStatus)
	m.HandleFunc("POST /api/cert/renew", s.certRenew)
	m.HandleFunc("PUT /api/settings", s.putSettings)
	if s.Mirror != nil {
		m.HandleFunc("GET /api/mirror", s.mirrorStream)
	}
	m.HandleFunc("GET /api/schedule", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.Sched.Get()) })
	m.HandleFunc("POST /api/schedule", s.setSchedule)
	m.HandleFunc("DELETE /api/schedule", func(w http.ResponseWriter, _ *http.Request) {
		s.Sched.Cancel()
		w.WriteHeader(http.StatusNoContent)
	})
	if s.Debug != nil {
		m.HandleFunc("GET /api/debug/calls", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, s.Debug()) })
	}
	m.Handle("/", s.static())
	return s.guard(m)
}

type stateResp struct {
	Thermal    []metrics.Zone   `json:"thermal"`
	Mem        metrics.Mem      `json:"mem"`
	CPU        float64          `json:"cpu"`
	Cores      []metrics.Core   `json:"cores,omitempty"`
	UptimeSec  float64          `json:"uptimeSec"`
	Schedule   *schedule.Job    `json:"schedule"`
	NowPlaying media.NowPlaying `json:"nowPlaying"`
	ServerTime time.Time        `json:"serverTime"`
}

// state devolve so o que o painel pediu: ?stats=1 (sensores, RAM, CPU) e
// ?np=1 (tocando agora, que roda dumpsys). Sem parametros: so o basico (barato).
func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	var st stateResp
	q := r.URL.Query()
	if q.Get("stats") == "1" {
		st.Thermal, _ = metrics.ReadThermal(s.Sys)
		st.Mem, _ = metrics.ReadMem(s.Proc)
		st.CPU, _ = s.cpu.Sample(s.Proc)
		st.Cores, _ = s.cores.Sample(s.Proc, s.Sys)
		st.UptimeSec, _ = metrics.ReadUptime(s.Proc)
	}
	st.Schedule = s.Sched.Get()
	st.ServerTime = s.Now()
	if q.Get("np") == "1" {
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		st.NowPlaying = s.nowPlaying(ctx)
		if s.Usage != nil && st.NowPlaying.Package != "" {
			s.Usage.Record(st.NowPlaying.Package, 0.2, s.Now(), observedMinGap)
		}
	}
	writeJSON(w, st)
}

func (s *Server) procs(w http.ResponseWriter, _ *http.Request) {
	p, err := metrics.TopProcs(s.Proc, 12)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	s.pss.Fill(s.Proc, p, s.Now())
	self, parent := s.selfPids()
	for i := range p {
		p[i].Protected = protectReason(p[i].PID, p[i].Name, self, parent)
		p[i].Name = media.AppName(p[i].Name)
	}
	writeJSON(w, p)
}

// summary: resumo so-leitura para qualquer usuario logado (temperatura, CPU, RAM, tempo ligado),
// sem lista de processos nem historico.
func (s *Server) summary(w http.ResponseWriter, _ *http.Request) {
	var r struct {
		TempC     float64 `json:"tempC"`
		CPU       float64 `json:"cpu"`
		RAMFreeMB int     `json:"ramFreeMB"`
		RAMPct    float64 `json:"ramPct"`
		UptimeSec float64 `json:"uptimeSec"`
	}
	if z, err := metrics.ReadThermal(s.Sys); err == nil {
		for _, t := range z {
			r.TempC = max(r.TempC, t.Celsius)
		}
	}
	if m, err := metrics.ReadMem(s.Proc); err == nil {
		r.RAMFreeMB = m.AvailableMB
		if m.TotalMB > 0 {
			r.RAMPct = float64(100*(m.TotalMB-m.AvailableMB)) / float64(m.TotalMB)
		}
	}
	r.CPU, _ = s.cpu.Sample(s.Proc)
	r.UptimeSec, _ = metrics.ReadUptime(s.Proc)
	writeJSON(w, r)
}

func (s *Server) preview(w http.ResponseWriter, r *http.Request) {
	// largura pedida pelo painel (tamanho real na tela do usuario), de 160 a 1024 px
	width, err := strconv.Atoi(r.URL.Query().Get("w"))
	if err != nil {
		width = 640
	}
	width = min(max(width, 160), 1024)
	// um print por vez: quem chega durante a captura espera e aproveita o mesmo resultado
	s.shotMu.Lock()
	f := s.lastFrame
	if s.lastShot.IsZero() || s.Now().Sub(s.lastShot) >= s.MinPreviewEvery || s.lastW < width {
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		raw, err := s.Capture(ctx)
		if err == nil {
			f, err = preview.FromRaw(raw, width, 82)
		}
		if err != nil {
			s.shotMu.Unlock()
			http.Error(w, "falha no print: "+err.Error(), http.StatusBadGateway)
			return
		}
		s.lastShot, s.lastFrame, s.lastW = s.Now(), f, width
	}
	s.shotMu.Unlock()
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Black", strconv.FormatBool(f.Black))
	w.Write(f.JPEG)
}

func (s *Server) key(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Key string `json:"key"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if err := s.press(r.Context(), body.Key); err != nil {
		code := http.StatusInternalServerError
		if errors.Is(err, input.ErrUnknownKey) {
			code = http.StatusBadRequest
		} else if body.Key == "sleep" {
			code = http.StatusBadGateway
		}
		http.Error(w, err.Error(), code)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// press envia uma tecla do controle; "sleep" apaga a luz (tela preta neste projetor).
func (s *Server) press(ctx context.Context, key string) error {
	if key == "sleep" && s.Sleep != nil {
		return s.Sleep(ctx)
	}
	return s.Input.Key(ctx, key)
}

func (s *Server) text(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Text string `json:"text"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if len([]rune(body.Text)) > 500 {
		http.Error(w, "texto longo demais (max 500)", http.StatusBadRequest)
		return
	}
	if err := s.Input.Text(r.Context(), body.Text); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) setSchedule(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Actions   []string `json:"actions"`
		InSeconds int      `json:"inSeconds"`
	}
	if !readJSON(w, r, &body) {
		return
	}
	if body.InSeconds < 1 || body.InSeconds > 24*3600 {
		http.Error(w, "inSeconds deve estar entre 1 e 86400", http.StatusBadRequest)
		return
	}
	now := s.Now()
	j, err := s.Sched.Set(now, now.Add(time.Duration(body.InSeconds)*time.Second), body.Actions)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, j)
}

// npShare: paineis abertos ao mesmo tempo dividem a leitura (cada uma sao dois dumpsys).
const npShare = 400 * time.Millisecond

func (s *Server) nowPlaying(ctx context.Context) media.NowPlaying {
	s.npMu.Lock()
	defer s.npMu.Unlock()
	start := time.Now()
	if !s.npAt.IsZero() && start.Sub(s.npAt) < npShare {
		return s.np
	}
	win, err := s.Runner.Run(ctx, "dumpsys", "window", "displays")
	sess, err2 := s.Runner.Run(ctx, "dumpsys", "media_session")
	np := media.Parse(string(win), string(sess))
	if err == nil && err2 == nil { // leitura cortada nao vale para os outros
		s.np, s.npAt = np, start
	}
	return np
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		http.Error(w, "JSON invalido", http.StatusBadRequest)
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	writeJSONBody(w, v)
}

func writeJSONBody(w http.ResponseWriter, v any) { _ = json.NewEncoder(w).Encode(v) }

func (s *Server) putSettings(w http.ResponseWriter, r *http.Request) {
	if userFrom(r).Role != auth.Admin {
		http.Error(w, "só administradores", http.StatusForbidden)
		return
	}
	var raw json.RawMessage
	if !readJSON(w, r, &raw) {
		return
	}
	// parte do valor atual: campo que nao veio fica como esta (outra pessoa pode te-lo mudado agora)
	old := s.Config.Get()
	v := old
	v.Audio = settings.Audio{} // tem lista: o Unmarshal escreveria na do valor atual
	if json.Unmarshal(raw, &v) != nil {
		http.Error(w, "JSON invalido", http.StatusBadRequest)
		return
	}
	v.Audio = old.Audio   // perfil de som: so pelo PUT /api/audio (aplica no projetor)
	v.Server = old.Server // porta, HTTPS, so-leitura e aprovacao: so pelo app do projetor
	if v.DuckDNS.Domain != "" {
		d, err := acmex.Normalize(v.DuckDNS.Domain)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		v.DuckDNS.Domain = d
	}
	switch {
	case v.DuckDNS.Domain == "":
		v.DuckDNS.Token = "" // desligou
	case v.DuckDNS.Token == "":
		v.DuckDNS.Token = old.DuckDNS.Token // painel nao recebe o token; vazio = manter
	}
	if err := s.Config.Set(v); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	nv := s.Config.Get()
	if s.Cert != nil && (nv.DuckDNS.Domain != old.DuckDNS.Domain || nv.DuckDNS.Token != old.DuckDNS.Token) {
		s.Cert.Kick(nv.DuckDNS.Domain, nv.DuckDNS.Token, true)
	}
	writeJSON(w, public(nv))
}

// PanelSeen e a hora do ultimo acesso autenticado ao painel (criterio de uso do timer de luz).
func (s *Server) PanelSeen() time.Time {
	ms := s.panelSeen.Load()
	if ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}

// public tira o token do DuckDNS antes de mandar ao painel.
func public(v settings.Values) settings.Values {
	v.DuckDNS.HasToken = v.DuckDNS.Token != ""
	v.DuckDNS.Token = ""
	return v
}

func (s *Server) certStatus(w http.ResponseWriter, _ *http.Request) {
	d := s.Config.Get().DuckDNS
	if s.Cert == nil {
		writeJSON(w, acmex.Status{Domain: d.Domain})
		return
	}
	writeJSON(w, s.Cert.Status(d.Domain))
}

func (s *Server) certRenew(w http.ResponseWriter, r *http.Request) {
	if userFrom(r).Role != auth.Admin {
		http.Error(w, "só administradores", http.StatusForbidden)
		return
	}
	d := s.Config.Get().DuckDNS
	if s.Cert == nil || d.Domain == "" || d.Token == "" {
		http.Error(w, "configure o nome e o token do DuckDNS", http.StatusBadRequest)
		return
	}
	s.Cert.Kick(d.Domain, d.Token, true)
	w.WriteHeader(http.StatusAccepted)
}

type activeUser struct {
	name string
	at   int64 // unix (s)
}

// ActiveUser devolve quem mexeu no painel nos ultimos within; vazio se ninguem.
func (s *Server) ActiveUser(now time.Time, within time.Duration) string {
	a := s.active.Load()
	if a == nil || now.Unix()-a.at > int64(within/time.Second) {
		return ""
	}
	return a.name
}
