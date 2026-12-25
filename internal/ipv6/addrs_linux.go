//go:build linux

package ipv6

import (
	"context"
	"os/exec"
)

// addrs 执行 ip，输出本机所有网卡上的地址，每个 inet6 地址一行，后面跟着它的标记。
func addrs(ctx context.Context) ([]byte, error) {
	return exec.CommandContext(ctx, "ip", "-o", "-6", "addr", "show").Output()
}
