//go:build darwin

package sync

import (
	"os"
	"syscall"
)

func creationTime(info os.FileInfo) int64 {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return info.ModTime().UnixMilli()
	}
	return stat.Birthtimespec.Sec*1000 + stat.Birthtimespec.Nsec/1e6
}
