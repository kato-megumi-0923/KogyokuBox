package app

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

// 单选菜单要在点击选项时提交，而不是等构建期读返回值。
func TestPetFilterSingleSelectCommitsOnPick(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	app.petsState.filterDraft.Open = "high"
	current := "不限"
	applied := ""
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(320), s.Height(220)).Children(func() {
			app.petFilterSingleSelect("high", current, []string{"不限", "SS"}, 240, func(v string) {
				current = v
				applied = v
			})
		})
	}, 320, 220)
	tt.Frame()
	if err := tt.Click("SS"); err != nil {
		t.Fatalf("click single select option: %v", err)
	}
	tt.Frame()
	if applied != "SS" {
		t.Fatalf("applied=%q, want SS", applied)
	}
	if app.petsState.filterDraft.Open != "" {
		t.Fatalf("menu should close after pick, open=%q", app.petsState.filterDraft.Open)
	}
}

// 勾选星彩 + 异色并切到“同时满足”后，互斥提示要立刻出现。
func TestPetFilterSpecialHintRefreshesImmediately(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	app.petsState.filterDraft = newFilterState()
	app.petsState.filterOpen.Set(true)
	tt := ui.NewTester(func() {
		ui.Dynamic(func() {
			_ = app.rev.Get()
			ui.DialogBase(app.petsState.filterOpen, func(_, panel ui.Element) {
				app.petFilterPage(panel)
			})
		})
	}, 900, 900)
	tt.Frame()
	tt.Scroll(ui.Point{X: 450, Y: 450}, 0, 600)
	tt.Frame()
	for _, label := range []string{"星彩", "异色"} {
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %s: %v", label, err)
		}
		tt.Frame()
	}
	if err := tt.Click("满足任一"); err != nil {
		t.Fatalf("open special mode: %v", err)
	}
	tt.Frame()
	if err := tt.Click("同时满足"); err != nil {
		t.Fatalf("pick special mode: %v", err)
	}
	tt.Frame()
	if !app.petsState.filterDraft.SpecialAll {
		t.Fatal("special mode did not switch to all")
	}
	if _, ok := tt.Find("星彩与异色互斥，同时满足时按「二选一」处理。"); !ok {
		t.Fatal("mutual exclusion hint did not refresh immediately")
	}
}

// 详情卡默认状态和区块开关即时写入仓库配置。
func TestPetOptionsDetailPageCommitsConfig(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	app.releaseConfig.DetailCollapsed = false
	tt := ui.NewTester(func() {
		ui.Column().Style(s.Width(520), s.Height(760)).Children(func() {
			app.petOptionsDetailPage("", true)
		})
	}, 520, 760)
	tt.Frame()
	if err := tt.Click("收起"); err != nil {
		t.Fatalf("click detail default: %v", err)
	}
	tt.Frame()
	if !loadReleaseConfig().DetailCollapsed {
		t.Fatal("detail default state did not switch to collapsed")
	}

	key := petDetailSectionDefs[0].Key
	before := app.releaseConfig.DetailSections[key]
	if err := tt.Click("选项开关"); err != nil {
		t.Fatalf("click detail section switch: %v", err)
	}
	tt.Frame()
	if loadReleaseConfig().DetailSections[key] == before {
		t.Fatalf("detail section %q did not toggle", key)
	}
}
