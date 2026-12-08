package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// ReleaseConfig 是「仓库选项」持久化的那份配置，字段名沿用 WebView 版
// tools/reference/release.js 的 releaseConfig，便于两边对照排查。
// 入、出参都按值传递，调用方随便改不会污染已保存的那份。
type ReleaseConfig struct {
	ExemptKeywords []string `json:"exemptKeywords"`
	// nil 表示按 ExemptKeywords 自动匹配；空数组表示用户把豁免全关了。
	ExemptBoxes []string `json:"exemptBoxes"`

	ProtectStarters         bool `json:"protectStarters"`
	MinGradeRank            int  `json:"minGradeRank"`
	ProtectSSDim            bool `json:"protectSSDim"`
	ProtectDoubleS          bool `json:"protectDoubleS"`
	MinNonInnateGoldGenes   int  `json:"minNonInnateGoldGenes"`
	LaborTopN               int  `json:"laborTopN"`
	ProtectMatchedLv3Talent bool `json:"protectMatchedLv3Talent"`
	MatchedTalentLaborTopN  int  `json:"matchedTalentLaborTopN"`
	// 10300 = 103%，和游戏里的移速系数同量纲。
	MinMountSpeedCoeff     float64 `json:"minMountSpeedCoeff"`
	ProtectFastestPerMount bool    `json:"protectFastestPerMount"`
	KeepOnePerSpecies      bool    `json:"keepOnePerSpecies"`
	WhitelistSpeciesIDs    []int   `json:"whitelistSpeciesIds"`

	DetailCollapsed   bool            `json:"detailCollapsed"`
	DetailSections    map[string]bool `json:"detailSections"`
	ShowEmptyPetSlots bool            `json:"showEmptyPetSlots"`

	// LiveSync 是「实时」开关的持久化状态，和旧版的 localStorage 同位。
	LiveSync bool `json:"liveSync"`
}

// petDetailSectionDefs 是详情卡片里可以折叠的区块，顺序即设置页的展示顺序。
var petDetailSectionDefs = []struct {
	Key   string
	Label string
	Open  bool
}{
	{"skills", "技能", true},
	{"six", "六维面板", false},
	{"genes", "词条", false},
	{"talents", "天赋", true},
	{"labor", "家园工种", true},
	{"evolution", "进化路线", false},
	{"species", "图鉴资料", false},
}

func defaultReleaseConfig() ReleaseConfig {
	cfg := ReleaseConfig{
		ExemptKeywords:          []string{"主力", "家园", "牧场", "特殊"},
		ProtectStarters:         true,
		MinGradeRank:            6,
		ProtectSSDim:            true,
		ProtectDoubleS:          true,
		MinNonInnateGoldGenes:   2,
		LaborTopN:               5,
		ProtectMatchedLv3Talent: true,
		MatchedTalentLaborTopN:  15,
		MinMountSpeedCoeff:      10300,
		ProtectFastestPerMount:  true,
		KeepOnePerSpecies:       true,
		DetailCollapsed:         true,
		DetailSections:          map[string]bool{},
		ShowEmptyPetSlots:       true,
	}
	for _, def := range petDetailSectionDefs {
		cfg.DetailSections[def.Key] = def.Open
	}
	return cfg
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
	// 旧文件里缺的键补默认值，避免新增字段读出零值。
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
	for _, def := range petDetailSectionDefs {
		if _, ok := cfg.DetailSections[def.Key]; !ok {
			cfg.DetailSections[def.Key] = def.Open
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

// releaseReason 是一条判定依据；weak 表示“参考项”，界面上画得淡一些。
type releaseReason struct {
	Text string
	Weak bool
}

type releaseVerdict struct {
	Tier    string
	Label   string
	Reasons []releaseReason
}

func releaseTierLabel(tier string) string {
	switch tier {
	case "hard_protect":
		return "硬保护"
	case "value_protect":
		return "建议保留"
	case "fodder_optional":
		return "狗粮备选"
	case "safe_release":
		return "放心放生"
	}
	return ""
}

// talentPrefixToLabor 天赋 ID 前四位映射到家园工种；不要解析中文描述。
var talentPrefixToLabor = map[int]int{
	1001: 5, 1002: 6, 2001: 3, 2003: 7, 2004: 9, 2005: 4,
	3003: 1, 3004: 2, 3005: 4, 3006: 2, 3007: 2, 8008: 11,
}

// releaseFunctionTalents 是全局功能型天赋，不参与工种匹配。
var releaseFunctionTalents = map[int]string{5001: "促进孵化"}

// releaseStarterSeeds 是御四家（含乌尔两种形态）的种子 ID。
var releaseStarterSeeds = map[int]bool{
	500258: true, 500244: true, 500261: true, 500020: true, 500072: true, 500356: true,
}

// releaseStarterIDs 在加载 evolutions.json 后展开御四家完整进化链；未展开前先含种子本身。
var releaseStarterIDs = map[int]bool{
	500258: true, 500244: true, 500261: true, 500020: true, 500072: true, 500356: true,
}

// setReleaseStarterFamilies 照 main 的 release.js：把御四家种子 ID 所在的完整进化链都加入保护集合。
func setReleaseStarterFamilies(evolutions map[string][]nativeEvolutionStep) {
	ids := map[int]bool{}
	for seed := range releaseStarterSeeds {
		ids[seed] = true
		for _, step := range evolutions[strconv.Itoa(seed)] {
			if id, err := strconv.Atoi(strings.TrimSpace(step.ID)); err == nil && id > 0 {
				ids[id] = true
			}
		}
	}
	releaseStarterIDs = ids
}

func isReleaseStarterID(id int) bool {
	return releaseStarterIDs[id] || releaseStarterSeeds[id]
}

func petTalentLaborID(talentID int64) int {
	return talentPrefixToLabor[int(talentID/10000)]
}

// releaseBoxExempt 判断某个小屋是否免检：显式勾选优先，否则按关键词匹配。
func releaseBoxExempt(name string, cfg ReleaseConfig) bool {
	box := strings.TrimSpace(name)
	if box == "" {
		return false
	}
	if cfg.ExemptBoxes != nil {
		for _, item := range cfg.ExemptBoxes {
			if item == box {
				return true
			}
		}
		return false
	}
	for _, keyword := range cfg.ExemptKeywords {
		if keyword != "" && strings.Contains(box, keyword) {
			return true
		}
	}
	return false
}

// releaseLaborThresholds 算每个工种的第 N 名分数；N 超出人数时取最后一名。
func releaseLaborThresholds(pets []nativePet, topN int) map[int]int {
	grades := map[int][]int{}
	for _, pet := range pets {
		for _, item := range pet.Labor {
			grades[item.LaborID] = append(grades[item.LaborID], item.LaborGrade)
		}
	}
	thresholds := map[int]int{}
	for id, list := range grades {
		sort.Sort(sort.Reverse(sort.IntSlice(list)))
		n := topN
		if n < 1 {
			n = 1
		}
		if n > len(list) {
			n = len(list)
		}
		thresholds[id] = list[n-1]
	}
	return thresholds
}

// releaseFastestMounts 找出每个物种移速最快的那只（同速比总评）。
func releaseFastestMounts(pets []nativePet) map[int]*nativePet {
	fastest := map[int]*nativePet{}
	for i := range pets {
		pet := &pets[i]
		if pet.MountSpeed <= 0 {
			continue
		}
		current := fastest[pet.PetID]
		if current == nil || pet.MountSpeed > current.MountSpeed ||
			(pet.MountSpeed == current.MountSpeed && pet.Grade > current.Grade) {
			fastest[pet.PetID] = pet
		}
	}
	return fastest
}

// releaseGoldGenes 统计非天生位（pos != 1）的金词条。
func releaseGoldGenes(pet nativePet, data *nativePetExport) []nativePetGene {
	var gold []nativePetGene
	for _, gene := range pet.Genes {
		if gene.Pos == 1 {
			continue
		}
		rarity := 0
		if data != nil {
			rarity = data.GeneDesc[fmt.Sprint(gene.GeneID)].Rarity
		}
		if rarity >= 5 {
			gold = append(gold, gene)
		}
	}
	return gold
}

func releaseNum(value any) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	}
	return 0
}

type releaseContext struct {
	cfg        ReleaseConfig
	topLabor   map[int]int
	topTalent  map[int]int
	fastest    map[int]*nativePet
	data       *nativePetExport
	whitelist  map[int]bool
	rankNames  map[string]string
	laborNames map[string]string
}

func (ctx *releaseContext) laborName(id int) string {
	if name := ctx.laborNames[fmt.Sprint(id)]; name != "" {
		return name
	}
	return fmt.Sprintf("工种%d", id)
}

func (ctx *releaseContext) talent(id int64) nativePetTalent {
	if ctx.data == nil {
		return nativePetTalent{}
	}
	return ctx.data.HomeTalents[fmt.Sprint(id)]
}

// judgeReleasePet 对应 tools/reference/release.js 的 judgeReleasePet：三层判定。
func judgeReleasePet(pet nativePet, ctx *releaseContext) releaseVerdict {
	var reasons []releaseReason
	add := func(text string) { reasons = append(reasons, releaseReason{Text: text}) }
	addWeak := func(text string) { reasons = append(reasons, releaseReason{Text: text, Weak: true}) }

	// 第一层 —— 硬保护
	if releaseBoxExempt(pet.BoxName, ctx.cfg) {
		add("免检小屋")
	}
	if pet.RanchBlockID > 0 {
		add("牧场在岗")
	}
	if pet.InHomeHub || pet.WorkBuildID > 0 {
		add("劳作在岗")
	}
	if pet.ShowBuildGUID > 0 {
		add("展示台")
	}
	if hero := strings.TrimSpace(fmt.Sprint(pet.HeroID)); hero != "" && hero != "0" && hero != "<nil>" {
		add("已绑角色")
	}
	if pet.MountRoulette > 0 {
		add("坐骑轮盘")
	}
	if pet.IsLock {
		add("已锁定")
	}
	if pet.Special > 0 || pet.Color > 0 || pet.IsColor || pet.IsFlash || pet.IsSpecial {
		add("异色/闪光/星彩")
	}
	if pet.FavorLV >= 2 {
		add(fmt.Sprintf("好感 Lv.%d", pet.FavorLV))
	}
	for _, six := range pet.Comprehension {
		if six.FeedFruit {
			addWeak("已喂果子")
			break
		}
	}
	if (pet.CatchLV > 0 && pet.Lv-pet.CatchLV >= 10) || (pet.CatchLV == 0 && pet.Lv >= 30) {
		addWeak("已手动练级")
	}
	if ctx.cfg.ProtectStarters && isReleaseStarterID(pet.PetID) {
		add("御四家保留")
	}
	if ctx.whitelist[pet.PetID] {
		add("物种白名单")
	}
	if len(reasons) > 0 {
		return releaseVerdict{Tier: "hard_protect", Label: releaseTierLabel("hard_protect"), Reasons: reasons}
	}

	// 第二层 —— 价值保护
	if pet.GradeRank >= ctx.cfg.MinGradeRank {
		name := ctx.rankNames[fmt.Sprint(pet.GradeRank)]
		if name == "" {
			name = fmt.Sprint(pet.GradeRank)
		}
		add("总评 " + name)
	}
	six := pet.Comprehension
	hasSS := false
	for _, item := range six {
		if item.Level >= 8 {
			hasSS = true
			break
		}
	}
	if ctx.cfg.ProtectSSDim && hasSS {
		add("含 SS/SSS 资质")
	}
	if ctx.cfg.ProtectDoubleS {
		count := 0
		for _, item := range six {
			if item.Level >= 7 {
				count++
			}
		}
		if count >= 2 {
			add("双 S+ 资质")
		}
	}
	gold := releaseGoldGenes(pet, ctx.data)
	if len(gold) >= ctx.cfg.MinNonInnateGoldGenes {
		add(fmt.Sprintf("多金词条 (%d)", len(gold)))
	}
	labor := map[int]int{}
	for _, item := range pet.Labor {
		labor[item.LaborID] = item.LaborGrade
	}
	for id, grade := range labor {
		if threshold, ok := ctx.topLabor[id]; ok && grade >= threshold {
			add(fmt.Sprintf("%s全仓前%d(%d)", ctx.laborName(id), ctx.cfg.LaborTopN, grade))
		}
	}
	var optionalTalents []string
	for _, talentID := range pet.TalentIDs {
		info := ctx.talent(talentID)
		if info.Level < 3 {
			continue
		}
		prefix := int(talentID / 10000)
		if name, ok := releaseFunctionTalents[prefix]; ok {
			label := info.Name
			if label == "" {
				label = name
			}
			optionalTalents = append(optionalTalents, "功能天赋："+label+" Lv.3")
			continue
		}
		laborID := petTalentLaborID(talentID)
		grade, hasGrade := labor[laborID]
		threshold, hasThreshold := ctx.topTalent[laborID]
		if !hasGrade || !hasThreshold {
			continue
		}
		name := info.Name
		if name == "" {
			name = fmt.Sprint(talentID)
		}
		if grade < threshold {
			optionalTalents = append(optionalTalents,
				fmt.Sprintf("对口 Lv.3 天赋（非前%d）：%s", ctx.cfg.MatchedTalentLaborTopN, name))
		} else if ctx.cfg.ProtectMatchedLv3Talent {
			add("对口 Lv.3 天赋：" + name)
		} else {
			optionalTalents = append(optionalTalents,
				fmt.Sprintf("对口 Lv.3 天赋（前%d，未启用保护）：%s", ctx.cfg.MatchedTalentLaborTopN, name))
		}
	}
	if pet.MountSpeed > 0 {
		if pet.Speed >= ctx.cfg.MinMountSpeedCoeff {
			add(fmt.Sprintf("高速坐骑（移速系数 %s%%）", trimFloat(pet.Speed/100)))
		}
		if ctx.cfg.ProtectFastestPerMount {
			if fastest, ok := ctx.fastest[pet.PetID]; ok && fastest.GUID == pet.GUID {
				add("同种最快坐骑")
			}
		}
	}
	if len(reasons) > 0 {
		return releaseVerdict{Tier: "value_protect", Label: releaseTierLabel("value_protect"), Reasons: reasons}
	}

	// 第三层 —— 狗粮 / 备选
	if len(gold) == 1 {
		name := ""
		if ctx.data != nil {
			name = ctx.data.GeneNames[fmt.Sprint(gold[0].GeneID)]
		}
		if name == "" {
			name = "卓越词条"
		}
		add("单金词条：" + name)
	}
	for _, item := range six {
		if item.Level == 7 {
			add("含单 S 资质")
			break
		}
	}
	for _, text := range optionalTalents {
		add(text)
	}
	if len(reasons) > 0 {
		return releaseVerdict{Tier: "fodder_optional", Label: releaseTierLabel("fodder_optional"), Reasons: reasons}
	}
	return releaseVerdict{Tier: "safe_release", Label: releaseTierLabel("safe_release")}
}

// evaluateRelease 逐只判定，再做物种独苗保底，结果按 guid 索引。
func evaluateRelease(pets []nativePet, data *nativePetExport, cfg ReleaseConfig) map[string]releaseVerdict {
	ctx := &releaseContext{
		cfg:        cfg,
		topLabor:   releaseLaborThresholds(pets, cfg.LaborTopN),
		topTalent:  releaseLaborThresholds(pets, cfg.MatchedTalentLaborTopN),
		fastest:    releaseFastestMounts(pets),
		data:       data,
		whitelist:  map[int]bool{},
		rankNames:  map[string]string{},
		laborNames: map[string]string{},
	}
	if data != nil {
		ctx.rankNames = data.ComprehensionRank
		ctx.laborNames = data.LaborNames
	}
	for _, id := range cfg.WhitelistSpeciesIDs {
		ctx.whitelist[id] = true
	}

	verdicts := make(map[string]releaseVerdict, len(pets))
	for _, pet := range pets {
		verdicts[pet.GUID] = judgeReleasePet(pet, ctx)
	}
	if !cfg.KeepOnePerSpecies {
		return verdicts
	}

	bySpecies := map[int][]nativePet{}
	order := []int{}
	for _, pet := range pets {
		if _, ok := bySpecies[pet.PetID]; !ok {
			order = append(order, pet.PetID)
		}
		bySpecies[pet.PetID] = append(bySpecies[pet.PetID], pet)
	}
	for _, id := range order {
		group := bySpecies[id]
		protected := false
		for _, pet := range group {
			tier := verdicts[pet.GUID].Tier
			if tier == "hard_protect" || tier == "value_protect" {
				protected = true
				break
			}
		}
		if protected {
			continue
		}
		best := group[0]
		for _, pet := range group[1:] {
			if releaseBetter(pet, best) {
				best = pet
			}
		}
		verdict := verdicts[best.GUID]
		verdict.Tier = "hard_protect"
		verdict.Label = releaseTierLabel("hard_protect")
		verdict.Reasons = append(verdict.Reasons, releaseReason{Text: "物种保底留1只"})
		verdicts[best.GUID] = verdict
	}
	return verdicts
}

// releaseBetter 比较两只同种奇波，谁更值得留。
func releaseBetter(a, b nativePet) bool {
	if a.PetTalentID != b.PetTalentID {
		return a.PetTalentID > b.PetTalentID
	}
	if a.Grade != b.Grade {
		return a.Grade > b.Grade
	}
	return a.Lv > b.Lv
}

// releaseConfigSummary 是「当前生效规则」那一行折叠里的摘要。
func releaseConfigSummary(cfg ReleaseConfig, rankNames map[string]string) string {
	grade := fmt.Sprint(cfg.MinGradeRank)
	if name := rankNames[fmt.Sprint(cfg.MinGradeRank)]; name != "" {
		grade = name
	}
	parts := []string{}
	if cfg.ProtectStarters {
		parts = append(parts, "御四家保留")
	}
	parts = append(parts, "总评≥"+grade, fmt.Sprintf("工种前%d", cfg.LaborTopN))
	if cfg.ProtectMatchedLv3Talent {
		parts = append(parts, fmt.Sprintf("对口天赋前%d", cfg.MatchedTalentLaborTopN))
	}
	if cfg.ProtectSSDim {
		parts = append(parts, "SS 资质")
	}
	if cfg.ProtectDoubleS {
		parts = append(parts, "双 S")
	}
	if cfg.ProtectFastestPerMount {
		parts = append(parts, "最快坐骑")
	}
	if cfg.KeepOnePerSpecies {
		parts = append(parts, "独苗保底")
	}
	parts = append(parts, fmt.Sprintf("金词条≥%d", cfg.MinNonInnateGoldGenes))
	if n := len(cfg.WhitelistSpeciesIDs); n > 0 {
		parts = append(parts, fmt.Sprintf("白名单 %d 种", n))
	}
	return strings.Join(parts, " · ")
}

func trimFloat(value float64) string {
	text := fmt.Sprintf("%.2f", value)
	text = strings.TrimRight(text, "0")
	return strings.TrimRight(text, ".")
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
