// Package hub: WebSocket minimo, presenca e repasse de mensagens (issue #11).
//
// Tudo fica em memoria e so enquanto ha gente conectada: nada e gravado.
package hub

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// MaxFrame e o maior texto aceito do navegador (bytes).
const MaxFrame = 4096

const (
	opCont, opText, opBinary = 0x0, 0x1, 0x2
	opClose, opPing, opPong  = 0x8, 0x9, 0xA

	closeNormal, closeProtocol, closeUnsupported = 1000, 1002, 1003
	closeBadData, closeTooBig                    = 1007, 1009
	writeWait                                    = 10 * time.Second
)

var errClosed = errors.New("websocket fechado")

// Socket e uma conexao WebSocket do lado do servidor (RFC 6455, so texto).
type Socket struct {
	// Max: maior mensagem aceita (0 = MaxFrame). A sinalizacao WebRTC (SDP) passa de 4 KB.
	Max uint64
	// Binary: aceita mensagens binarias (audio do falar no projetor, #12); sem isso, so texto.
	Binary bool
	c      net.Conn
	r      *bufio.Reader
	wm     sync.Mutex
}

// Upgrade troca a requisicao HTTP por um WebSocket. Em erro, ja respondeu ao cliente.
func Upgrade(w http.ResponseWriter, r *http.Request) (*Socket, error) {
	fail := func(code int, msg string) (*Socket, error) {
		http.Error(w, msg, code)
		return nil, errors.New(msg)
	}
	key, err := base64.StdEncoding.DecodeString(r.Header.Get("Sec-WebSocket-Key"))
	if !hasToken(r.Header.Get("Connection"), "upgrade") || !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") ||
		r.Header.Get("Sec-WebSocket-Version") != "13" || err != nil || len(key) != 16 {
		return fail(http.StatusUpgradeRequired, "esperava um WebSocket")
	}
	// O navegador nao aplica CORS a WebSocket: outra pagina nao pode usar o cookie do painel.
	if o := r.Header.Get("Origin"); o != "" {
		if u, err := url.Parse(o); err != nil || u.Host != r.Host {
			return fail(http.StatusForbidden, "origem não permitida")
		}
	}
	c, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		return fail(http.StatusInternalServerError, "WebSocket indisponível")
	}
	sum := sha1.Sum([]byte(r.Header.Get("Sec-WebSocket-Key") + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	_ = c.SetDeadline(time.Now().Add(writeWait)) // o servidor HTTP pode ter deixado outros prazos
	_, err = io.WriteString(c, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: "+
		base64.StdEncoding.EncodeToString(sum[:])+"\r\n\r\n")
	if err != nil {
		c.Close()
		return nil, err
	}
	_ = c.SetDeadline(time.Time{})
	return &Socket{c: c, r: rw.Reader}, nil
}

func hasToken(header, want string) bool {
	for t := range strings.SplitSeq(header, ",") {
		if strings.EqualFold(strings.TrimSpace(t), want) {
			return true
		}
	}
	return false
}

// Read devolve a proxima mensagem de texto. timeout conta desde o ultimo sinal
// de vida (qualquer quadro, inclusive o pong automatico do navegador).
func (s *Socket) Read(timeout time.Duration) ([]byte, error) {
	var msg []byte
	started, bin := false, false
	for {
		_ = s.c.SetReadDeadline(time.Now().Add(timeout))
		var h [2]byte
		if _, err := io.ReadFull(s.r, h[:]); err != nil {
			return nil, err
		}
		fin, op, n := h[0]&0x80 != 0, h[0]&0x0F, uint64(h[1]&0x7F)
		if h[0]&0x70 != 0 || h[1]&0x80 == 0 { // extensoes nao negociadas ou cliente sem mascara
			return nil, s.fail(closeProtocol)
		}
		if op >= opClose && (!fin || n > 125) {
			return nil, s.fail(closeProtocol)
		}
		switch n {
		case 126:
			var b [2]byte
			if _, err := io.ReadFull(s.r, b[:]); err != nil {
				return nil, err
			}
			n = uint64(binary.BigEndian.Uint16(b[:]))
		case 127:
			var b [8]byte
			if _, err := io.ReadFull(s.r, b[:]); err != nil {
				return nil, err
			}
			n = binary.BigEndian.Uint64(b[:])
		}
		max := uint64(MaxFrame)
		if s.Max > 0 {
			max = s.Max
		}
		if n > max || uint64(len(msg))+n > max {
			return nil, s.fail(closeTooBig)
		}
		var mask [4]byte
		if _, err := io.ReadFull(s.r, mask[:]); err != nil {
			return nil, err
		}
		p := make([]byte, n)
		if _, err := io.ReadFull(s.r, p); err != nil {
			return nil, err
		}
		for i := range p {
			p[i] ^= mask[i%4]
		}
		switch op {
		case opPing:
			if err := s.write(opPong, p); err != nil {
				return nil, err
			}
			continue
		case opPong:
			continue
		case opClose:
			_ = s.fail(closeNormal)
			return nil, errClosed
		case opText, opBinary:
			if op == opBinary && !s.Binary {
				return nil, s.fail(closeUnsupported)
			}
			if started {
				return nil, s.fail(closeProtocol)
			}
			started, bin = true, op == opBinary
		case opCont:
			if !started {
				return nil, s.fail(closeProtocol)
			}
		default:
			return nil, s.fail(closeUnsupported)
		}
		msg = append(msg, p...)
		if fin {
			if !bin && !utf8.Valid(msg) {
				return nil, s.fail(closeBadData)
			}
			return msg, nil
		}
	}
}

func (s *Socket) fail(code uint16) error {
	_ = s.write(opClose, binary.BigEndian.AppendUint16(nil, code))
	return errClosed
}

// WriteText envia uma mensagem de texto inteira.
func (s *Socket) WriteText(b []byte) error { return s.write(opText, b) }

// Ping pede um sinal de vida; o navegador responde sozinho, mesmo com a aba parada.
func (s *Socket) Ping() error { return s.write(opPing, nil) }

func (s *Socket) write(op byte, p []byte) error {
	f := []byte{0x80 | op}
	switch n := len(p); {
	case n < 126:
		f = append(f, byte(n))
	case n <= 0xFFFF:
		f = binary.BigEndian.AppendUint16(append(f, 126), uint16(n))
	default:
		f = binary.BigEndian.AppendUint64(append(f, 127), uint64(n))
	}
	s.wm.Lock()
	defer s.wm.Unlock()
	_ = s.c.SetWriteDeadline(time.Now().Add(writeWait))
	_, err := s.c.Write(append(f, p...))
	return err
}

// Close derruba a conexao.
func (s *Socket) Close() error { return s.c.Close() }
