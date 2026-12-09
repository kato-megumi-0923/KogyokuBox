package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHUDSettingsCard(t *testing.T) {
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
	if !tester.HasText("游戏 HUD") || !tester.HasText("HUD 热键") {
		t.Fatal("插件页应有游戏 HUD 开关与热键设置")
	}
	if tester.HasText("插件浮窗") {
		t.Fatal("旧的插件浮窗入口不应保留")
	}
}

func TestHUDModelReadsRadarCount(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	digest := strings.Repeat("ab", 32)
	installFakePluginWithMods(t, digest)
	dir, _ := petPluginPackageDir(configRoot(), digest)
	if err := os.WriteFile(filepath.Join(dir, "runtime", "enabled.ini"), []byte("[mods]\r\nkogyoku.petbridge=1\r\nkibo.hudrange=1\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	status := `{"schema":1,"pid":4242,"runtime":"ready","mods":[
		{"id":"kogyoku.petbridge","state":"active","message":""},
		{"id":"kibo.hudrange","state":"active","message":"常驻：特殊奇波 5000m（内存=25000000.0，发现=3）"}]}`
	if err := os.WriteFile(filepath.Join(dir, "runtime", "status.json"), []byte(status), 0600); err != nil {
		t.Fatal(err)
	}
	app := newNativeApp(buildInfo{}, false)
	app.settings.PetPluginPackage = digest
	app.settings.PetPluginEnabled = true
	m := app.buildHUDModel(true)
	if !m.found || !m.countKnown || m.count != 3 {
		t.Fatalf("HUD 状态 = %+v，想要发现 3 个", m)
	}
	if m.main != "已发现特殊奇波 ×3" || m.sub != "F9 开关常驻" {
		t.Fatalf("HUD 文案 = %q / %q", m.main, m.sub)
	}
}

func TestHUDIdleAndFoundView(t *testing.T) {
	app := newNativeApp(buildInfo{}, false)
	app.hud = &pluginHUD{rev: ui.NewSignal(0), model: hudModel{game: true, plugin: true, main: "雷达待机"}}
	tester := ui.NewTester(app.hudView, hudWidth, hudHeight)
	tester.Frame()
	if !tester.HasText("雷达待机") {
		t.Fatal("待机态应显示雷达待机")
	}

	app.hud.model = hudModel{
		game: true, plugin: true, radar: true, found: true,
		main: "已发现特殊奇波 ×3", sub: "F9 开关常驻", count: 3, countKnown: true,
	}
	app.hud.rev.Update(func(v int) int { return v + 1 })
	tester.Frame()
	if !tester.HasText("已发现特殊奇波 ×3") || !tester.HasText("F9 开关常驻") {
		t.Fatal("发现态应显示数量与 F9 提示")
	}
}

func TestHUDHiddenWhenDisabled(t *testing.T) {
	app := newNativeApp(buildInfo{}, false)
	app.hud = &pluginHUD{rev: ui.NewSignal(0), visible: true}
	off := false
	app.settings.HUDEnabled = &off
	app.pollHUD()
	if app.hud.visible || app.hud.shown {
		t.Fatal("关闭 HUD 后不应继续显示")
	}
}
