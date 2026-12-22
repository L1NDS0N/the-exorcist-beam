// Package sounds busca sons de meme no MyInstants (#68), sob demanda. O MyInstants nao
// tem API: o agente le a pagina de busca e tira so o titulo e a URL do mp3. O mp3 toca
// direto do servidor deles; aqui nada e baixado nem guardado alem de um cache curto.
package sounds

import (
	"context"
	"errors"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	Base     = "https://www.myinstants.com"
	cacheFor = 10 * time.Minute
	maxCache = 64
	maxHits  = 30
	maxBody  = 1 << 20
)

// Sound e um resultado: nome e o endereco completo do mp3.
type Sound struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

var (
	playRe  = regexp.MustCompile(`play\('(/media/sounds/[^']+\.mp3)'`)
	titleRe = regexp.MustCompile(`class="instant-link[^"]*"[^>]*>([^<]+)<`)
	// ErrBusy: buscas demais em pouco tempo (o site e de terceiros; nada de martelar).
	ErrBusy = errors.New("muitas buscas de som; aguarde um instante")
)

// Parse tira os sons de uma pagina de busca do MyInstants.
func Parse(page string) []Sound {
	var out []Sound
	for _, chunk := range strings.Split(page, `class="instant"`)[1:] {
		p, t := playRe.FindStringSubmatch(chunk), titleRe.FindStringSubmatch(chunk)
		if p == nil || t == nil {
			continue
		}
		title := strings.TrimSpace(html.UnescapeString(t[1]))
		path := html.UnescapeString(p[1])
		if title == "" || strings.Contains(path, "..") {
			continue
		}
		out = append(out, Sound{Title: title, URL: Base + path})
		if len(out) == maxHits {
			break
		}
	}
	return out
}

// Valid diz se u e um mp3 do MyInstants (o unico som aceito como reacao).
func Valid(u string) bool {
	x, err := url.Parse(u)
	return err == nil && x.Scheme == "https" && x.Host == "www.myinstants.com" &&
		strings.HasPrefix(x.Path, "/media/sounds/") && strings.HasSuffix(x.Path, ".mp3") && !strings.Contains(x.Path, "..")
}

type entry struct {
	at   time.Time
	hits []Sound
}

// Finder busca com cache em memoria e limite de frequencia.
type Finder struct {
	Client *http.Client
	Now    func() time.Time
	// Base troca o site (testes).
	Base string

	mu    sync.Mutex
	cache map[string]entry
	calls []time.Time
}

func New() *Finder {
	return &Finder{Client: &http.Client{Timeout: 8 * time.Second}, Now: time.Now, Base: Base, cache: map[string]entry{}}
}

func norm(q string) string { return strings.ToLower(strings.Join(strings.Fields(q), " ")) }

// Search devolve os sons para q (vazio = os mais populares). No maximo 10 idas ao site por minuto.
func (f *Finder) Search(ctx context.Context, q string) ([]Sound, error) {
	q = norm(q)
	if len([]rune(q)) > 60 {
		q = string([]rune(q)[:60])
	}
	now := f.Now()
	f.mu.Lock()
	if e, ok := f.cache[q]; ok && now.Sub(e.at) < cacheFor {
		f.mu.Unlock()
		return e.hits, nil
	}
	keep := f.calls[:0]
	for _, t := range f.calls {
		if now.Sub(t) < time.Minute {
			keep = append(keep, t)
		}
	}
	f.calls = keep
	if len(f.calls) >= 10 {
		f.mu.Unlock()
		return nil, ErrBusy
	}
	f.calls = append(f.calls, now)
	f.mu.Unlock()

	u := f.Base + "/pt/index/br/"
	if q != "" {
		u = f.Base + "/pt/search/?name=" + url.QueryEscape(q)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; painel-projetor)")
	res, err := f.Client.Do(req)
	if err != nil {
		return nil, errors.New("MyInstants fora do ar")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, errors.New("MyInstants respondeu " + res.Status)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, maxBody))
	if err != nil {
		return nil, err
	}
	hits := Parse(string(b))
	if hits == nil {
		hits = []Sound{}
	}
	f.mu.Lock()
	if len(f.cache) >= maxCache {
		for k, e := range f.cache {
			if now.Sub(e.at) >= cacheFor || len(f.cache) >= maxCache {
				delete(f.cache, k)
			}
		}
	}
	f.cache[q] = entry{now, hits}
	f.mu.Unlock()
	return hits, nil
}
