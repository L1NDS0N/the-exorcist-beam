// Package disk grava os arquivos de estado do agente sem o risco de ficarem pela metade.
// O projetor costuma ser desligado direto na tomada.
package disk

import (
	"math"
	"os"
	"path/filepath"
)

// Reserve e o espaco que nenhum envio pode ocupar: com o /data cheio o Android nao liga direito.
const Reserve = 300 << 20

// Write troca o conteudo de path de uma vez: quem cair no meio fica com a versao anterior inteira.
// Sem o Sync, o nome novo pode chegar ao disco antes dos dados e o arquivo volta vazio.
func Write(path string, b []byte) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if d, e := os.Open(filepath.Dir(path)); e == nil {
		_ = d.Sync() // garante o rename; nem todo sistema aceita sincronizar pasta
		_ = d.Close()
	}
	return nil
}

// Aside tira do caminho um arquivo ilegivel, sem apagar: fica em <path>.corrompido.
func Aside(path string) error { return os.Rename(path, path+".corrompido") }

// Room e quanto ainda cabe em dir sem invadir a reserva (sem leitura = sem limite).
func Room(dir string) int64 {
	n, ok := free(dir)
	if !ok {
		return math.MaxInt64 - 1
	}
	return max(0, n-Reserve)
}
