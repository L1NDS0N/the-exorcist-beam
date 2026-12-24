package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/disk"
	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/update"
)

// Atualizacao sozinha (#37): com o projetor parado, instala a release estavel sem perguntar. O agente
// troca primeiro e, se o novo nao subir, o anterior volta (update.Swap); depois vem o app. As notas
// so aparecem quando alguem voltar a usar, porque um aviso acende a luz.

// AutoUpdate sao as conexoes com o aparelho.
type AutoUpdate struct {
	State string                         // arquivo com a troca em andamento
	Bin   string                         // caminho do agente em disco
	Idle  func(ctx context.Context) bool // ninguem usando nem assistindo ha um tempo
	Used  func(ctx context.Context) bool // alguem acabou de mexer, com a luz acesa
	Dark  func(ctx context.Context) bool // tela preta do "apagar a luz" na frente
	Swap  func() error                   // agenda a troca; o agente sai em seguida
	Every time.Duration                  // intervalo entre as conferencias
}

type autoState struct {
	Tag     string `json:"tag,omitempty"`     // versao que esta entrando
	Notes   string `json:"notes,omitempty"`   // para mostrar depois
	Swapped bool   `json:"swapped,omitempty"` // o agente saiu para dar lugar a ela
	Failed  string `json:"failed,omitempty"`  // nao subiu: esta versao nao e tentada de novo sozinha
}

func (a *AutoUpdate) load() (st autoState) {
	if b, err := os.ReadFile(a.State); err == nil {
		_ = json.Unmarshal(b, &st)
	}
	return st
}

func (a *AutoUpdate) save(st autoState) {
	b, _ := json.Marshal(st)
	if err := disk.Write(a.State, b); err != nil {
		log.Printf("atualizacao automatica: %v", err)
	}
}

// wait espera ok, conferindo de tempos em tempos. false = acabou o prazo do ctx.
func (a *AutoUpdate) wait(ctx context.Context, ok func(context.Context) bool) bool {
	for {
		c, cancel := context.WithTimeout(ctx, 15*time.Second)
		done := ok(c)
		cancel()
		if done {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(a.Every):
		}
	}
}

func (s *Server) autoOn() bool { return s.Auto != nil && s.serverCfg().AutoUpdate }

// autoInstall espera o projetor ficar parado e troca o agente. Volta sem fazer nada se o prazo do ctx
// acabar, se a opcao for desligada ou se esta versao ja falhou antes.
func (s *Server) autoInstall(ctx context.Context, rel update.Release) error {
	a := s.Auto
	if a.load().Failed == rel.Tag {
		return nil
	}
	idle := func(c context.Context) bool { return !s.autoOn() || a.Idle(c) }
	if !a.wait(ctx, idle) || !s.autoOn() {
		return nil
	}
	st := a.load()
	if st.Tag == "" { // senao ja foi baixada numa parada anterior, e so falta trocar
		log.Printf("atualizacao automatica: baixando %s", rel.Tag)
		st = autoState{Tag: rel.Tag, Notes: rel.Notes}
		a.save(st) // antes de trocar o binario: se a energia cair agora, o novo termina o servico no boot
		c, cancel := context.WithTimeout(ctx, 10*time.Minute)
		err := s.Update.Install(c, rel)
		cancel()
		if err != nil {
			a.save(autoState{})
			return err
		}
	}
	if !a.wait(ctx, idle) || !s.autoOn() { // alguem voltou a usar durante o download: fica para a proxima parada
		return nil
	}
	st.Swapped = true
	a.save(st)
	if err := a.Swap(); err != nil {
		return err
	}
	log.Printf("atualizacao automatica: reiniciando na %s", st.Tag)
	s.exit()
	return nil
}

// autoFinish roda ao subir: conclui a troca que o agente anterior comecou.
func (s *Server) autoFinish(ctx context.Context) {
	a := s.Auto
	st := a.load()
	switch {
	case st.Tag == "":
	case st.Tag == s.Version:
		if err := s.autoAPK(ctx); err != nil {
			log.Printf("atualizacao automatica: app: %v", err)
		}
		a.save(autoState{})
		if s.serverCfg().Notify.Updates {
			go s.noticeWhenUsed(ctx, "Atualizado para a "+st.Tag, firstLines(st.Notes, 6))
		}
	case st.Swapped:
		log.Printf("atualizacao automatica: a %s nao subiu; voltou a %s", st.Tag, s.Version)
		a.save(autoState{Failed: st.Tag})
		go s.noticeWhenUsed(ctx, "Atualização", "A versão "+st.Tag+" não funcionou aqui. O projetor continua na "+s.Version+".")
	default: // a energia caiu antes da troca: a proxima verificacao recomeca
		a.save(autoState{})
	}
}

func (s *Server) noticeWhenUsed(ctx context.Context, title, msg string) {
	if s.Auto.wait(ctx, s.Auto.Used) {
		s.notice(title, msg)
	}
}

// autoAPK instala o app da mesma release com o projetor parado. Instalar fecha o app, e com ele a tela
// preta: se a luz estava apagada, apaga de novo.
func (s *Server) autoAPK(ctx context.Context) error {
	var rel update.Release
	var err error
	for i := range 5 { // recem-ligado, a rede pode demorar
		if i > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(s.Auto.Every):
			}
		}
		c, cancel := context.WithTimeout(ctx, 30*time.Second)
		rel, err = s.Update.Latest(c)
		cancel()
		if err == nil {
			break
		}
	}
	if err != nil {
		return err
	}
	c, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	dst, err := s.fetchAPK(c, rel)
	if err != nil || dst == "" {
		return err
	}
	defer os.Remove(dst)
	if !s.Auto.wait(ctx, s.Auto.Idle) {
		return ctx.Err()
	}
	dark := s.Auto.Dark(ctx)
	err = s.installAPK(dst)
	if dark && s.Sleep != nil {
		c, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		if e := s.Sleep(c); e != nil {
			log.Printf("atualizacao automatica: a luz nao apagou de novo: %v", e)
		}
	}
	return err
}

// fetchAPK baixa e confere o app da release. "" = o instalado ja e esse.
func (s *Server) fetchAPK(ctx context.Context, rel update.Release) (string, error) {
	f, ok := s.Update.(apkFetcher)
	if !ok {
		return "", nil
	}
	dst := filepath.Join(s.TmpDir, "beam-update.apk")
	sum, err := f.FetchAPK(ctx, rel, dst)
	if err != nil {
		return "", err
	}
	if out, err := s.Runner.Run(ctx, "pm", "path", "io.hy300.painel"); err == nil {
		cur := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(string(out)), "package:"))
		if cur != "" && fileSum(cur) == sum {
			os.Remove(dst)
			return "", nil
		}
	}
	return dst, nil
}

func (s *Server) installAPK(path string) error {
	c, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	out, err := s.Runner.Run(c, "pm", "install", "-r", path)
	if err != nil || !strings.Contains(string(out), "Success") {
		return fmt.Errorf("pm install: %v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}
