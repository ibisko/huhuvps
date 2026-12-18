//go:build linux

package ipv6

import "os/exec"

// addrs 执行 ip，输出本机所有网卡上的地址，每个 inet6 地址一行，后面跟着它的标记。
func addrs() ([]byte, error) {
	return exec.Command("ip", "-o", "-6", "addr", "show").Output()
}
