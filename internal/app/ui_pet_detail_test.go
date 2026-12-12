package app

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func findPetByID(app *nativeApp, id int) *nativePet {
	if app.pets == nil {
		return nil
	}
	for index := range app.pets.Pets {
		if app.pets.Pets[index].PetID == id {
			return &app.pets.Pets[index]
		}
	}
	return nil
}

// 详情页必须按 main 的区块结构渲染，而不是旧的简化列表。
func TestPetDetailMatchesMainSections(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.21", Display: "0.4.21"}, false)
	app.loadLocalData()
	if app.pets == nil || len(app.pets.Pets) == 0 {
		t.Skip("no pets")
	}
	pet := findPetByID(app, 500611)
	if pet == nil {
		t.Skip("梦华九尾不在导出数据里")
	}
	app.setPage(nativePagePets)
	app.petsState.box = ""
	app.petsState.boxReady = true
	app.petsState.selected = pet.GUID
	app.petsState.detailOpen = true
	for _, key := range []string{"skills", "six", "genes", "talents", "labor", "evolution", "species"} {
		app.petsState.sections[key] = true
	}
	app.invalidate()

	tt := ui.NewTester(app.view, 1260, 1600)
	tt.Frame()
	for _, text := range []string{
		"放生评估",
		"个体资料",
		"技能（6）",
		"引火体质",
		"六维面板",
		"暴击率",
		"词条",
		"天赋",
		"家园工种",
		"进化路线",
		"图鉴资料",
		"查看物种图鉴",
	} {
		if _, ok := tt.Find(text); !ok {
			t.Fatalf("detail is missing %q", text)
		}
	}
	if _, ok := tt.Find("本地图鉴暂无进化链数据"); ok {
		t.Fatal("detail still renders the old evolution placeholder")
	}
}

func TestPetDetailSectionToggles(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.21", Display: "0.4.21"}, false)
	app.loadLocalData()
	pet := findPetByID(app, 500611)
	if pet == nil {
		t.Skip("梦华九尾不在导出数据里")
	}
	app.setPage(nativePagePets)
	app.petsState.box = ""
	app.petsState.boxReady = true
	app.petsState.selected = pet.GUID
	app.petsState.detailOpen = true
	app.petsState.sections["six"] = false
	app.invalidate()
	tt := ui.NewTester(app.view, 1260, 1600)
	tt.Frame()
	if _, ok := tt.Find("生命"); ok {
		t.Fatal("six section rendered while collapsed")
	}
	if err := tt.Click("pet-section-six"); err != nil {
		t.Fatalf("click six header: %v", err)
	}
	tt.Frame()
	if !app.petsState.sections["six"] {
		t.Fatal("six section did not open")
	}
	if _, ok := tt.Find("生命"); !ok {
		t.Fatal("six section did not render after opening")
	}
}

func TestPetCountOmitsEggs(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.21", Display: "0.4.21"}, false)
	app.loadLocalData()
	if app.pets == nil {
		t.Skip("no pets")
	}
	if got := app.petCountText(app.pets.Pets); strings.Contains(got, "蛋") {
		t.Fatalf("count=%q, want no egg suffix", got)
	}
}

func TestPetDetailWidthMatchesMainClamp(t *testing.T) {
	if got := petDetailWidth(900); got != 260 {
		t.Fatalf("900px detail width=%v, want 260", got)
	}
	if got := petDetailWidth(1260); got != 315 {
		t.Fatalf("1260px detail width=%v, want 315", got)
	}
	if got := petDetailWidth(1600); got != 336 {
		t.Fatalf("1600px detail width=%v, want 336", got)
	}
}

func TestPetSubtitleKeepsSpeciesNameWhenDifferent(t *testing.T) {
	app := newNativeApp(buildInfo{Version: "0.4.21", Display: "0.4.21"}, false)
	app.loadLocalData()
	pet := findPetByID(app, 500611)
	if pet == nil {
		t.Skip("梦华九尾不在导出数据里")
	}
	item := app.catalogItemByID("500611")
	if item == nil {
		t.Skip("梦华九尾不在图鉴里")
	}
	if got := petSubtitle(pet, item); !strings.Contains(got, item.Name) && item.Name != pet.Name {
		t.Fatalf("subtitle=%q, want species name %q", got, item.Name)
	}
	variant := &nativePet{Name: "异色" + item.Name}
	if got := petSubtitle(variant, item); !strings.HasPrefix(got, item.Name) {
		t.Fatalf("variant subtitle=%q, want prefix %q", got, item.Name)
	}
}
