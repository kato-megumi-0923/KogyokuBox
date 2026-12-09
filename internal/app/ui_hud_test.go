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
	tester := ui.NewTester(app.hudView, hudFoundW, hudFoundH)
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
	if _, ok := tester.AccessNamed("拖动 HUD"); !ok {
		t.Fatal("HUD 最左侧应有拖动把手")
	}
}

func TestHUDHiddenWhenDisabled(t *testing.T) {
	app := newNativeApp(buildInfo{}, false)
	app.hud = &pluginHUD{rev: ui.NewSignal(0), visible: true, watching: true}
	off := false
	app.settings.HUDEnabled = &off
	if cont := app.pollHUD(); cont {
		t.Fatal("关闭 HUD 后不应继续轮询")
	}
	if app.hud.visible || app.hud.shown || app.hud.watching {
		t.Fatal("关闭 HUD 后不应继续显示或轮询")
	}
}

func TestHUDModelDoesNotFalseReportWhenZeroOrUnknown(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	digest := strings.Repeat("cd", 32)
	installFakePluginWithMods(t, digest)
	dir, _ := petPluginPackageDir(configRoot(), digest)
	if err := os.WriteFile(filepath.Join(dir, "runtime", "enabled.ini"), []byte("[mods]\r\nkogyoku.petbridge=1\r\nkibo.hudrange=1\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name      string
		msg       string
		wantMain  string
		wantBadge string
	}{
		{"常驻无数量", "常驻：特殊奇波 5000m（内存=25000000.0，按 F9 回安全脉冲）", "雷达常驻中", "探查中"},
		{"常驻发现0", "常驻：特殊奇波 5000m（内存=25000000.0，发现=0）", "雷达常驻中", "未发现特殊奇波"},
		{"脉冲无数量", "脉冲扫描中：3.5s 后还原 1225（内存=25000000.0）", "脉冲扫描中 · 剩余 3.5s", "探查中"},
		{"脉冲发现0", "脉冲扫描中：3.5s 后还原 1225（发现=0）", "脉冲扫描中 · 剩余 3.5s", "未发现特殊奇波"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status := `{"schema":1,"pid":4242,"runtime":"ready","mods":[{"id":"kibo.hudrange","state":"active","message":"` + tc.msg + `"}]}`
			if err := os.WriteFile(filepath.Join(dir, "runtime", "status.json"), []byte(status), 0600); err != nil {
				t.Fatal(err)
			}
			app := newNativeApp(buildInfo{}, false)
			app.settings.PetPluginPackage = digest
			app.settings.PetPluginEnabled = true
			m := app.buildHUDModel(true)
			if m.found {
				t.Fatalf("未发现特殊奇波时不应标记 found=true：%#v", m)
			}
			if m.main != tc.wantMain || m.badge != tc.wantBadge {
				t.Fatalf("HUD = (%q, %q)，想要 (%q, %q)", m.main, m.badge, tc.wantMain, tc.wantBadge)
			}
		})
	}
}

func TestHUDGlassPaletteFollowsTheme(t *testing.T) {
	lightIdle := hudPaletteFor(false, false)
	darkIdle := hudPaletteFor(true, false)
	if lightIdle.tint == darkIdle.tint || lightIdle.mainText == darkIdle.mainText {
		t.Fatal("浅色与深色主题的毛玻璃底色和字色应区分")
	}
	darkFound := hudPaletteFor(true, true)
	if darkFound.border == darkIdle.border {
		t.Fatal("发现态应使用独立的强调描边色")
	}
}
