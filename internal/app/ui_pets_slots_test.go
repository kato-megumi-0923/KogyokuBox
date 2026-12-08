package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPetCardsOptionKeepsHousePositions(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	app := newNativeApp(buildInfo{}, false)
	app.pets = &nativePetExport{
		Boxes: []nativePetBox{
			{Index: 1, Name: "主力", Limit: 30, Count: 3},
			{Index: 2, Name: "空小屋", Limit: 12},
		},
		Pets: []nativePet{
			{GUID: "snow", Name: "霜尾", BoxName: "主力", BoxSlot: 30, Grade: 11944, GradeRank: 6},
			{GUID: "ember", Name: "炽尾", BoxName: "主力", BoxSlot: 1, Grade: 9300, GradeRank: 5},
			{GUID: "egg", Name: "奇波蛋", BoxName: "主力", BoxSlot: 15},
		},
	}

	app.releaseConfig.DetailCollapsed = false
	app.settingsTab = settingsPagePets
	tt := ui.NewTester(app.view, 1260, 1360)
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
		tt.Advance(400 * time.Millisecond)
		tt.Frame()
	}
	require := func(label string) {
		t.Helper()
		if _, ok := tt.Find(label); !ok {
			t.Fatalf("missing %q", label)
		}
	}

	grid := "pet-cards-with-empty-slots"
	require(grid)
	click("设置")
	click("设置分类 我的奇波")
	require("跳过空白位")
	click("切换跳过空白位")
	click("关闭弹窗")
	if _, ok := tt.Find(grid); ok {
		t.Fatal("enabling skip did not remove empty slots")
	}
	click("设置")
	click("设置分类 我的奇波")
	click("切换跳过空白位")
	if !app.releaseConfig.ShowEmptyPetSlots {
		t.Fatal("the display setting did not take effect immediately")
	}
	click("关闭弹窗")
	if !loadReleaseConfig().ShowEmptyPetSlots {
		t.Fatal("card display option was not saved")
	}
	require(grid)
	require("01 号位 · 炽尾")
	require("15 号位 · 奇波蛋")
	require("20 号位 · 空位")
	require("30 号位 · 霜尾")
	click("30 号位 · 霜尾")
	require("pets-detail-panel")
	if app.petsState.selected != "snow" {
		t.Fatalf("selected %q, want snow", app.petsState.selected)
	}
	_ = tt.Click("20 号位 · 空位")
	tt.Frame()
	if app.petsState.selected != "snow" {
		t.Fatal("clicking an empty slot changed the selection")
	}

	app.petsState.query = "霜尾"
	app.invalidate()
	tt.Frame()
	require("01 号位 · 炽尾 · 未匹配")
	require("30 号位 · 霜尾")
	require("20 号位 · 空位")

	click("›")
	require("12 号位 · 空位")
	if _, ok := tt.Find("13 号位 · 空位"); ok {
		t.Fatal("the 12-slot house showed a thirteenth slot")
	}

	click("空小屋 · 0/12")
	click("全部小屋")
	if _, ok := tt.Find(grid); ok {
		t.Fatal("all houses showed slot placeholders")
	}
	click("›")
	require("30 号位 · 霜尾")
	if app.petsState.selected != "snow" {
		t.Fatal("returning to the house lost the selected pet")
	}

	click("列表")
	if _, ok := tt.Find(grid); ok {
		t.Fatal("list view showed slot placeholders")
	}
	click("卡片")
	require(grid)
	click("设置")
	click("设置分类 我的奇波")
	click("切换跳过空白位")
	click("关闭弹窗")
	if _, ok := tt.Find(grid); ok {
		t.Fatal("turning the option back on did not remove the placeholders")
	}
}

func TestPetSlotLayoutTracksUnresolvedOccupancy(t *testing.T) {
	app := newNativeApp(buildInfo{}, false)
	app.pets = &nativePetExport{
		Boxes: []nativePetBox{{Name: "主力", Limit: 6, Count: 4}},
		Pets: []nativePet{
			{GUID: "known", BoxName: "主力", BoxSlot: 4},
			{GUID: "unpositioned", BoxName: "主力", BoxSlot: 0},
			{GUID: "different-house", BoxName: "第二间", BoxSlot: 1},
		},
	}
	slots, unresolved := app.petSlotLayout(app.petBoxInfos()[0])
	if len(slots) != 6 || unresolved != 3 || slots[0] != nil || slots[3] == nil || slots[3].GUID != "known" {
		t.Fatalf("unexpected slot layout: slots=%v unresolved=%d", slots, unresolved)
	}
}
