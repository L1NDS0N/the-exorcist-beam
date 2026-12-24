package api

// Espelho do celular por ADB sem fio (issue #7): o projetor pareia com a Depuracao
// por Wi-Fi do Android 11+ (QR na tela) e sobe o scrcpy-server numa tela virtual,
// que segue funcionando com o celular bloqueado. O video chega ao mesmo receptor
// (MirrorService) do app emissor.

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/adbwifi"
)

func (s *Server) adbMirrorRoutes(m *http.ServeMux) {
	if s.AdbMirror == nil {
		return
	}
	am := s.AdbMirror
	m.HandleFunc("GET /api/adbmirror", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, am.Status()) })
	m.HandleFunc("POST /api/adbmirror/pair", func(w http.ResponseWriter, _ *http.Request) {
		if err := am.StartPairing(); err != nil {
			http.Error(w, "não deu para mostrar o QR no projetor: "+err.Error(), http.StatusBadGateway)
			return
		}
		writeJSON(w, am.Status())
	})
	m.HandleFunc("POST /api/adbmirror/start", func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			Quality string `json:"quality"`
			Audio   *bool  `json:"audio"`
		}
		_ = readJSONOptional(r, &b)
		o := adbwifi.MirrorOpts{Audio: b.Audio == nil || *b.Audio}
		switch b.Quality {
		case "baixa":
			o.Width, o.Height, o.DPI, o.BitRate = 854, 480, 120, 1_500_000
		case "alta":
			o.Width, o.Height, o.DPI, o.BitRate = 1280, 720, 160, 6_000_000
		}
		if err := am.StartMirror(o); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		writeJSON(w, am.Status())
	})
	m.HandleFunc("POST /api/adbmirror/app", func(w http.ResponseWriter, r *http.Request) {
		var b struct {
			App string `json:"app"`
		}
		if !readJSON(w, r, &b) {
			return
		}
		if err := am.OpenApp(b.App); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	m.HandleFunc("POST /api/adbmirror/stop", func(w http.ResponseWriter, _ *http.Request) {
		am.Stop()
		writeJSON(w, am.Status())
	})
	m.HandleFunc("DELETE /api/adbmirror/phone", func(w http.ResponseWriter, _ *http.Request) {
		am.Stop()
		am.Forget()
		writeJSON(w, am.Status())
	})
}

func readJSONOptional(r *http.Request, v any) error {
	if r.ContentLength == 0 {
		return nil
	}
	return json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(v)
}

// AdbMirrorHooks liga o Manager ao projetor: QR no PairService (overlay) e receptor MirrorService.
func (s *Server) AdbMirrorHooks(am *adbwifi.Manager) {
	am.ShowQR = func(text, hint string) error {
		rows, err := qrRows(text)
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if s.Input != nil {
			_ = s.Input.Key(ctx, "wakeup")
		}
		err = s.showPairQR(ctx, "--es", "qr", rows, "--es", "caption", hint, "--ei", "ttl", "120")
		return err
	}
	am.HideQR = s.hidePairing
	am.OpenReceiver = func(key string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, _ = s.Runner.Run(ctx, "appops", "set", "io.hy300.painel", "SYSTEM_ALERT_WINDOW", "allow")
		out, err := s.Runner.Run(ctx, "am", "start-foreground-service", "-n", PhoneMirrorService, "--es", "key", key, "--es", "who", "celular (ADB)", "--es", "from", "127.0.0.1")
		if err == nil && strings.Contains(string(out), "Error") {
			err = errString(strings.TrimSpace(string(out)))
		}
		return err
	}
}
