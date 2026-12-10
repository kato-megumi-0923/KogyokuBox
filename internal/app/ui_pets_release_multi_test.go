package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPetReleaseMenuStaysOpenWhileToggling(t *testing.T) {
	app := newNativeApp(buildInfo{}, false)
	app.pets = &nativePetExport{Pets: []nativePet{
		{GUID: "safe", Name: "可放", BoxName: "主力", BoxSlot: 1},
		{GUID: "fodder", Name: "狗粮", BoxName: "主力", BoxSlot: 2},
	}}
	app.releaseVerdicts = map[string]releaseVerdict{
		"safe":   {Tier: "safe_release"},
		"fodder": {Tier: "fodder_optional"},
	}
	app.petsState.box = "主力"

	tt := ui.NewTester(app.view, 1260, 900)
	tt.Frame()
	if err := tt.Click("放生评估"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(350 * time.Millisecond)
	tt.Frame()

	if err := tt.Click("放心放生"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.petsState.release["safe_release"] {
		t.Fatal("放心放生 was not selected")
	}
	if app.petsState.filterDraft.Open != "pet-release" {
		t.Fatalf("popover closed after first pick: %q", app.petsState.filterDraft.Open)
	}

	if err := tt.Click("狗粮备选"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.petsState.release["safe_release"] || !app.petsState.release["fodder_optional"] {
		t.Fatalf("release selection = %v, want both tiers", app.petsState.release)
	}
	if app.petsState.filterDraft.Open != "pet-release" {
		t.Fatalf("popover closed after second pick: %q", app.petsState.filterDraft.Open)
	}
}

func TestPetReleaseMenuSummaryMulti(t *testing.T) {
	counts := map[string]int{
		"safe_release":    4,
		"fodder_optional": 78,
	}
	selected := map[string]bool{
		"safe_release":    true,
		"fodder_optional": true,
	}
	label, total, active := petReleaseMenuSummary(selected, counts)
	if !active || total != 82 {
		t.Fatalf("active=%v total=%d, want active 82", active, total)
	}
	if label != "放心放生 +1 (82)" {
		t.Fatalf("label=%q, want 放心放生 +1 (82)", label)
	}
}

func TestPetHouseReleaseCountsUsesAllSelectedTiers(t *testing.T) {
	app := newNativeApp(buildInfo{}, false)
	app.pets = &nativePetExport{Pets: []nativePet{
		{GUID: "safe", Name: "可放", BoxName: "主力"},
		{GUID: "fodder", Name: "狗粮", BoxName: "主力"},
		{GUID: "protect", Name: "留", BoxName: "主力"},
	}}
	app.releaseVerdicts = map[string]releaseVerdict{
		"safe":    {Tier: "safe_release"},
		"fodder":  {Tier: "fodder_optional"},
		"protect": {Tier: "hard_protect"},
	}
	app.petsState.release = map[string]bool{
		"safe_release":    true,
		"fodder_optional": true,
	}

	total, byBox := app.petHouseReleaseCounts()
	if total != 2 || byBox["主力"] != 2 {
		t.Fatalf("total=%d byBox=%v, want 2 in 主力", total, byBox)
	}
	if app.petReleaseScope() != "含" {
		t.Fatalf("scope=%q, want 含 for mixed tiers", app.petReleaseScope())
	}

	app.petsState.release = map[string]bool{"safe_release": true}
	if app.petReleaseScope() != "可放" {
		t.Fatalf("scope=%q, want 可放 for safe-only", app.petReleaseScope())
	}
}
