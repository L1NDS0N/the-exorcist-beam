// Package update baixa o agente da ultima release estavel do GitHub e troca o binario em disco
// (issue #37). Nao reinicia nada: quem chama encerra o agente e o APK sobe a versao nova.
package update

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

const (
	asset   = "hy300d"
	sums    = "SHA256SUMS"
	maxSize = 64 << 20
)

var (
	ErrDev  = errors.New("esta versão foi compilada à mão; instale uma release pelo ADB para poder atualizar por aqui")
	ErrDone = errors.New("a atualização já foi baixada; reinicie o servidor para usar")
)

// Release e a ultima versao publicada.
type Release struct {
	Tag    string
	Notes  string
	assets map[string]string // nome -> endereco
}

type Updater struct {
	API  string       // .../repos/dono/repo
	HTTP *http.Client // sem Timeout: o prazo vem do contexto (o binario passa de 10 MB)
	Bin  string       // caminho do agente em disco
	mu   sync.Mutex
	done bool
}

func (u *Updater) get(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "hy300d")
	r, err := u.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	if r.StatusCode != http.StatusOK {
		r.Body.Close()
		return nil, fmt.Errorf("GitHub respondeu %d", r.StatusCode)
	}
	return r.Body, nil
}

// Latest consulta a ultima release estavel (o GitHub ja exclui rascunhos e pre-releases).
func (u *Updater) Latest(ctx context.Context) (Release, error) {
	b, err := u.get(ctx, u.API+"/releases/latest")
	if err != nil {
		return Release{}, err
	}
	defer b.Close()
	var j struct {
		Tag    string `json:"tag_name"`
		Body   string `json:"body"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(b, 1<<20)).Decode(&j); err != nil {
		return Release{}, err
	}
	r := Release{Tag: j.Tag, Notes: j.Body, assets: map[string]string{}}
	for _, a := range j.Assets {
		r.assets[a.Name] = a.URL
	}
	return r, nil
}

var semver = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)(-.+)?$`)

// Newer diz se a release e mais nova que a versao atual. Versao fora do padrao (compilada a mao)
// da ErrDev: sem como comparar, instalar poderia voltar para uma versao antiga.
func Newer(latest, current string) (bool, error) {
	l, c := semver.FindStringSubmatch(latest), semver.FindStringSubmatch(current)
	if c == nil {
		return false, ErrDev
	}
	if l == nil {
		return false, fmt.Errorf("versão da release fora do padrão: %q", latest)
	}
	for i := 1; i <= 3; i++ {
		a, _ := strconv.Atoi(l[i])
		b, _ := strconv.Atoi(c[i])
		if a != b {
			return a > b, nil
		}
	}
	return l[4] == "" && c[4] != "", nil // v1.2.0 e mais nova que v1.2.0-rc1
}

// Install baixa, confere (SHA256SUMS da release e cabecalho ARM) e troca o binario.
// O anterior fica em <bin>.old para o APK voltar atras se o novo nao subir.
func (u *Updater) Install(ctx context.Context, rel Release) error {
	if !u.mu.TryLock() {
		return errors.New("já há uma atualização em andamento")
	}
	defer u.mu.Unlock()
	if u.done {
		return ErrDone
	}
	if rel.assets[asset] == "" || rel.assets[sums] == "" {
		return fmt.Errorf("a release %s não tem %s e %s", rel.Tag, asset, sums)
	}
	want, err := u.checksum(ctx, rel.assets[sums], asset)
	if err != nil {
		return err
	}
	tmp := u.Bin + ".new"
	defer os.Remove(tmp)
	if err := u.download(ctx, rel.assets[asset], tmp, want); err != nil {
		return err
	}
	old := u.Bin + ".old"
	if err := os.Remove(old); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	// link: o nome do agente nunca some do disco, nem se a energia cair no meio
	if err := os.Link(u.Bin, old); err != nil {
		if err := os.Rename(u.Bin, old); err != nil {
			return err
		}
	}
	if err := os.Rename(tmp, u.Bin); err != nil {
		_ = os.Rename(old, u.Bin)
		return err
	}
	u.done = true
	return nil
}

func (u *Updater) checksum(ctx context.Context, url, name string) (string, error) {
	b, err := u.get(ctx, url)
	if err != nil {
		return "", err
	}
	defer b.Close()
	sc := bufio.NewScanner(io.LimitReader(b, 64<<10))
	for sc.Scan() {
		if f := strings.Fields(sc.Text()); len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			return strings.ToLower(f[0]), nil
		}
	}
	return "", fmt.Errorf("SHA256SUMS sem o %s", name)
}

func (u *Updater) download(ctx context.Context, url, path, want string) error {
	b, err := u.get(ctx, url)
	if err != nil {
		return err
	}
	defer b.Close()
	f, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0o755)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(b, maxSize+1))
	if err != nil {
		return fmt.Errorf("download interrompido: %w", err)
	}
	if n > maxSize || hex.EncodeToString(h.Sum(nil)) != want {
		return errors.New("o arquivo baixado não confere com o SHA256SUMS")
	}
	head := make([]byte, 20)
	if _, err := f.ReadAt(head, 0); err != nil || string(head[:5]) != "\x7fELF\x01" || binary.LittleEndian.Uint16(head[18:]) != 40 {
		return errors.New("o arquivo baixado não é um agente ARM de 32 bits")
	}
	if err := f.Chmod(0o755); err != nil {
		return err
	}
	return f.Sync()
}

// APK e o app do projetor publicado junto com o agente.
const APK = "the-exorcist-beam.apk"

// FetchAPK baixa o APK da release para dst e confere com o SHA256SUMS. Devolve o hash.
func (u *Updater) FetchAPK(ctx context.Context, rel Release, dst string) (string, error) {
	if rel.assets[APK] == "" || rel.assets[sums] == "" {
		return "", fmt.Errorf("a release %s não tem %s e %s", rel.Tag, APK, sums)
	}
	want, err := u.checksum(ctx, rel.assets[sums], APK)
	if err != nil {
		return "", err
	}
	b, err := u.get(ctx, rel.assets[APK])
	if err != nil {
		return "", err
	}
	defer b.Close()
	f, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0o644)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(b, maxSize+1))
	if err != nil {
		os.Remove(dst)
		return "", fmt.Errorf("download interrompido: %w", err)
	}
	head := make([]byte, 2)
	if _, rerr := f.ReadAt(head, 0); n > maxSize || hex.EncodeToString(h.Sum(nil)) != want || rerr != nil || string(head) != "PK" {
		os.Remove(dst)
		return "", errors.New("o APK baixado não confere com o SHA256SUMS")
	}
	return want, f.Sync()
}
