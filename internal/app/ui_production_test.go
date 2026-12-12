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
		{"初级农产品", nativeStorageRow{Item: nativeInventoryItem{Name: "红果"}, Group: "初级农产品"}, "初级农产品"},
	}
	for _, tc := range cases {
		if got := app.storageCardUsage(&tc.row); got != tc.want {
			t.Errorf("%s: storageCardUsage() = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestStorageGroupClassification(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.5.3", Display: "0.5.3"}, false)
	app.craftByName = map[string]*nativeCraftItem{
		"普通玉米粉": {Name: "普通玉米粉", Category: "料理半成品"},
		"风铜锭":   {Name: "风铜锭", Category: "工业半成品"},
		"木炭":    {Name: "木炭", Category: "工业半成品"},
		"盐":     {Name: "盐", Category: "料理材料"},
	}

	cases := []struct {
		name     string
		item     nativeInventoryItem
		fromSeed bool
		want     string
	}{
		{"普通玉米粉", nativeInventoryItem{Name: "普通玉米粉", ItemType: 317}, false, "料理半成品"},
		{"纤维", nativeInventoryItem{Name: "纤维", ItemType: 300}, false, "木材与皮革"},
		{"木炭", nativeInventoryItem{Name: "木炭", ItemType: 350}, false, "木材与皮革"},
		{"破损的兽皮", nativeInventoryItem{Name: "破损的兽皮", ItemType: 302}, false, "木材与皮革"},
		{"粗糙皮革", nativeInventoryItem{Name: "粗糙皮革", ItemType: 313}, false, "木材与皮革"},
		{"风铜锭", nativeInventoryItem{Name: "风铜锭", ItemType: 350}, false, "冶炼半成品"},
		{"尘石", nativeInventoryItem{Name: "尘石", ItemType: 301}, false, "矿产"},
		{"细碎的星结之辉", nativeInventoryItem{Name: "细碎的星结之辉", ItemType: 312}, false, "矿产"},
		{"细密软绒", nativeInventoryItem{Name: "细密软绒", ItemType: 302}, false, "奇波产物"},
		{"醇厚的奶", nativeInventoryItem{Name: "醇厚的奶", ItemType: 308}, false, "奇波产物"},
		{"新鲜的蛋", nativeInventoryItem{Name: "新鲜的蛋", ItemType: 308}, false, "奇波产物"},
		{"新鲜的禽肉", nativeInventoryItem{Name: "新鲜的禽肉", ItemType: 308}, false, "奇波产物"},
		{"新鲜的兽肉", nativeInventoryItem{Name: "新鲜的兽肉", ItemType: 308}, false, "奇波产物"},
		{"蜜汁", nativeInventoryItem{Name: "蜜汁", ItemType: 360}, false, "奇波产物"},
		{"盐", nativeInventoryItem{Name: "盐", ItemType: 360}, false, "初级农产品"},
		{"红果", nativeInventoryItem{Name: "红果", ItemType: 355}, false, "初级农产品"},
		{"普通金麦", nativeInventoryItem{Name: "普通金麦", ItemType: 305}, false, "初级农产品"},
		{"种子仓", nativeInventoryItem{Name: "月麻种子", ItemType: 310}, true, "种子"},
		{"星结卡", nativeInventoryItem{Name: "鎏光的星结卡", ItemType: 410}, false, "收藏品"},
		{"星赐", nativeInventoryItem{Name: "狼神之影·荧", ItemType: 424}, false, "养成材料"},
		{"祖灵水滴", nativeInventoryItem{Name: "祖灵水滴", ItemType: 701}, false, "药剂"},
		{"地底的宝物", nativeInventoryItem{Name: "地底的宝物", ItemType: 499}, false, "任务道具"},
	}

	for _, tc := range cases {
		if got := app.storageGroupOf(tc.item, tc.fromSeed); got != tc.want {
			t.Errorf("%s: storageGroupOf() = %q, want %q", tc.name, got, tc.want)
		}
	}
}
