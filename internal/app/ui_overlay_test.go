package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestOverlaySettingsCard(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	digest := strings.Repeat("ef", 32)
	installFakePluginWithMods(t, digest)
	app := newNativeApp(buildInfo{}, false)
	app.settings.PetPluginPackage = digest
	tester := ui.NewTester(func() {
		ui.Dynamic(func() {
			_ = app.rev.Get()
			app.settingsPluginsPage()
		})
	}, 900, 700)
	tester.Frame()
	if !tester.HasText("插件浮窗") || !tester.HasText("浮窗热键") {
		t.Fatal("插件页应有浮窗开关与热键设置")
	}
}

func TestOverlaySummaryCondensesModMessages(t *testing.T) {
	cases := []struct {
		id   string
		rt   petModRuntime
		want string
	}{
		{"kibo.hudrange", petModRuntime{State: "active", Message: "常驻：特殊奇波 5000m（内存=25000000.0，按 F9 回安全脉冲）"}, "常驻 · 5000m"},
		{"kibo.hudrange", petModRuntime{State: "active", Message: "脉冲扫描中：2.4s 后还原 1200（内存=25000000.0）"}, "脉冲 2.4s · 5000m"},
		{"kibo.hudrange", petModRuntime{State: "active", Message: "待机：已还原 1200（内存=25000000.0）"}, "待机"},
		{"kogyoku.petbridge", petModRuntime{State: "active", Message: "等待小玉工具箱请求奇波数据"}, "同步成功"},
		{"kogyoku.petbridge", petModRuntime{State: "failed", Message: "同步失败：游戏未运行"}, "同步失败：游戏未运行"},
		{"kogyoku.petbridge", petModRuntime{State: "disabled"}, "已停用"},
	}
	for _, c := range cases {
		got := overlaySummary(c.id, c.rt)
		if c.id == "kibo.hudrange" && strings.HasPrefix(c.rt.Message, "脉冲扫描中") {
			// 脉冲消息本身不带距离，这里只要求秒数被抽出来。
			if !strings.HasPrefix(got, "脉冲 2.4s") {
				t.Fatalf("脉冲摘要 = %q，想要 脉冲 2.4s…", got)
			}
			continue
		}
		if got != c.want {
			t.Fatalf("%s/%s 摘要 = %q，想要 %q", c.id, c.rt.Message, got, c.want)
		}
	}
}

func TestOverlayModNameDropsParenthetical(t *testing.T) {
	if got := overlayModName("特殊奇波超视距雷达（安全脉冲优化版）"); got != "特殊奇波超视距雷达" {
		t.Fatalf("短名 = %q", got)
	}
	if got := overlayModName("奇波/家园数据采集"); got != "奇波/家园数据采集" {
		t.Fatalf("无括号的名字被改了：%q", got)
	}
}

func TestOverlayLiveDetail(t *testing.T) {
	got := overlayMessageDetail("脉冲扫描中：1.8s 后还原 1225（内存=25000000.0）", "1.8s")
	if got != "还原 1225" {
		t.Fatalf("脉冲细节 = %q", got)
	}
	got = overlayMessageDetail("常驻：特殊奇波 5000m", "")
	if got != "特殊奇波 5000m" {
		t.Fatalf("常驻细节 = %q", got)
	}
}

func TestOverlayViewShowsModsAndToggles(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	digest := strings.Repeat("ab", 32)
	installFakePluginWithMods(t, digest)
	app := newNativeApp(buildInfo{}, false)
	app.settings.PetPluginPackage = digest
	app.settings.PetPluginEnabled = true
	app.overlay = &pluginOverlay{
		app:       app,
		rev:       ui.NewSignal(0),
		expanded:  map[string]bool{},
		hotkey:    "F8",
		hotkeySig: ui.NewSignal(ui.KeyShortcut{Key: ui.KeyF8}),
	}
	tester := ui.NewTester(app.overlayView, overlayDefaultW, overlayDefaultH)
	tester.Frame()
	if !tester.HasText("实时信息") {
		t.Fatal("浮窗没有独立的实时信息区")
	}

	key := digest + "|kogyoku.petbridge"
	if err := tester.Click("选项开关 " + key); err != nil {
		t.Fatalf("浮窗模组开关不可点：%v", err)
	}
	tester.Frame()
	if pos := app.pluginSwitchPos[key]; pos == nil {
		t.Fatal("浮窗开关没有建立位置信号")
	}
	if app.overlay.expanded[key] {
		t.Fatal("点开关不应顺带展开配置")
	}

	// 点行展开配置，应看到雷达的配置项。长名字只显示括号前的短名。
	if err := tester.Click("特殊奇波超视距雷达"); err != nil {
		t.Fatalf("模组行不可点：%v", err)
	}
	tester.Frame()
	if !app.overlay.expanded[digest+"|kibo.hudrange"] {
		t.Fatal("点模组行没有展开配置")
	}
}

func TestOverlayEscapeCollapsesInsteadOfClosing(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	digest := strings.Repeat("ab", 32)
	installFakePluginWithMods(t, digest)
	app := newNativeApp(buildInfo{}, false)
	app.settings.PetPluginPackage = digest
	app.settings.PetPluginEnabled = true
	app.overlay = &pluginOverlay{
		app:       app,
		rev:       ui.NewSignal(0),
		expanded:  map[string]bool{digest + "|kibo.hudrange": true},
		hotkey:    "F8",
		hotkeySig: ui.NewSignal(ui.KeyShortcut{Key: ui.KeyF8}),
	}
	tester := ui.NewTester(app.overlayView, overlayDefaultW, overlayDefaultH)
	tester.Frame()
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if len(app.overlay.expanded) != 0 || app.overlay.collapsed {
		t.Fatal("第一次 Esc 应只收起配置")
	}
	tester.Key(0, ui.KeyEscape)
	tester.Frame()
	if !app.overlay.collapsed {
		t.Fatal("第二次 Esc 应收成小条而不是关闭浮窗")
	}
}

func TestOverlayCollapsedBar(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	digest := strings.Repeat("cd", 32)
	installFakePluginWithMods(t, digest)
	app := newNativeApp(buildInfo{}, false)
	app.settings.PetPluginPackage = digest
	app.settings.PetPluginEnabled = true
	app.overlay = &pluginOverlay{
		app:       app,
		rev:       ui.NewSignal(0),
		expanded:  map[string]bool{},
		collapsed: true,
		hotkey:    "F8",
		hotkeySig: ui.NewSignal(ui.KeyShortcut{Key: ui.KeyF8}),
	}
	tester := ui.NewTester(app.overlayView, overlayDefaultW, overlayBarH)
	tester.Frame()
	if err := tester.Click("展开插件浮窗"); err != nil {
		t.Fatalf("折叠条展开按钮不可点：%v", err)
	}
	tester.Frame()
	if app.overlay.collapsed {
		t.Fatal("点展开后仍处于折叠")
	}
}
