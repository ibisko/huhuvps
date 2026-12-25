// Package ipv6 查找本机的公网 IPv6 地址，并约定 server 和 client 之间怎么同步它。
//
// server 定时 ping client。
// client 发现接收的 ping 超时，检查 IPv6 是否有变更，有变化才主动上报 IPv6。
// client 发现连接不上 server，就等一段时间再发。
// server 接收到新的 IPv6，修改预指定的配置文件路径（/etc/nginx/conf.d/backend_macmini_ipv6.conf），响应成功。
package ipv6

import (
	"context"
	"errors"
	"net"
	"slices"
	"strings"
)

// LocalIPv6 返回本机的公网 IPv6 地址：跳过临时（temporary）和已弃用（deprecated）的地址，优先取 autoconf secured 的，
// 没有则取第一个；没有时返回错误。
func LocalIPv6(ctx context.Context) (string, error) {
	out, err := addrs(ctx)
	if err != nil {
		return "", err
	}
	if ip := pick(string(out)); ip != "" {
		return ip, nil
	}
	return "", errors.New("no public IPv6 address")
}

// pick 从 addrs 的输出（每行一个 inet6 地址，后面跟着它的标记）里找出公网 IPv6 地址：跳过带 temporary、deprecated
// 标记的行，以及回环、链路本地和 ULA 地址，优先返回带 secured 标记的，没有则返回第一个。
func pick(out string) string {
	first := ""
	for line := range strings.SplitSeq(out, "\n") {
		f := strings.Fields(line)
		i := slices.Index(f, "inet6")
		if i < 0 || i+1 >= len(f) || slices.Contains(f, "temporary") || slices.Contains(f, "deprecated") {
			continue
		}
		addr, _, _ := strings.Cut(strings.SplitN(f[i+1], "%", 2)[0], "/")
		if ip := net.ParseIP(addr); ip != nil && ip.IsGlobalUnicast() && !ip.IsPrivate() {
			if slices.Contains(f, "secured") {
				return ip.String()
			}
			if first == "" {
				first = ip.String()
			}
		}
	}
	return first
}
