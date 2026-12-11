package app

import (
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
