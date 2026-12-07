package main

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCraftMaterialOpensStorage(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.0", Display: "0.4.0"}, false)
	app.loadLocalData()
	app.setPage(nativePageCraft)
	app.craft.query = "灵"
	app.craft.selected = "product-800027"
	app.craft.detailOpen.Set(true)
	tt := ui.NewTester(app.view, 1260, 900)
	tt.Frame()
	if err := tt.Click("兽灵之角"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if app.page.Get() != nativePageStorage || app.storage.selected != "兽灵之角" {
		t.Fatalf("点击无配方材料没有跳到仓库详情: page=%v selected=%q", app.page.Get(), app.storage.selected)
	}
	if app.storage.query != "" || app.storage.group != "all" {
		t.Fatalf("跳转后仓库筛选未清空: query=%q group=%q", app.storage.query, app.storage.group)
	}
}
