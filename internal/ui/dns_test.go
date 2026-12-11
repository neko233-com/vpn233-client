package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDNSPageRenders(t *testing.T) {
	a := testApp(t)
	u := New(a)
	u.Page = PageDNS
	tt := ui.NewTester(u.View, 1160, 780)
	for _, want := range []string{"DNS 服务器", "原生 IPv6", "自定义记录", "保存并应用"} {
		if !tt.HasText(want) {
			t.Fatalf("DNS page missing %q (texts=%q)", want, tt.Texts())
		}
	}
}
