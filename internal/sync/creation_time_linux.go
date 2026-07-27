//go:build linux

package sync

import "os"

func creationTime(info os.FileInfo) int64 {
	return info.ModTime().UnixMilli()
}
