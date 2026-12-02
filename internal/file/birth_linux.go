//go:build linux

package file

import (
	"os"
	"time"

	"golang.org/x/sys/unix"
)

// birthTime 返回文件的创建时间。Linux 上只有 ext4、xfs、btrfs 等文件系统记录了创建时间，
// 文件系统不支持时返回 nil。
func birthTime(path string, _ os.FileInfo) *time.Time {
	var st unix.Statx_t
	if unix.Statx(unix.AT_FDCWD, path, unix.AT_SYMLINK_NOFOLLOW, unix.STATX_BTIME, &st) != nil || st.Mask&unix.STATX_BTIME == 0 {
		return nil
	}
	t := time.Unix(st.Btime.Sec, int64(st.Btime.Nsec))
	return &t
}
