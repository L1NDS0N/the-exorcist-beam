package adbwifi

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"strings"
	"time"
)

// scrcpy-server oficial (Genymobile/scrcpy, Apache 2.0). Baixado na primeira
// vez e conferido pelo SHA-256 publicado em SHA256SUMS.txt da release.
const (
	ScrcpyVersion = "5.2"
	ScrcpyURL     = "https://github.com/Genymobile/scrcpy/releases/download/v5.2/scrcpy-server-v5.2"
	ScrcpySHA256  = "24c077cb675b72adfa759e9d46a561585201a999fba172e196de85c71aae7e56"
	scrcpyRemote  = "/data/local/tmp/scrcpy-server-exorcist.jar"
)

// ScrcpyJar devolve o jar em cache (path), baixando e conferindo se faltar.
func ScrcpyJar(ctx context.Context, path string) ([]byte, error) {
	if b, err := os.ReadFile(path); err == nil && sumOK(b) {
		return b, nil
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", ScrcpyURL, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("adbwifi: download do scrcpy-server: %s", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if !sumOK(b) {
		return nil, errors.New("adbwifi: scrcpy-server com SHA-256 errado")
	}
	return b, os.WriteFile(path, b, 0o644)
}

func sumOK(b []byte) bool {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:]) == ScrcpySHA256
}

// MirrorOpts sao as opcoes do espelho.
type MirrorOpts struct {
	Width, Height, DPI int // tela virtual (new_display)
	BitRate            int
	MaxFPS             int
	Audio              bool
	OnDisplay          func(id string) // avisa o numero da tela virtual criada
}

func (o MirrorOpts) args(scid string) []string {
	if o.Width == 0 {
		o.Width, o.Height, o.DPI = 1280, 720, 160
	}
	if o.BitRate == 0 {
		o.BitRate = 4_000_000
	}
	if o.MaxFPS == 0 {
		o.MaxFPS = 30
	}
	a := []string{
		"scid=" + scid, "log_level=info", "tunnel_forward=true",
		"video_codec=h264", fmt.Sprintf("video_bit_rate=%d", o.BitRate), fmt.Sprintf("max_fps=%d", o.MaxFPS),
		fmt.Sprintf("new_display=%dx%d/%d", o.Width, o.Height, o.DPI),
		"control=false", "send_device_meta=false", "send_dummy_byte=false",
		"cleanup=true", "power_on=true",
	}
	if o.Audio {
		a = append(a, "audio=true", "audio_codec=aac", "audio_bit_rate=128000")
	} else {
		a = append(a, "audio=false")
	}
	return a
}

// Packet e um pacote ja no formato do MirrorService do APK.
type Packet struct {
	Type byte // 1 cfg video, 2 quadro, 3 cfg audio (ASC), 4 AAC, 5 aviso, 6 vida
	PTS  int64
	Data []byte
}

// Mirror empurra o jar, inicia o scrcpy-server e entrega os pacotes em out
// ate ctx acabar ou o celular cair.
func Mirror(ctx context.Context, c *Conn, jar []byte, o MirrorOpts, out chan<- Packet) error {
	if err := c.Push(jar, scrcpyRemote, 0o644); err != nil {
		return err
	}
	scid := fmt.Sprintf("%08x", rand.Uint32()&0x7fffffff)
	cmd := "CLASSPATH=" + scrcpyRemote + " app_process / com.genymobile.scrcpy.Server " + ScrcpyVersion + " " + strings.Join(o.args(scid), " ")
	sh, err := c.Open("shell:" + cmd)
	if err != nil {
		return err
	}
	defer sh.Close()
	go func() { // log do servidor (erros de opcao, Android sem suporte...)
		b := make([]byte, 4096)
		for {
			n, err := sh.Read(b)
			if n > 0 {
				log.Printf("scrcpy: %s", strings.TrimSpace(string(b[:n])))
				if id := displayID(string(b[:n])); id != "" && o.OnDisplay != nil {
					go o.OnDisplay(id)
				}
			}
			if err != nil {
				return
			}
		}
	}()
	sock := "localabstract:scrcpy_" + scid
	var video, audio *Stream
	for i := 0; i < 50 && video == nil; i++ { // o servidor leva ~1 s para ouvir
		if video, err = c.Open(sock); err != nil {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(100 * time.Millisecond):
			}
		}
	}
	if video == nil {
		return fmt.Errorf("adbwifi: scrcpy nao abriu o socket: %w", err)
	}
	defer video.Close()
	if o.Audio {
		if audio, err = c.Open(sock); err != nil {
			return err
		}
		defer audio.Close()
	}
	errc := make(chan error, 2)
	go func() { errc <- readScrcpy(video, 1, out) }()
	if audio != nil {
		go func() { errc <- readScrcpy(audio, 3, out) }()
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errc:
		return err
	}
}

// readScrcpy (scrcpy 5.x) le [codec id u32], metas de sessao [bit63|..][w][h] e pacotes [pts_flags u64][tam u32][dados].
// base 1 = video (1/2), base 3 = audio (3/4).
func readScrcpy(r io.Reader, base byte, out chan<- Packet) error {
	h := make([]byte, 12)
	if _, err := io.ReadFull(r, h[:4]); err != nil {
		return err
	}
	if c := binary.BigEndian.Uint32(h); c == 1 {
		return errors.New("adbwifi: scrcpy recusou a configuracao (veja o log)")
	} else if c == 0 {
		return nil // audio desativado pelo celular (Android < 11 ou sem permissao)
	}
	for {
		if _, err := io.ReadFull(r, h); err != nil {
			return err
		}
		pf := binary.BigEndian.Uint64(h)
		if pf>>63 == 1 { // meta de sessao (nova resolucao), sem carga
			continue
		}
		n := binary.BigEndian.Uint32(h[8:])
		if n > 4<<20 {
			return errors.New("adbwifi: pacote scrcpy grande demais")
		}
		data := make([]byte, n)
		if _, err := io.ReadFull(r, data); err != nil {
			return err
		}
		p := Packet{Type: base + 1, PTS: int64(pf & (1<<61 - 1)), Data: data}
		if pf>>62&1 == 1 {
			p.Type, p.PTS = base, 0
		}
		out <- p
	}
}
