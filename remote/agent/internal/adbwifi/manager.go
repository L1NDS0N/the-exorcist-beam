package adbwifi

import (
	"bufio"
	"context"
	"crypto/rsa"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

// Manager orquestra pareamento e espelho para o painel (um celular por vez).
// Nada roda em segundo plano fora de um pareamento ou espelho em andamento.
type Manager struct {
	KeyPath, PhonePath, JarPath string
	Name                        string // nome do host no adbkey.pub, ex.: "exorcist@hy300"
	Browse                      func(ctx context.Context, service string, wait time.Duration) ([]Found, error)
	ShowQR                      func(text, hint string) error
	HideQR                      func()
	OpenReceiver                func(key string) error // abre o MirrorService com a chave
	ReceiverAddr                string                 // padrao 127.0.0.1:8302

	mu     sync.Mutex
	state  string // ocioso, pareando, conectando, espelhando, erro
	msg    string
	cancel context.CancelFunc

	// com o espelho no ar: tela virtual, comandos no celular e os apps dele (apps.go)
	display string
	shell   func(string) (string, error)
	apps    []string
}

// Found e um servico achado por mDNS (espelho de mdns.Found, sem dependencia).
type Found struct{ Instance, Addr string }

type phoneInfo struct {
	GUID  string    `json:"guid"`
	Addr  string    `json:"addr"` // ultimo endereco de conexao
	Since time.Time `json:"since"`
}

// Status e o que o painel mostra.
type Status struct {
	State  string `json:"state"`
	Msg    string `json:"msg,omitempty"`
	Paired bool   `json:"paired"`
	Phone  string `json:"phone,omitempty"`
	// Apps do celular que da para abrir na tela virtual; vazio sem espelho.
	Apps []string `json:"apps,omitempty"`
}

func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := Status{State: m.state, Msg: m.msg, Apps: m.apps}
	if st.State == "" {
		st.State = "ocioso"
	}
	if p, err := m.phone(); err == nil {
		st.Paired, st.Phone = true, p.GUID
	}
	return st
}

func (m *Manager) phone() (phoneInfo, error) {
	var p phoneInfo
	b, err := os.ReadFile(m.PhonePath)
	if err != nil {
		return p, err
	}
	return p, json.Unmarshal(b, &p)
}

func (m *Manager) savePhone(p phoneInfo) {
	b, _ := json.Marshal(p)
	_ = os.WriteFile(m.PhonePath, b, 0o600)
}

func (m *Manager) set(state, msg string) {
	m.mu.Lock()
	m.state, m.msg = state, msg
	m.mu.Unlock()
	if msg != "" {
		log.Printf("adb sem fio: %s: %s", state, msg)
	}
}

// begin cancela o que estiver rodando e devolve o contexto da nova tarefa.
func (m *Manager) begin(state string, d time.Duration) context.Context {
	m.mu.Lock()
	if m.cancel != nil {
		m.cancel()
	}
	var ctx context.Context
	if d > 0 {
		ctx, m.cancel = context.WithTimeout(context.Background(), d)
	} else {
		ctx, m.cancel = context.WithCancel(context.Background())
	}
	m.state, m.msg = state, ""
	m.mu.Unlock()
	return ctx
}

// Stop encerra pareamento ou espelho.
func (m *Manager) Stop() {
	m.mu.Lock()
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	m.state, m.msg = "ocioso", ""
	m.mu.Unlock()
}

// Forget apaga o celular pareado (a chave fica; o celular pode revogar do lado dele).
func (m *Manager) Forget() { _ = os.Remove(m.PhonePath) }

// StartPairing mostra o QR no projetor e espera o celular por ate 2 minutos.
func (m *Manager) StartPairing() error {
	key, err := LoadOrCreateKey(m.KeyPath)
	if err != nil {
		return err
	}
	svc, pw := NewPairing()
	if err := m.ShowQR(PairingQR(svc, pw), "No celular: Opções do desenvolvedor → Depuração por Wi-Fi → Parear dispositivo com QR code"); err != nil {
		return err
	}
	ctx := m.begin("pareando", 2*time.Minute)
	go func() {
		defer m.HideQR()
		for ctx.Err() == nil {
			fs, _ := m.Browse(ctx, "_adb-tls-pairing._tcp", 2*time.Second)
			for _, f := range fs {
				if f.Instance != svc {
					continue
				}
				peer, err := Pair(f.Addr, pw, key, m.Name)
				if err != nil {
					m.set("erro", "pareamento falhou: "+err.Error())
					return
				}
				guid := strings.TrimRight(string(peer[1:]), "\x00")
				m.savePhone(phoneInfo{GUID: guid, Since: time.Now()})
				m.set("ocioso", "pareado com "+guid)
				return
			}
		}
		if m.Status().State == "pareando" {
			m.set("erro", "o celular não leu o QR a tempo")
		}
	}()
	return nil
}

// StartMirror conecta ao celular pareado e abre o espelho na tela virtual.
func (m *Manager) StartMirror(o MirrorOpts) error {
	p, err := m.phone()
	if err != nil {
		return errors.New("nenhum celular pareado")
	}
	key, err := LoadOrCreateKey(m.KeyPath)
	if err != nil {
		return err
	}
	ctx := m.begin("conectando", 0)
	go func() {
		err := m.mirror(ctx, key, p, o)
		if ctx.Err() != nil {
			return // parado pelo painel
		}
		if err != nil {
			m.set("erro", err.Error())
		} else {
			m.set("ocioso", "espelho encerrado")
		}
	}()
	return nil
}

func (m *Manager) mirror(ctx context.Context, k *rsa.PrivateKey, p phoneInfo, o MirrorOpts) error {
	addr := ""
	for i := 0; i < 5 && addr == "" && ctx.Err() == nil; i++ {
		fs, _ := m.Browse(ctx, "_adb-tls-connect._tcp", 2*time.Second)
		for _, f := range fs {
			if f.Instance == p.GUID || (addr == "" && len(fs) == 1) {
				addr = f.Addr
			}
		}
	}
	if addr == "" {
		addr = p.Addr
	}
	if addr == "" {
		return errors.New("celular não encontrado na rede: ligue a Depuração por Wi-Fi nele")
	}
	c, err := Dial(addr, k, m.Name)
	if err != nil {
		return fmt.Errorf("conexão com o celular: %w", err)
	}
	defer c.Close()
	p.Addr = addr
	m.savePhone(p)
	jar, err := ScrcpyJar(ctx, m.JarPath)
	if err != nil {
		return err
	}
	rkey := randKey()
	if err := m.OpenReceiver(rkey); err != nil {
		return err
	}
	rc, err := dialReceiver(ctx, m.receiverAddr(), rkey)
	if err != nil {
		return err
	}
	defer rc.Close()
	go func() { <-ctx.Done(); rc.Close(); c.Close() }()
	out := make(chan Packet, 64)
	errc := make(chan error, 1)
	defer m.forgetApps()
	o.OnDisplay = func(id string) { m.ready(id, c.Shell) }
	go func() { errc <- Mirror(ctx, c, jar, o, out); close(out) }()
	m.set("espelhando", "")
	alive := time.NewTicker(5 * time.Second)
	defer alive.Stop()
	for {
		select {
		case pk, ok := <-out:
			if !ok {
				return <-errc
			}
			if err := writeBeam(rc, pk); err != nil {
				return errors.New("o projetor fechou o espelho")
			}
		case <-alive.C: // o receptor desiste apos 15 s sem dados (tela parada)
			if err := writeBeam(rc, Packet{Type: 6}); err != nil {
				return errors.New("o projetor fechou o espelho")
			}
		}
	}
}

func (m *Manager) receiverAddr() string {
	if m.ReceiverAddr != "" {
		return m.ReceiverAddr
	}
	return "127.0.0.1:8302"
}

func randKey() string {
	s, _ := NewPairing()
	return strings.TrimPrefix(s, "studio-") + randFrom("abcdef0123456789", 16)
}

// dialReceiver conecta ao MirrorService (ele leva um instante para ouvir).
func dialReceiver(ctx context.Context, addr, key string) (net.Conn, error) {
	var last error
	for i := 0; i < 40 && ctx.Err() == nil; i++ {
		nc, err := net.DialTimeout("tcp", addr, time.Second)
		if err != nil {
			last = err
			time.Sleep(250 * time.Millisecond)
			continue
		}
		_ = nc.SetDeadline(time.Now().Add(5 * time.Second))
		if _, err := fmt.Fprintf(nc, "BEAM1 %s\n", key); err != nil {
			nc.Close()
			return nil, err
		}
		line, err := bufio.NewReader(nc).ReadString('\n')
		if err != nil || strings.TrimSpace(line) != "OK" {
			nc.Close()
			return nil, errors.New("o receptor do projetor recusou a chave")
		}
		_ = nc.SetDeadline(time.Time{})
		return nc, nil
	}
	return nil, fmt.Errorf("receptor do projetor não abriu: %v", last)
}

// writeBeam grava [tipo u8][flags u8][tam u32][pts i64][dados] (big-endian).
func writeBeam(w net.Conn, p Packet) error {
	h := make([]byte, 14, 14+len(p.Data))
	h[0] = p.Type
	binary.BigEndian.PutUint32(h[2:], uint32(len(p.Data)))
	binary.BigEndian.PutUint64(h[6:], uint64(p.PTS))
	_ = w.SetWriteDeadline(time.Now().Add(10 * time.Second))
	_, err := w.Write(append(h, p.Data...))
	return err
}
