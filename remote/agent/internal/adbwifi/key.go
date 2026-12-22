// Package adbwifi e o cliente ADB do projetor para a depuracao sem fio do
// Android 11+ (issue #7): chave RSA no formato do adb, QR de pareamento e a
// conexao TLS (STLS) com os streams do protocolo ADB. O pareamento SPAKE2
// ainda nao esta implementado; veja docs/espelho-adb.md.
package adbwifi

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
)

// LoadOrCreateKey le a chave RSA 2048 do adb em path (PEM PKCS#1) ou cria uma.
func LoadOrCreateKey(path string) (*rsa.PrivateKey, error) {
	if b, err := os.ReadFile(path); err == nil {
		blk, _ := pem.Decode(b)
		if blk == nil {
			return nil, errors.New("adbwifi: chave invalida")
		}
		if k, err := x509.ParsePKCS1PrivateKey(blk.Bytes); err == nil {
			return k, nil
		}
		k, err := x509.ParsePKCS8PrivateKey(blk.Bytes)
		if err != nil {
			return nil, err
		}
		rk, ok := k.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("adbwifi: chave nao e RSA")
		}
		return rk, nil
	}
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	b := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)})
	return k, os.WriteFile(path, b, 0o600)
}

// AndroidPubKey codifica a chave publica no formato binario do adb
// (RSAPublicKey de libcrypto_utils): len, n0inv, n, rr, e — little-endian.
func AndroidPubKey(pub *rsa.PublicKey) ([]byte, error) {
	const words = 64
	if pub.N.BitLen() != 2048 {
		return nil, errors.New("adbwifi: chave precisa ter 2048 bits")
	}
	out := make([]byte, 4+4+words*4+words*4+4)
	binary.LittleEndian.PutUint32(out, words)
	r32 := new(big.Int).Lsh(big.NewInt(1), 32)
	n0inv := new(big.Int).Mod(pub.N, r32)
	n0inv.ModInverse(n0inv, r32)
	n0inv.Sub(r32, n0inv)
	binary.LittleEndian.PutUint32(out[4:], uint32(n0inv.Uint64()))
	putLE(out[8:8+words*4], pub.N)
	rr := new(big.Int).Lsh(big.NewInt(1), words*32*2)
	rr.Mod(rr, pub.N)
	putLE(out[8+words*4:8+words*8], rr)
	binary.LittleEndian.PutUint32(out[8+words*8:], uint32(pub.E))
	return out, nil
}

// putLE grava v em little-endian ocupando todo dst.
func putLE(dst []byte, v *big.Int) {
	be := v.Bytes()
	for i := range be {
		dst[i] = be[len(be)-1-i]
	}
}

// PubKeyLine e a linha enviada no AUTH tipo 3 (igual ao adbkey.pub).
func PubKeyLine(pub *rsa.PublicKey, name string) ([]byte, error) {
	b, err := AndroidPubKey(pub)
	if err != nil {
		return nil, err
	}
	return append([]byte(base64.StdEncoding.EncodeToString(b)+" "+name), 0), nil
}
