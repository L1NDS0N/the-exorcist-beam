// Package device abstrai a execucao de comandos no aparelho.
// No projetor real os comandos rodam localmente (o agente ja e root);
// em testes e no modo simulado usa-se Fake.
package device

import (
	"context"
	"os/exec"
)

// Runner executa um programa sem passar por shell (evita injecao de comandos).
type Runner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

// Local executa no proprio sistema.
type Local struct{}

func (Local) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	return exec.CommandContext(ctx, name, args...).Output()
}
