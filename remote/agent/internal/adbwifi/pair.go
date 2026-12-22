package adbwifi

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

// Protocolo de pareamento do adb (pairing_connection.cpp / pairing_auth.cpp):
// TLS 1.3 -> SPAKE2(senha + exporter "adb-label\0") -> AES-128-GCM -> troca de PeerInfo.

const (
	pairVersion    = 1
	pairSpake2Msg  = 0
	pairPeerInfo   = 1
	peerInfoSize   = 8192
	peerRSAPubKey  = 0
	maxPairPayload = peerInfoSize * 2
)

var (
	pairClientName = []byte("adb pair client\x00")
	pairServerName = []byte("adb pair server\x00")
)

type pairCipher struct {
	aead     cipher.AEAD
	enc, dec uint64
}

func newPairCipher(keyMaterial []byte) (*pairCipher, error) {
	key, err := hkdf.Key(sha256.New, keyMaterial, nil, "adb pairing_auth aes-128-gcm key", 16)
	if err != nil {
		return nil, err
	}
	blk, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	a, err := cipher.NewGCM(blk)
	return &pairCipher{aead: a}, err
}

func seqNonce(n uint64) []byte {
	b := make([]byte, 12)
	binary.LittleEndian.PutUint64(b, n)
	return b
}

func (c *pairCipher) seal(p []byte) []byte {
	out := c.aead.Seal(nil, seqNonce(c.enc), p, nil)
	c.enc++
	return out
}

func (c *pairCipher) open(p []byte) ([]byte, error) {
	out, err := c.aead.Open(nil, seqNonce(c.dec), p, nil)
	c.dec++
	return out, err
}

func writePairPacket(w io.Writer, typ byte, payload []byte) error {
	h := make([]byte, 6, 6+len(payload))
	h[0], h[1] = pairVersion, typ
	binary.BigEndian.PutUint32(h[2:], uint32(len(payload)))
	_, err := w.Write(append(h, payload...))
	return err
}

func readPairPacket(r io.Reader, want byte) ([]byte, error) {
	h := make([]byte, 6)
	if _, err := io.ReadFull(r, h); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(h[2:])
	if h[0] != pairVersion || h[1] != want || n == 0 || n > maxPairPayload {
		return nil, fmt.Errorf("adbwifi: pacote de pareamento invalido %x", h)
	}
	b := make([]byte, n)
	_, err := io.ReadFull(r, b)
	return b, err
}

// ErrWrongPassword indica que o SPAKE2 nao fechou (senha/QR errados).
var ErrWrongPassword = errors.New("adbwifi: senha de pareamento incorreta")

// Pair pareia com o servico _adb-tls-pairing._tcp em addr usando a senha do QR
// (ou o codigo de 6 digitos). Devolve o PeerInfo do celular (tipo 1 = GUID).
func Pair(addr, password string, key *rsa.PrivateKey, name string) ([]byte, error) {
	nc, err := net.DialTimeout("tcp", addr, 5*time.Second)
	if err != nil {
		return nil, err
	}
	defer nc.Close()
	_ = nc.SetDeadline(time.Now().Add(30 * time.Second))
	return pairOn(nc, password, key, name)
}

func pairOn(nc net.Conn, password string, key *rsa.PrivateKey, name string) ([]byte, error) {
	cert, err := ClientCert(key)
	if err != nil {
		return nil, err
	}
	tc := tls.Client(nc, &tls.Config{
		Certificates:       []tls.Certificate{cert},
		InsecureSkipVerify: true, // autenticacao vem do SPAKE2
		MinVersion:         tls.VersionTLS13,
		MaxVersion:         tls.VersionTLS13,
	})
	if err := tc.Handshake(); err != nil {
		return nil, fmt.Errorf("adbwifi: TLS do pareamento: %w", err)
	}
	st := tc.ConnectionState()
	ekm, err := st.ExportKeyingMaterial("adb-label\x00", nil, 64)
	if err != nil {
		return nil, err
	}
	pw := append([]byte(password), ekm...)
	sp, err := randomSpake2(spakeAlice, pairClientName, pairServerName, pw)
	if err != nil {
		return nil, err
	}
	if err := writePairPacket(tc, pairSpake2Msg, sp.myMsg); err != nil {
		return nil, err
	}
	their, err := readPairPacket(tc, pairSpake2Msg)
	if err != nil {
		return nil, err
	}
	km, err := sp.process(their)
	if err != nil {
		return nil, err
	}
	c, err := newPairCipher(km)
	if err != nil {
		return nil, err
	}
	line, err := PubKeyLine(&key.PublicKey, name)
	if err != nil {
		return nil, err
	}
	info := make([]byte, peerInfoSize)
	info[0] = peerRSAPubKey
	copy(info[1:], line)
	if err := writePairPacket(tc, pairPeerInfo, c.seal(info)); err != nil {
		return nil, err
	}
	enc, err := readPairPacket(tc, pairPeerInfo)
	if err != nil {
		// o adbd fecha a conexao quando a senha nao confere
		return nil, ErrWrongPassword
	}
	peer, err := c.open(enc)
	if err != nil || len(peer) != peerInfoSize {
		return nil, ErrWrongPassword
	}
	return peer, nil
}
