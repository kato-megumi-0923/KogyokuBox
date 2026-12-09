package app

import (
	"context"
	"fmt"
	"math"
	"os"
	"slices"
	"sort"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 小屋左右切换照 main 的 enterView(cards, { x: 18 * direction, opacity: .38 }):
// 190ms，cubic-bezier(.22, 1, .36, 1)，只让卡片区滑入，小屋导航和详情不动。

type petMenuChoice struct {
	Value string
	Label string
}

var (
	iconSparkle   = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l2.2 6.2L20.5 12l-6.3 2.8L12 21l-2.2-6.2L3.5 12l6.3-2.8z"/></svg>`))
	iconHouse     = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 10.5L12 3l9 7.5"/><path d="M5 9.5V20a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V9.5"/><path d="M9.5 21v-6h5v6"/></svg>`))
	iconShield    = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l7 3v5c0 5-3.2 8.4-7 10-3.8-1.6-7-5-7-10V6l7-3z"/></svg>`))
	iconBriefcase = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="7" width="18" height="13" rx="2"/><path d="M8 7V5a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/><path d="M3 12h18"/></svg>`))
	iconSort      = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M7 4v16"/><path d="M3 8l4-4 4 4"/><path d="M17 20V4"/><path d="M13 16l4 4 4-4"/></svg>`))
)

var petElementChoices = []petMenuChoice{
	{"火", "火"}, {"水", "水"}, {"冰", "冰"}, {"风", "风"}, {"木", "木"},
	{"地", "地"}, {"雷", "雷"}, {"光", "光"}, {"暗", "暗"}, {"无", "无"},
}

var petAssignmentChoices = []petMenuChoice{
	{"home", "劳作"}, {"home-idle", "劳作·无业"}, {"ranch", "牧场"}, {"unassigned", "未派驻"},
}

var petReleaseChoices = []petMenuChoice{
	{"", "全部"}, {"safe_release", "放心放生"}, {"fodder_optional", "狗粮备选"},
	{"value_protect", "建议保留"}, {"hard_protect", "硬保护"},
}

func (a *nativeApp) filteredPets() []nativePet {
	if a.pets == nil {
		return nil
	}
	query := strings.ToLower(strings.TrimSpace(a.petsState.query))
	out := make([]nativePet, 0, len(a.pets.Pets))
	for _, pet := range a.pets.Pets {
		if a.petsState.box != "" && pet.BoxName != a.petsState.box {
			continue
		}
		if query != "" {
			if !a.petMatchesQuery(pet, query) {
				continue
			}
		}
		if !a.petMatchesFilter(pet) {
			continue
		}
		out = append(out, pet)
	}
	sortMode := a.petsState.sort
	if a.petCardsShowEmptySlots() {
		sortMode = "slot"
	}
	sort.SliceStable(out, func(i, j int) bool {
		left, right := out[i], out[j]
		switch sortMode {
		case "slot":
			if left.BoxSlot != right.BoxSlot {
				return right.BoxSlot <= 0 || (left.BoxSlot > 0 && left.BoxSlot < right.BoxSlot)
			}
		case "grade":
			if left.Grade != right.Grade {
				return left.Grade > right.Grade
			}
			if left.Lv != right.Lv {
				return left.Lv > right.Lv
			}
		case "level":
			if left.Lv != right.Lv {
				return left.Lv > right.Lv
			}
			if left.Grade != right.Grade {
				return left.Grade > right.Grade
			}
		case "favor":
			if left.FavorLV != right.FavorLV {
				return left.FavorLV > right.FavorLV
			}
			if left.FavorVal != right.FavorVal {
				return left.FavorVal > right.FavorVal
			}
		case "speed":
			if left.MountSpeed != right.MountSpeed {
				return left.MountSpeed > right.MountSpeed
			}
		case "labor":
			labor := a.petSingleLabor()
			leftScore := a.petLaborScoreFor(left, labor)
			rightScore := a.petLaborScoreFor(right, labor)
			if leftScore != rightScore {
				return leftScore > rightScore
			}
		case "number":
			leftNo, rightNo := "", ""
			if item := a.catalogItemByID(fmt.Sprint(left.PetID)); item != nil {
				leftNo = item.Number
			}
			if item := a.catalogItemByID(fmt.Sprint(right.PetID)); item != nil {
				rightNo = item.Number
			}
			if leftNo != rightNo {
				return leftNo < rightNo
			}
		default:
			if left.BoxIndex != right.BoxIndex {
				return left.BoxIndex < right.BoxIndex
			}
			if left.BoxSlot != right.BoxSlot {
				return left.BoxSlot < right.BoxSlot
			}
		}
		return left.Name < right.Name
	})
	return out
}

func (a *nativeApp) petMatchesFilter(pet nativePet) bool {
	filter := a.petsState.filter
	if len(filter.Values["元素"]) > 0 {
		item := a.catalogItemByID(fmt.Sprint(pet.PetID))
		if item == nil {
			return false
		}
		matched := false
		for _, element := range item.Facets["元素"] {
			if filter.has("元素", element) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	if len(filter.Values["评级"]) > 0 && !filter.has("评级", fmt.Sprint(pet.GradeRank)) {
		return false
	}
	if len(filter.Values["状态"]) > 0 {
		status := "unlocked"
		if pet.IsLock {
			status = "locked"
		}
		if !filter.has("状态", status) {
			return false
		}
	}
	if !a.petMatchesAdvancedFilter(pet) {
		return false
	}
	if a.petsState.release != "" {
		tier, _, _ := a.petRelease(pet)
		if tier != a.petsState.release {
			return false
		}
	}
	if len(a.petsState.assignments) > 0 {
		if !a.petMatchesAssignment(pet) {
			return false
		}
	}
	return true
}

// petAssignmentKind 对齐 main 的 petAssignment：牧场优先，其次劳作建筑/家园。
func (a *nativeApp) petAssignmentKind(pet nativePet) string {
	if pet.RanchBlockID > 0 {
		return "ranch"
	}
	if pet.WorkBuildID <= 0 && pet.WorkBuildGUID <= 0 && !pet.InHomeHub {
		return "unassigned"
	}
	if strings.Contains(a.petBuildingName(pet.WorkBuildID), "牧场") {
		return "ranch"
	}
	return "home"
}

func (a *nativeApp) petMatchesAssignment(pet nativePet) bool {
	kind := a.petAssignmentKind(pet)
	if a.petsState.assignments[kind] {
		return true
	}
	// main 的「劳作·无业」是 kind=home 且在家园、没有任何建筑绑定的子集。
	return a.petsState.assignments["home-idle"] && kind == "home" && pet.InHomeHub &&
		pet.WorkBuildID <= 0 && pet.WorkBuildGUID <= 0 && pet.WorkBlockID <= 0 && pet.ShowBuildGUID <= 0
}

// petMatchesQuery 照 main 的 row.search：支持空格多词 AND 搜索，覆盖名称、编号、词条、天赋、工种、技能、特性、种族、建筑。
func (a *nativeApp) petMatchesQuery(pet nativePet, query string) bool {
	terms := strings.Fields(query)
	if len(terms) == 0 {
		return true
	}
	var b strings.Builder
	write := func(part string) {
		if part != "" {
			b.WriteString(strings.ToLower(part))
			b.WriteByte(' ')
		}
	}
	write(pet.Name)
	write(fmt.Sprint(pet.PetID))
	write(pet.BoxName)
	if item := a.catalogItemByID(fmt.Sprint(pet.PetID)); item != nil {
		write(item.Name)
		write(item.Number)
		if item.Number != "" {
			write("no." + item.Number)
		}
		for _, race := range item.Facets["种族"] {
			write(race)
		}
	}
	for _, g := range pet.Genes {
		write(a.petGeneName(g.GeneID))
	}
	for _, tid := range pet.TalentIDs {
		t := a.petTalent(tid)
		write(t.Name)
		write(t.Desc)
	}
	for _, labor := range pet.Labor {
		write(a.petLaborName(labor.LaborID))
	}
	for _, sk := range pet.Skill {
		write(a.petSkillInfo(sk.SkillID).Name)
	}
	if pet.FeatureID > 0 {
		write(a.petFeatureName(pet.FeatureID))
	}
	if pet.WorkBuildID > 0 {
		write(a.petBuildingName(pet.WorkBuildID))
	}
	hay := b.String()
	for _, term := range terms {
		if !strings.Contains(hay, term) {
			return false
		}
	}
	return true
}

func (a *nativeApp) petFilterGroups() []filterGroup {
	if a.pets == nil {
		return nil
	}
	elementCounts := map[string]int{}
	gradeCounts := map[string]int{}
	locked, unlocked := 0, 0
	for _, pet := range a.pets.Pets {
		gradeCounts[fmt.Sprint(pet.GradeRank)]++
		if pet.IsLock {
			locked++
		} else {
			unlocked++
		}
		if item := a.catalogItemByID(fmt.Sprint(pet.PetID)); item != nil {
			seen := map[string]bool{}
			for _, element := range item.Facets["元素"] {
				if !seen[element] {
					seen[element] = true
					elementCounts[element]++
				}
			}
		}
	}
	elementOptions := make([]filterOption, 0, len(elementCounts))
	for value, count := range elementCounts {
		elementOptions = append(elementOptions, filterOption{Value: value, Label: value, Count: count})
	}
	gradeOptions := make([]filterOption, 0, len(gradeCounts))
	for value, count := range gradeCounts {
		gradeOptions = append(gradeOptions, filterOption{
			Value: value,
			Label: petGradeLetter(atoiSafe(value)),
			Count: count,
		})
	}
	return []filterGroup{
		{Key: "元素", Label: "元素", Options: elementOptions},
		{Key: "评级", Label: "评级", Options: gradeOptions, Single: true},
		{Key: "状态", Label: "状态", Options: []filterOption{
			{Value: "locked", Label: "已锁定", Count: locked},
			{Value: "unlocked", Label: "未锁定", Count: unlocked},
		}, Single: true},
	}
}

func (a *nativeApp) petSingleLabor() string {
	labor := ""
	for name := range a.petsState.filter.Values["工种"] {
		if labor != "" {
			return ""
		}
		labor = name
	}
	return labor
}

func (a *nativeApp) petLaborScoreFor(pet nativePet, labor string) int {
	if labor == "" {
		return -1
	}
	for _, item := range pet.Labor {
		if a.petLaborName(item.LaborID) == labor {
			return item.LaborGrade
		}
	}
	return -1
}

func (a *nativeApp) petFilterIsActive() bool {
	if strings.TrimSpace(a.petsState.query) != "" || a.petsState.release != "" || len(a.petsState.assignments) > 0 {
		return true
	}
	return a.petsState.filter.activeCount() > 0
}

func (a *nativeApp) petCountText(pets []nativePet) string {
	unique := map[int]bool{}
	for _, pet := range pets {
		unique[pet.PetID] = true
	}
	text := fmt.Sprintf("%d 只 · %d 种", len(pets), len(unique))
	if a.petFilterIsActive() {
		return "筛选结果共 " + text
	}
	return text
}

func (a *nativeApp) petsPage() {
	if a.pets != nil && !a.petsState.boxReady {
		if boxes := a.petBoxes(); len(boxes) > 0 {
			a.petsState.box = boxes[0]
		}
		a.petsState.boxReady = true
	}
	if a.pets != nil && a.petsState.box != "" {
		found := false
		boxes := a.petBoxes()
		for _, box := range boxes {
			if box == a.petsState.box {
				found = true
				break
			}
		}
		if !found && len(boxes) > 0 {
			a.petsState.box = boxes[0]
		}
	}
	pets := a.filteredPets()
	detailMaxHeight := a.detailPanelMaxHeight()
	ui.ScrollView().TrackScroll(a.scrollState("page:pets")).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(28, 36, 48, 36)).Children(func() {
			tabSig := ui.NewSignal(a.petsState.tab)
			ui.Row().Style(s.Width(s.Fill), s.Height(36), s.Align(s.Center), s.Gap(12)).Children(func() {
				ui.Dynamic(func() {
					activeTab := tabSig.Get()
					a.catalogSegmented(activeTab, []catalogSegment{{Label: "小屋"}, {Label: "星结补漏"}}, func(index int) {
						if index == activeTab {
							return
						}
						if index > activeTab {
							a.innerDirection = -1
						} else {
							a.innerDirection = 1
						}
						a.petsState.tab = index
						a.scrollState("page:pets").ScrollTo(0, 0)
						tabSig.Set(index)
					})
				})
				// 旧版切到星结补漏后会藏掉整条工具栏和计数，只留分段控件。
				ui.Dynamic(func() {
					if tabSig.Get() == 1 {
						return
					}
					ui.Box().Style(s.Grow(1))
					if a.pets != nil {
						ui.Text(a.petCountText(pets)).Style(s.FontSize(13), s.TextColor(a.pal.muted))
					}
				})
			})
			if a.pets == nil {
				ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(12), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Align(s.Start)).Children(func() {
					ui.Text("奇波数据没有载入。"+a.errorSuffix(a.petsErr)).Style(s.FontSize(13), s.TextColor(a.pal.muted))
					chooseBtn := motionButton().Style(s.Padding(7, 14), s.Radius(9), s.Background(a.pal.accentFill), s.Hover(s.Background(primaryButtonHover))).Children(func() {
						ui.Text("选择数据文件").Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(s.Hex("#ffffff")))
					})
					chooseBtn.OnClick(func() {
						go func() {
							chosen, err := (PetLibrary{}).Choose(context.Background())
							if a.win == nil {
								return
							}
							a.win.Update(func() {
								if err != nil {
									a.petsErr = err
									a.invalidate()
									return
								}
								if chosen != "" {
									a.reloadSettingsData()
									a.refreshSettingsStatus()
									a.invalidate()
								}
							})
						}()
					})
				})
				return
			}
			a.innerSwap(tabSig, false, 0, func(tab int) {
				a.petsState.tab = tab
				if tab == 1 {
					a.starPage()
					return
				}
				ui.Box().Style(s.Height(22))
				a.petsToolbar()
				ui.Box().Style(s.Height(8))
				a.petsContent(pets, detailMaxHeight)
			})
		})
	})
}

func (a *nativeApp) petsToolbar() {
	c := ui.Current()
	toolbarWidth := c.Size().Get().Width - 84
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(toolbarWidth), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			querySig := ui.NewSignal(a.petsState.query)
			a.searchField("搜索名称、编号或词条", querySig, s.Basis(216), s.MinWidth(150), s.MaxWidth(216), s.Shrink(1), s.Height(38))
			ui.Effect(func() {
				if v := querySig.Get(); v != a.petsState.query {
					a.petsState.query = v
					a.invalidateSearch("搜索名称、编号或词条")
				}
			})

			if a.petsState.filter.Values["元素"] == nil {
				a.petsState.filter.Values["元素"] = map[string]bool{}
			}
			a.petMultiToolbarMenu("pet-element", "全部元素", petElementChoices, a.petsState.filter.Values["元素"])

			a.petHouseToolbarMenu()

			a.petReleaseToolbarMenu()

			if a.petsState.assignments == nil {
				a.petsState.assignments = map[string]bool{}
			}
			a.petMultiToolbarMenu("pet-assignment", "全部派驻状态", petAssignmentChoices, a.petsState.assignments)

			if !a.petCardsShowEmptySlots() {
				a.petSortToolbarMenu()
			}

			filterCount := a.petFilterChipCount()
			filterLabel := "筛选"
			if filterCount > 0 {
				filterLabel = fmt.Sprintf("筛选 (%d)", filterCount)
			}
			if len(a.pets.Pets) == 0 {
				a.petDisabledButton(filterLabel)
			} else {
				a.petToolButton(filterLabel, filterCount > 0, func() {
					a.petsState.filterDraft = a.petsState.filter.clone()
					a.petsState.filterOpen.Set(true)
				})
			}
			a.petQuietButton("重置", func() {
				a.petsState.query = ""
				a.petsState.filter.clear()
				a.petsState.release = ""
				a.petsState.assignments = map[string]bool{}
				a.petsState.sort = "box"
				if boxes := a.petBoxes(); len(boxes) > 0 {
					a.setPetHouse(boxes[0])
				}
				a.petsState.collection.lastN = -1
				a.invalidate()
			})
			if len(a.pets.Pets) > 0 {
				if a.petsState.selected == "" {
					a.petDisabledButton("展开详情")
				} else {
					detailLabel := "展开详情"
					if a.petsState.detailOpen {
						detailLabel = "收起详情"
					}
					a.petToolButton(detailLabel, false, func() {
						a.petsState.detailOpen = !a.petsState.detailOpen
						if a.petsState.detailOpen {
							a.playPetDetailEnter(10, 0, 0.55)
						} else {
							a.playPetCardsFade()
						}
						a.invalidate()
					})
				}
			}
			// 插件供数时没有文件可盯，「实时」只在 JSON 数据源下出现。
			if !a.petPluginSnapshot {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					a.petLiveButton()
				})
			}
		})
		a.petFilterChips()
		a.petSourceLine()
	})
}

type petFilterChip struct {
	Label  string
	Remove func()
}

func sortedPetValues(values map[string]bool, order []string) []string {
	out := []string{}
	if len(order) > 0 {
		for _, value := range order {
			if values[value] {
				out = append(out, value)
			}
		}
		return out
	}
	for value := range values {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func (a *nativeApp) petFilterChipList() []petFilterChip {
	f := &a.petsState.filter
	chips := []petFilterChip{}
	if high := atoiSafe(f.High); high > 0 {
		chips = append(chips, petFilterChip{
			Label:  fmt.Sprintf("至少 %d 项 S+", high),
			Remove: func() { f.High = "" },
		})
	}
	if favor := atoiSafe(f.Favor); favor > 0 {
		chips = append(chips, petFilterChip{
			Label:  fmt.Sprintf("好感 ≥ Lv.%d", favor),
			Remove: func() { f.Favor = "" },
		})
	}
	for _, name := range petSixFilterNames {
		name := name
		grades := f.Six[name]
		if len(grades) == 0 {
			continue
		}
		selected := sortedPetValues(grades, petGradeChoicesDesc)
		chips = append(chips, petFilterChip{
			Label:  name + " " + strings.Join(selected, "、"),
			Remove: func() { delete(f.Six, name) },
		})
	}
	if len(f.Values["工种"]) > 0 {
		names := sortedPetValues(f.Values["工种"], nil)
		label := strings.Join(names, "、")
		if score := atoiSafe(f.LaborScore); score > 0 {
			label += fmt.Sprintf(" ≥ %d", score)
		}
		chips = append(chips, petFilterChip{
			Label: label,
			Remove: func() {
				delete(f.Values, "工种")
				f.LaborScore = ""
			},
		})
	}
	if len(f.Values["天赋"]) > 0 {
		names := sortedPetValues(f.Values["天赋"], nil)
		label := strings.Join(names, "、")
		if level := atoiSafe(f.TalentLv); level > 0 {
			label += fmt.Sprintf(" ≥ Lv.%d", level)
		}
		chips = append(chips, petFilterChip{
			Label: label,
			Remove: func() {
				delete(f.Values, "天赋")
				f.TalentLv = ""
			},
		})
	}
	if len(f.Values["骑乘"]) > 0 {
		chips = append(chips, petFilterChip{
			Label:  strings.Join(sortedPetValues(f.Values["骑乘"], nil), "、"),
			Remove: func() { delete(f.Values, "骑乘") },
		})
	}
	if speed := atoiSafe(f.Speed); speed > 0 {
		chips = append(chips, petFilterChip{
			Label:  fmt.Sprintf("骑乘速度 ≥ %d", speed),
			Remove: func() { f.Speed = "" },
		})
	}
	if len(f.Values["特殊"]) > 0 {
		variant := []string{}
		others := []string{}
		for _, kind := range sortedPetValues(f.Values["特殊"], []string{"星彩", "异色", "闪光"}) {
			if kind == "星彩" || kind == "异色" {
				variant = append(variant, kind)
			} else {
				others = append(others, kind)
			}
		}
		parts := []string{}
		if len(variant) > 0 {
			parts = append(parts, strings.Join(variant, "/"))
		}
		parts = append(parts, others...)
		join := " 或 "
		if f.SpecialAll {
			join = " 且 "
		}
		chips = append(chips, petFilterChip{
			Label: strings.Join(parts, join),
			Remove: func() {
				delete(f.Values, "特殊")
				f.SpecialAll = false
			},
		})
	}
	return chips
}

func (a *nativeApp) petFilterChipCount() int {
	return len(a.petFilterChipList())
}

func (a *nativeApp) petFilterChips() {
	chips := a.petFilterChipList()
	if len(chips) == 0 {
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(6), s.Align(s.Center), s.Margin(2, 0, 0, 0)).Children(func() {
		for _, chip := range chips {
			chip := chip
			button := motionButton().Style(s.Height(28), s.Padding(5, 10), s.Radius(8), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(a.pal.paper), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(a.pal.hover))).Children(func() {
				ui.Text(chip.Label+" ×").Style(s.FontSize(12), s.TextColor(a.pal.ink), s.NoWrap(true))
			})
			button.OnClick(func() {
				chip.Remove()
				a.petsState.collection.lastN = -1
				a.invalidate()
			})
		}
		if len(chips) > 1 {
			clear := motionButton().Style(s.Height(28), s.Padding(5, 10), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(a.pal.hover))).Children(func() {
				ui.Text("清空全部").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
			})
			clear.OnClick(func() {
				a.petsState.filter.clear()
				a.petsState.collection.lastN = -1
				a.invalidate()
			})
		}
	})
}

func maskPetDataPath(path string) string {
	if path == "" {
		return ""
	}
	marker := "\\state\\home.inventory\\"
	lower := strings.ToLower(path)
	index := strings.Index(lower, strings.ToLower(marker))
	if index < 0 {
		return path
	}
	tail := path[index+len(marker):]
	parts := strings.FieldsFunc(tail, func(r rune) bool { return r == '\\' || r == '/' })
	if len(parts) > 1 && strings.ToLower(parts[0]) != "data.json" {
		parts[0] = "账号目录"
		return path[:index+len(marker)] + strings.Join(parts, "\\")
	}
	return path
}

func (a *nativeApp) petSourceLine() {
	if a.petPluginSnapshot {
		label := "数据来源：数据采集插件"
		if a.petPluginCachedAt != "" {
			label += " · 上次采集 " + a.petPluginCachedAt
		}
		ui.Text(label).Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		return
	}
	if a.petSourcePath == "" {
		return
	}
	textColor := a.pal.muted
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Margin(0, 0, 4, 0)).Children(func() {
		ui.Text("数据文件：").Style(s.FontSize(12.5), s.TextColor(textColor))
		ui.Text(maskPetDataPath(a.petSourcePath)).Style(s.FontSize(12), s.TextColor(a.pal.ink), s.Padding(1, 5), s.Radius(4), s.Background(a.pal.surface))
		if a.petSourceUpdated != "" {
			ui.Text(" · 更新于 "+a.petSourceUpdated).Style(s.FontSize(12.5), s.TextColor(textColor))
		}
		if a.pets != nil {
			text := fmt.Sprintf(" · %d 间小屋", len(a.petBoxInfos()))
			if a.pets.BoxLimit > 0 {
				text += fmt.Sprintf("（每间上限 %d）", a.pets.BoxLimit)
			}
			ui.Text(text).Style(s.FontSize(12.5), s.TextColor(textColor))
		}
		if a.petsErr != nil {
			warn := s.Hex("#9a5b16")
			if a.dark {
				warn = s.Hex("#e0b062")
			}
			ui.Text(" · 读取失败，保留上次载入的数据").Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(warn))
		}
	})
}

func (a *nativeApp) petToolButton(label string, active bool, action func()) {
	bg := a.pal.paper
	border := a.pal.line
	textColor := a.pal.ink
	attrs := []s.Attr{s.Width(petToolbarButtonWidth(label)), s.Height(38), s.Padding(0, 11), s.Radius(8), s.BorderWidth(1), s.Align(s.Center), s.Justify(s.Center)}
	if active {
		bg = a.pal.accentSoft
		border = a.pal.accent
		textColor = a.pal.accent
	} else {
		attrs = append(attrs, s.Hover(s.Background(a.pal.hover)))
	}
	attrs = append(attrs, s.Background(bg), s.BorderColor(border))
	b := motionButton().Style(attrs...).Children(func() {
		weight := s.FontWeight(400)
		if active {
			weight = s.FontWeight(s.Bold)
		}
		ui.Text(label).Style(s.FontSize(12.5), s.TextColor(textColor), s.NoWrap(true), s.Ellipsis(label), weight)
	})
	b.OnClick(func() {
		action()
	})
}

func (a *nativeApp) petDisabledButton(label string) {
	ui.Box().Style(s.Width(petToolbarButtonWidth(label)), s.Height(38), s.Padding(0, 11), s.Radius(8), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Align(s.Center), s.Justify(s.Center), s.Opacity(0.45)).Children(func() {
		ui.Text(label).Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(label))
	})
}

func (a *nativeApp) petQuietButton(label string, action func()) {
	b := motionButton().Style(s.Width(petToolbarButtonWidth(label)), s.Height(38), s.Radius(8), s.Background(s.RGBA(0, 0, 0, 0)), s.BorderWidth(1), s.BorderColor(s.RGBA(0, 0, 0, 0)), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(a.pal.hover))).Children(func() {
		ui.Text(label).Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(label))
	})
	b.OnClick(func() {
		action()
	})
}

// petToolbarButtonWidth 对应旧版 .outline/.quiet 的内容宽度：左右各 11px。
func petToolbarButtonWidth(label string) float32 {
	return max32(nativeCatalogMeasureText(label, 12.5)+28, 42)
}

// petToolbarMenuWidth 为 Linear 风格左侧 14px 语义图标 + 文字留足宽度，不再挂右侧下拉箭头。
func petToolbarMenuWidth(label string, dot, selectFilter bool) float32 {
	width := nativeCatalogMeasureText(label, 12.5) + 48
	if dot {
		width += 4
	}
	if selectFilter {
		width = max32(width, 126)
	}
	return min32(width, 190)
}

func (a *nativeApp) petToolbarIcon(icon *ui.SVG, active bool) {
	color := a.pal.muted
	if active {
		color = a.pal.accent
	}
	ui.Icon(icon).Style(s.Width(14), s.Height(14), s.NoShrink(true), s.TextColor(color))
}

// petToolbarPopover 是工具条上的通用弹层：触发按钮按内容宽，面板
// 取 max(触发按钮宽, 最长选项内容宽)；传入 onClear 且处于激活态时，右侧直接提供一键清除按钮。
func (a *nativeApp) petToolbarPopover(key string, width, panelWidth, height float32, active, disabled bool, onClear func(), summary func(), rows func(float32)) {
	open := a.petsState.filterDraft.Open == key
	poppedSig := ui.NewSignal(open)
	bg, border := a.pal.paper, a.pal.line
	if active {
		bg, border = a.pal.accentSoft, a.pal.accent
	} else if open {
		bg = a.pal.hover
	}
	opacity := float32(1)
	if disabled {
		opacity = 0.45
	}
	showClear := active && !disabled && onClear != nil
	if showClear {
		width += 24
	}
	var anchor ui.Element
	var trigger ui.Element
	if showClear {
		anchor = ui.Row().Style(
			s.Width(width), s.Height(38), s.Padding(0, 6, 0, 11), s.Radius(8),
			s.Background(bg), s.BorderWidth(1), s.BorderColor(border),
			s.Align(s.Center), s.Gap(4), s.Opacity(opacity),
		).Children(func() {
			trigger = motionButton().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Overflow(s.Clip), s.Background(s.Transparent), s.Align(s.Center), s.Justify(s.Start)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Overflow(s.Clip)).Children(summary)
			})
			clearBtn := closeButton().Label("清除筛选").Style(
				s.Width(22), s.Height(22), s.Radius(11), s.NoShrink(true),
				s.Background(s.Transparent), s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(s.RGBA(189, 53, 75, 0.14))),
			).Children(func() {
				ui.Icon(iconClose).Style(s.Width(12), s.Height(12), s.TextColor(a.pal.accent))
			})
			clearBtn.OnClick(func() {
				a.petsState.filterDraft.Open = ""
				poppedSig.Set(false)
				onClear()
				a.invalidate()
			})
		})
	} else {
		triggerAttrs := []s.Attr{
			s.Width(width), s.Height(38), s.Padding(0, 11), s.Radius(8),
			s.Background(bg), s.BorderWidth(1), s.BorderColor(border),
			s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(9), s.Opacity(opacity),
		}
		if disabled {
			triggerAttrs = append(triggerAttrs, s.Cursor(s.CursorDefault))
			trigger = ui.ButtonBase().Style(triggerAttrs...)
		} else {
			if !active {
				triggerAttrs = append(triggerAttrs, s.Hover(s.Background(a.pal.hover)))
			}
			trigger = motionButton().Style(triggerAttrs...)
		}
		trigger.Children(func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Start)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(summary)
			})
		})
		anchor = trigger
	}
	trigger.OnClick(func() {
		if disabled {
			return
		}
		next := !poppedSig.Get()
		if next {
			a.petsState.filterDraft.Open = key
			a.petsPopoverAnimate = key
		} else {
			a.petsState.filterDraft.Open = ""
			a.petsPopoverAnimate = ""
		}
		poppedSig.Set(next)
	})
	ui.PopoverBase(anchor, poppedSig, func(panel ui.Element) {
		panelWidth = max32(panelWidth, width)
		viewHeight := min32(height, 240)
		panelAttrs := []s.Attr{s.Width(panelWidth)}
		if a.petsPopoverAnimate == key {
			panelAttrs = append(panelAttrs, popoverEnter(false)...)
			a.petsPopoverAnimate = ""
		}
		panel.Style(panelAttrs...).Label("pet-toolbar-popover")
		ui.Column().Style(s.Width(panelWidth), s.Padding(5), s.Gap(1), s.Margin(4, 0, 0, 0), s.Radius(14), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Overflow(s.Clip), s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 26, Spread: 0, Color: s.RGBA(0, 0, 0, 0.20)})).Children(func() {
			ui.ScrollView().TrackScroll(a.scrollState("popover:"+key)).Style(s.Width(panelWidth-10), s.Height(viewHeight), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(panelWidth-10), s.Height(height), s.Gap(1)).Children(func() {
					rows(panelWidth - 10)
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: 5, EdgeMargin: 8})
}

// petSelectDot 是旧版 .pets-select-option::before 的小圆点。
func (a *nativeApp) petSelectDot(selected bool) {
	color := a.pal.muted
	if selected {
		color = a.pal.accent
	}
	dot := ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true), s.BorderWidth(1), s.BorderColor(color))
	if selected {
		dot.Style(s.Background(color))
	}
	dot.Children(func() {})
}

// petReleaseDot 是旧版 .release-dot 的彩色圆点；全部档位是空心圆。
func (a *nativeApp) petReleaseDot(tier string) {
	color := a.petReleaseColor(tier)
	if tier == "" {
		ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true), s.BorderWidth(1), s.BorderColor(a.pal.muted))
		return
	}
	ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true), s.Background(color))
}

func (a *nativeApp) petReleaseColor(tier string) s.Color {
	dark := a.dark
	switch tier {
	case "safe_release":
		if dark {
			return s.Hex("#74c99b")
		}
		return s.Hex("#3f8f61")
	case "fodder_optional":
		if dark {
			return s.Hex("#e0b061")
		}
		return s.Hex("#b57f24")
	case "value_protect":
		if dark {
			return s.Hex("#8fb6e3")
		}
		return s.Hex("#47719e")
	case "hard_protect":
		if dark {
			return s.Hex("#a4a4ae")
		}
		return s.Hex("#8b8b94")
	}
	return a.pal.muted
}

// petSelectOptionRow 是房屋/排序菜单的一行：圆点 + 名称 + 右侧计数。
func (a *nativeApp) petSelectOptionRow(width float32, label, count string, selected, disabled bool, pick func()) {
	bg := s.RGBA(0, 0, 0, 0)
	textColor := a.pal.ink
	countColor := a.pal.muted
	if selected {
		bg = a.pal.accentSoft
		textColor = a.pal.accent
		countColor = a.pal.accent
	}
	opacity := float32(1)
	if disabled {
		opacity = 0.45
	}
	rowAttrs := []s.Attr{s.Width(width), s.MinHeight(32), s.Padding(7, 9), s.Radius(9), s.Gap(8), s.Align(s.Center), s.Background(bg), s.Opacity(opacity)}
	if disabled {
		rowAttrs = append(rowAttrs, s.Cursor(s.CursorDefault))
	} else {
		rowAttrs = append(rowAttrs, s.Cursor(s.CursorPointer))
		if !selected {
			rowAttrs = append(rowAttrs, s.Hover(s.Background(a.pal.hover)))
		}
	}
	labelAttrs := []s.Attr{s.FontSize(13), s.TextColor(textColor), s.Grow(1), s.MinWidth(0), s.Ellipsis(label)}
	if selected {
		labelAttrs = append(labelAttrs, s.FontWeight(s.Bold))
	}
	row := ui.ButtonBase().Style(rowAttrs...).Unselectable()
	row.Children(func() {
		a.petSelectDot(selected)
		ui.Text(label).Style(labelAttrs...)
		if count != "" {
			ui.Text(count).Style(s.FontSize(12), s.TextColor(countColor), s.NoWrap(true))
		}
	})
	row.OnClick(func() {
		if !disabled {
			pick()
		}
	})
}

// petReleaseOptionRow 是放生评估菜单的一行：彩色圆点 + 名称 + (数量)，不带勾。
func (a *nativeApp) petReleaseOptionRow(width float32, tier, label string, count int, selected bool, pick func()) {
	bg := s.RGBA(0, 0, 0, 0)
	textColor := a.pal.ink
	if selected {
		bg = a.pal.accentSoft
		textColor = a.pal.accent
	}
	rowAttrs := []s.Attr{s.Width(width), s.MinHeight(32), s.Padding(7, 9), s.Radius(9), s.Gap(8), s.Align(s.Center), s.Background(bg), s.Cursor(s.CursorPointer)}
	labelAttrs := []s.Attr{s.FontSize(13), s.TextColor(textColor), s.Grow(1), s.MinWidth(0)}
	if selected {
		labelAttrs = append(labelAttrs, s.FontWeight(s.Bold))
	} else {
		rowAttrs = append(rowAttrs, s.Hover(s.Background(a.pal.hover)))
	}
	row := ui.ButtonBase().Style(rowAttrs...).Unselectable()
	row.Children(func() {
		a.petReleaseDot(tier)
		ui.Text(label).Style(labelAttrs...)
		countColor := a.pal.muted
		if selected {
			countColor = a.pal.accent
		}
		ui.Textf("(%d)", count).Style(s.FontSize(12), s.TextColor(countColor), s.NoWrap(true))
	})
	row.OnClick(func() {
		pick()
	})
}

// petMultiToolbarMenu 是工具条上的多选菜单：摘要按选项顺序拼接，弹层是勾选行。
func (a *nativeApp) petMultiToolbarMenu(key, emptyLabel string, choices []petMenuChoice, selected map[string]bool) {
	if selected == nil {
		selected = map[string]bool{}
	}
	names := []string{}
	for _, choice := range choices {
		if selected[choice.Value] {
			names = append(names, choice.Label)
		}
	}
	summary := emptyLabel
	if n := len(names); n == 1 {
		summary = names[0]
	} else if n > 1 {
		joined := strings.Join(names, "、")
		if len([]rune(joined)) <= 5 {
			summary = joined
		} else if len([]rune(names[0])) == 1 && len([]rune(names[1])) == 1 {
			if n == 2 {
				summary = names[0] + "、" + names[1]
			} else {
				summary = fmt.Sprintf("%s、%s +%d", names[0], names[1], n-2)
			}
		} else {
			summary = fmt.Sprintf("%s +%d", names[0], n-1)
		}
	}
	width := petToolbarMenuWidth(summary, false, false)
	panelWidth := width
	for _, choice := range choices {
		panelWidth = max32(panelWidth, nativeCatalogMeasureText(choice.Label, 13)+52)
	}
	height := float32(len(choices)*33 + 2)
	a.petToolbarPopover(key, width, panelWidth, height, len(names) > 0, false, func() {
		for value := range selected {
			delete(selected, value)
		}
		a.petsState.collection.lastN = -1
	}, func() {
		active := len(names) > 0
		color := a.pal.ink
		if active {
			color = a.pal.accent
		}
		icon := iconSparkle
		if key == "pet-assignment" {
			icon = iconBriefcase
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
			a.petToolbarIcon(icon, active)
			textAttrs := []s.Attr{s.FontSize(12.5), s.TextColor(color), s.NoWrap(true), s.Ellipsis(summary)}
			if active {
				textAttrs = append(textAttrs, s.FontWeight(s.Bold))
			}
			ui.Text(summary).Style(textAttrs...)
		})
	}, func(rowWidth float32) {
		for _, choice := range choices {
			choice := choice
			a.petFilterOptionRow(rowWidth, choice.Label, selected[choice.Value], false, func() {
				if selected[choice.Value] {
					delete(selected, choice.Value)
				} else {
					selected[choice.Value] = true
				}
			})
		}
	})
}

func (a *nativeApp) petReleaseTierCounts() map[string]int {
	counts := map[string]int{}
	if a.pets != nil {
		for _, pet := range a.pets.Pets {
			tier, _, _ := a.petRelease(pet)
			if tier != "" {
				counts[tier]++
			}
		}
	}
	return counts
}

// petReleaseToolbarMenu 是主菜单：触发文字显示档位和数量，行内是彩点 + 名称 + 数量。
func (a *nativeApp) petReleaseToolbarMenu() {
	counts := a.petReleaseTierCounts()
	total := 0
	if a.pets != nil {
		total = len(a.pets.Pets)
	}
	label := "放生评估"
	if a.petsState.release != "" {
		for _, choice := range petReleaseChoices {
			if choice.Value == a.petsState.release {
				label = fmt.Sprintf("%s (%d)", choice.Label, counts[a.petsState.release])
				break
			}
		}
	}
	width := petToolbarMenuWidth(label, a.petsState.release != "", false)
	panelWidth := width
	for _, choice := range petReleaseChoices {
		count := total
		if choice.Value != "" {
			count = counts[choice.Value]
		}
		rowWidth := nativeCatalogMeasureText(choice.Label, 13) + nativeCatalogMeasureText(fmt.Sprintf("(%d)", count), 12) + 48
		panelWidth = max32(panelWidth, rowWidth)
	}
	height := float32(len(petReleaseChoices)*33 + 2)
	a.petToolbarPopover("pet-release", width, panelWidth, height, a.petsState.release != "", a.pets == nil || len(a.pets.Pets) == 0, func() {
		a.petsState.release = ""
		a.petsState.collection.lastN = -1
	}, func() {
		active := a.petsState.release != ""
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
			if active {
				a.petReleaseDot(a.petsState.release)
			} else {
				a.petToolbarIcon(iconShield, false)
			}
			color := a.pal.ink
			textAttrs := []s.Attr{s.FontSize(12.5), s.NoWrap(true), s.Ellipsis(label)}
			if active {
				color = a.pal.accent
				textAttrs = append(textAttrs, s.FontWeight(s.Bold))
			}
			textAttrs = append(textAttrs, s.TextColor(color))
			ui.Text(label).Style(textAttrs...)
		})
	}, func(rowWidth float32) {
		for _, choice := range petReleaseChoices {
			choice := choice
			count := total
			if choice.Value != "" {
				count = counts[choice.Value]
			}
			a.petReleaseOptionRow(rowWidth, choice.Value, choice.Label, count, a.petsState.release == choice.Value, func() {
				a.petsState.release = choice.Value
				if choice.Value != "" && !a.petCardsShowEmptySlots() {
					a.setPetHouse("")
				}
				a.petsState.filterDraft.Open = ""
				a.petsState.collection.lastN = -1
				a.invalidate()
			})
		}
	})
}

// petHouseReleaseCounts 单次遍历统计全部与每间小屋符合当前放生档位的数量。
func (a *nativeApp) petHouseReleaseCounts() (int, map[string]int) {
	byBox := map[string]int{}
	if a.pets == nil || a.petsState.release == "" {
		return 0, byBox
	}
	total := 0
	for _, pet := range a.pets.Pets {
		tier, _, _ := a.petRelease(pet)
		if tier == a.petsState.release {
			total++
			byBox[fallback(pet.BoxName, "未分小屋")]++
		}
	}
	return total, byBox
}

func petHouseMatchesQuery(index int, name, query string) bool {
	if query == "" {
		return true
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	if strings.Contains(strings.ToLower(name), q) {
		return true
	}
	if index > 0 {
		num := fmt.Sprintf("%d", index)
		padded := fmt.Sprintf("%02d", index)
		if strings.Contains(num, q) || strings.Contains(padded, q) || strings.Contains(num+"号", q) {
			return true
		}
	}
	return false
}

func (a *nativeApp) petHouseToolbarMenu() {
	infos := a.petBoxInfos()
	if len(infos) == 0 {
		return
	}
	type houseEntry struct {
		Index   int
		Value   string
		Label   string
		Count   string
		Trigger string
	}
	releaseTotal, releaseByBox := a.petHouseReleaseCounts()
	entries := make([]houseEntry, 0, len(infos)+1)
	allCount := ""
	allTrigger := "全部小屋"
	if a.petsState.release != "" {
		scope := "含"
		if a.petsState.release == "safe_release" {
			scope = "可放"
		}
		allCount = fmt.Sprintf("%s %d 只", scope, releaseTotal)
		allTrigger = "全部小屋 · " + allCount
	}
	entries = append(entries, houseEntry{Index: 0, Value: "", Label: "全部小屋", Count: allCount, Trigger: allTrigger})
	selectedLabel := allTrigger
	for i, info := range infos {
		label := info.Name
		count := ""
		trigger := info.Name
		if a.petsState.release != "" {
			scope := "含"
			if a.petsState.release == "safe_release" {
				scope = "可放"
			}
			count = fmt.Sprintf("%s %d 只", scope, releaseByBox[info.Name])
			trigger = info.Name + " · " + count
		} else {
			count = fmt.Sprintf("%d/%d", info.Count, info.Limit)
			trigger = info.Name + " · " + count
		}
		entries = append(entries, houseEntry{Index: i + 1, Value: info.Name, Label: label, Count: count, Trigger: trigger})
		if info.Name == a.petsState.box {
			selectedLabel = trigger
		}
	}
	width := petToolbarMenuWidth(selectedLabel, false, true)
	panelWidth := max32(width, 224)
	for _, entry := range entries {
		panelWidth = max32(panelWidth, nativeCatalogMeasureText(entry.Label, 13)+nativeCatalogMeasureText(entry.Count, 12)+48)
	}
	open := a.petsState.filterDraft.Open == "pet-house"
	poppedSig := ui.NewSignal(open)
	bg := a.pal.paper
	if open {
		bg = a.pal.hover
	}
	trigger := motionButton().Style(
		s.Width(width), s.Height(38), s.Padding(0, 11), s.Radius(8),
		s.Background(bg), s.BorderWidth(1), s.BorderColor(a.pal.line),
		s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(9),
		s.Hover(s.Background(a.pal.hover)),
	).Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
			a.petToolbarIcon(iconHouse, false)
			ui.Text(selectedLabel).Style(s.FontSize(12.5), s.TextColor(a.pal.ink), s.NoWrap(true), s.Ellipsis(selectedLabel))
		})
	})
	trigger.OnClick(func() {
		next := !poppedSig.Get()
		if next {
			a.petsState.filterDraft.Open = "pet-house"
			a.petsPopoverAnimate = "pet-house"
		} else {
			a.petsState.filterDraft.Open = ""
			a.petsPopoverAnimate = ""
		}
		poppedSig.Set(next)
	})
	ui.PopoverBase(trigger, poppedSig, func(panel ui.Element) {
		panelAttrs := []s.Attr{s.Width(panelWidth)}
		if a.petsPopoverAnimate == "pet-house" {
			panelAttrs = append(panelAttrs, popoverEnter(false)...)
			a.petsPopoverAnimate = ""
		}
		panel.Style(panelAttrs...).Label("pet-toolbar-popover")
		querySig := ui.NewSignal("")
		innerW := panelWidth - 10
		ui.Column().Style(
			s.Width(panelWidth), s.Padding(5), s.Gap(5), s.Margin(4, 0, 0, 0),
			s.Radius(14), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line),
			s.Overflow(s.Clip), s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 26, Spread: 0, Color: s.RGBA(0, 0, 0, 0.20)}),
		).Children(func() {
			a.searchField("搜索小屋", querySig, s.Width(innerW), s.Height(32), s.Radius(9), s.Padding(0, 6, 0, 9))
			ui.Dynamic(func() {
				q := strings.TrimSpace(querySig.Get())
				filtered := make([]houseEntry, 0, len(entries))
				for _, entry := range entries {
					if q == "" || petHouseMatchesQuery(entry.Index, entry.Label, q) {
						filtered = append(filtered, entry)
					}
				}
				if len(filtered) == 0 {
					ui.Box().Style(s.Width(innerW), s.Height(40), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text("没有匹配的小屋").Style(s.FontSize(12), s.TextColor(a.pal.muted))
					})
					return
				}
				listHeight := float32(len(filtered)*33 + 2)
				viewHeight := min32(listHeight, 320)
				ui.ScrollView().TrackScroll(a.scrollState("popover:pet-house")).Style(s.Width(innerW), s.Height(viewHeight), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(innerW), s.Height(listHeight), s.Gap(1)).Children(func() {
						for _, entry := range filtered {
							entry := entry
							a.petSelectOptionRow(innerW, entry.Label, entry.Count, a.petsState.box == entry.Value, false, func() {
								a.petsState.filterDraft.Open = ""
								poppedSig.Set(false)
								a.switchPetHouse(entry.Value, 0)
							})
						}
					})
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: 5, EdgeMargin: 8})
}

func (a *nativeApp) petSortToolbarMenu() {
	laborEnabled := len(a.petsState.filter.Values["工种"]) == 1
	if a.petsState.sort == "labor" && !laborEnabled {
		a.petsState.sort = "box"
	}
	type sortEntry struct {
		Value    string
		Label    string
		Disabled bool
	}
	entries := []sortEntry{
		{"box", "小屋顺序", false},
		{"grade", "总评降序", false},
		{"level", "等级降序", false},
		{"number", "图鉴编号", false},
		{"favor", "好感等级降序", false},
		{"speed", "骑乘速度降序", false},
		{"labor", "所选工种评分降序", !laborEnabled},
	}
	label := "小屋顺序"
	for _, entry := range entries {
		if entry.Value == a.petsState.sort {
			label = entry.Label
			break
		}
	}
	width := petToolbarMenuWidth(label, false, true)
	panelWidth := width
	for _, entry := range entries {
		panelWidth = max32(panelWidth, nativeCatalogMeasureText(entry.Label, 13)+42)
	}
	height := float32(len(entries)*33 + 2)
	a.petToolbarPopover("pet-sort", width, panelWidth, height, false, false, nil, func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
			a.petToolbarIcon(iconSort, false)
			ui.Text(label).Style(s.FontSize(12.5), s.TextColor(a.pal.ink), s.NoWrap(true), s.Ellipsis(label))
		})
	}, func(rowWidth float32) {
		for _, entry := range entries {
			entry := entry
			a.petSelectOptionRow(rowWidth, entry.Label, "", a.petsState.sort == entry.Value, entry.Disabled, func() {
				a.petsState.sort = entry.Value
				a.petsState.filterDraft.Open = ""
				a.petsState.collection.lastN = -1
				a.invalidate()
			})
		}
	})
}

func (a *nativeApp) petHouseButton(label string, disabled bool, action func()) {
	opacity := float32(1)
	attrs := []s.Attr{s.Width(42), s.Height(40), s.Radius(9), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Align(s.Center), s.Justify(s.Center)}
	var b ui.Element
	if disabled {
		opacity = 0.4
		attrs = append(attrs, s.Opacity(opacity), s.Cursor(s.CursorDefault))
		b = ui.ButtonBase().Style(attrs...)
	} else {
		attrs = append(attrs, s.Opacity(opacity), s.Hover(s.Background(a.pal.hover)))
		b = motionButton().Style(attrs...)
	}
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(24), s.TextColor(a.pal.ink))
	})
	b.OnClick(func() {
		if !disabled {
			action()
		}
	})
}

// petLiveButton 是工具条上的「实时」开关，对应旧版 .quiet.pets-live：
// 无边框、透明底、muted 文字；开启时 accent-soft 底 + accent 字，圆点转绿并带脉冲。
func (a *nativeApp) petLiveButton() {
	on := a.petsState.live
	text := a.pal.muted
	bg := s.RGBA(0, 0, 0, 0)
	attrs := []s.Attr{s.Height(38), s.Radius(8), s.Padding(0, 12, 0, 6), s.BorderWidth(1), s.BorderColor(s.RGBA(0, 0, 0, 0)), s.Align(s.Center), s.Justify(s.Center)}
	if on {
		text = a.pal.accent
		bg = a.pal.accentSoft
	} else {
		attrs = append(attrs, s.Hover(s.Background(a.pal.hover)))
	}
	attrs = append(attrs, s.Background(bg))
	b := motionButton().Style(attrs...).Children(func() {
		ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
			a.petLiveDot(on)
			ui.Text("实时").Style(s.FontSize(12.5), s.TextColor(text), s.NoWrap(true))
		})
	})
	b.OnClick(func() {
		a.setPetsLive(!on)
	})
}

// petLiveDot 画 7px 状态点；开启时外加一圈从 0 扩到 6px 再淡出的脉冲光晕，
// 对应 .live-dot 上的 box-shadow 动画与 @keyframes live-pulse（2s ease-out）。
// 只通过局部信号重绘这颗 19×19 的圆点，不再每 16ms 调 a.invalidate() 重建整页，
// 避免频繁重建把按钮点击吞掉或拖卡主线程。
func (a *nativeApp) petLiveDot(on bool) {
	const box = 19
	tick := ui.NewSignal(0)
	ui.Dynamic(func() {
		_ = tick.Get()
		c := ui.Current()
		liveNow := a.petsState.live
		ui.Box().Style(s.Width(box), s.Height(box), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			if liveNow {
				phase := float32(time.Since(a.livePulseStart).Seconds() / 2)
				phase -= float32(math.Floor(float64(phase)))
				// 0→70% 扩散并淡出；70→100% 两端都是透明，不用画。
				if phase < 0.7 {
					q := cssEaseOut(phase / 0.7)
					radius := 3.5 + 6*q
					p.Fill(ui.Rect{X: cx - radius, Y: cy - radius, W: radius * 2, H: radius * 2},
						s.RGBA(63, 138, 99, 0.33*(1-q)), radius)
				}
			}
			p.Fill(ui.Rect{X: cx - 3.5, Y: cy - 3.5, W: 7, H: 7}, a.liveDotColor(liveNow), 3.5)
		})
		if liveNow || time.Since(a.liveDotAt) < 250*time.Millisecond {
			c.After(16*time.Millisecond, func() {
				if a.petsState.live || time.Since(a.liveDotAt) < 250*time.Millisecond {
					tick.Update(func(v int) int { return v + 1 })
				}
			})
		}
	})
}

// liveDotColor 让圆点底色按 .live-dot 的 transition .2s ease-out 过渡，而不是硬切。
func (a *nativeApp) liveDotColor(on bool) s.Color {
	from, to := s.Hex("#b4c1b6"), s.Hex("#3f8a63")
	if !on {
		from, to = to, from
	}
	k := float32(time.Since(a.liveDotAt).Seconds() / 0.2)
	if k >= 1 {
		return to
	}
	k = cssEaseOut(k)
	mix := func(f, t uint8) uint8 {
		return uint8(float32(f) + (float32(t)-float32(f))*k)
	}
	return s.RGBA(mix(from.R, to.R), mix(from.G, to.G), mix(from.B, to.B), float32(mix(from.A, to.A))/255)
}

// cssEaseOut 求 CSS ease-out（cubic-bezier(0,0,.58,1)）在 t 处的进度。
func cssEaseOut(t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	u := t
	for i := 0; i < 5; i++ {
		slope := bezierSlope(u, 0, 0.58)
		if slope < 1e-4 {
			break
		}
		u -= (bezierPoint(u, 0, 0.58) - t) / slope
		if u < 0 {
			u = 0
		} else if u > 1 {
			u = 1
		}
	}
	return bezierPoint(u, 0, 1)
}

// bezierPoint 是三次贝塞尔在参数 u 处的取值，控制点固定为 (0,0)(a)(b)(1,1)。
func bezierPoint(u, a, b float32) float32 {
	inv := 1 - u
	return 3*inv*inv*u*a + 3*inv*u*u*b + u*u*u
}

func bezierSlope(u, a, b float32) float32 {
	inv := 1 - u
	return 3*inv*inv*a + 6*inv*u*(b-a) + 3*u*u*(1-b)
}

// setPetsLive 开关实时同步；状态写进 pets-options.json，下次启动恢复。
func (a *nativeApp) setPetsLive(on bool) {
	if a.petsState.live == on {
		return
	}
	a.petsState.live = on
	a.livePulseStart = time.Now()
	a.liveDotAt = time.Now()
	cfg := a.releaseConfig
	cfg.LiveSync = on
	// 详情卡的默认展开状态由设置写入；这里不能顺带把
	// 当前临时展开/收起固化成默认值，main 的 setPetsLive 也没有这个副作用。
	a.releaseConfig = cfg
	_ = saveReleaseConfig(cfg)
	if !on {
		a.stopLiveWatcher()
		a.invalidate()
		return
	}
	a.startLiveWatcher()
	a.invalidate()
}

func (a *nativeApp) stopLiveWatcher() {
	if a.liveStop == nil {
		return
	}
	close(a.liveStop)
	a.liveStop = nil
}

// startLiveWatcher 起轮询；旧版只在「我的奇波 / 图鉴」页挂着定时器，
// 进这两页时会先静默对齐一次。
func (a *nativeApp) startLiveWatcher() {
	if a.petPluginSnapshot || a.liveStop != nil || a.win == nil || !a.petsState.live {
		return
	}
	if a.page.Get() != nativePagePets && a.page.Get() != nativePageCatalog {
		return
	}
	stop := make(chan struct{})
	a.liveStop = stop
	path := a.petSourcePath
	go a.watchPetsFile(stop, path, func(p string, size int64, mod time.Time) {
		a.win.Update(func() { a.applyLiveStat(p, size, mod) })
	})
	a.win.Update(a.applyLiveNow)
}

// applyLiveNow 是开启实时（或回到奇波页）时的立即对齐。
func (a *nativeApp) applyLiveNow() {
	if a.petSourcePath == "" {
		return
	}
	if info, err := os.Stat(a.petSourcePath); err == nil {
		a.applyLiveStat(a.petSourcePath, info.Size(), info.ModTime())
	}
}

// applyLiveStat 在 UI 线程决定要不要重读：页面不对就跳过且不记基线，
// 上次读取失败时即使 stat 没变也强制重读，避免卡在警告态。
func (a *nativeApp) applyLiveStat(path string, size int64, mod time.Time) {
	if a.petPluginSnapshot || !a.petsState.live {
		return
	}
	if a.page.Get() != nativePagePets && a.page.Get() != nativePageCatalog {
		return
	}
	if a.petsErr == nil && a.livePath == path && a.liveSize == size && a.liveMod.Equal(mod) {
		return
	}
	a.livePath, a.liveSize, a.liveMod = path, size, mod
	a.reloadPets(path)
}

// petsLiveInterval 是实时同步的轮询间隔；测试里会调小。
var petsLiveInterval = 2 * time.Second

// watchPetsFile 是实时同步的轮询循环：每轮只做一次 Stat，把结果交给 apply。
func (a *nativeApp) watchPetsFile(stop <-chan struct{}, path string, apply func(string, int64, time.Time)) {
	ticker := time.NewTicker(petsLiveInterval)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}

		if path != "" {
			if info, err := os.Stat(path); err == nil {
				apply(path, info.Size(), info.ModTime())
				continue
			}
		}
		// 没路径、或原文件不在了：看看配置是不是已经指到别的数据文件。
		found, err := readPetConfig()
		if err != nil || strings.TrimSpace(found) == "" {
			continue
		}
		path = strings.TrimSpace(found)
		if info, err := os.Stat(path); err == nil {
			apply(path, info.Size(), info.ModTime())
		}
	}
}

// reloadPets 只重读奇波快照，不动库存和加工；选中项没了就清空。
func (a *nativeApp) reloadPets(path string) {
	a.petPluginSnapshot = false
	pets, err := loadNativePets(path)
	a.pets, a.petsErr = pets, err
	a.petSourcePath = path
	if info, statErr := os.Stat(path); statErr == nil {
		a.petSourceUpdated = info.ModTime().Format("2006-01-02 15:04")
	}
	a.refreshPetSnapshot()
}

func (a *nativeApp) refreshPetSnapshot() {
	a.recomputeRelease()
	a.petsState.collection.lastN = -1
	if a.petsState.selected != "" {
		found := false
		if a.pets != nil {
			for _, pet := range a.pets.Pets {
				if pet.GUID == a.petsState.selected {
					found = true
					break
				}
			}
		}
		if !found {
			a.petsState.selected = ""
		}
	}
}

func (a *nativeApp) petElementLabels() []string {
	labels := []string{"全部元素"}
	seen := map[string]bool{}
	if a.pets != nil {
		for _, pet := range a.pets.Pets {
			item := a.catalogItemByID(fmt.Sprint(pet.PetID))
			if item == nil {
				continue
			}
			for _, element := range item.Facets["元素"] {
				if element != "" && !seen[element] {
					seen[element] = true
					labels = append(labels, element)
				}
			}
		}
	}
	sort.Strings(labels[1:])
	return labels
}

type petBoxInfo struct {
	Index         int
	Name          string
	Count         int
	Limit         int
	ReportedCount int
}

func (a *nativeApp) petBoxInfos() []petBoxInfo {
	out := []petBoxInfo{}
	if a.pets != nil {
		for _, box := range a.pets.Boxes {
			name := strings.TrimSpace(box.Name)
			if name == "" {
				continue
			}
			limit := box.Limit
			if limit <= 0 {
				limit = a.pets.BoxLimit
			}
			if limit <= 0 {
				limit = 30
			}
			out = append(out, petBoxInfo{Index: box.Index, Name: name, Limit: limit, ReportedCount: box.Count})
		}
	}
	if len(out) == 0 {
		seen := map[string]bool{}
		if a.pets != nil {
			for _, pet := range a.pets.Pets {
				name := fallback(pet.BoxName, "未分小屋")
				if !seen[name] {
					seen[name] = true
					out = append(out, petBoxInfo{Name: name, Limit: 30})
				}
			}
		}
	}
	if a.pets != nil {
		counts := make(map[string]int, len(out))
		for _, pet := range a.pets.Pets {
			counts[fallback(pet.BoxName, "未分小屋")]++
		}
		for i := range out {
			out[i].Count = counts[out[i].Name]
		}
	}
	return out
}

func (a *nativeApp) petBoxes() []string {
	infos := a.petBoxInfos()
	boxes := make([]string, 0, len(infos))
	for _, box := range infos {
		boxes = append(boxes, box.Name)
	}
	return boxes
}

func (a *nativeApp) petBoxInfoByName(name string) (petBoxInfo, bool) {
	for _, box := range a.petBoxInfos() {
		if box.Name == name {
			return box, true
		}
	}
	return petBoxInfo{}, false
}

// setPetSelection also remembers the selection for the current house.
func (a *nativeApp) setPetSelection(guid string) {
	a.petsState.selected = guid
	if guid != "" {
		a.petsState.selectedByHouse[a.petsState.box] = guid
	}
}

func (a *nativeApp) pickPet(guid string) {
	if a.petsState.detailOpen && a.petsState.selected != guid {
		a.playPetDetailEnter(0, 6, 0.75)
	}
	a.setPetSelection(guid)
	a.invalidate()
}

func (a *nativeApp) setPetHouse(box string) bool {
	if a.petsState.box == box {
		return false
	}
	a.petsState.box = box
	a.petsState.collection.lastN = -1
	pets := a.filteredPets()
	if len(pets) == 0 {
		a.setPetSelection("")
		return true
	}

	selected := pets[0].GUID
	remembered := a.petsState.selectedByHouse[box]
	for _, pet := range pets {
		if pet.GUID == remembered {
			selected = remembered
			break
		}
	}
	a.setPetSelection(selected)
	return true
}

func (a *nativeApp) switchPetHouse(box string, direction int) {
	a.petsState.filterDraft.Open = ""
	previous := a.petsState.selected
	if a.setPetHouse(box) {
		a.playPetHouseSwap(direction)
		if a.petsState.detailOpen && a.petsState.selected != "" && a.petsState.selected != previous {
			a.playPetDetailEnter(0, 6, 0.75)
		}
		a.scrollState("page:pets").ScrollTo(0, 0)
	}
	a.invalidate()
}

func (a *nativeApp) petHouseNav(boxes []petBoxInfo, index int) {
	if len(boxes) == 0 {
		return
	}
	title := a.petsState.box
	position := ""
	if index >= 0 {
		position = fmt.Sprintf("%d / %d", index+1, len(boxes))
	} else {
		title = "全部小屋"
		position = fmt.Sprintf("%d 间小屋", len(boxes))
	}
	canSwitch := len(boxes) > 1 || (len(boxes) == 1 && a.petsState.box == "")
	ui.Row().Style(s.Width(s.Fill), s.Height(40), s.Align(s.Center), s.Gap(8)).Children(func() {
		a.petHouseButton("‹", !canSwitch, func() {
			if len(boxes) > 0 {
				prev := len(boxes) - 1
				if index >= 0 {
					prev = (index - 1 + len(boxes)) % len(boxes)
				}
				a.switchPetHouse(boxes[prev].Name, -1)
			}
		})
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			titleBtn := motionButton().Label("选择小屋").Style(
				s.Padding(3, 14), s.Radius(10), s.Background(s.Transparent),
				s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(a.pal.hover)),
			).Children(func() {
				ui.Column().Style(s.Align(s.Center), s.Gap(1)).Children(func() {
					ui.Text(title).Style(s.FontSize(15.5), s.FontWeight(s.Bold))
					ui.Text(position).Style(s.FontSize(11.5), s.TextColor(a.pal.muted))
				})
			})
			titleBtn.OnClick(func() {
				a.openPetHousePicker()
			})
			a.petsState.housePickerAnchor = titleBtn
		})
		a.petHouseButton("›", !canSwitch, func() {
			if len(boxes) > 0 {
				next := 0
				if index >= 0 {
					next = (index + 1) % len(boxes)
				}
				a.switchPetHouse(boxes[next].Name, 1)
			}
		})
	})
}

func (a *nativeApp) petsContent(pets []nativePet, detailMaxHeight float32) {
	boxes := a.petBoxInfos()
	boxIndex := -1
	for i, box := range boxes {
		if box.Name == a.petsState.box {
			boxIndex = i
			break
		}
	}
	showEmptySlots := boxIndex >= 0 && a.petCardsShowEmptySlots()

	var slots []*nativePet
	var unresolved int
	var selected *nativePet
	if showEmptySlots {
		slots, unresolved = a.petSlotLayout(boxes[boxIndex])
		for _, pet := range slots {
			if pet != nil && pet.GUID != "" && pet.GUID == a.petsState.selected {
				selected = pet
				break
			}
		}
	} else {
		for i := range pets {
			if pets[i].GUID == a.petsState.selected {
				selected = &pets[i]
				break
			}
		}
	}
	width := ui.Current().Size().Get().Width
	detailW := petDetailWidth(width)
	const gap float32 = 16
	showDetail := a.petsState.detailOpen && selected != nil
	available := width - 72
	if showDetail {
		available -= detailW + gap
	}
	if available < 300 {
		available = 300
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(gap), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				a.petHouseNav(boxes, boxIndex)
				a.petHouseGrid(func() {
					if showEmptySlots {
						a.petSlotsGrid(slots, unresolved, pets, available)
						return
					}
					a.petsGrid(pets, available)
				})
			})
			if showDetail {
				a.petsSidePane(selected, detailW, detailMaxHeight)
			}
		})
	})
}

// petDetailWidth 是 main 的 clamp(260px, 25vw, 336px)。
func petDetailWidth(viewWidth float32) float32 {
	width := viewWidth * 0.25
	if width < 260 {
		return 260
	}
	if width > 336 {
		return 336
	}
	return width
}

// playPetHouseSwap 重置一次 0.38→1 的透明度和 18px 侧向位移，走 main 的
// motionEase。动画值直接绑到卡片容器的样式上，不依赖节点重新挂载。
func (a *nativeApp) playPetHouseSwap(dir int) {
	if a.petsHouseSlide == nil {
		return
	}
	a.petsHouseDirNow = dir
	a.petsHouseSlide.Jump(0)
	a.petsHouseSlide.Play([]ui.Keyframe{
		{At: 0, Value: 0},
		{At: 190 * time.Millisecond, Value: 1, Ease: ui.CubicBezier(.22, 1, .36, 1)},
	})
}

// playPetDetailEnter 照 main 的 enterView(pets-detail)：换奇波时 y=6、
// opacity .75；工具栏展开时 x=10、opacity .55。都是 190ms motionEase。
func (a *nativeApp) playPetDetailEnter(x, y, opacity float32) {
	if a.petDetailIn == nil {
		return
	}
	a.petDetailEnterX = x
	a.petDetailEnterY = y
	a.petDetailEnterAlpha = opacity
	a.petDetailIn.Jump(0)
	a.petDetailIn.Play([]ui.Keyframe{
		{At: 0, Value: 0},
		{At: 190 * time.Millisecond, Value: 1, Ease: ui.CubicBezier(.22, 1, .36, 1)},
	})
}

// playPetCardsFade 照 main 收起详情时的 enterView(pets-cards, {opacity: .8})。
func (a *nativeApp) playPetCardsFade() {
	if a.petCardsIn == nil {
		return
	}
	a.petCardsIn.Jump(0)
	a.petCardsIn.Play([]ui.Keyframe{
		{At: 0, Value: 0},
		{At: 190 * time.Millisecond, Value: 1, Ease: ui.CubicBezier(.22, 1, .36, 1)},
	})
}

func (a *nativeApp) petDetailEnterStyle() s.Attr {
	return s.Dynamic(func() s.Attr {
		if a.petDetailIn == nil {
			return s.Opacity(1)
		}
		out := 1 - a.petDetailIn.Get()
		return s.Of(
			s.Translate(a.petDetailEnterX*out, a.petDetailEnterY*out),
			s.Opacity(1-(1-a.petDetailEnterAlpha)*out),
		)
	})
}

func (a *nativeApp) petHouseGrid(render func()) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Dynamic(func() s.Attr {
			out := 1 - a.petsHouseSlide.Get()
			cardsOut := float32(0)
			if a.petCardsIn != nil {
				cardsOut = 1 - a.petCardsIn.Get()
			}
			return s.Of(
				s.Translate(float32(a.petsHouseDirNow)*18*out, 0),
				s.Opacity((1-0.62*out)*(1-0.2*cardsOut)),
			)
		}),
	).Children(render)
}

func petGridLayout(available float32) (int, float32) {
	cols := int((available + petCardGap) / (petCardMinWidth + petCardGap))
	if cols < 1 {
		cols = 1
	}
	cardWidth := (available - float32(cols-1)*petCardGap) / float32(cols)
	return cols, cardWidth
}

func (a *nativeApp) petsGrid(pets []nativePet, available float32) {
	if len(pets) == 0 {
		ui.Column().Style(s.Width(s.Fill), s.Padding(24, 0), s.Gap(6)).Children(func() {
			ui.Text("—").Style(s.FontSize(24), s.TextColor(a.pal.muted))
			ui.Text("没有匹配的奇波。").Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		})
		return
	}
	cols, cardWidth := petGridLayout(available)
	a.petsState.collection.topInset = 12
	reveal := slices.IndexFunc(pets, func(pet nativePet) bool {
		return a.petsState.revealGUID != "" && pet.GUID == a.petsState.revealGUID
	})
	list := a.petsState.collection.render(len(pets), petCardGap, petCardMinWidth, cardWidth, petCardHeight, available, cols, func(i int) {
		a.petCard(&pets[i], cardWidth, petCardHeight, 0, true)
	})
	if reveal >= 0 {
		list.Keep(func() []int { return []int{reveal / cols} })
	}
}

func (a *nativeApp) petsSidePane(selected *nativePet, width, maxHeight float32) {
	detailKey := "pets-detail:empty"
	if selected != nil {
		detailKey = "pets-detail:" + selected.GUID
	}
	ui.Column().Style(s.Width(width), s.MaxHeight(maxHeight), s.Position(s.Sticky), s.Top(12), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(20), s.Overflow(s.Clip), s.Padding(14, 6, 14, 14), a.petDetailEnterStyle()).Label("pets-detail-panel").Children(func() {
		if selected == nil {
			ui.Text("奇波详情").Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
			ui.Text("选择一只奇波").Style(s.FontSize(20), s.FontWeight(s.Bold))
			ui.Text("点左侧卡片查看个体资料。").Style(s.FontSize(12), s.TextColor(a.pal.muted))
			return
		}
		ui.ScrollView().TrackScroll(a.scrollState(detailKey)).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 10, 0, 0), s.Gap(0)).Children(func() {
				a.petDetailPane(selected)
			})
		})
	})
}

const (
	petCardMinWidth float32 = 146
	petCardGap      float32 = 10
	petCardHeight   float32 = 196
)

func petHouseShortLabel(pet *nativePet) string {
	name := strings.TrimSpace(pet.BoxName)
	if name == "" && pet.BoxIndex > 0 {
		name = fmt.Sprintf("奇波小屋%d号", pet.BoxIndex)
	}
	if strings.HasPrefix(name, "奇波小屋") {
		rest := strings.TrimSpace(strings.TrimPrefix(name, "奇波小屋"))
		rest = strings.TrimSuffix(rest, "号")
		if rest != "" {
			return rest + "号"
		}
	}
	return name
}

func (a *nativeApp) petCard(pet *nativePet, width, height float32, slot int, matches bool) {
	selected := a.petsState.selected == pet.GUID
	border := a.pal.line
	bg := a.pal.paper
	if selected {
		border = a.pal.accent
		bg = a.pal.accentSoft
	}
	item := a.catalogItemByID(fmt.Sprint(pet.PetID))
	firstElement := ""
	if item != nil && len(item.Facets["元素"]) > 0 {
		firstElement = item.Facets["元素"][0]
	}
	tones := elementPalette(firstElement, a.dark)
	portraitGlow := ui.RadialGradient{
		Stops: []ui.GradientStop{
			{Color: tones.tint, At: 0},
			{Color: s.RGBA(tones.tint.R, tones.tint.G, tones.tint.B, 0), At: 0.78},
		},
		Center: ui.Point{X: 0.5, Y: 0.5},
	}

	verdict := a.releaseVerdicts[pet.GUID]
	dimmed := !matches || (a.petsState.release != "" && (verdict.Tier == "hard_protect" || verdict.Tier == "value_protect"))
	cardStyle := []s.Attr{
		ui.Animate(cardHoverMotion),
		s.Width(width), s.Height(height), s.Radius(14), s.Background(bg),
		s.BorderWidth(1), s.BorderColor(border), s.Padding(10),
		s.Align(s.Stretch), s.Justify(s.Start),
		s.Hover(s.BorderColor(a.pal.muted), s.Translate(0, -2), s.Shadow(s.BoxShadow{Y: 8, Blur: 22, Color: s.RGBA(22, 22, 31, 0.082)})),
	}
	if dimmed {
		cardStyle = append(cardStyle, s.Opacity(0.55))
	}

	assignLabel := ""
	switch a.petAssignmentKind(*pet) {
	case "ranch":
		switch pet.RanchRole {
		case "harvest":
			assignLabel = "牧场采集"
		case "product":
			assignLabel = "牧场产出"
		default:
			assignLabel = "牧场"
		}
	case "home":
		assignLabel = "劳作"
	}
	houseLabel := ""
	if slot > 0 {
		houseLabel = fmt.Sprintf("%02d", slot)
	} else if a.petsState.box == "" {
		houseLabel = petHouseShortLabel(pet)
	}

	b := ui.ButtonBase().Style(cardStyle...).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(82), s.Radius(9), s.Overflow(s.Clip), s.Position(s.Relative), ui.GradientFill(portraitGlow)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(82), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					a.petArtElement(pet, 74, selected)
				})
				if houseLabel != "" {
					ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Padding(1, 5), s.Radius(5), s.Background(a.pal.surface)).Children(func() {
						ui.Text(houseLabel).Style(s.FontSize(10.5), s.TextColor(a.pal.muted), s.NoWrap(true))
					})
				}
				if assignLabel != "" {
					ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Padding(2, 5), s.Radius(5), s.Background(s.Hex("#a8323c"))).Children(func() {
						ui.Text(assignLabel).Style(s.FontSize(10.5), s.TextColor(s.Hex("#ffffff")), s.NoWrap(true))
					})
				}
				if verdict.Tier == "safe_release" || verdict.Tier == "fodder_optional" {
					badgeText := "可放生"
					badgeBg := s.Hex("#e8f6ec")
					badgeColor := s.Hex("#2c7a4b")
					if a.dark {
						badgeBg = s.Hex("#1e3327")
						badgeColor = s.Hex("#8fd6aa")
					}
					if verdict.Tier == "fodder_optional" {
						badgeText = "可选放"
						badgeBg = s.Hex("#fdf1da")
						badgeColor = s.Hex("#8a5a14")
						if a.dark {
							badgeBg = s.Hex("#3a2f1c")
							badgeColor = s.Hex("#e9c07a")
						}
					}
					posAttr := s.Top(0)
					if houseLabel != "" {
						posAttr = s.Bottom(0)
					}
					ui.Box().Style(s.Position(s.Absolute), posAttr, s.Left(0), s.Padding(1, 5), s.Radius(5), s.Background(badgeBg)).Children(func() {
						ui.Text(badgeText).Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(badgeColor), s.NoWrap(true))
					})
				}
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center)).Children(func() {
				nameWidth := width - 22
				if pet.IsLock {
					nameWidth -= 17
				}
				ui.Text(pet.Name).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.MaxLines(1), s.MaxWidth(nameWidth), s.Ellipsis("…"))
				if pet.IsLock {
					ui.Icon(iconLock).Style(s.Width(13), s.Height(13), s.NoShrink(true), s.TextColor(a.pal.muted))
				}
			})
			number := fmt.Sprint(pet.PetID)
			if item != nil && item.Number != "" {
				number = item.Number
			}
			meta := fmt.Sprintf("Lv. %d · No. %s", pet.Lv, number)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text(meta).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Grow(1), s.MaxLines(1))
			})
			ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
				grade := petGradeLetter(pet.GradeRank)
				if grade != "" {
					letterBG := s.Hex("#e8efe4")
					letterFG := s.Hex("#3c6a4f")
					if a.dark {
						letterBG = s.Hex("#28362c")
						letterFG = s.Hex("#9cd0ad")
					}
					if grade == "S" || grade == "SS" || grade == "SSS" {
						letterBG = s.Hex("#f8ecd0")
						letterFG = s.Hex("#815414")
						if a.dark {
							letterBG = s.Hex("#3d311c")
							letterFG = s.Hex("#f0c476")
						}
					}
					ui.Box().Style(s.Padding(1, 4), s.Radius(4), s.Background(letterBG)).Children(func() {
						ui.Text(grade).Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(letterFG), s.NoWrap(true))
					})
				}
				ui.Text(a.fmtCount(pet.Grade)).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.ink))
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center), s.Padding(0), s.Overflow(s.Clip)).Children(func() {
				if pet.Rank > 0 {
					rankBG := s.Hex("#e6efe4")
					rankFG := s.Hex("#3c6a4f")
					if a.dark {
						rankBG = s.Hex("#243429")
						rankFG = s.Hex("#9cd0ad")
					}
					if pet.Rank >= 2 {
						rankBG = s.Hex("#f6ecd4")
						rankFG = s.Hex("#7a5a20")
						if a.dark {
							rankBG = s.Hex("#3a2f1c")
							rankFG = s.Hex("#e9c07a")
						}
					}
					ui.Box().Style(s.Padding(1, 5), s.Radius(4), s.Background(rankBG)).Children(func() {
						ui.Text(fmt.Sprintf("%d 阶", pet.Rank)).Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(rankFG), s.NoWrap(true))
					})
				}
				for _, flag := range petFlags(pet) {
					a.petFlagBadge(flag, flag == "星彩")
				}
			})
		})
	})
	if slot > 0 {
		label := fmt.Sprintf("%02d 号位 · %s", slot, pet.Name)
		if !matches {
			label += " · 未匹配"
		}
		b.Label(label)
	}
	if pet.GUID != "" {
		b.OnClick(func() { a.pickPet(pet.GUID) })
		a.revealPetCard(pet.GUID, b)
	}
}

func (a *nativeApp) revealPetCard(guid string, card ui.Element) {
	if guid == "" || a.petsState.revealGUID != guid {
		return
	}
	a.petsState.revealGUID = ""
	card.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, Animation: &ui.Smooth})
	card.AutoFocus(ui.FocusOptions{PreventScroll: true})
}

func (a *nativeApp) petBadge(text string, accent bool) {
	bg := a.pal.surface
	color := a.pal.muted
	if accent {
		bg = a.pal.accentSoft
		color = a.pal.accent
	}
	ui.Box().Style(s.Padding(3, 10), s.Radius(12), s.Background(bg)).Children(func() {
		ui.Text(text).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.NoWrap(true), s.TextColor(color))
	})
}

func (a *nativeApp) petPlainBadge(text string) {
	ui.Text(text).Style(s.FontSize(9), s.TextColor(a.pal.accent))
}

func (a *nativeApp) petElementBadge(element string) {
	label := element
	if runes := []rune(element); len(runes) > 1 {
		label = string(runes[0])
	}
	tones := elementPalette(element, a.dark)
	ui.Box().Style(s.Width(23), s.Height(23), s.AlignSelf(s.Start), s.Radius(6), s.Background(s.RGBA(tones.tone.R, tones.tone.G, tones.tone.B, 0.10)), s.BorderWidth(1), s.BorderColor(s.RGBA(tones.tone.R, tones.tone.G, tones.tone.B, 0.24)), s.Align(s.Center), s.Justify(s.Center)).Label("pet-element-badge").Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Bold), s.NoWrap(true), s.TextColor(tones.tone))
	})
}

// petElementTint mirrors main's [data-element] --tint values for the detail
// hero. The card itself keeps its paper background; only this header is tinted.
func (a *nativeApp) petElementTint(element string) s.Color {
	if a.dark {
		switch element {
		case "木", "风":
			return s.Hex("#263b34")
		case "火":
			return s.Hex("#432d2c")
		case "水", "冰":
			return s.Hex("#253745")
		case "雷", "暗":
			return s.Hex("#382d48")
		case "地", "光":
			return s.Hex("#413728")
		case "无":
			return s.Hex("#2e3230")
		}
		return s.Hex("#2e2e36")
	}
	switch element {
	case "木":
		return s.Hex("#e1ebd5")
	case "火":
		return s.Hex("#f2e1d4")
	case "水":
		return s.Hex("#dfeaf1")
	case "风":
		return s.Hex("#dcebe5")
	case "冰":
		return s.Hex("#deedf0")
	case "雷":
		return s.Hex("#eae1f3")
	case "地":
		return s.Hex("#eee5d1")
	case "光":
		return s.Hex("#f2ead1")
	case "暗":
		return s.Hex("#e6e3ee")
	case "无":
		return s.Hex("#e9ece7")
	}
	return s.Hex("#e3ebe0")
}

func (a *nativeApp) petReasonBadge(text string) {
	ui.Box().Style(s.Padding(2, 8), s.Radius(12), s.BorderWidth(1), s.BorderColor(a.pal.line)).Children(func() {
		ui.Text(text).Style(s.FontSize(11), s.NoWrap(true), s.TextColor(a.pal.muted))
	})
}

func (a *nativeApp) petFlagBadge(text string, star bool) {
	color := s.Hex("#8a5a33")
	bg := s.Hex("#f2e7d8")
	if star {
		color = s.Hex("#3f8a63")
		bg = s.Hex("#eef7f1")
	}
	ui.Box().Style(s.Padding(1, 5), s.Radius(4), s.Background(bg)).Children(func() {
		ui.Text(text).Style(s.FontSize(10), s.NoWrap(true), s.TextColor(color))
	})
}

func (a *nativeApp) petGradeColor(rank int) s.Color {
	if rank >= 7 {
		return s.Hex("#8a7635")
	}
	if rank == 6 {
		return a.pal.ink
	}
	return a.pal.muted
}

func (a *nativeApp) petSkillRow(name, element string, level int) {
	ui.Row().Style(s.Width(s.Fill), s.Height(23), s.Padding(2, 0), s.Gap(7), s.Align(s.Center)).Children(func() {
		ui.Text(name).Style(s.FontSize(12), s.Grow(1), s.MaxLines(1))
		if element != "" {
			a.petElementBadge(element)
		}
		ui.Textf("Lv.%d", level).Style(s.FontSize(11), s.TextColor(a.pal.muted))
	})
}

// petActiveSkills 照 main 的 app.js:2765-2773：取所有有名字的技能，
// 按 skill_slot 排序，不再按槽位白名单过滤。
func (a *nativeApp) petActiveSkills(pet *nativePet) []nativePetSkill {
	out := make([]nativePetSkill, 0, len(pet.Skill))
	for _, skill := range pet.Skill {
		if strings.TrimSpace(a.petSkillInfo(skill.SkillID).Name) == "" {
			continue
		}
		out = append(out, skill)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Slot < out[j].Slot })
	return out
}

func (a *nativeApp) petSkillInfo(id int) nativePetSkillInfo {
	if a.pets != nil {
		if info, ok := a.pets.SkillInfo[fmt.Sprint(id)]; ok {
			return info
		}
	}
	return nativePetSkillInfo{}
}

func (a *nativeApp) petTalent(id int64) nativePetTalent {
	if a.pets != nil {
		if talent, ok := a.pets.HomeTalents[fmt.Sprint(id)]; ok {
			return talent
		}
	}
	if id == 50010220 {
		return nativePetTalent{Name: "促进孵化", Level: 2}
	}
	if id > 0 {
		return nativePetTalent{Name: fmt.Sprintf("天赋 #%d", id)}
	}
	return nativePetTalent{}
}

func (a *nativeApp) petGeneName(id int) string {
	if a.pets != nil {
		if name := a.pets.GeneNames[fmt.Sprint(id)]; name != "" {
			return name
		}
	}
	return fmt.Sprintf("词条 #%d", id)
}

func (a *nativeApp) petLaborName(id int) string {
	if a.pets != nil {
		if name := a.pets.LaborNames[fmt.Sprint(id)]; name != "" {
			return name
		}
	}
	return fmt.Sprintf("工种 #%d", id)
}

func (a *nativeApp) petHeroName(pet *nativePet) string {
	id := strings.TrimSpace(fmt.Sprint(pet.HeroID))
	if id == "" || id == "0" || id == "<nil>" {
		return "未绑定"
	}
	if a.pets != nil {
		if hero, ok := a.pets.HeroNames[id]; ok && strings.TrimSpace(hero.Name) != "" {
			return hero.Name
		}
	}
	return "已绑定"
}

func (a *nativeApp) petCatchName(id int64) string {
	if id <= 0 {
		return "无瑕的星结卡"
	}
	if a.pets != nil {
		if name := a.pets.CatchItemNames[fmt.Sprint(id)]; strings.TrimSpace(name) != "" {
			return name
		}
	}
	return fmt.Sprintf("星结卡 #%d", id)
}

func (a *nativeApp) petAssignment(pet nativePet) string {
	if pet.RanchBlockID > 0 {
		return "牧场在岗"
	}
	if pet.InHomeHub || pet.WorkBuildID > 0 {
		if name := a.petBuildingName(pet.WorkBuildID); name != "" {
			return name
		}
		return "劳作在岗"
	}
	return "未派驻"
}

func (a *nativeApp) petBuildingName(id int64) string {
	if a.pets != nil {
		return a.pets.BuildNames[fmt.Sprint(id)]
	}
	return ""
}

// petRelease 读重算好的判定结果；规则在 release.go 里。
func (a *nativeApp) petRelease(pet nativePet) (string, string, []releaseReason) {
	verdict, ok := a.releaseVerdicts[pet.GUID]
	if !ok {
		return "", "", nil
	}
	return verdict.Tier, verdict.Label, verdict.Reasons
}

func (a *nativeApp) petArt(pet *nativePet, frame int) string {
	if a.settings.PetArtStyle == "hd" {
		if item := a.catalogItemByID(fmt.Sprint(pet.PetID)); item != nil {
			if path := nativeCatalogArtPath(*item); path != "" {
				return path
			}
		}
	}
	frames := nativePetPixelFrames(pet.PetID, pet.Color)
	if len(frames) > 0 {
		return frames[frame%len(frames)]
	}
	if item := a.catalogItemByID(fmt.Sprint(pet.PetID)); item != nil {
		return nativeCatalogArtPath(*item)
	}
	return ""
}

// petArtElement draws the pixel sprite. The selected one animates its 8 frames
// at 100ms each through the painter, so a frame repaints only the sprite
// instead of rebuilding the whole 458-card page.
func (a *nativeApp) petArtElement(pet *nativePet, size float32, animate bool) {
	if a.settings.PetArtStyle == "hd" {
		a.image(a.petArt(pet, 0), size, size, nativeInitial(pet.Name))
		return
	}
	frames := nativePetPixelFrames(pet.PetID, pet.Color)
	if !animate || len(frames) < 2 {
		a.image(a.petArt(pet, 0), size, size, nativeInitial(pet.Name))
		return
	}
	key := fmt.Sprintf("%d:%d", pet.PetID, pet.Color)
	if a.petAnimKey != key || a.petAnimStart.IsZero() {
		a.petAnimKey = key
		a.petAnimStart = time.Now()
	}
	start := a.petAnimStart
	ui.Box().Style(s.Width(size), s.Height(size)).Draw(func(p *ui.Painter, r ui.Rect) {
		frame := int(time.Since(start)/(100*time.Millisecond)) % len(frames)
		if bmp := a.assets.pixelBitmap(frames[frame], int(size)); bmp != nil {
			p.Image(bmp, r, ui.Contain)
		}
		p.RepaintAfter(100 * time.Millisecond)
	})
}

func (a *nativeApp) catalogItemByID(id string) *nativeCatalogItem {
	if a.catalog == nil {
		return nil
	}
	for i := range a.catalog.Items {
		if a.catalog.Items[i].ID == id {
			return &a.catalog.Items[i]
		}
	}
	return nil
}

func petGradeLetter(rank int) string {
	letters := []string{"", "F", "E", "D", "C", "B", "A", "S", "SS", "SSS"}
	if rank > 0 && rank < len(letters) {
		return letters[rank]
	}
	return "—"
}

func petRollGrade(level int) string {
	return petGradeLetter(level)
}

func petSixGrade(level int) string {
	return petGradeLetter(level)
}

func petCrownName(talentID int) string {
	names := map[int]string{6: "幻彩皇冠", 5: "金色皇冠", 4: "银色皇冠", 3: "铜色皇冠"}
	if name, ok := names[talentID]; ok {
		return fmt.Sprintf("%s（%d 档）", name, talentID)
	}
	if talentID > 0 {
		return fmt.Sprintf("无皇冠（%d 档）", talentID)
	}
	return "—"
}

func petFlags(pet *nativePet) []string {
	star := pet.Special&4 != 0
	flags := []string{}
	if star {
		flags = append(flags, "星彩")
	}
	if pet.Color > 0 || (!star && pet.IsColor) {
		flags = append(flags, "异色")
	}
	if pet.IsFlash {
		flags = append(flags, "闪光")
	}
	if pet.IsSpecial && len(flags) == 0 {
		flags = append(flags, "特殊")
	}
	return flags
}

func petElementName(elements []int) string {
	if len(elements) == 0 {
		return "无"
	}
	names := []string{"无", "火", "风", "地", "木", "冰", "水", "雷", "光", "暗"}
	index := elements[0]
	if index >= 0 && index < len(names) {
		return names[index]
	}
	return "无"
}

func petRoleText(item *nativeCatalogItem) string {
	if item == nil {
		return "本地奇波"
	}
	for _, key := range []string{"战斗定位", "定位"} {
		if values := item.Facets[key]; len(values) > 0 {
			return values[0]
		}
	}
	return "本地奇波"
}

func gradeRankText(rank int) string {
	return petGradeLetter(rank)
}

func atoiSafe(value string) int {
	var n int
	fmt.Sscan(value, &n)
	return n
}
