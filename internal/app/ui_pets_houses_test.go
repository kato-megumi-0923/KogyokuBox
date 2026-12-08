package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func buildManyHousesExport(houseCount, petsPerHouse int) *nativePetExport {
	exp := &nativePetExport{
		BoxLimit: 30,
		Boxes:    make([]nativePetBox, 0, houseCount),
		Pets:     make([]nativePet, 0, houseCount*petsPerHouse),
	}
	for i := 1; i <= houseCount; i++ {
		name := fmt.Sprintf("奇波小屋%d号", i)
		if i == 1 {
			name = "主力"
		} else if i == 56 {
			name = "采矿专屋"
		}
		exp.Boxes = append(exp.Boxes, nativePetBox{
			Index: i,
			Name:  name,
			Limit: 30,
			Count: petsPerHouse,
		})
		for slot := 1; slot <= petsPerHouse; slot++ {
			exp.Pets = append(exp.Pets, nativePet{
				GUID:     fmt.Sprintf("p-%d-%d", i, slot),
				Name:     fmt.Sprintf("奇波%d-%d", i, slot),
				BoxIndex: i,
				BoxName:  name,
				BoxSlot:  slot,
				Grade:    float64(10000 + slot),
			})
		}
	}
	return exp
}

func TestPetHousePickerDialogSupports80Houses(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	app := newNativeApp(buildInfo{}, false)
	app.pets = buildManyHousesExport(80, 10)

	infos := app.petBoxInfos()
	if len(infos) != 80 {
		t.Fatalf("got %d houses, want 80", len(infos))
	}
	if infos[55].Name != "采矿专屋" || infos[55].Count != 10 {
		t.Fatalf("unexpected house 56 info: %+v", infos[55])
	}

	tt := ui.NewTester(app.view, 1100, 760)
	tt.Frame()

	if err := tt.Click("选择小屋"); err != nil {
		t.Fatalf("click house title: %v", err)
	}
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.Find("pet-house-picker-dialog"); !ok {
		t.Fatal("house picker dialog did not open")
	}

	// 按编号 56 过滤并点击跳转
	if err := tt.Click("搜索小屋名称或编号"); err != nil {
		t.Fatalf("focus picker search: %v", err)
	}
	tt.Type("56")
	tt.Frame()
	if _, ok := tt.Find("小屋 01 · 主力"); ok {
		t.Fatal("non-matching house remained visible after filtering by 56")
	}
	if err := tt.Click("小屋 56 · 采矿专屋"); err != nil {
		t.Fatalf("click house 56 card: %v", err)
	}
	tt.Advance(350 * time.Millisecond)
	tt.Frame()

	if app.petsState.housePickerOpen.Peek() {
		t.Fatal("house picker dialog stayed open after picking a house")
	}
	if app.petsState.box != "采矿专屋" {
		t.Fatalf("active box = %q, want 采矿专屋", app.petsState.box)
	}
}

func TestPetHouseToolbarDropdownSearchFiltersHouses(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	app := newNativeApp(buildInfo{}, false)
	app.pets = buildManyHousesExport(80, 5)

	tt := ui.NewTester(app.view, 1100, 760)
	tt.Frame()

	if err := tt.Click("主力 · 5/30"); err != nil {
		t.Fatalf("open house dropdown: %v", err)
	}
	tt.Advance(350 * time.Millisecond)
	tt.Frame()

	if err := tt.Click("搜索小屋"); err != nil {
		t.Fatalf("focus dropdown search: %v", err)
	}
	tt.Type("采矿")
	tt.Frame()

	if err := tt.Click("采矿专屋"); err != nil {
		t.Fatalf("select filtered house in dropdown: %v", err)
	}
	tt.Advance(350 * time.Millisecond)
	tt.Frame()

	if app.petsState.box != "采矿专屋" {
		t.Fatalf("active box = %q, want 采矿专屋", app.petsState.box)
	}
}
