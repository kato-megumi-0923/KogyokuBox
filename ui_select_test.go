package main

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 弹层按最长选项量宽，取 max(按钮宽, 最长选项宽)，不能强行等于按钮宽。
func TestPetSelectPopoverWidthUsesLongestOption(t *testing.T) {
	longest := "这是一个非常非常长的选项名称"
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Padding(0, 100)).Children(func() {
			app.petSelectMenu("短", []string{"短", longest}, petSelectConfig{Width: 120}, func(string) {})
		})
	}, 900, 700)
	tt.Frame()
	trigger, ok := tt.Find("pet-select-trigger")
	if !ok {
		t.Fatal("no trigger")
	}
	if err := tt.Click("短"); err != nil {
		t.Fatalf("open select: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	panel, ok := tt.Find("pet-select-popover")
	if !ok {
		t.Fatal("no popover")
	}
	want := max32(trigger.W, petSelectPanelWidth([]string{"短", longest}, 13))
	if math.Abs(float64(panel.W-want)) > 1 {
		t.Fatalf("popover width %.1f, want max(trigger %.1f, longest) = %.1f", panel.W, trigger.W, want)
	}
	if panel.W <= trigger.W+1 {
		t.Fatalf("popover width %.1f did not grow past trigger %.1f", panel.W, trigger.W)
	}
	if math.Abs(float64((panel.X+panel.W/2)-(trigger.X+trigger.W/2))) > 1 {
		t.Fatalf("popover center %.1f, trigger center %.1f", panel.X+panel.W/2, trigger.X+trigger.W/2)
	}
}
