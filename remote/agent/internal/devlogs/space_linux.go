package devlogs

import (
	"os"
	"syscall"
)

func diskSpace(p string) (free, total int64) {
	var st syscall.Statfs_t
	if syscall.Statfs(p, &st) != nil {
		return 0, 0
	}
	return int64(st.Bavail) * int64(st.Bsize), int64(st.Blocks) * int64(st.Bsize)
}

// AppendStdout reabre o stdout/stderr (redirecionados pelo APK com `>` para path) em modo
// append. Sem isso, zerar o arquivo deixaria o agente escrevendo no deslocamento antigo
// (arquivo esparso que parece do mesmo tamanho). Nada acontece se o stdout nao for path.
func AppendStdout(path string) {
	var a, b syscall.Stat_t
	if syscall.Fstat(1, &a) != nil || syscall.Stat(path, &b) != nil || a.Ino != b.Ino || a.Dev != b.Dev {
		return
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return
	}
	defer f.Close()
	_ = syscall.Dup3(int(f.Fd()), 1, 0)
	_ = syscall.Dup3(int(f.Fd()), 2, 0)
}
