package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The view runs without a window in tests, which click and type as a user
// would.
func TestViewShowsSystemInfo(t *testing.T) {
	// Fictional values: tests never carry the developer's own information.
	a := &app{
		ip:       "192.0.2.10",
		hostName: "example-mac.local",
		hostname: "example-bonjour.local",
		username: "alice",
		home:     "/Users/alice",
	}
	tt := ui.NewTester(a.view, 400, 420)
	for _, want := range []string{
		"My 系统信息!!",
		"当前 IP 地址", "192.0.2.10",
		"主机名", "example-mac.local",
		"Bonjour 主机名", "example-bonjour.local",
		"当前登录用户", "alice",
		"用户 Home 目录", "/Users/alice",
		"复制",
	} {
		if !tt.HasText(want) {
			t.Errorf("view lacks %q; texts: %q", want, tt.Texts())
		}
	}
}