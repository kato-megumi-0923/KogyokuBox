package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func starTestApp() *nativeApp {
	app := newNativeApp(buildInfo{}, false)
	app.catalog = &nativeCatalog{Items: []nativeCatalogItem{
		{ID: "500001", Name: "甲兽", Number: "1"},
		{ID: "500002", Name: "乙兽", Number: "2"},
		{ID: "500003", Name: "丙兽", Number: "3"},
		{ID: "500004", Name: "丁兽", Number: "4"},
		{ID: "500005", Name: "戊兽", Number: "5"},
	}}
	app.pets = &nativePetExport{PetCatalog: []nativePetCatalog{
		{PetID: 500001, ObtainCount: 13, StarSoulDone: true, StarSoulRemaining: 0},
		{PetID: 500002, ObtainCount: 4, StarSoulRemaining: 1},
		{PetID: 500003, ObtainCount: 2, StarSoulRemaining: 3},
		{PetID: 500004, ObtainCount: 1, StarSoulRemaining: 5},
	}}
	return app
}

func TestStarGapsUsesRemainingForAllSpecies(t *testing.T) {
	app := starTestApp()
	gaps := app.starGaps()
	if len(gaps) != 4 {
		t.Fatalf("应只列出未满的 4 个物种，实得 %d", len(gaps))
	}
	// 500004 已拥有但 star_soul_remaining 仍是 5，说明这只没算过星结。
	// 500005 完全没有 pet_catalog 记录，按图鉴全量该算差 5。
	want := map[string]int{"500002": 1, "500003": 3, "500004": 5, "500005": 5}
	for _, gap := range gaps {
		if want[gap.item.ID] != gap.diff {
			t.Fatalf("%s 差额应为 %d，实得 %d", gap.item.ID, want[gap.item.ID], gap.diff)
		}
		if gap.count != 5-gap.diff {
			t.Fatalf("%s 进度应为 %d，实得 %d", gap.item.ID, 5-gap.diff, gap.count)
		}
	}
}

func TestStarBucketsRespectOnlyOne(t *testing.T) {
	app := starTestApp()
	all := app.starBuckets(app.sortedStarGaps(app.starGaps()))
	if len(all) != 3 {
		t.Fatalf("应分成三档，实得 %d 档", len(all))
	}
	if len(all[0].items) != 1 || len(all[1].items) != 1 || len(all[2].items) != 2 {
		t.Fatalf("分档数量不对：%d/%d/%d", len(all[0].items), len(all[1].items), len(all[2].items))
	}

	app.starState.onlyOne = true
	one := app.starBuckets(app.sortedStarGaps(app.starGaps()))
	if len(one) != 1 || one[0].key != starBucketOne {
		t.Fatalf("勾选只看差 1 只后应只剩一档，实得 %+v", one)
	}
}

func TestStarSortByNameAndNumber(t *testing.T) {
	app := starTestApp()
	app.starState.sort = "name"
	byName := app.sortedStarGaps(app.starGaps())
	// 中文排序按拼音：丙(bing) < 丁(ding) < 戊(wu) < 乙(yi)。
	if byName[0].item.Name != "丙兽" || byName[3].item.Name != "乙兽" {
		t.Fatalf("按名称排序不对：%s … %s", byName[0].item.Name, byName[3].item.Name)
	}

	app.starState.sort = "number"
	byNumber := app.sortedStarGaps(app.starGaps())
	if byNumber[0].item.Number != "2" || byNumber[3].item.Number != "5" {
		t.Fatalf("按编号排序不对：%s … %s", byNumber[0].item.Number, byNumber[3].item.Number)
	}
}

func TestStarGroupToggleAnimation(t *testing.T) {
	app := starTestApp()
	app.petsState.tab = 1
	tt := ui.NewTester(app.view, 1260, 900)
	tt.Frame()

	anim := app.starState.anim[starBucketNone]
	if anim == nil {
		t.Fatal("star bucket animation was not initialized")
	}
	if got := anim.Get(); got != 0 {
		t.Fatalf("collapsed bucket starts at %v, want 0", got)
	}

	if err := tt.Click("差 5 只（还没星结过）"); err != nil {
		t.Fatalf("click collapsed star group: %v", err)
	}
	tt.Advance(100 * time.Millisecond)
	if got := anim.Get(); got <= 0 || got >= 1 {
		t.Fatalf("expand animation is not in flight halfway, value=%v", got)
	}
	tt.Advance(200 * time.Millisecond)
	if got := anim.Get(); got != 1 {
		t.Fatalf("expand animation did not settle at 1, value=%v", got)
	}

	if err := tt.Click("差 5 只（还没星结过）"); err != nil {
		t.Fatalf("click expanded star group: %v", err)
	}
	tt.Advance(100 * time.Millisecond)
	if got := anim.Get(); got <= 0 || got >= 1 {
		t.Fatalf("collapse animation is not in flight halfway, value=%v", got)
	}
	tt.Advance(200 * time.Millisecond)
	if got := anim.Get(); got != 0 {
		t.Fatalf("collapse animation did not settle at 0, value=%v", got)
	}
}
