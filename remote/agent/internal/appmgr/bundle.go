package appmgr

// Apps divididos (APKM, XAPK, APKS): um zip com o APK base e um APK por processador, densidade de
// tela e idioma. Instala so as partes que servem ao aparelho, numa sessao do gerenciador de pacotes.

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/disk"
)

var (
	abis      = map[string]string{"armeabi": "armeabi", "armeabi_v7a": "armeabi-v7a", "arm64_v8a": "arm64-v8a", "x86": "x86", "x86_64": "x86_64"}
	densities = map[string]int{"ldpi": 120, "mdpi": 160, "tvdpi": 213, "hdpi": 240, "xhdpi": 320, "xxhdpi": 480, "xxxhdpi": 640}
	sessionRe = regexp.MustCompile(`\[(\d+)\]`)
)

// Install instala um APK comum ou um pacote dividido, pelo conteudo, e apaga o arquivo.
func Install(ctx context.Context, run Runner, file string) error {
	z, err := zip.OpenReader(file)
	if err != nil {
		os.Remove(file)
		return errors.New("o arquivo não é um APK nem um pacote APKM, XAPK ou APKS")
	}
	defer os.Remove(file)
	defer z.Close()
	if slices.ContainsFunc(z.File, func(f *zip.File) bool { return f.Name == "AndroidManifest.xml" }) {
		return InstallFile(ctx, run, file)
	}
	abi, _ := run(ctx, "getprop", "ro.product.cpu.abilist")
	dpi, _ := run(ctx, "getprop", "ro.sf.lcd_density")
	d, _ := strconv.Atoi(strings.TrimSpace(string(dpi)))
	if d == 0 {
		d = densities["xhdpi"]
	}
	parts, err := pickSplits(z.File, strings.Split(strings.TrimSpace(string(abi)), ","), d)
	if err != nil {
		return err
	}
	return installSplits(ctx, run, filepath.Dir(file), parts)
}

// pickSplits escolhe o base, os modulos, todos os idiomas, um processador e uma densidade.
func pickSplits(files []*zip.File, device []string, dpi int) ([]*zip.File, error) {
	type split struct {
		f           *zip.File
		module, abi string
		dpi         int
	}
	var all []split
	base := false
	for _, f := range files {
		n := strings.ToLower(path.Base(f.Name))
		switch {
		case n == "toc.pb":
			return nil, errors.New("pacote gerado pelo bundletool não é suportado; use APK, APKM ou XAPK")
		case strings.HasSuffix(n, ".obb"):
			return nil, errors.New("este app traz arquivos extras (OBB), que ainda não são instalados pelo painel")
		case !strings.HasSuffix(n, ".apk"):
			continue
		}
		s := split{f: f}
		if module, cfg, ok := strings.Cut(strings.TrimSuffix(n, ".apk"), "config."); ok {
			s.module, s.abi, s.dpi = module, abis[cfg], densities[cfg]
		} else {
			base = true
		}
		all = append(all, s)
	}
	if !base {
		return nil, errors.New("o pacote não tem o APK principal")
	}
	abi, hasABI := "", false
	for _, want := range device {
		if slices.ContainsFunc(all, func(s split) bool { hasABI = hasABI || s.abi != ""; return s.abi == want && want != "" }) {
			abi = want
			break
		}
	}
	if hasABI && abi == "" {
		return nil, fmt.Errorf("este pacote não tem versão para o processador do projetor (%s)", strings.Join(device, ", "))
	}
	best := map[string]int{} // modulo -> densidade: a menor que cobre a tela, senao a maior
	for _, s := range all {
		b := best[s.module]
		if s.dpi > 0 && (b == 0 || b < dpi && s.dpi > b || b >= dpi && s.dpi >= dpi && s.dpi < b) {
			best[s.module] = s.dpi
		}
	}
	var out []*zip.File
	var total uint64
	for _, s := range all {
		if s.abi != "" && s.abi != abi || s.dpi != 0 && s.dpi != best[s.module] {
			continue
		}
		total += s.f.UncompressedSize64
		if s.f.UncompressedSize64 > MaxAPK || total > MaxAPK {
			return nil, fmt.Errorf("app maior que %d MB", MaxAPK>>20)
		}
		out = append(out, s.f)
	}
	return out, nil
}

func installSplits(ctx context.Context, run Runner, dir string, parts []*zip.File) (err error) {
	tmp, err := os.MkdirTemp(dir, "splits-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := os.Chmod(tmp, 0o755); err != nil { // quem le e o system_server
		return err
	}
	var total uint64
	for _, f := range parts {
		total += f.UncompressedSize64
	}
	installMu.Lock()
	defer installMu.Unlock()
	if int64(total) > disk.Room(dir) {
		return errNoRoom
	}
	out, err := pmOK(run(ctx, "pm", "install-create", "-r", "-S", strconv.FormatUint(total, 10)))
	if err != nil {
		return err
	}
	m := sessionRe.FindStringSubmatch(out)
	if m == nil {
		return fmt.Errorf("o Android não abriu a instalação: %s", out)
	}
	id := m[1]
	defer func() {
		if err != nil {
			_, _ = run(context.WithoutCancel(ctx), "pm", "install-abandon", id)
		}
	}()
	for i, f := range parts {
		name := strconv.Itoa(i) + ".apk"
		p := filepath.Join(tmp, name)
		if err := extract(f, p); err != nil {
			return err
		}
		if _, err := pmOK(run(ctx, "pm", "install-write", "-S", strconv.FormatUint(f.UncompressedSize64, 10), id, name, p)); err != nil {
			return err
		}
		os.Remove(p) // ja esta na sessao: nao ocupa o disco duas vezes
	}
	_, err = pmOK(run(ctx, "pm", "install-commit", id))
	return err
}

// extract grava uma parte; o tamanho declarado no zip e o limite.
func extract(f *zip.File, dst string) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	w, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	n, err := io.Copy(w, io.LimitReader(r, int64(f.UncompressedSize64)+1))
	if e := w.Close(); err == nil {
		err = e
	}
	if err == nil && uint64(n) != f.UncompressedSize64 {
		err = errors.New("pacote corrompido")
	}
	return err
}

// pmOK trata a resposta do pm, que nem sempre falha pelo codigo de saida.
func pmOK(out []byte, err error) (string, error) {
	s := strings.TrimSpace(string(out))
	if err != nil {
		return s, err
	}
	if !strings.Contains(s, "Success") {
		if s == "" {
			s = "falha ao instalar"
		}
		return s, errors.New(s)
	}
	return s, nil
}
