//go:build windows

package sync

import (
	"os"
	"syscall"
)

func creationTime(info os.FileInfo) int64 {
	stat, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if !ok {
		return info.ModTime().UnixMilli()
	}
	return stat.CreationTime.Nanoseconds() / 1e6
}
