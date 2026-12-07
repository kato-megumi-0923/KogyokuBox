package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestUpdateModalCloseButtonClosesDialog(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	app.updateOpen.Set(true)
	tt := ui.NewTester(func() {
		ui.Dynamic(func() {
			_ = app.rev.Get()
			app.updateModal()
		})
	}, 900, 700)
	tt.Frame()
	if err := tt.Click("关闭弹窗"); err != nil {
		t.Fatalf("click update close: %v", err)
	}
	tt.Frame()
	if app.updateOpen.Get() {
		t.Fatal("update dialog stayed open after close")
	}
}

func TestUpdateHintForStates(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	cases := []struct {
		status UpdateStatus
		want   string
	}{
		{UpdateStatus{State: "checking"}, "正在检查 GitHub Releases…"},
		{UpdateStatus{State: "downloading", Downloaded: 25, Total: 100}, "正在后台下载新版本… 25%"},
		{UpdateStatus{State: "ready"}, "新版本已下载完成，下次启动将自动更新。"},
		{UpdateStatus{State: "up_to_date"}, "已是最新版本。"},
		{UpdateStatus{State: "applied"}, "新版本已就位，请关闭并重新打开程序。"},
		{UpdateStatus{State: "error", Error: "boom"}, "检查更新失败：boom"},
	}
	for _, tc := range cases {
		if got := app.updateHintFor(tc.status); got != tc.want {
			t.Errorf("%s hint = %q, want %q", tc.status.State, got, tc.want)
		}
	}
	if got := app.settingsUpdateHint(); got != "" {
		t.Fatalf("idle settings hint = %q, want empty", got)
	}
	app.updateStatus = UpdateStatus{State: "ready"}
	if got := app.settingsUpdateHint(); got == "" {
		t.Fatal("ready settings hint should not be empty")
	}
}
