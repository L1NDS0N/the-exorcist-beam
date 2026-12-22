package adbwifi

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"strings"
	"sync"
	"time"
)

const (
	cmdCNXN = 0x4e584e43
	cmdAUTH = 0x48545541
	cmdOPEN = 0x4e45504f
	cmdOKAY = 0x59414b4f
	cmdCLSE = 0x45534c43
	cmdWRTE = 0x45545257
	cmdSTLS = 0x534c5453

	version     = 0x01000001 // sem checksum
	stlsVersion = 0x01000000
	maxData     = 256 * 1024

	authToken     = 1
	authSignature = 2
	authPubKey    = 3
)

type msg struct {
	cmd, a0, a1 uint32
	data        []byte
}

func writeMsg(w io.Writer, m msg) error {
	h := make([]byte, 24, 24+len(m.data))
	binary.LittleEndian.PutUint32(h[0:], m.cmd)
	binary.LittleEndian.PutUint32(h[4:], m.a0)
	binary.LittleEndian.PutUint32(h[8:], m.a1)
	binary.LittleEndian.PutUint32(h[12:], uint32(len(m.data)))
	var sum uint32
	for _, b := range m.data {
		sum += uint32(b)
	}
	binary.LittleEndian.PutUint32(h[16:], sum)
	binary.LittleEndian.PutUint32(h[20:], m.cmd^0xffffffff)
	_, err := w.Write(append(h, m.data...))
	return err
}

func readMsg(r io.Reader) (msg, error) {
	h := make([]byte, 24)
	if _, err := io.ReadFull(r, h); err != nil {
		return msg{}, err
	}
	m := msg{cmd: binary.LittleEndian.Uint32(h), a0: binary.LittleEndian.Uint32(h[4:]), a1: binary.LittleEndian.Uint32(h[8:])}
	if binary.LittleEndian.Uint32(h[20:]) != m.cmd^0xffffffff {
		return msg{}, errors.New("adbwifi: magic invalido")
	}
	n := binary.LittleEndian.Uint32(h[12:])
	if n > 1<<20 {
		return msg{}, errors.New("adbwifi: mensagem grande demais")
	}
	m.data = make([]byte, n)
	_, err := io.ReadFull(r, m.data)
	return m, err
}

// Conn e uma conexao ADB autenticada com o celular.
type Conn struct {
	rw     io.ReadWriteCloser
	wmu    sync.Mutex
	mu     sync.Mutex
	next   uint32
	stream map[uint32]*Stream
	Banner string
	err    error
}

// ClientCert gera o certificado autoassinado usado no TLS do adb (a chave e o
// que o celular reconhece como pareada; o certificado em si nao importa).
func ClientCert(key *rsa.PrivateKey) (tls.Certificate, error) {
	tpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "adb", Organization: []string{"The Exorcist Beam"}},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(10, 0, 0),
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}

// Dial conecta em addr (servico _adb-tls-connect._tcp ou adb tcpip).
func Dial(addr string, key *rsa.PrivateKey, name string) (*Conn, error) {
	nc, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, err
	}
	c, err := Handshake(nc, key, name)
	if err != nil {
		nc.Close()
	}
	return c, err
}

// Handshake negocia CNXN, STLS (TLS 1.3 com a chave pareada) e AUTH em nc.
func Handshake(nc net.Conn, key *rsa.PrivateKey, name string) (*Conn, error) {
	_ = nc.SetDeadline(time.Now().Add(15 * time.Second))
	var rw io.ReadWriteCloser = nc
	banner := "host::features=shell_v2,cmd,stat_v2,ls_v2,fixed_push_mkdir,apex,abb,abb_exec\x00"
	if err := writeMsg(rw, msg{cmdCNXN, version, maxData, []byte(banner)}); err != nil {
		return nil, err
	}
	sentPub := false
	for {
		m, err := readMsg(rw)
		if err != nil {
			return nil, err
		}
		switch m.cmd {
		case cmdSTLS:
			if err := writeMsg(rw, msg{cmdSTLS, stlsVersion, 0, nil}); err != nil {
				return nil, err
			}
			cert, err := ClientCert(key)
			if err != nil {
				return nil, err
			}
			tc := tls.Client(nc, &tls.Config{
				Certificates:       []tls.Certificate{cert},
				InsecureSkipVerify: true, // o adbd usa certificado autoassinado
				MinVersion:         tls.VersionTLS13,
			})
			if err := tc.Handshake(); err != nil {
				return nil, fmt.Errorf("adbwifi: TLS (celular nao pareado?): %w", err)
			}
			rw = tc
		case cmdAUTH:
			if m.a0 != authToken {
				return nil, errors.New("adbwifi: AUTH inesperado")
			}
			if !sentPub {
				sig, err := rsa.SignPKCS1v15(nil, key, crypto.SHA1, m.data)
				if err != nil {
					return nil, err
				}
				sentPub = true
				if err := writeMsg(rw, msg{cmdAUTH, authSignature, 0, sig}); err != nil {
					return nil, err
				}
				continue
			}
			line, err := PubKeyLine(&key.PublicKey, name)
			if err != nil {
				return nil, err
			}
			if err := writeMsg(rw, msg{cmdAUTH, authPubKey, 0, line}); err != nil {
				return nil, err
			}
		case cmdCNXN:
			_ = nc.SetDeadline(time.Time{})
			c := &Conn{rw: rw, next: 1, stream: map[uint32]*Stream{}, Banner: strings.TrimRight(string(m.data), "\x00")}
			go c.loop()
			return c, nil
		default:
			return nil, fmt.Errorf("adbwifi: comando inesperado %08x", m.cmd)
		}
	}
}

// Stream e um servico aberto no celular (shell:, exec:, localabstract:...).
type Stream struct {
	c             *Conn
	local, remote uint32
	ready         chan error
	pr            *io.PipeReader
	pw            *io.PipeWriter
	okay          chan struct{}
	closeOnce     sync.Once
}

func (c *Conn) send(m msg) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	return writeMsg(c.rw, m)
}

func (c *Conn) loop() {
	var err error
	for {
		var m msg
		if m, err = readMsg(c.rw); err != nil {
			break
		}
		c.mu.Lock()
		s := c.stream[m.a1]
		c.mu.Unlock()
		if s == nil {
			continue
		}
		switch m.cmd {
		case cmdOKAY:
			if s.remote == 0 {
				s.remote = m.a0
				s.ready <- nil
			} else {
				select {
				case s.okay <- struct{}{}:
				default:
				}
			}
		case cmdWRTE:
			_, _ = s.pw.Write(m.data)
			_ = c.send(msg{cmdOKAY, s.local, s.remote, nil})
		case cmdCLSE:
			if s.remote == 0 {
				s.ready <- errors.New("adbwifi: servico recusado")
			}
			s.finish(io.EOF)
		}
	}
	c.mu.Lock()
	c.err = err
	for _, s := range c.stream {
		s.finish(err)
	}
	c.mu.Unlock()
}

// Open abre um servico, por exemplo "shell:ls" ou "localabstract:scrcpy".
func (c *Conn) Open(service string) (*Stream, error) {
	c.mu.Lock()
	if c.err != nil {
		c.mu.Unlock()
		return nil, c.err
	}
	id := c.next
	c.next++
	pr, pw := io.Pipe()
	s := &Stream{c: c, local: id, ready: make(chan error, 1), pr: pr, pw: pw, okay: make(chan struct{}, 1)}
	c.stream[id] = s
	c.mu.Unlock()
	if err := c.send(msg{cmdOPEN, id, 0, append([]byte(service), 0)}); err != nil {
		return nil, err
	}
	select {
	case err := <-s.ready:
		if err != nil {
			return nil, err
		}
	case <-time.After(10 * time.Second):
		return nil, errors.New("adbwifi: tempo esgotado abrindo " + service)
	}
	return s, nil
}

func (s *Stream) Read(p []byte) (int, error) { return s.pr.Read(p) }

// Write envia em blocos e espera o OKAY de cada um (controle de fluxo do adb).
func (s *Stream) Write(p []byte) (int, error) {
	n := 0
	for len(p) > 0 {
		k := min(len(p), maxData)
		if err := s.c.send(msg{cmdWRTE, s.local, s.remote, p[:k]}); err != nil {
			return n, err
		}
		select {
		case <-s.okay:
		case <-time.After(10 * time.Second):
			return n, errors.New("adbwifi: sem OKAY")
		}
		n += k
		p = p[k:]
	}
	return n, nil
}

func (s *Stream) finish(err error) {
	s.closeOnce.Do(func() { s.pw.CloseWithError(err) })
}

func (s *Stream) Close() error {
	_ = s.c.send(msg{cmdCLSE, s.local, s.remote, nil})
	s.finish(io.EOF)
	s.c.mu.Lock()
	delete(s.c.stream, s.local)
	s.c.mu.Unlock()
	return nil
}

// Shell roda um comando e devolve a saida.
func (c *Conn) Shell(cmd string) (string, error) {
	s, err := c.Open("shell:" + cmd)
	if err != nil {
		return "", err
	}
	defer s.Close()
	b, err := io.ReadAll(s)
	return string(b), err
}

func (c *Conn) Close() error { return c.rw.Close() }
