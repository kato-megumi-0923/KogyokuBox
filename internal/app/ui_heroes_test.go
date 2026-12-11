package app

import (
	"math"
	"testing"

	"kogyokubox/internal/data"
)

func TestHeroRowsPreferPluginInventory(t *testing.T) {
	eq, err := data.LoadEquipment()
	if err != nil {
		t.Fatal(err)
	}
	app := newNativeApp(buildInfo{}, false)
	app.inventory = &nativeInventory{
		Heroes: []data.OwnedHero{
			{ID: "103002", Level: 65, Star: 1, Rank: 6}, // 红宝石
		},
	}
	rows := app.heroRows(eq)
	foundRuby := false
	for _, r := range rows {
		if r.hero.ID == 103002 {
			foundRuby = true
			if !r.owned || r.lv != 65 {
				t.Fatalf("ruby owned=%v lv=%d, want owned=true lv=65", r.owned, r.lv)
			}
		} else if r.owned {
			t.Fatalf("unexpected owned hero %d when plugin inventory is present", r.hero.ID)
		}
	}
	if !foundRuby {
		t.Fatal("ruby hero 103002 not found in equipment data")
	}
}

func TestHeroRowsDefaultUnownedWithoutPluginData(t *testing.T) {
	eq, err := data.LoadEquipment()
	if err != nil {
		t.Fatal(err)
	}
	app := newNativeApp(buildInfo{}, false)
	for _, r := range app.heroRows(eq) {
		if r.owned {
			t.Fatalf("expected all heroes unowned without plugin data, got %d owned", r.hero.ID)
		}
	}
}

func TestHeroBackdropRect(t *testing.T) {
	// 宽屏默认窗口：按宽度 1260 等比铺满，底边对齐（top = ch - dh < 0），只从顶部裁剪
	left, top, dw, dh := heroBackdropRect(1260, 840, 1200, 877)
	if dw != 1260 || left != 0 || top >= 0 || int(top+dh+0.5) != 840 {
		t.Fatalf("default window: left=%v top=%v dw=%v dh=%v", left, top, dw, dh)
	}
	// 窄高窗口：按高度 900 等比铺满，底边对齐（top ≈ 0）
	leftNarrow, topNarrow, dwNarrow, dhNarrow := heroBackdropRect(1000, 900, 1200, 877)
	if math.Abs(float64(dhNarrow-900)) > 0.01 || math.Abs(float64(topNarrow)) > 0.01 || leftNarrow >= 0 || dwNarrow <= 1000 {
		t.Fatalf("narrow window: left=%v top=%v dw=%v dh=%v", leftNarrow, topNarrow, dwNarrow, dhNarrow)
	}
}

func TestToggleHeroPortrait(t *testing.T) {
	app := newNativeApp(buildInfo{}, false)
	app.selectHero("101010")
	if got := app.heroPortraitAsset(101010); got != "portraits/101010.webp" {
		t.Fatalf("default asset = %q, want portraits/101010.webp", got)
	}
	if got := app.heroBackdropSignal().Get(); got != "101010:0" {
		t.Fatalf("default backdrop key = %q, want 101010:0", got)
	}

	app.toggleHeroPortrait(101010)
	if got := app.heroPortraitAsset(101010); got != "portraits/101029.webp" {
		t.Fatalf("toggled asset = %q, want portraits/101029.webp", got)
	}
	if got := app.heroBackdropSignal().Get(); got != "101010:1" {
		t.Fatalf("toggled backdrop key = %q, want 101010:1", got)
	}

	app.toggleHeroPortrait(101010)
	if got := app.heroPortraitAsset(101010); got != "portraits/101010.webp" {
		t.Fatalf("restored asset = %q, want portraits/101010.webp", got)
	}

	app.toggleHeroPortrait(107003)
	if got := app.heroPortraitAsset(107003); got != "portraits/107003_p1.webp" {
		t.Fatalf("toggled 107003 asset = %q, want portraits/107003_p1.webp", got)
	}
	app.toggleHeroPortrait(107003)
	if got := app.heroPortraitAsset(107003); got != "portraits/107003.webp" {
		t.Fatalf("restored 107003 asset = %q, want portraits/107003.webp", got)
	}

	app.toggleHeroPortrait(101003)
	if got := app.heroPortraitAsset(101003); got != "portraits/101003.webp" {
		t.Fatalf("single-portrait hero asset = %q, want portraits/101003.webp", got)
	}
}

func TestHeroSubtitleRomaji(t *testing.T) {
	eq, err := data.LoadEquipment()
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range eq.Heroes {
		if heroRomaji[h.ID] == "" {
			t.Fatalf("missing romaji for hero %d (%s)", h.ID, h.Name)
		}
	}
	if got := heroSubtitleName(eq.Heroes["101010"]); got != "TOSAN KOGYOKU" {
		t.Fatalf("101010 romaji = %q, want TOSAN KOGYOKU", got)
	}
}

func TestHeroRowsSingleStarborn(t *testing.T) {
	eq, err := data.LoadEquipment()
	if err != nil {
		t.Fatal(err)
	}
	countStarborn := func(rows []heroRow) (has199001, has199002 bool) {
		for _, r := range rows {
			if r.hero.ID == 199001 {
				has199001 = true
			}
			if r.hero.ID == 199002 {
				has199002 = true
			}
		}
		return
	}

	// 无插件数据时默认仅展示女版（199001）
	app := newNativeApp(buildInfo{}, false)
	h1, h2 := countStarborn(app.heroRows(eq))
	if !h1 || h2 {
		t.Fatalf("without data: 199001=%v 199002=%v, want true/false", h1, h2)
	}

	// 拥有男版（199002）时只展示男版，隐藏女版
	app.inventory = &nativeInventory{Heroes: []data.OwnedHero{{ID: "199002", Level: 20}}}
	h1, h2 = countStarborn(app.heroRows(eq))
	if h1 || !h2 {
		t.Fatalf("with male owned: 199001=%v 199002=%v, want false/true", h1, h2)
	}

	// 拥有女版（199001）时只展示女版，隐藏男版
	app.inventory = &nativeInventory{Heroes: []data.OwnedHero{{ID: "199001", Level: 20}}}
	h1, h2 = countStarborn(app.heroRows(eq))
	if !h1 || h2 {
		t.Fatalf("with female owned: 199001=%v 199002=%v, want true/false", h1, h2)
	}
}
