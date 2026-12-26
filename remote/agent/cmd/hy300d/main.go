// hy300d: agente leve do controle remoto web do HY300 (issue #1).
package main

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/blobs"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/disk"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/acmex"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/adbwifi"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/api"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/appmgr"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/apps"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/auth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/cast"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/device"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/devlogs"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/gauth"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/guard"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/input"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/license"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/logbuf"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/mdns"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/media"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/metrics"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/mirror"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/schedule"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/settings"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/telemetry"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/tlsx"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/update"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/webpush"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/webui"
)

var version = "dev"

// Credencial Google (tipo TV) injetada na compilacao: -ldflags "-X main.googleID=... -X main.googleSecret=..."
var googleID, googleSecret string

// Chave publica do app no Google Play (Play Console > Configuracao de monetizacao), para conferir a
// licenca de apoiador: -ldflags "-X main.playKey=...". Vazia = sem licenca e sem aviso no painel.
var playKey string

func main() {
	addr := flag.String("addr", ":8300", "endereco de escuta")
	fake := flag.Bool("fake-device", false, "dados simulados (dev/CI sem projetor)")
	useTLS := flag.String("tls", "auto", "HTTPS na mesma porta: on, off ou auto (on no aparelho, off no simulado)")
	localAddr := flag.String("local", "127.0.0.1:8301", "servidor so-local (player e tela compartilhada do APK)")
	acmeStaging := flag.Bool("acme-staging", false, "usar o ambiente de testes do Let's Encrypt")
	mdnsName := flag.String("name", "Projetor HY300", "nome anunciado na rede local (mDNS, app do celular)")
	dataDir := flag.String("data", "/data/local/tmp/hy300d-data", "pasta de dados (agendamento, estatisticas)")
	flag.Parse()

	if *fake && *dataDir == "/data/local/tmp/hy300d-data" {
		*dataDir = "" // simulado: tudo em memoria
	}
	file := func(n string) string {
		if *dataDir == "" {
			return ""
		}
		_ = os.MkdirAll(*dataDir, 0o700)
		return filepath.Join(*dataDir, n)
	}

	// o log tambem fica em memoria, para a aba Logs do app do projetor
	logs := &logbuf.Buffer{Max: 300}
	log.SetOutput(io.MultiWriter(os.Stderr, logs))

	srv := &api.Server{Logs: logs, Version: version, Now: time.Now, Web: webui.FS(), MinPreviewEvery: 10 * time.Second, PairEvery: 5 * time.Second, ScreenW: 1024, ScreenH: 600}
	if *fake {
		srv.PairEvery = 0
	}
	var runner device.Runner
	if *fake {
		f := device.SimFake()
		runner = f
		srv.Sys, srv.Proc, srv.Debug = device.SimSys(), device.SimProc(), f.History
		srv.Capture = func(context.Context) ([]byte, error) { return device.SimScreencap(time.Now()), nil }
		srv.Input = &input.Injector{Runner: f}
		srv.Mouse = &input.Mouse{Runner: f, W: srv.ScreenW, H: srv.ScreenH}
		srv.Mirror = mirror.New(simStream)
		srv.Logcat = simLogcat
	} else {
		runner = device.Local{}
		srv.Sys, srv.Proc = os.DirFS("/sys"), os.DirFS("/proc")
		srv.Capture = func(ctx context.Context) ([]byte, error) { return runner.Run(ctx, "screencap") }
		inj := &input.Injector{Runner: runner}
		if u, err := input.OpenUinput(); err == nil {
			inj.Dev = u
			log.Print("teclado virtual (uinput) ativo")
		} else {
			log.Printf("uinput indisponivel (%v); usando `input keyevent`", err)
		}
		srv.Input = inj
		// mouse virtual: abre so quando usado e fecha sozinho quando ocioso
		srv.Mouse = &input.Mouse{Open: input.OpenMouse, Runner: runner, W: srv.ScreenW, H: srv.ScreenH}
		srv.Mirror = mirror.New(streamOf("screenrecord")) // encoder H.264 por hardware
		srv.Logcat = streamOf("logcat")
		devlogs.AppendStdout(devlogs.AgentLog)
		if n := disk.Sweep(time.Now(), // tarefas cortadas pela tomada deixam arquivos para tras
			disk.Leftover{Dir: "/data/local/tmp", Patterns: []string{"upload.apk", "beam-update.apk", "fdroid-*.apk", "splits-*"}},
			disk.Leftover{Dir: alertDir, Patterns: []string{"alert-*.json", "alert-*.img", "popup.img"}},
			disk.Leftover{Dir: *dataDir, Patterns: []string{"*.tmp"}},
			disk.Leftover{Dir: *dataDir, Patterns: []string{"*.corrompido"}, Old: 30 * 24 * time.Hour}); n > 0 {
			log.Printf("sobras apagadas: %d", n)
		}
		srv.DevLogs = devlogs.Android(func(ctx context.Context) { _, _ = runner.Run(ctx, "logcat", "-c") })
		srv.DevLogs.App = func() []devlogs.Size { return devlogs.AppData(*dataDir) }
		go func() { // o log do agente nao cresce sem limite
			for {
				if devlogs.Cap(devlogs.AgentLog, 5<<20) {
					log.Print("hy300d.log passou de 5 MB; zerado")
				}
				time.Sleep(10 * time.Minute)
			}
		}()
	}
	srv.Runner = runner
	st, err := auth.New(file("users.json"), time.Now)
	if err != nil {
		log.Fatal(err)
	}
	srv.Auth = st
	cfg, err := settings.New(file("settings.json"))
	if err != nil {
		log.Fatal(err)
	}
	srv.Config = cfg
	if *fake {
		key, sign := license.Sim()
		playKey = key
		srv.DebugPurchase = func() license.Purchase { return sign(license.SimData()) }
	}
	srv.License = license.New(file("license.json"), playKey)
	if *fake {
		// simulado: o "projetor" autoriza sozinho e os E2E entram direto; ligue em POST /admin/server
		_ = cfg.Update(func(v *settings.Values) { v.Server.ApproveLogins = false })
	} else {
		acmex.UseResolvers() // antes de qualquer acesso a internet, com HTTPS ligado ou nao
	}
	if !*fake && *dataDir != "" {
		am := &adbwifi.Manager{KeyPath: file("adbwifi.key"), PhonePath: file("adbwifi-phone.json"), JarPath: file("scrcpy-server.jar"), Name: "exorcist@hy300",
			Browse: func(ctx context.Context, svc string, d time.Duration) ([]adbwifi.Found, error) {
				fs, err := mdns.Browse(ctx, svc, d)
				out := make([]adbwifi.Found, len(fs))
				for i, f := range fs {
					out[i] = adbwifi.Found{Instance: f.Instance, Addr: f.Addr}
				}
				return out, err
			}}
		srv.AdbMirrorHooks(am) // espelho por ADB sem fio (#7)
		srv.AdbMirror = am
	}
	srv.Usage = apps.NewUsage(file("apps-usage.json"))
	if *fake {
		srv.Apps = apps.NewCatalog(device.SimApps, time.Now)
	} else {
		srv.Apps = apps.NewCatalog(func(ctx context.Context, n string, a ...string) ([]byte, error) { return runner.Run(ctx, n, a...) }, time.Now)
		srv.Apps.Out = file("apps") // nomes e icones gerados direto do APK (app_process)
	}
	// lista de apps: carrega a ultima do disco ja (a 1a consulta responde na hora) e aquece uma vez
	go func(c *apps.Catalog) {
		c.LoadCached(context.Background())
		time.Sleep(10 * time.Second)
		c.List(context.Background())
	}(srv.Apps)
	if st.NeedsSetup() {
		log.Print("primeiro acesso: abra o painel e toque em Entrar com QR para criar o administrador")
	}
	_ = os.Remove(file("stats.json")) // historico de luz removido: apaga o arquivo antigo
	srv.Telemetry = telemetry.New(file("telemetry.json"))
	srv.Sched = schedule.New(file("schedule.json"), func(a string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		log.Printf("programador: executando %q", a)
		switch a {
		case "sleep":
			return blackScreen(ctx, runner.Run)
		case "pause":
			return srv.Input.Key(ctx, a)
		case "poweroff":
			_, err := runner.Run(ctx, "reboot", "-p")
			return err
		}
		return nil
	})

	go background(srv)
	go record(srv, runner)
	srv.HTTP = &http.Client{Timeout: 20 * time.Second}
	if *fake {
		srv.Google = fakeGoogle{}
		srv.Ask = func(context.Context, guard.Alert, []byte) (guard.Result, error) { return guard.Result{Button: 1}, nil }
		srv.Popup = func(_ context.Context, p api.Popup) error { log.Printf("popup simulado: %+v", p); return nil }
	} else {
		srv.Ask = asker(srv, runner)
		srv.Popup = popup(srv, runner)
		srv.Dismiss = func(id string) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_, _ = runner.Run(ctx, "am", "start-foreground-service", "-n", "io.hy300.painel/.AlertService", "--es", "id", id, "--ez", "dismiss", "true")
		}
		srv.Toast = func(title, msg string) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			id := fmt.Sprintf("note%d", time.Now().UnixNano())
			_ = showAlert(ctx, srv, runner.Run, api.NoticeAlert(id, title, msg), "")
		}
		if googleID != "" && googleSecret != "" {
			srv.Google = gauth.New(googleID, googleSecret)
		}
		if bin, err := os.Executable(); err == nil {
			srv.Update = &update.Updater{API: "https://api.github.com/repos/L1NDS0N/the-exorcist-beam", HTTP: &http.Client{}, Bin: bin}
			srv.Auto = autoUpdate(srv, runner, bin, file("update.json"))
			go srv.WatchWiFi(context.Background())
		}
	}
	srv.TmpDir = "/data/local/tmp"
	if *fake {
		srv.TmpDir = os.TempDir()
		srv.Store = fakeStore{}
	} else {
		srv.Store = appmgr.NewFDroid()
	}
	if v, err := webpush.LoadVAPID(file("vapid.pem")); err == nil {
		srv.Push = &api.Push{VAPID: v, Subs: webpush.NewStore(file("push-subs.json")), HTTP: srv.HTTP}
	} else {
		log.Printf("push desligado: %v", err)
	}
	// midia enviada: o player do APK le por um servidor que so escuta em 127.0.0.1 (nao sai do aparelho)
	mediaDir := file("media")
	if mediaDir == "" {
		mediaDir = filepath.Join(os.TempDir(), "hy300d-media")
	}
	os.RemoveAll(mediaDir) // a fila nao sobrevive a reinicio: nao acumular arquivos
	srv.Cast = &cast.Caster{Dir: mediaDir, LocalURL: "http://" + *localAddr, State: alertDir + "/player.json", MaxBytes: 4 << 30,
		Run: func(ctx context.Context, n string, a ...string) ([]byte, error) { return runner.Run(ctx, n, a...) }}
	go func() {
		if err := http.ListenAndServe(*localAddr, srv.LocalHandler(srv.Cast.Files())); err != nil {
			log.Printf("servidor de midia local: %v", err)
		}
	}()
	srv.Sleep = func(ctx context.Context) error { return blackScreen(ctx, runner.Run) }
	srv.Started = time.Now()
	if !*fake {
		srv.LocalPeer = apkOnly(runner, *localAddr)
	}
	if !*fake {
		keepAwake()
		go ensureBootTrigger(runner)
		if cfg.Get().Audio.Profile != "off" {
			// perfil de som salvo: reaplica na subida do agente (que acontece no boot); "off" nao abre nada
			go func() {
				time.Sleep(15 * time.Second) // deixa o sistema de audio terminar de subir
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()
				_ = srv.ApplyAudio(ctx)
			}()
		}
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			if !overlayAllowed(ctx, runner.Run) {
				log.Printf("sem permissao de sobreposicao: avisos vao abrir em tela propria")
			}
		}()
	}
	go protect(srv, runner)
	if v := cfg.Get().Server.HTTPS; v != "" { // escolha feita no app do projetor
		*useTLS = v
	}
	srv.TLS = *useTLS == "on" || (*useTLS == "auto" && !*fake)
	ln, err := listen(addr, cfg.Get().Server.Port)
	if err != nil {
		log.Fatal(err)
	}
	srv.Addr = *addr
	srv.LocalAddr = *localAddr
	txt := map[string]string{"version": version, "https": "0"}
	if srv.TLS {
		cert, err := tlsx.LoadOrCreate(file("cert.pem"), tlsx.LocalIPs(), time.Now())
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("HTTPS ativo; impressao digital do certificado: %s", tlsx.Fingerprint(cert))
		txt["https"] = "1"
		txt["sha256"] = strings.ToLower(strings.ReplaceAll(tlsx.Fingerprint(cert), ":", ""))
		srv.CertPin = txt["sha256"]
		cm := acmex.New(filepath.Dir(file("cert.pem")))
		cm.Log = log.Printf
		cm.Staging = *acmeStaging
		cm.LocalIP = func() string {
			if ips := tlsx.LocalIPs(); len(ips) > 0 {
				return ips[0].String()
			}
			return ""
		}
		srv.Cert = cm
		if d := cfg.Get().DuckDNS; !*fake && !cfg.Get().Server.DuckDNSOff {
			cm.Kick(d.Domain, d.Token, false)
		}
		self := cert
		ln = tlsx.NewListener(ln, &tls.Config{MinVersion: tls.VersionTLS12, GetCertificate: func(h *tls.ClientHelloInfo) (*tls.Certificate, error) {
			if c := cm.Get(h.ServerName); c != nil {
				return c, nil
			}
			return &self, nil
		}})
	}
	// anuncio na rede local para o app do celular achar o projetor sozinho (#4)
	if _, p, err := net.SplitHostPort(ln.Addr().String()); err == nil && !*fake {
		port, _ := strconv.Atoi(p)
		ad := &mdns.Info{Name: *mdnsName, Host: "hy300", Port: port, TXT: txt, IPs: tlsx.LocalIPs}
		go func() {
			if err := ad.Run(context.Background()); err != nil {
				log.Printf("mDNS desligado: %v", err)
			}
		}()
	}
	log.Printf("hy300d %s escutando em %s (simulado=%v, https=%v)", version, *addr, *fake, srv.TLS)
	// prazo so para o cabecalho e para conexao parada: envio de video e WebSocket duram o que precisarem
	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 15 * time.Second, IdleTimeout: 2 * time.Minute}
	if bin, err := os.Executable(); err == nil {
		_ = update.Up(bin) // a porta abriu: a troca de versao em curso nao precisa voltar
	}
	if srv.Auto != nil {
		go srv.WatchUpdates(context.Background())
	}
	log.Fatal(hs.Serve(ln))
}

// listen abre a porta escolhida no app do projetor. Se ela nao abrir, volta para a da flag:
// sem painel, so daria para consertar pelo proprio projetor.
func listen(addr *string, port int) (net.Listener, error) {
	if port != 0 {
		host, _, _ := net.SplitHostPort(*addr)
		a := net.JoinHostPort(host, strconv.Itoa(port))
		ln, err := net.Listen("tcp", a)
		if err == nil {
			*addr = a
			return ln, nil
		}
		log.Printf("a porta %d nao abriu (%v); usando %s", port, err, *addr)
	}
	return net.Listen("tcp", *addr)
}

// streamOf devolve quem abre um programa e entrega a saida padrao enquanto ele roda.
func streamOf(name string) func(context.Context, ...string) (io.ReadCloser, error) {
	return func(ctx context.Context, args ...string) (io.ReadCloser, error) {
		cmd := exec.CommandContext(ctx, name, args...)
		out, err := cmd.StdoutPipe()
		if err != nil {
			return nil, err
		}
		if err := cmd.Start(); err != nil {
			return nil, err
		}
		return waitCloser{out, cmd}, nil
	}
}

type waitCloser struct {
	io.ReadCloser
	cmd *exec.Cmd
}

func (w waitCloser) Close() error {
	_ = w.cmd.Process.Kill()
	w.ReadCloser.Close()
	return w.cmd.Wait()
}

// simStream imita o encoder no modo simulado (NALs sinteticos a ~30 fps).
func simStream(ctx context.Context, _ ...string) (io.ReadCloser, error) {
	pr, pw := io.Pipe()
	go func() {
		defer pw.Close()
		t := time.NewTicker(33 * time.Millisecond)
		defer t.Stop()
		for i := 0; ; i++ {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if _, err := pw.Write([]byte{0, 0, 0, 1, 0x65, 0x88, byte(i)}); err != nil {
					return
				}
			}
		}
	}()
	return pr, nil
}

// simLogcat imita o logcat no modo simulado: uma linha a cada 200 ms, de apps e niveis variados.
func simLogcat(ctx context.Context, args ...string) (io.ReadCloser, error) {
	const levels = "VDIWEF"
	min := strings.Index(levels, strings.TrimPrefix(args[len(args)-1], "*:"))
	lines := []struct {
		pid   int
		level byte
		text  string
	}{
		{7023, 'I', "ExoPlayerImpl: Init 3f1c [AndroidXMedia3]"},
		{9012, 'W', "MediaCodec: buffer atrasado em 42 ms"},
		{3341, 'D', "Launcher: foco no cartao 3"},
		{9012, 'E', "IgnitionPlayer: falha ao renovar a licenca"},
	}
	pr, pw := io.Pipe()
	go func() {
		defer pw.Close()
		for i := 0; ; i++ {
			if l := lines[i%len(lines)]; strings.IndexByte(levels, l.level) >= min {
				if _, err := fmt.Fprintf(pw, "%s %5d %5d %c %s\n", time.Now().Format("01-02 15:04:05.000"), l.pid, l.pid, l.level, l.text); err != nil {
					return
				}
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(200 * time.Millisecond):
			}
		}
	}()
	return pr, nil
}

// background: relogio do programador (1 s, so memoria).
func background(srv *api.Server) {
	sec := time.NewTicker(time.Second)
	for now := range sec.C {
		srv.Sched.Tick(now)
	}
}

// record grava a telemetria (issue #14). Desligada em Config: nenhuma leitura do aparelho, so
// acorda de hora em hora para vencer um lote que ninguem buscou.
func record(srv *api.Server, runner device.Runner) {
	col := &telemetry.Collector{Sys: srv.Sys, Proc: srv.Proc, Run: runner.Run,
		Who: func(now time.Time) string { return srv.ActiveUser(now, 10*time.Minute) }}
	col.Prime()
	changed := make(chan struct{}, 1)
	srv.Config.OnChange(func(settings.Values) {
		select {
		case changed <- struct{}{}:
		default:
		}
	})
	var last, mirrored time.Time
	for {
		cfg, now, wait := srv.Config.Get().Telemetry, time.Now(), time.Hour
		if cfg.Enabled {
			every := time.Duration(cfg.Seconds) * time.Second
			if now.Sub(last) >= every {
				last = now
				ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
				if s, ok := col.Collect(ctx, now); ok {
					srv.Telemetry.Add(s)
				}
				cancel()
			}
			wait = time.Until(last.Add(every))
		} else {
			srv.Telemetry.Expire(now)
		}
		if !cfg.Disk || !cfg.Enabled || now.Sub(mirrored) >= 5*time.Minute {
			mirrored = now
			if err := srv.Telemetry.Sync(cfg.Disk); err != nil {
				log.Printf("telemetria: %v", err)
			}
		}
		select {
		case <-changed:
		case <-time.After(wait):
		}
	}
}

const alertDir = "/sdcard/Android/data/io.hy300.painel/files"

// protect roda o timer de luz e o alerta termico (issue #13), so se algum estiver ligado.
// A cada 15 s: uma leitura de sysfs e um dumpsys power. Com aviso na tela: confere a resposta a cada 2 s.
func protect(srv *api.Server, runner device.Runner) {
	run := func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return runner.Run(ctx, name, args...)
	}
	lastSignal := ""
	g := guard.New(guard.Deps{
		Now:      time.Now,
		Settings: srv.Config.Get,
		SetDND:   func() { _ = srv.Config.Update(func(v *settings.Values) { v.Thermal.DND = true }) },
		TempC: func() (float64, bool) {
			z, err := metrics.ReadThermal(srv.Sys)
			if err != nil || len(z) == 0 {
				return 0, false
			}
			m := z[0].Celsius
			for _, x := range z {
				m = max(m, x.Celsius)
			}
			return m, true
		},
		Power: func(ctx context.Context) (guard.Power, error) {
			out, err := run(ctx, "dumpsys", "power")
			if err != nil {
				return guard.Power{}, err
			}
			awake, idle, ok := guard.ParsePower(string(out))
			if awake && blackOn(ctx, run) {
				awake = false // tela preta = luz "apagada" para a protecao
			}
			if !ok {
				idle = 0 // formato desconhecido: nunca apaga por engano
			}
			return guard.Power{Awake: awake, Idle: idle, Sound: media.AudioLock(string(out))}, nil
		},
		Playing: func(ctx context.Context) bool {
			sig, err := media.Signal(func(args ...string) (string, error) {
				out, err := run(ctx, "dumpsys", args...)
				return string(out), err
			})
			if err != nil {
				sig = "sem resposta de " + err.Error() // sem leitura nao da para dizer que parou: nao avisa
			}
			if sig != lastSignal { // fica no log para diagnosticar aviso indevido (ou falta dele)
				log.Printf("protecao: uso detectado: %q", sig)
				lastSignal = sig
			}
			return sig != ""
		},
		Panel: srv.PanelSeen,
		Show: func(ctx context.Context, a guard.Alert) error {
			// o mesmo aviso vai para os celulares inscritos (com atalho para apagar a luz)
			srv.Notify(webpush.Notification{Title: a.Title, Body: a.Message, Tag: a.ID,
				Actions: []webpush.Action{{Action: "sleep", Title: "Apagar luz"}}})
			return showAlert(ctx, srv, run, a, "")
		},
		Poll:  func(ctx context.Context, id string) (guard.Result, bool) { return pollAlert(ctx, run, id) },
		Sleep: func(ctx context.Context) error { return blackScreen(ctx, run) },
		Log:   log.Printf,
	})
	for {
		wait := 15 * time.Second
		if guard.Active(srv.Config.Get()) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			g.Tick(ctx)
			cancel()
			if g.Pending() {
				wait = 2 * time.Second
			}
		}
		time.Sleep(wait)
	}
}

// stillFor: sem ninguem mexer por este tempo o projetor conta como parado para se atualizar.
const stillFor = 10 * time.Minute

// autoUpdate liga a atualizacao automatica (#37) aos sinais de uso do aparelho.
func autoUpdate(srv *api.Server, runner device.Runner, bin, state string) *api.AutoUpdate {
	dump := func(ctx context.Context, args ...string) (string, error) {
		out, err := runner.Run(ctx, "dumpsys", args...)
		return string(out), err
	}
	dark := func(ctx context.Context) bool { return blackOn(ctx, runner.Run) }
	return &api.AutoUpdate{State: state, Bin: bin, Every: time.Minute, Dark: dark,
		Idle: func(ctx context.Context) bool {
			out, err := dump(ctx, "power")
			awake, idle, ok := guard.ParsePower(out)
			if err != nil || !ok || awake && idle < stillFor || time.Since(srv.PanelSeen()) < stillFor || len(srv.Games.List()) > 0 {
				return false
			}
			if q, _ := srv.Cast.Queue(); len(q) > 0 { // reiniciar esvazia a fila, mesmo pausada
				return false
			}
			if sig, err := media.Signal(func(a ...string) (string, error) { return dump(ctx, a...) }); err != nil || sig != "" {
				return false
			}
			// instalar o app encerra o espelho do celular, que pode estar sem som
			svc, err := dump(ctx, "activity", "services", "io.hy300.painel")
			return err == nil && !strings.Contains(svc, ".MirrorService") && !strings.Contains(svc, ".TalkService")
		},
		Used: func(ctx context.Context) bool {
			out, err := dump(ctx, "power")
			awake, idle, ok := guard.ParsePower(out)
			return err == nil && ok && awake && idle < 2*time.Minute && !dark(ctx)
		},
		Swap: func() error { return update.Swap(bin, devlogs.AgentLog, os.Getpid(), os.Args[1:]) },
	}
}

// showAlert abre a tela de aviso do APK (img = caminho de uma foto, opcional).
func showAlert(ctx context.Context, srv *api.Server, run func(context.Context, string, ...string) ([]byte, error), a guard.Alert, img string) error {
	// Sobreposicao (AlertService) sem trocar de activity: o patch do fabricante ("xzj") mata o app
	// em primeiro plano quando outra activity assume a tela. AlertActivity so se faltar o overlay.
	extras := []string{"--es", "id", a.ID, "--es", "title", a.Title, "--es", "msg", a.Message,
		"--es", "buttons", strings.Join(a.Buttons, "|"), "--ei", "ttl", strconv.Itoa(a.TTL)}
	if a.Check != "" {
		extras = append(extras, "--es", "check", a.Check)
	}
	if img != "" {
		extras = append(extras, "--es", "img", img)
	}
	if a.Square {
		extras = append(extras, "--ez", "square", "true")
	}
	if a.NoFocus {
		extras = append(extras, "--ez", "nofocus", "true")
	}
	if a.Anim != "" {
		extras = append(extras, "--es", "anim", a.Anim)
	}
	if a.Sound != "" {
		extras = append(extras, "--es", "sound", a.Sound)
	}
	if a.Big {
		extras = append(extras, "--ez", "big", "true")
	}
	if a.Style != "" {
		extras = append(extras, "--es", "style", a.Style)
	}
	if a.From != "" {
		extras = append(extras, "--es", "from", a.From)
	}
	_ = srv.Input.Key(ctx, "wakeup")
	try := func(verb, comp string) error {
		out, err := run(ctx, "am", append([]string{verb, "-n", comp}, extras...)...)
		if err == nil && strings.Contains(string(out), "Error") {
			err = fmt.Errorf("%s", strings.TrimSpace(string(out)))
		}
		return err
	}
	if overlayAllowed(ctx, run) {
		err := try("start-foreground-service", "io.hy300.painel/.AlertService")
		if err == nil {
			return nil
		}
		log.Printf("aviso sobreposto falhou (%v); usando a tela de aviso", err)
	}
	return try("start", "io.hy300.painel/.AlertActivity")
}

// overlayAllowed garante (como root) e confere a permissao de sobreposicao do APK.
func overlayAllowed(ctx context.Context, run func(context.Context, string, ...string) ([]byte, error)) bool {
	get := func() bool {
		out, _ := run(ctx, "appops", "get", "io.hy300.painel", "SYSTEM_ALERT_WINDOW")
		return strings.Contains(string(out), "allow")
	}
	if get() {
		return true
	}
	_, _ = run(ctx, "appops", "set", "io.hy300.painel", "SYSTEM_ALERT_WINDOW", "allow")
	return get()
}

func pollAlert(ctx context.Context, run func(context.Context, string, ...string) ([]byte, error), id string) (guard.Result, bool) {
	f := alertDir + "/alert-" + id + ".json"
	out, err := run(ctx, "cat", f)
	var r guard.Result
	if err != nil || json.Unmarshal(out, &r) != nil {
		return r, false
	}
	_, _ = run(ctx, "rm", "-f", f)
	return r, true
}

// asker: mostra o aviso e espera a resposta (ou o prazo do ctx: botao -1).
func asker(srv *api.Server, runner device.Runner) api.Asker {
	run := func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return runner.Run(ctx, name, args...)
	}
	return func(ctx context.Context, a guard.Alert, pic []byte) (guard.Result, error) {
		img := ""
		if len(pic) > 0 {
			p := alertDir + "/alert-" + a.ID + ".img"
			if os.WriteFile(p, pic, 0o644) == nil {
				img = p
				defer os.Remove(p)
			}
		}
		if err := showAlert(ctx, srv, run, a, img); err != nil {
			return guard.Result{Button: -1}, err
		}
		for {
			select {
			case <-ctx.Done():
				return guard.Result{Button: -1}, nil
			case <-time.After(time.Second):
			}
			if r, ok := pollAlert(ctx, run, a.ID); ok {
				return r, nil
			}
		}
	}
}

// fakeGoogle: login Google simulado (modo -fake-device): confirma na 1a consulta.
type fakeGoogle struct{}

func (fakeGoogle) Start(context.Context) (gauth.Device, error) {
	return gauth.Device{DeviceCode: "dc", UserCode: "ABCD-EFGH", VerificationURL: "https://www.google.com/device", ExpiresIn: 600, Interval: 1}, nil
}
func (fakeGoogle) Poll(context.Context, string) (gauth.Identity, error) {
	return gauth.Identity{Sub: "sim-1", Email: "ana.google@gmail.com", Verified: true, Name: "Ana Google"}, nil
}

// fakeStore: loja F-Droid simulada (modo -fake-device).
type fakeStore struct{}

func (fakeStore) Find(_ context.Context, q string) ([]appmgr.Hit, error) {
	return []appmgr.Hit{{Package: "org.schabi.newpipe", Name: "NewPipe", Summary: "YouTube leve e sem anúncios (" + q + ")", Icon: "/favicon.svg"}}, nil
}

func (fakeStore) Install(ctx context.Context, run appmgr.Runner, _, pkg string) (string, error) {
	_, err := run(ctx, "pm", "install", "-r", "/data/local/tmp/fdroid-"+pkg+".apk")
	return "0.29.3", err
}

// keepAwake impede a suspensao profunda do kernel. Neste firmware (RK3326) o aparelho as vezes
// nao volta da suspensao: Wi-Fi some, o controle e o botao nao acordam e so tirando da tomada.
// Com o wakelock, "apagar a luz" so desliga a tela/lampada; o sistema e a rede seguem no ar.
// Precisa de root (o APK sobe o agente como root); sem root apenas avisa no log.
func keepAwake() {
	if err := os.WriteFile("/sys/power/wake_lock", []byte("hy300d"), 0); err != nil {
		log.Printf("wakelock indisponivel (%v): apagar a luz pode suspender o aparelho", err)
		return
	}
	log.Printf("wakelock ativo: apagar a luz nao suspende o sistema")
}

// ensureBootTrigger deixa a Home invisivel do APK como tela inicial padrao. O fabricante bloqueia o
// BOOT_COMPLETED e apaga servicos de acessibilidade de terceiros, mas o Android sempre abre a Home ao
// ligar; ela sobe o agente e passa na hora para o launcher de verdade (Projectivy).
func ensureBootTrigger(r device.Runner) {
	const home = "io.hy300.painel/.HomeActivity"
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	out, _ := r.Run(ctx, "cmd", "package", "query-activities", "-a", "android.intent.action.MAIN", "-c", "android.intent.category.HOME")
	if !strings.Contains(string(out), "io.hy300.painel") {
		return // APK antigo ou ausente
	}
	cur, _ := r.Run(ctx, "cmd", "package", "resolve-activity", "--brief", "-a", "android.intent.action.MAIN", "-c", "android.intent.category.HOME")
	if strings.Contains(string(cur), home) {
		return
	}
	// papel de Home (Android 10+) sem a caixa "qual app usar", e a atividade preferida
	r.Run(ctx, "cmd", "role", "add-role-holder", "android.app.role.HOME", "io.hy300.painel", "0")
	if _, err := r.Run(ctx, "cmd", "package", "set-home-activity", home); err == nil {
		log.Printf("Home invisivel ativada (%s): o agente sobe sozinho no boot", home)
	}
}

// BlackActivity: "apagar a luz" sem suspender (ver BlackActivity.java no APK).
const blackActivity = "io.hy300.painel/.BlackActivity"

func blackScreen(ctx context.Context, run func(context.Context, string, ...string) ([]byte, error)) error {
	_, err := run(ctx, "am", "start", "-n", blackActivity)
	return err
}

// blackOn diz se a tela preta esta na frente.
func blackOn(ctx context.Context, run func(context.Context, string, ...string) ([]byte, error)) bool {
	out, _ := run(ctx, "dumpsys", "activity", "activities")
	for _, l := range strings.Split(string(out), "\n") {
		if strings.Contains(l, "mResumedActivity") || strings.Contains(l, "ResumedActivity:") {
			return strings.Contains(l, "BlackActivity")
		}
	}
	return false
}

// apkOnly: /admin do servidor local so atende o APK (ou root). O dono da conexao vem de /proc/net/tcp.
func apkOnly(r device.Runner, localAddr string) func(*http.Request) bool {
	_, sp, _ := net.SplitHostPort(localAddr)
	serverPort, _ := strconv.Atoi(sp)
	var apkUID atomic.Int64
	apkUID.Store(-1)
	return func(req *http.Request) bool {
		client, err := netip.ParseAddrPort(req.RemoteAddr)
		if err != nil {
			return false
		}
		var table []byte
		for _, f := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
			b, _ := os.ReadFile(f)
			table = append(table, b...)
		}
		uid, ok := api.PeerUID(string(table), client, serverPort)
		if !ok {
			return false
		}
		if uid == 0 {
			return true
		}
		if apkUID.Load() < 0 {
			ctx, cancel := context.WithTimeout(req.Context(), 3*time.Second)
			out, err := r.Run(ctx, "stat", "-c", "%u", "/data/data/io.hy300.painel")
			cancel()
			if n, e := strconv.Atoi(strings.TrimSpace(string(out))); err == nil && e == nil {
				apkUID.Store(int64(n))
			}
		}
		return apkUID.Load() > 0 && int64(uid) == apkUID.Load()
	}
}

// popup mostra a mensagem do painel (#57) no overlay do AlertService, sem esperar resposta.
// A imagem (Noto/memegen, ja validada) e baixada para um arquivo que o APK le; o som toca da URL.
func popup(srv *api.Server, runner device.Runner) api.PopupFunc {
	run := func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return runner.Run(ctx, name, args...)
	}
	return func(ctx context.Context, p api.Popup) error {
		a := guard.Alert{ID: p.ID, Title: "Mensagem de " + p.From, Message: p.Text, Buttons: []string{"OK"},
			TTL: p.TTL, Sound: p.Sound, Big: p.Big, From: p.From, Style: p.Style, NoFocus: p.Style == guard.StyleToast}
		if p.Style == guard.StyleToast && (a.TTL == 0 || a.TTL > 10) {
			a.TTL = 6 // toast sempre some sozinho
		}
		local := "http://" + srv.LocalAddr // o app busca da RAM do agente: nada vai para o disco
		if strings.HasPrefix(p.Sound, blobs.Prefix) {
			a.Sound = local + p.Sound
		}
		if strings.HasPrefix(p.Image, blobs.Prefix) {
			a.Anim = local + p.Image
		} else if p.Image != "" {
			f := alertDir + "/popup.img" // um so: a mensagem nova substitui a anterior
			if err := fetchSmall(ctx, srv.HTTP, p.Image, f, 4<<20); err != nil {
				return fmt.Errorf("não deu para baixar a imagem: %w", err)
			}
			a.Anim = f
		}
		return showAlert(ctx, srv, run, a, "")
	}
}

// fetchSmall baixa ate max bytes de u para o arquivo dst.
func fetchSmall(ctx context.Context, c *http.Client, u, dst string, max int64) error {
	if c == nil {
		c = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	res, err := c.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", res.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, max+1))
	if err != nil {
		return err
	}
	if int64(len(b)) > max {
		return fmt.Errorf("imagem grande demais")
	}
	return os.WriteFile(dst, b, 0o644)
}
