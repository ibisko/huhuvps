package ipv6

import "testing"

// TestPick 用 macOS 的 ifconfig 和 Linux 的 ip 的真实输出格式做样例，地址用的是文档专用的 2001:db8:: 前缀。
func TestPick(t *testing.T) {
	tests := []struct {
		name string
		out  string
		want string
	}{
		{
			name: "macOS 优先 secured",
			out: `lo0: flags=8049<UP,LOOPBACK,RUNNING,MULTICAST> mtu 16384
	inet6 ::1 prefixlen 128
en0: flags=8863<UP,BROADCAST,SMART,RUNNING,SIMPLEX,MULTICAST> mtu 1500
	inet6 fe80::1%en0 prefixlen 64 secured scopeid 0xb
	inet6 2001:db8::2 prefixlen 64 autoconf temporary
	inet6 2001:db8::1 prefixlen 64 autoconf secured
`,
			want: "2001:db8::1",
		},
		{
			name: "Linux 跳过 temporary",
			out: `1: lo    inet6 ::1/128 scope host noprefixroute \       valid_lft forever preferred_lft forever
2: eth0    inet6 fe80::1/64 scope link noprefixroute \       valid_lft forever preferred_lft forever
2: eth0    inet6 2001:db8::2/64 scope global temporary dynamic \       valid_lft 86394sec preferred_lft 14394sec
2: eth0    inet6 2001:db8::1/64 scope global dynamic mngtmpaddr noprefixroute \       valid_lft 86399sec preferred_lft 14399sec
`,
			want: "2001:db8::1",
		},
		{
			name: "没有 secured 时取第一个",
			out: `2: eth0    inet6 2001:db8::1/64 scope global dynamic mngtmpaddr \       valid_lft 86399sec preferred_lft 14399sec
2: eth0    inet6 2001:db8::2/64 scope global dynamic mngtmpaddr \       valid_lft 86399sec preferred_lft 14399sec
`,
			want: "2001:db8::1",
		},
		{
			name: "只有链路本地和 ULA",
			out: `2: eth0    inet6 fe80::1/64 scope link \       valid_lft forever preferred_lft forever
2: eth0    inet6 fd00::1/64 scope global \       valid_lft forever preferred_lft forever
`,
			want: "",
		},
		{
			name: "已弃用的不要",
			out: `	enet0: flags=8863<UP,BROADCAST,SMART,RUNNING,SIMPLEX,MULTICAST> mtu 1500
	inet6 2001:db8::1 prefixlen 64 deprecated autoconf
`,
			want: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pick(tt.out); got != tt.want {
				t.Errorf("pick() = %q, want %q", got, tt.want)
			}
		})
	}
}
