// Package cast: enviar midia do celular para tocar no projetor (arquivos, links e m3u8).
// O arquivo vai para o disco do projetor e o player do APK le por http://127.0.0.1 (so local).
package cast

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image/jpeg"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/disk"
)

const Player = "io.hy300.painel/.PlayerActivity"

type Kind string

const (
	Video Kind = "video"
	Audio Kind = "audio"
	Image Kind = "image"
	Web   Kind = "web" // pagina (YouTube etc.): abre no app que trata o link
)

// Item e uma entrada da fila.
type Item struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind Kind   `json:"kind"`
	URL  string `json:"url"`            // o que o player abre
	File string `json:"file,omitempty"` // arquivo local (enviado)
	Size int64  `json:"size,omitempty"`
	// Thumb: ha miniatura (feita pelo navegador de quem enviou, para nao gastar o projetor).
	Thumb bool `json:"thumb,omitempty"`
}

// KindOf adivinha o tipo pelo nome/extensao (m3u8 = video).
func KindOf(name string) (Kind, bool) {
	switch strings.ToLower(path.Ext(strings.SplitN(name, "?", 2)[0])) {
	case ".mp4", ".mkv", ".webm", ".mov", ".m4v", ".3gp", ".ts", ".m3u8", ".avi":
		return Video, true
	case ".mp3", ".m4a", ".aac", ".ogg", ".opus", ".flac", ".wav":
		return Audio, true
	case ".jpg", ".jpeg", ".png", ".gif", ".webp", ".bmp":
		return Image, true
	}
	return "", false
}

type Runner func(ctx context.Context, name string, args ...string) ([]byte, error)

// Caster guarda a fila e conversa com o player.
type Caster struct {
	Dir      string // onde ficam os arquivos enviados
	LocalURL string // ex.: http://127.0.0.1:8301 (servidor so-local)
	State    string // caminho do player.json escrito pelo APK
	Run      Runner
	MaxBytes int64
	Room     func(dir string) int64 // quanto ainda cabe; nil = disk.Room

	mu     sync.Mutex
	queue  []Item
	cur    int
	noAuto bool // tocar em sequencia nasce ligado
}

func (c *Caster) room() int64 {
	if c.Room != nil {
		return c.Room(c.Dir)
	}
	return disk.Room(c.Dir)
}

func randID() string {
	b := make([]byte, 8)
	rand.Read(b)
	return hex.EncodeToString(b)
}

var safeName = strings.NewReplacer("/", "_", "\\", "_", "\"", "", "\n", " ", "\r", " ")

// Upload grava o arquivo (streaming) e coloca na fila.
func (c *Caster) Upload(name string, r io.Reader) (Item, error) {
	k, ok := KindOf(name)
	if !ok {
		return Item{}, errors.New("formato não suportado (vídeo, música ou imagem)")
	}
	if err := os.MkdirAll(c.Dir, 0o755); err != nil {
		return Item{}, err
	}
	id := randID()
	file := filepath.Join(c.Dir, id+strings.ToLower(path.Ext(name)))
	f, err := os.Create(file)
	if err != nil {
		return Item{}, err
	}
	n, err := disk.Copy(f, r, c.MaxBytes, func(_, next int64) bool { return next <= c.room() })
	f.Close()
	if errors.Is(err, disk.ErrTooBig) {
		err = fmt.Errorf("arquivo maior que %d MB", c.MaxBytes>>20)
	} else if errors.Is(err, disk.ErrFull) {
		err = errors.New("sem espaço no projetor para este arquivo; tire itens da fila ou apps que não usa")
	}
	if err != nil {
		os.Remove(file)
		return Item{}, err
	}
	it := Item{ID: id, Name: safeName.Replace(name), Kind: k, URL: c.LocalURL + "/media/" + filepath.Base(file), File: file, Size: n}
	c.add(it)
	return it, nil
}

// AddLink coloca um link http(s) na fila (mp4, mp3, m3u8…).
func (c *Caster) AddLink(raw, name string) (Item, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || len(raw) > 2000 {
		return Item{}, errors.New("link inválido (use http ou https)")
	}
	k, ok := KindOf(u.Path)
	if !ok {
		k = Video // streams sem extensao: tenta como video
	}
	if isPage(u) {
		k = Web
		if name == "" {
			name = "YouTube"
		}
	}
	if name == "" {
		name = path.Base(u.Path)
	}
	it := Item{ID: randID(), Name: safeName.Replace(name), Kind: k, URL: u.String()}
	c.add(it)
	return it, nil
}

func (c *Caster) add(it Item) {
	c.mu.Lock()
	c.queue = append(c.queue, it)
	if len(c.queue) > 50 { // sai o mais antigo, nunca o que esta tocando
		if c.cur == 0 {
			c.drop(1)
		} else {
			c.drop(0)
		}
	}
	c.mu.Unlock()
}

func (c *Caster) drop(i int) {
	if c.queue[i].File != "" {
		os.Remove(c.queue[i].File)
		os.Remove(c.thumbPath(c.queue[i].ID))
	}
	c.queue = append(c.queue[:i], c.queue[i+1:]...)
	if c.cur >= i && c.cur > 0 {
		c.cur--
	}
}

// Queue devolve a fila e o indice atual.
func (c *Caster) Queue() ([]Item, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]Item(nil), c.queue...), c.cur
}

// Remove tira da fila (e apaga o arquivo).
func (c *Caster) Remove(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i, it := range c.queue {
		if it.ID == id {
			c.drop(i)
			return
		}
	}
}

// Move leva o item para a posicao `to` da fila; o que esta tocando continua sendo o atual.
func (c *Caster) Move(id string, to int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	from := slices.IndexFunc(c.queue, func(it Item) bool { return it.ID == id })
	if from < 0 || to < 0 || to >= len(c.queue) {
		return errors.New("item fora da fila")
	}
	playing := c.queue[c.cur].ID
	it := c.queue[from]
	c.queue = slices.Insert(slices.Delete(c.queue, from, from+1), to, it)
	c.cur = slices.IndexFunc(c.queue, func(it Item) bool { return it.ID == playing })
	return nil
}

const MaxThumb = 64 << 10

func (c *Caster) thumbPath(id string) string { return filepath.Join(c.Dir, id+".thumb.jpg") }

// SetThumb guarda a miniatura (JPEG pequeno) de um arquivo enviado.
func (c *Caster) SetThumb(id string, b []byte) error {
	if cfg, err := jpeg.DecodeConfig(bytes.NewReader(b)); err != nil || len(b) > MaxThumb || cfg.Width > 640 || cfg.Height > 640 {
		return errors.New("miniatura inválida (JPEG de até 64 KB)")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	i := slices.IndexFunc(c.queue, func(it Item) bool { return it.ID == id })
	if i < 0 || c.queue[i].File == "" {
		return errors.New("item fora da fila")
	}
	if err := os.WriteFile(c.thumbPath(id), b, 0o644); err != nil {
		return err
	}
	c.queue[i].Thumb = true
	return nil
}

// Photo devolve a imagem de um item da fila: a miniatura ou, sem ela, a propria foto enviada.
func (c *Caster) Photo(id string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, it := range c.queue {
		if it.ID == id && it.Thumb {
			return c.thumbPath(id), true
		}
		if it.ID == id && it.Kind == Image && it.File != "" {
			return it.File, true
		}
	}
	return "", false
}

// Play toca o item (id) ou anda na fila (step = +1/-1 quando id vazio).
func (c *Caster) Play(ctx context.Context, id string, step int) (Item, error) {
	c.mu.Lock()
	idx := -1
	if id != "" {
		for i, it := range c.queue {
			if it.ID == id {
				idx = i
			}
		}
	} else if len(c.queue) > 0 {
		idx = c.cur + step
	}
	if idx < 0 || idx >= len(c.queue) {
		c.mu.Unlock()
		return Item{}, errors.New("nada para tocar")
	}
	c.cur = idx
	it := c.queue[idx]
	c.mu.Unlock()
	if it.Kind == Web {
		_, err := c.Run(ctx, "am", "start", "-a", "android.intent.action.VIEW", "-d", it.URL)
		return it, err
	}
	_, err := c.Run(ctx, "am", "start", "-n", Player, "--es", "id", it.ID, "--es", "url", it.URL, "--es", "kind", string(it.Kind), "--es", "title", it.Name)
	return it, err
}

// Auto diz se a fila toca em sequencia.
func (c *Caster) Auto() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return !c.noAuto
}

func (c *Caster) SetAuto(on bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.noAuto = !on
}

// Ended: o player acabou o item id. Passa a fila para o proximo e o devolve; aviso atrasado ou
// repetido nao anda. Nao abre nada: um "am start" aqui acenderia a tela apagada ou tomaria a frente
// de outro app. Quem abre e o proprio player, se ainda estiver na tela.
func (c *Caster) Ended(id string) (Item, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.noAuto || c.cur+1 >= len(c.queue) || c.queue[c.cur].ID != id {
		return Item{}, false
	}
	c.cur++
	return c.queue[c.cur], true
}

var cmds = map[string]bool{"play": true, "pause": true, "toggle": true, "seek": true, "rel": true, "speed": true, "boost": true, "eq": true, "stop": true}

// Control manda um comando ao player (valor numerico validado).
func (c *Caster) Control(ctx context.Context, cmd, v string) error {
	if !cmds[cmd] {
		return errors.New("comando desconhecido")
	}
	if v != "" {
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || (cmd == "speed" && (f < 0.25 || f > 3)) || (cmd == "boost" && (f < 0 || f > 2000)) {
			return errors.New("valor inválido")
		}
	}
	args := []string{"start", "-n", Player, "--es", "cmd", cmd}
	if v != "" {
		args = append(args, "--es", "v", v)
	}
	_, err := c.Run(ctx, "am", args...)
	return err
}

// Status le o estado que o player escreveu (vazio = nada tocando).
func (c *Caster) Status(ctx context.Context) json.RawMessage {
	out, err := c.Run(ctx, "cat", c.State)
	if err != nil || !json.Valid(out) || len(out) == 0 {
		return json.RawMessage("null")
	}
	return out
}

// Files serve os arquivos enviados (so para o servidor local 127.0.0.1).
func (c *Caster) Files() http.Handler {
	return http.StripPrefix("/media/", http.FileServer(http.Dir(c.Dir)))
}

// isPage: links de pagina de video (nao arquivo) que o app do aparelho sabe abrir.
func isPage(u *url.URL) bool {
	h := strings.TrimPrefix(strings.ToLower(u.Host), "www.")
	switch h {
	case "youtube.com", "m.youtube.com", "youtu.be", "music.youtube.com":
		return true
	}
	return false
}
