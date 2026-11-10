package file

import (
	"os"
	"syscall"
)

// fileOwner returns the UID owning path. ok is false if the file does not
// exist or its owner cannot be determined.
func fileOwner(path string) (uid uint32, ok bool) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, false
	}
	stat, isStat := info.Sys().(*syscall.Stat_t)
	if !isStat {
		return 0, false
	}
	return stat.Uid, true
}
