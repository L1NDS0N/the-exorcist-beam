package disk

import (
	"math"
	"syscall"
)

func free(dir string) (int64, bool) {
	var s syscall.Statfs_t
	if err := syscall.Statfs(dir, &s); err != nil || s.Bsize <= 0 {
		return 0, false
	}
	n := s.Bavail
	if m := uint64(math.MaxInt64) / uint64(s.Bsize); n > m {
		n = m
	}
	return int64(n) * int64(s.Bsize), true
}
