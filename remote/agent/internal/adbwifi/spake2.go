package adbwifi

import (
	"crypto/rand"
	"crypto/sha512"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"math/big"

	"filippo.io/edwards25519"
)

// Porte do SPAKE2 do BoringSSL (crypto/curve25519/spake25519.cc), usado no
// pareamento do adb. Inclui o "password scalar hack" (escalar da senha somado
// a multiplos da ordem ate ficar multiplo de 8), sem o qual nao interopera.

// Coordenadas afins (x, y little-endian) de N e M, primeira entrada das
// tabelas kSpakeNSmallPrecomp/kSpakeMSmallPrecomp.
const (
	spakeNx = "201bc5b343177110441e73b3ae3fbf9ff544c8138fd101c28a1a6dea4d005d6e"
	spakeNy = "10e3df0ae37d8e7a99b5fe74b44672103dbddcbd06af680d71329a11693bc778"
	spakeMx = "c8a663c597f1ee40ab6242ee256f326c752ca7d3bd323b1e119cbd04a9786f45"
	spakeMy = "5ada7e4bf6ddd9adb6626d32131c6b5c51a1e347a3478f53cfcf441b88eed12e"
)

func affinePoint(xh, yh string) *edwards25519.Point {
	x, _ := hex.DecodeString(xh)
	y, _ := hex.DecodeString(yh)
	y[31] |= (x[0] & 1) << 7
	p, err := new(edwards25519.Point).SetBytes(y)
	if err != nil {
		panic(err)
	}
	return p
}

var (
	spakeN = affinePoint(spakeNx, spakeNy)
	spakeM = affinePoint(spakeMx, spakeMy)
	// ordem l do subgrupo primo
	spakeL, _ = new(big.Int).SetString("1000000000000000000000000000000014def9dea2f79cd65812631a5cf5d3ed", 16)
)

type spakeRole int

const (
	spakeAlice spakeRole = iota // cliente do adb
	spakeBob                    // adbd
)

type spake2 struct {
	role             spakeRole
	myName, theirMsg []byte
	theirName        []byte
	r                *edwards25519.Scalar // chave privada = 8*r
	pwHash           []byte               // 64 bytes
	pwScalar         *big.Int             // < 8*l, multiplo de 8
	myMsg            []byte
}

func leBytes(v *big.Int, n int) []byte {
	b := make([]byte, n)
	putLE(b, v)
	return b
}

// mulBig calcula k*P para 0 <= k < 8*l, sem reduzir k (P pode ter componente
// de ordem pequena, como M e N).
func mulBig(k *big.Int, p *edwards25519.Point) *edwards25519.Point {
	q, r := new(big.Int).QuoRem(k, spakeL, new(big.Int))
	rs, err := new(edwards25519.Scalar).SetCanonicalBytes(leBytes(r, 32))
	if err != nil {
		panic(err)
	}
	out := new(edwards25519.Point).ScalarMult(rs, p)
	lm1, _ := new(edwards25519.Scalar).SetCanonicalBytes(leBytes(new(big.Int).Sub(spakeL, big.NewInt(1)), 32))
	lP := new(edwards25519.Point).ScalarMult(lm1, p)
	lP.Add(lP, p)
	for i := int64(0); i < q.Int64(); i++ {
		out.Add(out, lP)
	}
	return out
}

func newSpake2(role spakeRole, myName, theirName, password []byte, rnd [64]byte) (*spake2, error) {
	return newSpake2Opt(role, myName, theirName, password, rnd, false)
}

// noHack reproduz o BoringSSL antigo (disable_password_scalar_hack), so para teste.
func newSpake2Opt(role spakeRole, myName, theirName, password []byte, rnd [64]byte, noHack bool) (*spake2, error) {
	s := &spake2{role: role, myName: myName, theirName: theirName}
	var err error
	if s.r, err = new(edwards25519.Scalar).SetUniformBytes(rnd[:]); err != nil {
		return nil, err
	}
	h := sha512.Sum512(password)
	s.pwHash = h[:]
	red, _ := new(edwards25519.Scalar).SetUniformBytes(h[:])
	rb := red.Bytes()
	ps := new(big.Int).SetBytes(reverse(rb))
	for _, m := range []int64{1, 2, 4} {
		if noHack {
			break
		}
		if new(big.Int).And(ps, big.NewInt(m)).Sign() != 0 {
			ps.Add(ps, new(big.Int).Mul(spakeL, big.NewInt(m)))
		}
	}
	s.pwScalar = ps
	eightB := new(edwards25519.Point).MultByCofactor(edwards25519.NewGeneratorPoint())
	P := new(edwards25519.Point).ScalarMult(s.r, eightB)
	mine, _ := s.masks()
	P.Add(P, mulBig(ps, mine))
	s.myMsg = P.Bytes()
	return s, nil
}

func (s *spake2) masks() (mine, theirs *edwards25519.Point) {
	if s.role == spakeAlice {
		return spakeM, spakeN
	}
	return spakeN, spakeM
}

func reverse(b []byte) []byte {
	o := make([]byte, len(b))
	for i := range b {
		o[i] = b[len(b)-1-i]
	}
	return o
}

func lenPrefixed(h interface{ Write([]byte) (int, error) }, b []byte) {
	var l [8]byte
	binary.LittleEndian.PutUint64(l[:], uint64(len(b)))
	h.Write(l[:])
	h.Write(b)
}

// process recebe a mensagem do outro lado e devolve a chave de 64 bytes.
func (s *spake2) process(their []byte) ([]byte, error) {
	if len(their) != 32 {
		return nil, errors.New("spake2: mensagem invalida")
	}
	Q, err := new(edwards25519.Point).SetBytes(their)
	if err != nil {
		return nil, errors.New("spake2: ponto fora da curva")
	}
	_, theirs := s.masks()
	Q.Subtract(Q, mulBig(s.pwScalar, theirs))
	Q.MultByCofactor(Q)
	dh := new(edwards25519.Point).ScalarMult(s.r, Q).Bytes()
	h := sha512.New()
	if s.role == spakeAlice {
		lenPrefixed(h, s.myName)
		lenPrefixed(h, s.theirName)
		lenPrefixed(h, s.myMsg)
		lenPrefixed(h, their)
	} else {
		lenPrefixed(h, s.theirName)
		lenPrefixed(h, s.myName)
		lenPrefixed(h, their)
		lenPrefixed(h, s.myMsg)
	}
	lenPrefixed(h, dh)
	lenPrefixed(h, s.pwHash)
	return h.Sum(nil), nil
}

func randomSpake2(role spakeRole, myName, theirName, password []byte) (*spake2, error) {
	var rnd [64]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return nil, err
	}
	return newSpake2(role, myName, theirName, password, rnd)
}
