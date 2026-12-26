package license

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"fmt"
)

// Sim imita o Google Play no modo simulado e nos testes: uma chave nova e quem assina com ela.
func Sim() (key string, sign func(data string) Purchase) {
	k, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	der, _ := x509.MarshalPKIXPublicKey(&k.PublicKey)
	return base64.StdEncoding.EncodeToString(der), func(data string) Purchase {
		h := sha1.Sum([]byte(data))
		sig, _ := rsa.SignPKCS1v15(nil, k, crypto.SHA1, h[:])
		return Purchase{Data: data, Signature: base64.StdEncoding.EncodeToString(sig)}
	}
}

// SimData e o JSON de uma compra paga do nosso produto.
func SimData() string {
	return fmt.Sprintf(`{"orderId":"GPA.0000","packageName":%q,"productId":%q,"purchaseTime":1798000000000,"purchaseState":0,"purchaseToken":"t","quantity":1,"acknowledged":false}`, pkg, Product)
}
