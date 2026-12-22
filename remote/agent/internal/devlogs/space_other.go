//go:build !linux

package devlogs

func diskSpace(string) (free, total int64) { return 0, 0 }

// AppendStdout: so faz sentido no projetor (Linux).
func AppendStdout(string) {}
