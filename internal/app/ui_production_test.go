package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCraftDetailWithoutInventoryDoesNotPanic(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	app := newNativeApp(buildInfo{Version: "0.4.21", Display: "0.4.21"}, false)
	app.loadLocalData()
	app.inventory = nil

	items := app.filteredCraftItems()
	if len(items) == 0 {
		t.Fatal("expected crafting items to load without inventory")
	}

	tt := ui.NewTester(app.view, 1260, 900)
	app.setPage(nativePageCraft)
	app.craft.selected = items[0].ID
	app.craft.detailOpen.Set(true)
	app.invalidate()
	tt.Frame()

	// 按 Esc 关闭加工详情卡
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.craft.detailOpen.Peek() || app.craft.selected != "" {
		t.Fatalf("Escape did not close craft detail: open=%v selected=%q", app.craft.detailOpen.Peek(), app.craft.selected)
	}
}

func TestStorageDetailEscapeAndDownstreamTarget(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	app := newNativeApp(buildInfo{Version: "0.4.21", Display: "0.4.21"}, false)
	app.loadLocalData()

	// 构造一份最小库存，验证仓库详情 Esc 关闭与下游跳转优先留在本页。
	app.inventory = &nativeInventory{
		ItemDetails: map[string]nativeItemDetail{},
	}
	app.storageRows = []nativeStorageRow{
		{Item: nativeInventoryItem{ID: 1, Name: "原木", Count: 10}, Count: 10, Group: "半成品"},
		{Item: nativeInventoryItem{ID: 2, Name: "木板", Count: 5}, Count: 5, Group: "半成品"},
	}
	app.stock = map[string]float64{"原木": 10, "木板": 5}

	tt := ui.NewTester(app.view, 860, 800)
	app.setPage(nativePageStorage)
	app.storage.selected = "原木"
	app.storage.detailOpen.Set(true)
	app.invalidate()
	tt.Frame()

	// 仓库里有「木板」时应留在仓库页并选中「木板」
	app.goToStorageOrTarget("木板", app.filteredStorageRows())
	if app.page.Peek() != nativePageStorage {
		t.Fatalf("expected to stay on storage page, got %v", app.page.Peek())
	}
	if app.storage.selected != "木板" {
		t.Fatalf("storage selected = %q, want 木板", app.storage.selected)
	}
	tt.Frame()

	// 按 Esc 关闭仓库详情卡
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.storage.detailOpen.Peek() || app.storage.selected != "" {
		t.Fatalf("Escape did not close storage detail: open=%v selected=%q", app.storage.detailOpen.Peek(), app.storage.selected)
	}
}

func TestStorageCardShortUsage(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.21", Display: "0.4.21"}, false)
	app.craftByName = map[string]*nativeCraftItem{
		"木板": {Name: "木板", Facilities: []string{"木工台"}},
		"铁锭": {Name: "铁锭", Facilities: []string{"熔炉"}},
	}
	app.craftMaterialUses = map[string]int{
		"木板": 3,
		"纤维": 4,
	}

	cases := []struct {
		name string
		row  nativeStorageRow
		want string
	}{
		{"加工且被用", nativeStorageRow{Item: nativeInventoryItem{Name: "木板"}, Group: "半成品"}, "木工台 · 3 配方"},
		{"仅加工产出", nativeStorageRow{Item: nativeInventoryItem{Name: "铁锭"}, Group: "半成品"}, "熔炉产出"},
		{"加工原料", nativeStorageRow{Item: nativeInventoryItem{Name: "纤维"}, Group: "半成品"}, "用于 4 配方"},
		{"种子", nativeStorageRow{Item: nativeInventoryItem{Name: "狼椒种子"}, Group: "种子", FromSeed: true}, "家园播种"},
		{"食材", nativeStorageRow{Item: nativeInventoryItem{Name: "红果"}, Group: "食材"}, "烹饪食材"},
	}
	for _, tc := range cases {
		if got := app.storageCardUsage(&tc.row); got != tc.want {
			t.Errorf("%s: storageCardUsage() = %q, want %q", tc.name, got, tc.want)
		}
	}
}
