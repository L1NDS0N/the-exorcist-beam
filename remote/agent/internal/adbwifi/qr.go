package adbwifi

import (
	"crypto/rand"
	"strings"
)

// PairingQR devolve o texto do QR de "Parear dispositivo com QR code" do
// Android 11+. O celular anuncia entao _adb-tls-pairing._tcp com o nome service.
func PairingQR(service, password string) string {
	esc := strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, ":", `\:`, `"`, `\"`)
	return "WIFI:T:ADB;S:" + esc.Replace(service) + ";P:" + esc.Replace(password) + ";;"
}

// NewPairing sorteia nome de servico e senha no padrao do Android Studio
// (studio-XXXXXXXXXX e 12 digitos).
func NewPairing() (service, password string) {
	const al = "abcdefghijklmnopqrstuvwxyz0123456789"
	return "studio-" + randFrom(al, 10), randFrom("0123456789", 12)
}

func randFrom(al string, n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	for i := range b {
		b[i] = al[int(b[i])%len(al)]
	}
	return string(b)
}
