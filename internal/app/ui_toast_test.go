package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestToastTopCenteredAndClickableAction(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	app := newNativeApp(buildInfo{Version: "0.5.3", Display: "0.5.3"}, false)
	app.settings.DataSyncNoticeShown = true
	app.loadLocalData()

	tt := ui.NewTester(app.view, 1280, 720)
	tt.Frame()

	clicked := false
	app.showToastAction("发现插件新版本", "可在设置 → 插件页更新", func() {
		clicked = true
		if !app.settingsOpen.Peek() {
			app.openSettings()
		}
		app.selectSettingsPage(settingsPagePlugins, "", "")
	})
	tt.Frame()
	tt.Advance(320 * time.Millisecond)
	tt.Frame()

	rect, ok := tt.Find("toast-card")
	if !ok {
		t.Fatal("toast-card not found")
	}
	if rect.Y < 60 || rect.Y > 120 {
		t.Fatalf("toast-card Y = %.1f, want top-positioned below topBar (60..120)", rect.Y)
	}
	centerX := rect.X + rect.W/2
	if centerX < 620 || centerX > 660 {
		t.Fatalf("toast-card centerX = %.1f, want centered near 640", centerX)
	}
	if !tt.HasText("发现插件新版本") || !tt.HasText("›") {
		t.Fatal("toast-card missing title or chevron")
	}

	if err := tt.Click("toast-card"); err != nil {
		t.Fatalf("click toast-card: %v", err)
	}
	tt.Frame()
	if !clicked {
		t.Fatal("clicking toast-card did not trigger action")
	}
	if !app.settingsOpen.Peek() || app.settingsTab != settingsPagePlugins {
		t.Fatalf("expected settings open on plugins tab, got open=%v tab=%q", app.settingsOpen.Peek(), app.settingsTab)
	}
}
