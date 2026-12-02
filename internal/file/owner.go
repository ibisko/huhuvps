package file

import (
	"os"
	"os/user"
	"strconv"
	"syscall"
)

// ownerGroup 返回文件的所有者和所属组，查不到名称时用数字 ID 代替。
func ownerGroup(info os.FileInfo) (owner, group string) {
	st := info.Sys().(*syscall.Stat_t)
	owner, group = strconv.FormatUint(uint64(st.Uid), 10), strconv.FormatUint(uint64(st.Gid), 10)
	if u, err := user.LookupId(owner); err == nil {
		owner = u.Username
	}
	if g, err := user.LookupGroupId(group); err == nil {
		group = g.Name
	}
	return
}
