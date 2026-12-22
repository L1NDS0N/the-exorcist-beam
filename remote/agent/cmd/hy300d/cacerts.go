package main

import "os"

// O binario e GOOS=linux, que procura certificados em /etc/ssl (inexistente no Android).
// Aponta para a lista de CAs do proprio Android antes de qualquer HTTPS de saida.
func init() {
	if os.Getenv("SSL_CERT_DIR") != "" || os.Getenv("SSL_CERT_FILE") != "" {
		return
	}
	for _, d := range []string{"/apex/com.android.conscrypt/cacerts", "/system/etc/security/cacerts"} {
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			os.Setenv("SSL_CERT_DIR", d)
			return
		}
	}
}
