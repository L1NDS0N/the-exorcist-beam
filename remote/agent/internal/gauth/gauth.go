// Package gauth: login com Google pelo fluxo de dispositivo (OAuth 2.0 Device Authorization Grant).
// O usuario abre google.com/device e digita o codigo; o projetor recebe nome, e-mail e foto.
// Nao precisa de origem/endereco cadastrado: funciona por IP, com DHCP, para qualquer usuario.
package gauth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var (
	ErrPending  = errors.New("aguardando o usuario")
	ErrSlowDown = errors.New("devagar")
	ErrDenied   = errors.New("o usuario recusou no Google")
	ErrExpired  = errors.New("o codigo expirou")
)

const (
	DeviceURL = "https://oauth2.googleapis.com/device/code"
	TokenURL  = "https://oauth2.googleapis.com/token"
)

// Client fala com o Google. ID e Secret sao da credencial "TVs e dispositivos de entrada limitada".
type Client struct {
	ID, Secret string
	HTTP       *http.Client
	deviceURL  string
	tokenURL   string
}

func New(id, secret string) *Client {
	return &Client{ID: id, Secret: secret, HTTP: &http.Client{Timeout: 20 * time.Second}, deviceURL: DeviceURL, tokenURL: TokenURL}
}

// Device e o codigo que o usuario digita em VerificationURL.
type Device struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURL string `json:"verification_url"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

// Identity e quem entrou.
type Identity struct {
	Sub      string `json:"sub"`
	Email    string `json:"email"`
	Verified bool   `json:"email_verified"`
	Name     string `json:"name"`
	Picture  string `json:"picture"`
	Aud      string `json:"aud"`
	Iss      string `json:"iss"`
}

func (c *Client) post(ctx context.Context, u string, v url.Values, out any) (int, error) {
	req, _ := http.NewRequestWithContext(ctx, "POST", u, strings.NewReader(v.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r, err := c.HTTP.Do(req)
	if err != nil {
		return 0, err
	}
	defer r.Body.Close()
	return r.StatusCode, json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(out)
}

// Start pede um codigo novo.
func (c *Client) Start(ctx context.Context) (Device, error) {
	var d Device
	code, err := c.post(ctx, c.deviceURL, url.Values{"client_id": {c.ID}, "scope": {"openid email profile"}}, &d)
	if err == nil && (code != 200 || d.DeviceCode == "") {
		err = errors.New("o Google recusou o pedido (credencial do tipo TV?)")
	}
	if d.Interval < 5 {
		d.Interval = 5
	}
	return d, err
}

// Poll pergunta uma vez se o usuario ja confirmou.
func (c *Client) Poll(ctx context.Context, deviceCode string) (Identity, error) {
	var r struct {
		IDToken string `json:"id_token"`
		Error   string `json:"error"`
	}
	_, err := c.post(ctx, c.tokenURL, url.Values{"client_id": {c.ID}, "client_secret": {c.Secret}, "device_code": {deviceCode},
		"grant_type": {"urn:ietf:params:oauth:grant-type:device_code"}}, &r)
	if err != nil {
		return Identity{}, err
	}
	switch r.Error {
	case "":
	case "authorization_pending":
		return Identity{}, ErrPending
	case "slow_down":
		return Identity{}, ErrSlowDown
	case "access_denied":
		return Identity{}, ErrDenied
	case "expired_token":
		return Identity{}, ErrExpired
	default:
		return Identity{}, errors.New("Google: " + r.Error)
	}
	return c.Parse(r.IDToken)
}

// Parse le o id_token. Ele veio direto do Google por TLS (token endpoint), entao basta conferir
// emissor e audiencia (OpenID Connect Core 3.1.3.7, item 6).
func (c *Client) Parse(idToken string) (Identity, error) {
	parts := strings.Split(idToken, ".")
	if len(parts) != 3 {
		return Identity{}, errors.New("id_token invalido")
	}
	b, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Identity{}, err
	}
	var id Identity
	if err := json.Unmarshal(b, &id); err != nil {
		return Identity{}, err
	}
	if id.Aud != c.ID || (id.Iss != "https://accounts.google.com" && id.Iss != "accounts.google.com") || id.Sub == "" {
		return Identity{}, errors.New("id_token de outra origem")
	}
	return id, nil
}

// BigPicture troca o tamanho da foto do Google para ficar nitida na tela (=s96-c -> =s512-c).
func BigPicture(u string) string {
	if i := strings.LastIndex(u, "="); i > 0 && strings.Contains(u, "googleusercontent.com") {
		return u[:i] + "=s512-c"
	}
	return u
}
