// Package schedule implementa o programador ("pausar/apagar a luz/desligar daqui a X").
package schedule

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"sync"
	"time"

	"github.com/L1NDS0N/hy300-debloat-rk3326/remote/agent/internal/disk"
)

// Acoes aceitas, executadas na ordem abaixo.
var validActions = []string{"pause", "sleep", "poweroff"}

// ErrInvalid indica agendamento sem acao valida ou no passado.
var ErrInvalid = errors.New("agendamento invalido")

// Job e um agendamento ativo.
type Job struct {
	At      time.Time `json:"at"`
	Actions []string  `json:"actions"`
}

// late e o atraso aceito. O projetor desligado na hora marcada nao pode apagar sozinho ao ser ligado
// horas depois; ja um agente que so reiniciou (atualizacao, queda) ainda cumpre o combinado.
const late = 2 * time.Minute

// Scheduler guarda um unico agendamento (o painel substitui o anterior).
// O relogio e externo: Tick(now) e chamado a cada segundo, o que torna os testes deterministicos.
type Scheduler struct {
	mu   sync.Mutex
	job  *Job
	path string               // onde persistir ("" = memoria)
	Exec func(action string) error
}

// New carrega o agendamento salvo em path, se houver.
func New(path string, exec func(string) error) *Scheduler {
	s := &Scheduler{path: path, Exec: exec}
	if path != "" {
		if b, err := os.ReadFile(path); err == nil {
			var j Job
			if json.Unmarshal(b, &j) == nil && len(j.Actions) > 0 {
				s.job = &j
			}
		}
	}
	return s
}

// Set agenda as acoes para o instante at.
func (s *Scheduler) Set(now, at time.Time, actions []string) (Job, error) {
	var ordered []string
	for _, v := range validActions {
		for _, a := range actions {
			if a == v {
				ordered = append(ordered, v)
				break
			}
		}
	}
	if len(ordered) == 0 || !at.After(now) {
		return Job{}, ErrInvalid
	}
	j := Job{At: at, Actions: ordered}
	s.mu.Lock()
	s.job = &j
	s.mu.Unlock()
	s.save()
	return j, nil
}

// Get devolve o agendamento ativo, se houver.
func (s *Scheduler) Get() *Job {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.job == nil {
		return nil
	}
	j := *s.job
	return &j
}

// Cancel remove o agendamento.
func (s *Scheduler) Cancel() {
	s.mu.Lock()
	s.job = nil
	s.mu.Unlock()
	s.save()
}

// Tick dispara o agendamento vencido, ou o descarta se passou demais da hora. Devolve as acoes executadas.
func (s *Scheduler) Tick(now time.Time) []string {
	s.mu.Lock()
	j := s.job
	if j == nil || now.Before(j.At) {
		s.mu.Unlock()
		return nil
	}
	s.job = nil
	s.mu.Unlock()
	s.save()
	if d := now.Sub(j.At); d > late {
		log.Printf("programador: %v venceu ha %s, com o projetor desligado; descartado", j.Actions, d.Round(time.Second))
		return nil
	}
	for _, a := range j.Actions {
		if s.Exec != nil {
			_ = s.Exec(a)
		}
	}
	return j.Actions
}

func (s *Scheduler) save() {
	if s.path == "" {
		return
	}
	s.mu.Lock()
	j := s.job
	s.mu.Unlock()
	if j == nil {
		_ = os.Remove(s.path)
		return
	}
	b, _ := json.Marshal(j)
	_ = disk.Write(s.path, b)
}
