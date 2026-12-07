package main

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
