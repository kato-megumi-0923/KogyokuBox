package main

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 开关必须在点击回调里写入状态，不能依赖构建期局部变量回写。
func TestOptSwitchActionCommitsOnClick(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	value := false
	calls := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(160)).Children(func() {
			app.optSwitchAction(value, func(v bool) {
				value = v
				calls++
			})
		})
	}, 160, 60)
	tt.Frame()
	if err := tt.Click("选项开关"); err != nil {
		t.Fatalf("click switch: %v", err)
	}
	tt.Frame()
	if !value || calls != 1 {
		t.Fatalf("switch value=%v calls=%d, want true/1", value, calls)
	}
}

// 分段控件同样要在点击回调里提交选项。
func TestOptSegmentedActionCommitsOnClick(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	selected := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(200)).Children(func() {
			app.optSegmentedAction([]string{"展开", "收起"}, selected, func(v int) {
				selected = v
			})
		})
	}, 200, 60)
	tt.Frame()
	if err := tt.Click("收起"); err != nil {
		t.Fatalf("click segmented option: %v", err)
	}
	tt.Frame()
	if selected != 1 {
		t.Fatalf("segmented selected=%d, want 1", selected)
	}
}
