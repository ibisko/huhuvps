//go:build darwin

package file

import (
	"os"
	"syscall"
	"time"
)

// birthTime 返回文件的创建时间。
func birthTime(_ string, info os.FileInfo) *time.Time {
	st := info.Sys().(*syscall.Stat_t)
	t := time.Unix(st.Birthtimespec.Sec, st.Birthtimespec.Nsec)
	return &t
}
