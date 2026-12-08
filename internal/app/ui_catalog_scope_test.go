package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 结果计数从 215 / 215 只变成 29 / 29 只时不能变窄，否则后面三个分段按钮会整体前移。
func TestCatalogScopeTabsStayPut(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	app.loadLocalData()
	tt := ui.NewTester(app.view, 1260, 900)
	app.setPage(nativePageCatalog)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	tt.Frame()

	all := len(app.catalogVisibleItems())
	allRect, ok := tt.Find(fmt.Sprintf("%d / %d 只", all, all))
	if !ok {
		t.Fatal("all count not found")
	}

	if err := tt.Click("未开"); err != nil {
		t.Fatalf("click 未开: %v", err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	locked := len(app.catalogVisibleItems())
	lockedRect, ok := tt.Find(fmt.Sprintf("%d / %d 只", locked, locked))
	if !ok {
		t.Fatal("locked count not found")
	}
	if lockedRect.X != allRect.X || lockedRect.W != allRect.W {
		t.Fatalf("locked count moved or resized: all=%+v locked=%+v", allRect, lockedRect)
	}

	if err := tt.Click("已开"); err != nil {
		t.Fatalf("click 已开: %v", err)
	}
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	tt.Frame()
	unlocked := len(app.catalogVisibleItems())
	unlockedRect, ok := tt.Find(fmt.Sprintf("%d / %d 只", unlocked, unlocked))
	if !ok {
		t.Fatal("unlocked count not found")
	}
	if unlockedRect.X != allRect.X || unlockedRect.W != allRect.W {
		t.Fatalf("unlocked count moved or resized: all=%+v unlocked=%+v", allRect, unlockedRect)
	}
}

func TestCatalogDefaultsToSelectedSortAndShowsVersionInSettings(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	app := newNativeApp(buildInfo{}, false)
	catalog, err := loadNativeCatalog()
	if err != nil {
		t.Fatal(err)
	}
	app.catalog = catalog
	app.page.Set(nativePageCatalog)
	app.settingsTab = settingsPageAbout

	tt := ui.NewTester(app.view, 1260, 900)
	tt.Frame()
	if app.catalogState.strength != "仅按所选排序" || app.catalogState.sortKey != "图鉴编号" {
		t.Fatalf("unexpected default order: %q / %q", app.catalogState.strength, app.catalogState.sortKey)
	}
	if _, ok := tt.Find(catalog.Version); ok {
		t.Fatal("catalog header still displays the game version")
	}

	app.catalogState.strength = "协战优先"
	app.catalogState.sortKey = "骑乘速度上限"
	app.catalogState.descending = true
	app.invalidate()
	tt.Frame()
	if err := tt.Click("重置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.catalogState.strength != "仅按所选排序" || app.catalogState.sortKey != "图鉴编号" || app.catalogState.descending {
		t.Fatal("reset did not restore the new default order")
	}

	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("蓝色星原：旅谣 · " + catalog.Version); !ok {
		t.Fatal("game version is missing from About")
	}
}

func TestCatalogDetailsStayWithinShortWindow(t *testing.T) {
	app := newNativeApp(buildInfo{}, false)
	catalog, err := loadNativeCatalog()
	if err != nil {
		t.Fatal(err)
	}
	app.catalog = catalog
	app.page.Set(nativePageCatalog)
	app.showCatalogDetails("500132")
	tt := ui.NewTester(app.view, 1000, 680)
	tt.Advance(450 * time.Millisecond)
	tt.Frame()
	panel, ok := tt.Find("catalog-detail-dialog")
	if !ok || panel.Y < 1 || panel.Y+panel.H >= 680 || panel.H > 680*0.88+1 {
		t.Fatalf("detail panel spills outside the viewport: %+v, found=%v", panel, ok)
	}
	app.scrollState("catalog:detail").ScrollTo(0, 10_000)
	tt.Frame()
	source, ok := tt.Find("查看来源详情 ↗")
	if !ok || source.Y+source.H > panel.Y+panel.H {
		t.Fatalf("could not scroll to the source link: %+v, found=%v", source, ok)
	}
}
