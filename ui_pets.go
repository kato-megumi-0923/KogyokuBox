package main

import (
	"fmt"
	"math"
	"os"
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
			item := a.catalogItemByID(fmt.Sprint(pet.PetID))
			hay := strings.ToLower(pet.Name + " " + fmt.Sprint(pet.PetID) + " " + pet.BoxName)
			if item != nil {
				hay += " " + strings.ToLower(item.Name+" "+item.Number)
			}
			if !strings.Contains(hay, query) {
				continue
			}
		}
		if !a.petMatchesFilter(pet) {
			continue
		}
		out = append(out, pet)
	}
	sort.SliceStable(out, func(i, j int) bool {
		left, right := out[i], out[j]
		switch a.petsState.sort {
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
		pet.WorkBuildID <= 0 && pet.WorkBuildGUID <= 0 && pet.ShowBuildGUID <= 0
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
	if a.pets != nil && a.pets.EggCount > 0 {
		text += fmt.Sprintf(" · 蛋 %d 枚", a.pets.EggCount)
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
			ui.Row().Style(s.Width(s.Fill), s.Height(34), s.Align(s.Center), s.Gap(12)).Children(func() {
				ui.Tabs(tabSig, "仓库", "星结补漏").Style(s.Width(190))
				ui.Effect(func() {
					if v := tabSig.Get(); v != a.petsState.tab {
						if v > a.petsState.tab {
							a.innerDirection = -1
						} else {
							a.innerDirection = 1
						}
						a.petsState.tab = v
						a.scrollState("page:pets").ScrollTo(0, 0)
					}
				})
				// 旧版切到星结补漏后会藏掉整条工具栏和计数，只留分段控件。
				ui.Dynamic(func() {
					if tabSig.Get() == 1 {
						return
					}
					ui.Box().Style(s.Grow(1))
					if a.pets != nil {
						ui.Text(a.petCountText(pets)).Style(s.FontSize(12), s.TextColor(a.pal.muted))
					}
				})
			})
			if a.pets == nil {
				a.notice("奇波数据没有载入。" + a.errorSuffix(a.petsErr))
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
			a.searchField("搜索名称、编号或词条", querySig).Style(s.Basis(216), s.MinWidth(150), s.MaxWidth(216), s.Shrink(1), s.Height(38), s.FontSize(11.5))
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

			a.petSortToolbarMenu()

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
					a.petsState.box = boxes[0]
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
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				a.petLiveButton()
				a.petToolButton("刷新", false, func() { a.loadLocalData() })
				a.petQuietButton("仓库选项", func() { a.openPetOptions() })
			})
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
	if a.petSourcePath == "" {
		return
	}
	textColor := a.pal.muted
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Margin(0, 0, 4, 0)).Children(func() {
		ui.Text("数据文件：").Style(s.FontSize(11.5), s.TextColor(textColor))
		ui.Text(maskPetDataPath(a.petSourcePath)).Style(s.FontSize(11), s.TextColor(a.pal.ink), s.Padding(1, 5), s.Radius(4), s.Background(a.pal.surface))
		if a.petSourceUpdated != "" {
			ui.Text(" · 更新于 "+a.petSourceUpdated).Style(s.FontSize(11.5), s.TextColor(textColor))
		}
		if a.pets != nil {
			text := fmt.Sprintf(" · %d 间小屋", len(a.petBoxInfos()))
			if a.pets.BoxLimit > 0 {
				text += fmt.Sprintf("（每间上限 %d）", a.pets.BoxLimit)
			}
			ui.Text(text).Style(s.FontSize(11.5), s.TextColor(textColor))
		}
		if a.petsErr != nil {
			warn := s.Hex("#9a5b16")
			if a.dark {
				warn = s.Hex("#e0b062")
			}
			ui.Text(" · 读取失败，保留上次载入的数据").Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(warn))
		}
	})
}

func (a *nativeApp) petToolButton(label string, active bool, action func()) {
	bg := a.pal.paper
	border := a.pal.line
	textColor := a.pal.ink
	if active {
		bg = a.pal.accentSoft
		border = a.pal.accent
		textColor = a.pal.accent
	}
	b := motionButton().Style(s.Width(petToolbarButtonWidth(label)), s.Height(38), s.Padding(0, 11), s.Radius(8), s.Background(bg), s.BorderWidth(1), s.BorderColor(border), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(a.pal.hover))).Children(func() {
		weight := s.FontWeight(400)
		if active {
			weight = s.FontWeight(s.Bold)
		}
		ui.Text(label).Style(s.FontSize(11.5), s.TextColor(textColor), s.NoWrap(true), s.Ellipsis(label), weight)
	})
	b.OnClick(func() {
		action()
	})
}

func (a *nativeApp) petDisabledButton(label string) {
	ui.Box().Style(s.Width(petToolbarButtonWidth(label)), s.Height(38), s.Padding(0, 11), s.Radius(8), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Align(s.Center), s.Justify(s.Center), s.Opacity(0.45)).Children(func() {
		ui.Text(label).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(label))
	})
}

func (a *nativeApp) petQuietButton(label string, action func()) {
	b := motionButton().Style(s.Width(petToolbarButtonWidth(label)), s.Height(38), s.Radius(8), s.Background(s.RGBA(0, 0, 0, 0)), s.BorderWidth(1), s.BorderColor(s.RGBA(0, 0, 0, 0)), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(a.pal.hover))).Children(func() {
		ui.Text(label).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(label))
	})
	b.OnClick(func() {
		action()
	})
}

// petToolbarButtonWidth 对应旧版 .outline/.quiet 的内容宽度：左右各 11px。
func petToolbarButtonWidth(label string) float32 {
	return max32(nativeCatalogMeasureText(label, 13)+25, 38)
}

// petToolbarMenuWidth 对应旧版 summary 的宽度：
// 内容宽，最大 175；房屋/排序这类 select 菜单最低 138。菜单面板另按最长选项量宽。
func petToolbarMenuWidth(label string, dot, selectFilter bool) float32 {
	width := nativeCatalogMeasureText(label, 13) + 38
	if dot {
		width += 15
	}
	if selectFilter {
		width = max32(width, 138)
	}
	return min32(width, 175)
}

// petToolbarPopover 是工具条上的通用弹层：触发按钮按内容宽，面板
// 取 max(触发按钮宽, 最长选项内容宽)，对应 main 的 measureMenuWidth。
func (a *nativeApp) petToolbarPopover(key string, width, panelWidth, height float32, active, disabled bool, summary func(), rows func(float32)) {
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
	trigger := motionButton().Style(s.Width(width), s.Height(38), s.Padding(0, 11), s.Radius(8), s.Background(bg), s.BorderWidth(1), s.BorderColor(border), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(9), s.Opacity(opacity), s.Hover(s.Background(a.pal.hover))).Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(9)).Children(func() {
			ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(summary)
		})
		a.petChevron(open)
	})
	trigger.OnClick(func() {
		if disabled {
			return
		}
		next := !poppedSig.Get()
		poppedSig.Set(next)
		if next {
			a.petsState.filterDraft.Open = key
		} else {
			a.petsState.filterDraft.Open = ""
		}
	})
	ui.PopoverBase(trigger, poppedSig, func(panel ui.Element) {
		panelWidth = max32(panelWidth, width)
		viewHeight := min32(height, 240)
		panel.Style(append([]s.Attr{s.Width(panelWidth)}, popoverEnter(false)...)...).Label("pet-toolbar-popover")
		ui.Column().Style(s.Width(panelWidth), s.Padding(5), s.Gap(1), s.Margin(4, 0, 0, 0), s.Radius(14), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Overflow(s.Clip), s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 26, Spread: 0, Color: s.RGBA(0, 0, 0, 0.20)})).Children(func() {
			ui.ScrollView().Style(s.Width(panelWidth-10), s.Height(viewHeight), s.MinHeight(0)).Children(func() {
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
	row := ui.ButtonBase().Style(s.Width(width), s.MinHeight(32), s.Padding(7, 9), s.Radius(9), s.Gap(8), s.Align(s.Center), s.Background(bg), s.Opacity(opacity), s.Cursor(s.CursorPointer), s.Hover(s.Background(a.pal.hover))).Unselectable()
	row.Children(func() {
		a.petSelectDot(selected)
		ui.Text(label).Style(s.FontSize(13), s.TextColor(textColor), s.Grow(1), s.MinWidth(0), s.Ellipsis(label))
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
	row := ui.ButtonBase().Style(s.Width(width), s.MinHeight(32), s.Padding(7, 9), s.Radius(9), s.Gap(8), s.Align(s.Center), s.Background(bg), s.Cursor(s.CursorPointer), s.Hover(s.Background(a.pal.hover))).Unselectable()
	row.Children(func() {
		a.petReleaseDot(tier)
		ui.Text(label).Style(s.FontSize(13), s.TextColor(textColor), s.Grow(1), s.MinWidth(0))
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
	if len(names) > 0 {
		summary = strings.Join(names, "、")
	}
	width := petToolbarMenuWidth(summary, false, false)
	panelWidth := width
	for _, choice := range choices {
		panelWidth = max32(panelWidth, nativeCatalogMeasureText(choice.Label, 13)+50)
	}
	height := float32(len(choices)*33 + 2)
	if len(names) > 0 {
		height += 32
	}
	a.petToolbarPopover(key, width, panelWidth, height, len(names) > 0, false, func() {
		color := a.pal.ink
		if len(names) > 0 {
			color = a.pal.accent
		}
		ui.Text(summary).Style(s.FontSize(11.5), s.TextColor(color), s.Ellipsis(summary))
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
		if len(selected) > 0 {
			clear := motionButton().Style(s.Width(rowWidth), s.Height(30), s.Padding(8, 0), s.Margin(2, 0, 0, 0), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(a.pal.hover))).Children(func() {
				ui.Text("清空选择").Style(s.FontSize(12), s.TextColor(a.pal.muted))
			})
			clear.OnClick(func() {
				for value := range selected {
					delete(selected, value)
				}
				a.invalidate()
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
		rowWidth := nativeCatalogMeasureText(choice.Label, 13) + nativeCatalogMeasureText(fmt.Sprintf("(%d)", count), 12) + 50
		panelWidth = max32(panelWidth, rowWidth)
	}
	height := float32(len(petReleaseChoices)*33 + 2)
	a.petToolbarPopover("pet-release", width, panelWidth, height, a.petsState.release != "", a.pets == nil || len(a.pets.Pets) == 0, func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(9), s.MinWidth(0)).Children(func() {
			if a.petsState.release != "" {
				a.petReleaseDot(a.petsState.release)
			}
			color := a.pal.ink
			if a.petsState.release != "" {
				color = a.pal.accent
			}
			ui.Text(label).Style(s.FontSize(11.5), s.TextColor(color), s.Ellipsis(label))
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
				if choice.Value != "" {
					a.petsState.box = ""
				}
				a.petsState.filterDraft.Open = ""
				a.petsState.collection.lastN = -1
				a.invalidate()
			})
		}
	})
}

// petHouseReleaseCount 统计某间小屋里符合当前放生档位的数量。
func (a *nativeApp) petHouseReleaseCount(box string) int {
	if a.pets == nil {
		return 0
	}
	count := 0
	for _, pet := range a.pets.Pets {
		if box != "" && fallback(pet.BoxName, "未分小屋") != box {
			continue
		}
		tier, _, _ := a.petRelease(pet)
		if tier == a.petsState.release {
			count++
		}
	}
	return count
}

func (a *nativeApp) petHouseToolbarMenu() {
	infos := a.petBoxInfos()
	if len(infos) == 0 {
		return
	}
	type houseEntry struct {
		Value   string
		Label   string
		Count   string
		Trigger string
	}
	entries := []houseEntry{}
	allCount := ""
	allTrigger := "全部小屋"
	if a.petsState.release != "" {
		scope := "含"
		if a.petsState.release == "safe_release" {
			scope = "可放"
		}
		allCount = fmt.Sprintf("%s %d 只", scope, a.petHouseReleaseCount(""))
		allTrigger = "全部小屋 · " + allCount
	}
	entries = append(entries, houseEntry{Value: "", Label: "全部小屋", Count: allCount, Trigger: allTrigger})
	selectedLabel := allTrigger
	for _, info := range infos {
		label := info.Name
		count := ""
		trigger := info.Name
		if a.petsState.release != "" {
			scope := "含"
			if a.petsState.release == "safe_release" {
				scope = "可放"
			}
			count = fmt.Sprintf("%s %d 只", scope, a.petHouseReleaseCount(info.Name))
			trigger = info.Name + " · " + count
		} else {
			count = fmt.Sprintf("%d/%d", info.Count, info.Limit)
			trigger = info.Name + " · " + count
		}
		entries = append(entries, houseEntry{Value: info.Name, Label: label, Count: count, Trigger: trigger})
		if info.Name == a.petsState.box {
			selectedLabel = trigger
		}
	}
	width := petToolbarMenuWidth(selectedLabel, false, true)
	panelWidth := width
	for _, entry := range entries {
		panelWidth = max32(panelWidth, nativeCatalogMeasureText(entry.Label, 13)+nativeCatalogMeasureText(entry.Count, 12)+50)
	}
	height := float32(len(entries)*33 + 2)
	a.petToolbarPopover("pet-house", width, panelWidth, height, false, false, func() {
		ui.Text(selectedLabel).Style(s.FontSize(11.5), s.Ellipsis(selectedLabel))
	}, func(rowWidth float32) {
		for _, entry := range entries {
			entry := entry
			a.petSelectOptionRow(rowWidth, entry.Label, entry.Count, a.petsState.box == entry.Value, false, func() {
				if a.petsState.box == entry.Value {
					a.petsState.filterDraft.Open = ""
					a.invalidate()
					return
				}
				a.petsState.box = entry.Value
				a.petsState.selected = ""
				a.petsState.collection.lastN = -1
				a.petsState.filterDraft.Open = ""
				a.playPetHouseSwap(0)
				a.scrollState("page:pets").ScrollTo(0, 0)
				a.invalidate()
			})
		}
	})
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
		panelWidth = max32(panelWidth, nativeCatalogMeasureText(entry.Label, 13)+50)
	}
	height := float32(len(entries)*33 + 2)
	a.petToolbarPopover("pet-sort", width, panelWidth, height, false, false, func() {
		ui.Text(label).Style(s.FontSize(11.5), s.Ellipsis(label))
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
	if disabled {
		opacity = 0.4
	}
	b := motionButton().Style(s.Width(42), s.Height(40), s.Radius(9), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Align(s.Center), s.Justify(s.Center), s.Opacity(opacity), s.Hover(s.Background(a.pal.hover))).Children(func() {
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
	c := ui.Current()
	on := a.petsState.live
	text := a.pal.muted
	bg := s.RGBA(0, 0, 0, 0)
	if on {
		text = a.pal.accent
		bg = a.pal.accentSoft
	}
	b := motionButton().Style(s.Width(petToolbarButtonWidth("实时")+3), s.Height(38), s.Radius(8), s.Padding(8, 6), s.Background(bg), s.BorderWidth(1), s.BorderColor(s.RGBA(0, 0, 0, 0)), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(a.pal.hover))).Children(func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			a.petLiveDot(on)
			ui.Text("实时").Style(s.FontSize(11.5), s.TextColor(text), s.NoWrap(true))
		})
	})
	b.OnClick(func() {
		a.setPetsLive(!on)
	})
	// 脉冲和圆点换色都要连续重画：开启态一直跑，关闭后 0.2s 内还要把颜色过渡画完。
	if on || time.Since(a.liveDotAt) < 250*time.Millisecond {
		c.After(16*time.Millisecond, func() {
			if a.petsState.live || time.Since(a.liveDotAt) < 250*time.Millisecond {
				a.invalidate()
			}
		})
	}
}

// petLiveDot 画 7px 状态点；开启时外加一圈从 0 扩到 6px 再淡出的脉冲光晕，
// 对应 .live-dot 上的 box-shadow 动画与 @keyframes live-pulse（2s ease-out）。
func (a *nativeApp) petLiveDot(on bool) {
	// 光晕最大到圆点外 6px，盒子要留到 19 才不会被裁。
	const box = 19
	ui.Box().Style(s.Width(box), s.Height(box), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		if on {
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
		p.Fill(ui.Rect{X: cx - 3.5, Y: cy - 3.5, W: 7, H: 7}, a.liveDotColor(on), 3.5)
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
	// 详情卡的默认展开状态只由「仓库选项 → 保存」写入；这里不能顺带把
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
	if a.liveStop != nil || a.win == nil || !a.petsState.live {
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
	if !a.petsState.live {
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
	pets, err := loadNativePets(path)
	a.pets, a.petsErr = pets, err
	a.petSourcePath = path
	if info, statErr := os.Stat(path); statErr == nil {
		a.petSourceUpdated = info.ModTime().Format("2006-01-02 15:04")
	}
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
	Index int
	Name  string
	Count int
	Limit int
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
			out = append(out, petBoxInfo{Index: box.Index, Name: name, Limit: limit})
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
		for i := range out {
			for _, pet := range a.pets.Pets {
				if fallback(pet.BoxName, "未分小屋") == out[i].Name {
					out[i].Count++
				}
			}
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

func (a *nativeApp) petHouseNav() {
	boxes := a.petBoxes()
	if len(boxes) == 0 {
		return
	}
	index := -1
	for i, name := range boxes {
		if name == a.petsState.box {
			index = i
			break
		}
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
	ui.Row().Style(s.Width(s.Fill), s.Height(40), s.Align(s.Center)).Children(func() {
		a.petHouseButton("‹", !canSwitch, func() {
			if len(boxes) > 0 {
				prev := len(boxes) - 1
				if index >= 0 {
					prev = (index - 1 + len(boxes)) % len(boxes)
				}
				a.petsState.box = boxes[prev]
				a.petsState.selected = ""
				a.playPetHouseSwap(-1)
				a.scrollState("page:pets").ScrollTo(0, 0)
				a.invalidate()
			}
		})
		ui.Box().Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Align(s.Center), s.Gap(1)).Children(func() {
				ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold))
				ui.Text(position).Style(s.FontSize(10.5), s.TextColor(a.pal.muted))
			})
		})
		a.petHouseButton("›", !canSwitch, func() {
			if len(boxes) > 0 {
				next := 0
				if index >= 0 {
					next = (index + 1) % len(boxes)
				}
				a.petsState.box = boxes[next]
				a.petsState.selected = ""
				a.playPetHouseSwap(1)
				a.scrollState("page:pets").ScrollTo(0, 0)
				a.invalidate()
			}
		})
	})
}

func (a *nativeApp) petsContent(pets []nativePet, detailMaxHeight float32) {
	c := ui.Current()
	var selected *nativePet
	for i := range pets {
		if pets[i].GUID == a.petsState.selected {
			selected = &pets[i]
			break
		}
	}
	width := c.Size().Get().Width
	const detailW float32 = 282
	const gap float32 = 16
	showDetail := a.petsState.detailOpen && selected != nil
	available := width - 72
	if showDetail {
		available -= detailW + gap
	}
	if available < 300 {
		available = 300
	}
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(gap), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				a.petHouseNav()
				a.petHouseGrid(available)
			})
			if showDetail {
				a.petsSidePane(selected, detailMaxHeight)
			}
		})
	})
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

func (a *nativeApp) petHouseGrid(available float32) {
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
	).Children(func() {
		a.petsGrid(a.filteredPets(), available)
	})
}

func (a *nativeApp) petsGrid(pets []nativePet, available float32) {
	if len(pets) == 0 {
		ui.Column().Style(s.Width(s.Fill), s.Padding(24, 0), s.Gap(6)).Children(func() {
			ui.Text("—").Style(s.FontSize(24), s.TextColor(a.pal.muted))
			ui.Text("没有匹配的奇波。").Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		})
		return
	}
	cols := int((available + petCardGap) / (petCardMinWidth + petCardGap))
	if cols < 1 {
		cols = 1
	}
	cardWidth := (available - float32(cols-1)*petCardGap) / float32(cols)
	a.petsState.collection.topInset = 12
	a.petsState.collection.render(len(pets), petCardGap, petCardMinWidth, cardWidth, petCardHeight, available, cols, func(i int) {
		a.petCard(&pets[i], cardWidth, petCardHeight)
	}, func(i int) {
		a.petListRow(&pets[i])
	})
}

func (a *nativeApp) petsSidePane(selected *nativePet, maxHeight float32) {
	detailKey := "pets-detail:empty"
	if selected != nil {
		detailKey = "pets-detail:" + selected.GUID
	}
	ui.Column().Style(s.Width(282), s.MaxHeight(maxHeight), s.Position(s.Sticky), s.Top(12), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(20), s.Overflow(s.Clip), s.Padding(14), a.petDetailEnterStyle()).Label("pets-detail-panel").Children(func() {
		if selected == nil {
			ui.Text("奇波详情").Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
			ui.Text("选择一只奇波").Style(s.FontSize(20), s.FontWeight(s.Bold))
			ui.Text("点左侧卡片查看个体资料。").Style(s.FontSize(12), s.TextColor(a.pal.muted))
			return
		}
		ui.ScrollView().TrackScroll(a.scrollState(detailKey)).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(0)).Children(func() {
				a.petDetailPane(selected)
			})
		})
	})
}

const (
	petCardMinWidth float32 = 146
	petCardGap      float32 = 10
	petCardHeight   float32 = 183
)

func (a *nativeApp) petCard(pet *nativePet, width, height float32) {
	selected := a.petsState.selected == pet.GUID
	border := a.pal.line
	bg := a.pal.paper
	if selected {
		border = a.pal.accent
		bg = a.pal.accentSoft
	}
	b := ui.ButtonBase().Style(s.Width(width), s.Height(height), s.Radius(14), s.Background(bg), s.BorderWidth(1), s.BorderColor(border), s.Padding(10), s.Align(s.Stretch), s.Justify(s.Start), s.Hover(s.BorderColor(a.pal.muted))).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(82)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(82), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					a.petArtElement(pet, 74, selected)
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Text(pet.Name).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.MaxLines(1))
				if pet.IsLock {
					ui.Icon(iconLock).Style(s.Width(13), s.Height(13), s.TextColor(a.pal.muted))
				}
			})
			item := a.catalogItemByID(fmt.Sprint(pet.PetID))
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
				ui.Text(grade).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.petGradeColor(pet.GradeRank)))
				ui.Text(a.fmtCount(pet.Grade)).Style(s.FontSize(12), s.FontWeight(s.Bold))
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center), s.Padding(0), s.Overflow(s.Clip)).Children(func() {
				if pet.Rank > 0 {
					a.petFlagBadge(fmt.Sprintf("%d阶", pet.Rank), false)
				}
				for _, flag := range petFlags(pet) {
					a.petFlagBadge(flag, flag == "星彩")
				}
			})
		})
	})
	b.OnClick(func() {
		changed := a.petsState.detailOpen && a.petsState.selected != pet.GUID
		a.petsState.selected = pet.GUID
		if changed {
			a.playPetDetailEnter(0, 6, 0.75)
		}
		a.invalidate()
	})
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
	color := a.pal.muted
	bg := a.pal.surface
	switch element {
	case "火":
		color, bg = s.Hex("#b85c43"), s.Hex("#fbefe9")
	case "风":
		color, bg = s.Hex("#3f7d5a"), s.Hex("#eef7f1")
	case "地":
		color, bg = s.Hex("#8a6a3b"), s.Hex("#f7f1e8")
	case "木":
		color, bg = s.Hex("#4b7d3f"), s.Hex("#eef7ea")
	case "冰":
		color, bg = s.Hex("#4a7fa8"), s.Hex("#eef5fb")
	case "水":
		color, bg = s.Hex("#3f6fa8"), s.Hex("#edf3fb")
	case "雷":
		color, bg = s.Hex("#8a6aa8"), s.Hex("#f5eefb")
	case "光":
		color, bg = s.Hex("#9a7a2e"), s.Hex("#fbf5e6")
	case "暗":
		color, bg = s.Hex("#5a5570"), s.Hex("#f0eef5")
	}
	ui.Box().Style(s.Height(22), s.MinWidth(22), s.AlignSelf(s.Start), s.Padding(0, 5), s.Radius(6), s.Background(bg), s.Align(s.Center), s.Justify(s.Center)).Label("pet-element-badge").Children(func() {
		ui.Text(element).Style(s.FontSize(11), s.NoWrap(true), s.TextColor(color))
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

func (a *nativeApp) petListRow(pet *nativePet) {
	selected := a.petsState.selected == pet.GUID
	bg := a.pal.paper
	if selected {
		bg = a.pal.accentSoft
	}
	b := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(64), s.Radius(10), s.Background(bg), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Padding(8, 10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			a.image(a.petArt(pet, 0), 44, 44, nativeInitial(pet.Name))
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text(pet.Name).Style(s.FontSize(13), s.FontWeight(s.Bold), s.Ellipsis(pet.Name))
				ui.Textf("Lv.%d · %s · 总评 %s", pet.Lv, fallback(pet.BoxName, "未分小屋"), a.fmtCount(pet.Grade)).Style(s.FontSize(10.5), s.TextColor(a.pal.muted))
			})
			ui.Text(petGradeLetter(pet.GradeRank)).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.petGradeColor(pet.GradeRank)))
		})
	})
	b.OnClick(func() {
		changed := a.petsState.detailOpen && a.petsState.selected != pet.GUID
		a.petsState.selected = pet.GUID
		if changed {
			a.playPetDetailEnter(0, 6, 0.75)
		}
		a.invalidate()
	})
}

func (a *nativeApp) petDetailPane(pet *nativePet) {
	item := a.catalogItemByID(fmt.Sprint(pet.PetID))
	number := fmt.Sprint(pet.PetID)
	element := ""
	if item != nil {
		if item.Number != "" {
			number = item.Number
		}
		if values := item.Facets["元素"]; len(values) > 0 {
			element = values[0]
		}
	}

	ui.Box().Style(s.Width(s.Fill), s.Height(138), s.Padding(13), s.Background(a.petElementTint(element)), s.Radius(11)).Label("pet-hero").Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text("No. "+number).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(a.pal.muted))
				ui.Text(pet.Name).Style(s.FontSize(19), s.FontWeight(s.Bold), s.Ellipsis(pet.Name))
				ui.Text(petRoleText(item)).Style(s.FontSize(12), s.TextColor(a.pal.muted))
				if element != "" {
					a.petElementBadge(element)
				}
			})
			ui.Box().Style(s.Width(92)).Children(func() {
				a.petArtElement(pet, 92, true)
			})
		})
	})

	tier, tierLabel, reasons := a.petRelease(*pet)
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Margin(2, 0, 0, 0)).Children(func() {
		ui.Text("放生评估").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
		a.petBadge("● "+tierLabel, false)
	})
	ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Height(26), s.Margin(2, 0, 0, 0)).Children(func() {
		ui.Row().Style(s.Gap(5)).Children(func() {
			for _, reason := range reasons {
				a.petReasonBadge(reason)
			}
			if len(reasons) == 0 {
				a.petReasonBadge("暂无判定")
			}
		})
	})
	if tier != "" {
		listed := false
		for _, id := range a.releaseConfig.WhitelistSpeciesIDs {
			if id == pet.PetID {
				listed = true
				break
			}
		}
		label := "本物种加入保护白名单"
		if listed {
			label = "本物种已在保护白名单"
		}
		b := motionButton().Style(s.Width(s.Fill), s.Height(34), s.Margin(7, 0, 0, 0), s.Radius(8), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text(label).Style(s.FontSize(11.5), s.TextColor(a.pal.ink))
		})
		if !listed {
			b.OnClick(func() {
				a.addSpeciesToWhitelist(pet.PetID)
				a.invalidate()
			})
		}
	}

	a.petPlainSectionTitle("个体资料")
	rows := []detailRow{
		{Label: "等级", Value: fmt.Sprintf("%d / 70", pet.Lv)},
		{Label: "总评", Value: fmt.Sprintf("%s · %s", petGradeLetter(pet.GradeRank), a.fmtCount(pet.Grade))},
		{Label: "突破阶段", Value: map[bool]string{true: fmt.Sprintf("%d 阶", pet.Rank), false: "未突破"}[pet.Rank > 0]},
		{Label: "天资皇冠", Value: petCrownName(pet.PetTalentID)},
		{Label: "小屋", Value: fallback(pet.BoxName, "未放入小屋")},
		{Label: "槽位", Value: fmt.Sprintf("%d 号位", pet.BoxSlot)},
		{Label: "锁定", Value: map[bool]string{true: "已锁定", false: "否"}[pet.IsLock]},
		{Label: "好感度", Value: fmt.Sprintf("Lv.%d · 经验 %s", pet.FavorLV, a.fmtCount(pet.FavorVal))},
		{Label: "出战角色", Value: a.petHeroName(pet)},
		{Label: "捕获星结卡", Value: a.petCatchName(pet.CatchItem)},
		{Label: "骑乘速度", Value: map[bool]string{true: a.fmtCount(pet.MountSpeed), false: "不可骑乘"}[pet.MountSpeed > 0]},
	}
	a.petInfoGrid(rows)

	a.petSectionTitle(fmt.Sprintf("技能（%d）", len(a.petActiveSkills(pet))), "", "skills")
	if a.petsState.sections["skills"] {
		for _, skill := range a.petActiveSkills(pet) {
			info := a.petSkillInfo(skill.SkillID)
			a.petSkillRow(info.Name, petElementName(info.Element), skill.SkillLV)
		}
		if len(a.petActiveSkills(pet)) == 0 {
			ui.Text("暂无技能").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Padding(4, 0))
		}
	}

	a.petSectionTitle("六维面板", "", "six")
	if a.petsState.sections["six"] {
		for _, row := range a.petSixRows(pet) {
			a.petKeyValueRow(row.Label, row.Value)
		}
	}

	a.petSectionTitle("词条", "", "genes")
	if a.petsState.sections["genes"] {
		if len(pet.Genes) == 0 {
			ui.Text("暂无词条").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Padding(4, 0))
		}
		for _, gene := range pet.Genes {
			name := a.petGeneName(gene.GeneID)
			a.petKeyValueRow(name, fmt.Sprintf("Lv.%d", gene.GeneLV))
		}
	}

	a.petSectionTitle("天赋", "", "talents")
	if a.petsState.sections["talents"] {
		if len(pet.TalentIDs) == 0 {
			ui.Text("暂无天赋").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Padding(4, 0))
		}
		for _, id := range pet.TalentIDs {
			talent := a.petTalent(id)
			ui.Column().Style(s.Width(s.Fill), s.Padding(3, 0), s.Gap(2)).Children(func() {
				ui.Textf("%s Lv.%d", fallback(talent.Name, fmt.Sprintf("天赋 #%d", id)), talent.Level).Style(s.FontSize(11), s.FontWeight(s.Bold))
				if talent.Desc != "" {
					ui.Text(talent.Desc).Style(s.FontSize(10), s.TextColor(a.pal.muted), s.LineHeight(1.45))
				}
			})
		}
	}

	a.petSectionTitle("家园工种", "", "labor")
	if a.petsState.sections["labor"] {
		if len(pet.Labor) == 0 {
			ui.Text("暂无家园工种").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Padding(4, 0))
		}
		for _, labor := range pet.Labor {
			a.petKeyValueRow(a.petLaborName(labor.LaborID), fmt.Sprintf("Lv.%d", labor.LaborGrade))
		}
	}

	a.petSectionTitle("进化路线", "", "evolution")
	if a.petsState.sections["evolution"] {
		ui.Text("本地图鉴暂无进化链数据").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Padding(4, 0))
	}

	a.petSectionTitle("图鉴资料", "", "species")
	if a.petsState.sections["species"] {
		item := a.catalogItemByID(fmt.Sprint(pet.PetID))
		if item == nil {
			ui.Text("暂无图鉴资料").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Padding(4, 0))
			return
		}
		for _, key := range []string{"元素", "阶段", "种族", "体型", "奇波类型", "骑乘类型", "捕捉地图", "牧场产物"} {
			if values := item.Facets[key]; len(values) > 0 {
				a.petKeyValueRow(key, nativeJoin(values, " · "))
			}
		}
	}
}

func (a *nativeApp) petPlainSectionTitle(title string) {
	ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.accent), s.Margin(6, 0, 4, 0))
}

func (a *nativeApp) petSectionTitle(title, note, key string) {
	open := a.petsState.sections[key]
	b := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(28), s.Margin(14, 0, 0, 0), s.Padding(9, 0, 0, 0), s.BorderColor(a.pal.line), s.BorderWidth(1, 0, 0, 0)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.accent), s.Grow(1))
			if note != "" {
				ui.Text(note).Style(s.FontSize(10), s.TextColor(a.pal.muted))
			}
			chevron := "⌄"
			if open {
				chevron = "⌃"
			}
			ui.Text(chevron).Style(s.FontSize(13), s.TextColor(a.pal.muted))
		})
	})
	b.OnClick(func() {
		a.petsState.sections[key] = !open
		a.invalidate()
	})
}

func (a *nativeApp) petInfoGrid(rows []detailRow) {
	for i := 0; i < len(rows); i += 2 {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			a.petInfoCell(rows[i])
			if i+1 < len(rows) {
				a.petInfoCell(rows[i+1])
			} else {
				ui.Box().Style(s.Grow(1))
			}
		})
	}
}

func (a *nativeApp) petInfoCell(row detailRow) {
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1), s.Padding(1, 0), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Text(row.Label).Style(s.FontSize(11), s.LineHeight(1.15), s.TextColor(a.pal.muted))
		ui.Text(fallback(row.Value, "—")).Style(s.FontSize(13), s.LineHeight(1.15), s.MaxLines(1))
	})
}

func (a *nativeApp) petKeyValueRow(label, value string) {
	ui.Row().Style(s.Width(s.Fill), s.Padding(3, 0)).Children(func() {
		ui.Text(label).Style(s.FontSize(10.5), s.Grow(1), s.Ellipsis(label))
		ui.Text(value).Style(s.FontSize(10.5), s.TextColor(a.pal.muted))
	})
}

func (a *nativeApp) petSkillRow(name, element string, level int) {
	ui.Row().Style(s.Width(s.Fill), s.Height(24), s.Padding(1, 0), s.Gap(7), s.Align(s.Center)).Children(func() {
		ui.Text(name).Style(s.FontSize(12), s.Grow(1), s.MaxLines(1))
		if element != "" {
			a.petElementBadge(element)
		}
		ui.Textf("Lv.%d", level).Style(s.FontSize(11), s.TextColor(a.pal.muted))
	})
}

func (a *nativeApp) petActiveSkills(pet *nativePet) []nativePetSkill {
	out := make([]nativePetSkill, 0, len(pet.Skill))
	for _, skill := range pet.Skill {
		switch skill.Slot {
		case 1, 2, 101, 206, 601:
			out = append(out, skill)
		}
	}
	if len(out) == 0 {
		out = append(out, pet.Skill...)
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

func (a *nativeApp) petSixRows(pet *nativePet) []detailRow {
	rows := []detailRow{}
	seen := map[string]bool{}
	for _, item := range pet.Comprehension {
		name := fmt.Sprintf("属性 #%d", item.AttrID)
		if a.pets != nil {
			if label := a.pets.SixDimNames[fmt.Sprint(item.AttrID)]; label != "" {
				name = label
			}
		}
		seen[fmt.Sprint(item.AttrID)] = true
		rows = append(rows, detailRow{Label: name, Value: fmt.Sprintf("%s · Lv.%d", petSixGrade(item.Level), item.Level)})
	}
	for attr, value := range pet.Panel {
		if seen[attr] || value == 0 {
			continue
		}
		name := fmt.Sprintf("属性 #%s", attr)
		if a.pets != nil {
			if label := a.pets.SixDimNames[attr]; label != "" {
				name = label
			}
		}
		rows = append(rows, detailRow{Label: name, Value: fmt.Sprintf("面板 %s", a.fmtCount(value))})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Label < rows[j].Label })
	return rows
}

func (a *nativeApp) petTalent(id int64) nativePetTalent {
	if a.pets != nil {
		if talent, ok := a.pets.HomeTalents[fmt.Sprint(id)]; ok {
			return talent
		}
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
func (a *nativeApp) petRelease(pet nativePet) (string, string, []string) {
	verdict, ok := a.releaseVerdicts[pet.GUID]
	if !ok {
		return "", "", nil
	}
	texts := make([]string, 0, len(verdict.Reasons))
	for _, reason := range verdict.Reasons {
		texts = append(texts, reason.Text)
	}
	return verdict.Tier, verdict.Label, texts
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
