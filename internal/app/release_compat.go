package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"kogyokubox/internal/release"
)

type ReleaseConfig = release.ReleaseConfig
type releaseVerdict = release.ReleaseVerdict
type releaseReason = release.ReleaseReason

var petDetailSectionDefs = release.PetDetailSectionDefs

func defaultReleaseConfig() ReleaseConfig {
	return release.DefaultReleaseConfig()
}

func evaluateRelease(pets []nativePet, data *nativePetExport, cfg ReleaseConfig) map[string]releaseVerdict {
	return release.EvaluateRelease(pets, data, cfg)
}

func setReleaseStarterFamilies(evolutions map[string][]nativeEvolutionStep) {
	release.SetReleaseStarterFamilies(evolutions)
}

func petTalentLaborID(talentID int64) int {
	return release.PetTalentLaborID(talentID)
}

func releaseBoxExempt(name string, cfg ReleaseConfig) bool {
	return release.ReleaseBoxExempt(name, cfg)
}

func releaseConfigSummary(cfg ReleaseConfig, rankNames map[string]string) string {
	return release.ReleaseConfigSummary(cfg, rankNames)
}

func trimFloat(value float64) string {
	return release.TrimFloat(value)
}

func petsOptionsPath() string {
	root := configRoot()
	if root == "" {
		return ""
	}
	return filepath.Join(root, "pets-options.json")
}

func loadReleaseConfig() ReleaseConfig {
	cfg := defaultReleaseConfig()
	path := petsOptionsPath()
	if path == "" {
		return cfg
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return cfg
	}
	var saved struct {
		ReleaseConfig
		ExemptBoxes       *[]string `json:"exemptBoxes"`
		ShowEmptyPetSlots *bool     `json:"showEmptyPetSlots"`
	}
	if err := json.Unmarshal(raw, &saved); err != nil {
		return cfg
	}
	showEmpty := cfg.ShowEmptyPetSlots
	cfg = saved.ReleaseConfig
	cfg.ShowEmptyPetSlots = showEmpty
	if saved.ShowEmptyPetSlots != nil {
		cfg.ShowEmptyPetSlots = *saved.ShowEmptyPetSlots
	}
	cfg.ExemptBoxes = nil
	if saved.ExemptBoxes != nil {
		cfg.ExemptBoxes = append([]string{}, (*saved.ExemptBoxes)...)
	}
	if len(cfg.ExemptKeywords) == 0 {
		cfg.ExemptKeywords = []string{"主力", "家园", "牧场", "特殊"}
	}
	if cfg.MinGradeRank <= 0 {
		cfg.MinGradeRank = 6
	}
	if cfg.LaborTopN <= 0 {
		cfg.LaborTopN = 5
	}
	if cfg.MatchedTalentLaborTopN <= 0 {
		cfg.MatchedTalentLaborTopN = 15
	}
	if cfg.MinMountSpeedCoeff <= 0 {
		cfg.MinMountSpeedCoeff = 10300
	}
	if cfg.MinNonInnateGoldGenes <= 0 {
		cfg.MinNonInnateGoldGenes = 2
	}
	if cfg.DetailSections == nil {
		cfg.DetailSections = map[string]bool{}
	}
	for key, open := range defaultReleaseConfig().DetailSections {
		if _, ok := cfg.DetailSections[key]; !ok {
			cfg.DetailSections[key] = open
		}
	}
	return cfg
}

func saveReleaseConfig(cfg ReleaseConfig) error {
	path := petsOptionsPath()
	if path == "" {
		return fmt.Errorf("无法定位本机数据目录")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

// recomputeRelease 在载入快照或保存设置之后重算一遍所有判定。
func (a *nativeApp) recomputeRelease() {
	if a.pets == nil {
		a.releaseVerdicts = nil
		return
	}
	a.releaseVerdicts = evaluateRelease(a.pets.Pets, a.pets, a.releaseConfig)
}

// addSpeciesToWhitelist 让详情卡上的「加入保护白名单」按钮真正生效。
func (a *nativeApp) addSpeciesToWhitelist(id int) {
	cfg := a.releaseConfig
	for _, existing := range cfg.WhitelistSpeciesIDs {
		if existing == id {
			return
		}
	}
	cfg.WhitelistSpeciesIDs = append(append([]int{}, cfg.WhitelistSpeciesIDs...), id)
	a.releaseConfig = cfg
	_ = saveReleaseConfig(cfg)
	a.recomputeRelease()
}

// toggleSpeciesWhitelist 是 main 的白名单按钮：已加入时再点一次要移除。
func (a *nativeApp) toggleSpeciesWhitelist(id int) {
	cfg := a.releaseConfig
	ids := make([]int, 0, len(cfg.WhitelistSpeciesIDs))
	found := false
	for _, existing := range cfg.WhitelistSpeciesIDs {
		if existing == id {
			found = true
			continue
		}
		ids = append(ids, existing)
	}
	if !found {
		ids = append(ids, id)
	}
	cfg.WhitelistSpeciesIDs = ids
	a.releaseConfig = cfg
	_ = saveReleaseConfig(cfg)
	a.recomputeRelease()
}
