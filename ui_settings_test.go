package main

import (
	"strings"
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
		{UpdateStatus{State: "downloading", Downloaded: 1 << 20, Total: 4 << 20}, "发现新版本，正在静默下载（25% · 1.0 MB / 4.0 MB）"},
		{UpdateStatus{State: "downloading"}, "发现新版本，正在静默下载…"},
		{UpdateStatus{State: "ready"}, "新版本已下载完成，下次启动时将自动更新。"},
		{UpdateStatus{State: "up_to_date"}, "当前已是最新版本。"},
		{UpdateStatus{State: "applied"}, "新版本已替换就位，请手动关闭并重新打开小玉工具箱。"},
		{UpdateStatus{State: "error", Error: "boom"}, "检查更新未完成。"},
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
	if got := app.settingsUpdateHint(); got != "新版本已下载完成，下次启动将自动更新。" {
		t.Fatalf("ready settings hint = %q", got)
	}
	app.updateStatus = UpdateStatus{State: "downloading"}
	if got := app.settingsUpdateHint(); got != "正在后台下载新版本…" {
		t.Fatalf("downloading settings hint = %q", got)
	}
	app.updateStatus = UpdateStatus{State: "applied"}
	if got := app.settingsUpdateHint(); got != "新版本已就位，请关闭并重新打开程序。" {
		t.Fatalf("applied settings hint = %q", got)
	}
}

func TestUpdateProgressMatchesMain(t *testing.T) {
	cases := []struct {
		status UpdateStatus
		want   int
	}{
		{UpdateStatus{}, 0},
		{UpdateStatus{Downloaded: 1, Total: 3}, 33},
		{UpdateStatus{Downloaded: 2, Total: 3}, 67},
		{UpdateStatus{Downloaded: 99, Total: 100}, 99},
		{UpdateStatus{Downloaded: 120, Total: 100}, 100},
	}
	for _, tc := range cases {
		if got := updateProgressPercent(tc.status); got != tc.want {
			t.Errorf("progress(%+v) = %d, want %d", tc.status, got, tc.want)
		}
	}
	if got := updateRecheckDisabled(UpdateStatus{State: "downloading"}); !got {
		t.Fatal("downloading should disable recheck")
	}
	if got := updateRecheckDisabled(UpdateStatus{State: "ready"}); got {
		t.Fatal("ready should keep recheck enabled")
	}
}

func TestUpdateModalLongNotesFitsViewport(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	app.updateStatus = UpdateStatus{
		State: "downloading", CurrentDisplay: "0.4.21", LatestLabel: "0.4.22",
		Downloaded: 10 << 20, Total: 20 << 20,
		Notes: strings.Repeat("- 修复一个很长很长的更新说明，确认弹窗不会被内容顶出视口。\n", 40),
	}
	app.updateHint = app.updateHintFor(app.updateStatus)
	app.updateOpen.Set(true)
	tt := ui.NewTester(func() {
		ui.Dynamic(func() {
			_ = app.rev.Get()
			app.updateModal()
		})
	}, 900, 700)
	tt.Frame()
	panel, ok := tt.Find("update-panel")
	if !ok {
		t.Fatal("update panel not rendered")
	}
	if panel.Y < 0 || panel.Y+panel.H > 700 {
		t.Fatalf("update panel out of viewport: y=%.1f h=%.1f", panel.Y, panel.H)
	}
	if _, ok := tt.Find("发现新版本，正在静默下载（50% · 10.0 MB / 20.0 MB）"); !ok {
		t.Fatal("downloading status text missing")
	}
}
