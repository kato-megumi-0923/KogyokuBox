package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReleaseEngine(t *testing.T) {
	pets := []nativePet{
		{GUID: "locked", PetID: 1, BoxName: "奇波小屋2号", BoxSlot: 5, IsLock: true},
		{GUID: "good", PetID: 2, BoxName: "奇波小屋2号", GradeRank: 6, Grade: 11000},
		{GUID: "weak-a", PetID: 3, BoxName: "奇波小屋2号", GradeRank: 2, Grade: 5000, Lv: 20},
		{GUID: "weak-b", PetID: 3, BoxName: "奇波小屋2号", GradeRank: 3, Grade: 7000, Lv: 22},
	}
	cfg := defaultReleaseConfig()
	verdicts := evaluateRelease(pets, &nativePetExport{}, cfg)

	if got := verdicts["locked"].Tier; got != "hard_protect" {
		t.Fatalf("锁定个体应该是硬保护，得到 %s", got)
	}
	if got := verdicts["good"].Tier; got != "value_protect" {
		t.Fatalf("总评达门槛应该是建议保留，得到 %s", got)
	}
	// 同种两只都不够档，最后一只要被保底抬到硬保护，且挑总评高的那只。
	if got := verdicts["weak-b"].Tier; got != "hard_protect" {
		t.Fatalf("物种保底应该挑总评高的那只，得到 %s", got)
	}
	if got := verdicts["weak-a"].Tier; got != "safe_release" {
		t.Fatalf("同种较差的一只应该放心放生，得到 %s", got)
	}

	cfg.KeepOnePerSpecies = false
	verdicts = evaluateRelease(pets, &nativePetExport{}, cfg)
	if got := verdicts["weak-b"].Tier; got != "safe_release" {
		t.Fatalf("关掉保底后应该是放心放生，得到 %s", got)
	}
}

func TestReleaseBoxExempt(t *testing.T) {
	cfg := defaultReleaseConfig()
	if !releaseBoxExempt("主力", cfg) {
		t.Fatal("主力小屋应该按关键词自动免检")
	}
	cfg.ExemptBoxes = []string{"奇波小屋2号"}
	if releaseBoxExempt("主力", cfg) {
		t.Fatal("显式勾选后不再按关键词匹配")
	}
	if !releaseBoxExempt("奇波小屋2号", cfg) {
		t.Fatal("显式勾选的小屋应该免检")
	}
}

func TestPetsOptionsRoundTrip(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("LOCALAPPDATA", temp)

	app := newNativeApp(buildInfo{}, false)
	app.loadReleaseDraft(app.releaseConfig)
	app.petsOptions.gradeText = "7"
	app.petsOptions.laborText = "8"
	app.petsOptions.speedText = "110"
	app.petsOptions.whitelist = []int{500258}
	app.petOptionsSave()

	path := filepath.Join(temp, "KogyokuBox", "pets-options.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("保存后应该有配置文件：%v", err)
	}
	cfg := loadReleaseConfig()
	if cfg.MinGradeRank != 7 || cfg.LaborTopN != 8 || cfg.MinMountSpeedCoeff != 11000 {
		t.Fatalf("配置没有落盘：%+v", cfg)
	}
	if len(cfg.WhitelistSpeciesIDs) != 1 || cfg.WhitelistSpeciesIDs[0] != 500258 {
		t.Fatalf("白名单没有保存：%+v", cfg.WhitelistSpeciesIDs)
	}
	if !cfg.DetailCollapsed || !app.petsState.detailOpen {
		t.Fatal("saving release rules changed the current detail state")
	}
}

func TestShowEmptyPetSlotsDefaultsForNewAndLegacySettings(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	if !loadReleaseConfig().ShowEmptyPetSlots {
		t.Fatal("new settings should show empty slots")
	}
	path := petsOptionsPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{\"liveSync\":true}"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg := loadReleaseConfig()
	if !cfg.ShowEmptyPetSlots || !cfg.LiveSync {
		t.Fatal("legacy settings should inherit the default and preserve other choices")
	}
	cfg.ShowEmptyPetSlots = false
	if err := saveReleaseConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if loadReleaseConfig().ShowEmptyPetSlots {
		t.Fatal("an explicit preference to skip empty slots should survive a reload")
	}
}
