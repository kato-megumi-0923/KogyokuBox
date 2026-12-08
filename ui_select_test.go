package main

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 弹出的选项面板至少要跟触发按钮一样宽，不能比触发按钮窄一截。
func TestPetSelectPopoverWidthMatchesTrigger(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	tt := ui.NewTester(func() {
		ui.Row().Style(s.Padding(0, 100)).Children(func() {
			app.petSelectMenu("强度优先", []string{"强度优先", "协战优先", "奇波对决优先", "仅按所选排序"}, petSelectConfig{Width: 168}, func(string) {})
		})
	}, 900, 700)
	tt.Frame()
	trigger, ok := tt.Find("pet-select-trigger")
	if !ok {
		t.Fatal("no trigger")
	}
	if err := tt.Click("强度优先"); err != nil {
		t.Fatalf("open select: %v", err)
	}
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	panel, ok := tt.Find("pet-select-popover")
	if !ok {
		t.Fatal("no popover")
	}
	if math.Abs(float64(panel.W-trigger.W)) > 1 {
		t.Fatalf("popover width %.1f, trigger width %.1f", panel.W, trigger.W)
	}
	if math.Abs(float64(panel.X-trigger.X)) > 1 {
		t.Fatalf("popover x %.1f, trigger x %.1f", panel.X, trigger.X)
	}
}
