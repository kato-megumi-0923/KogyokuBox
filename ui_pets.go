package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *nativeApp) filteredPets() []nativePet {
	if a.pets == nil {
		return nil
	}
	query := strings.ToLower(strings.TrimSpace(a.petsState.query))
	out := make([]nativePet, 0, len(a.pets.Pets))
	for _, pet := range a.pets.Pets {
		if query != "" &&
			!strings.Contains(strings.ToLower(pet.Name), query) &&
			!strings.Contains(fmt.Sprint(pet.PetID), query) {
			continue
		}
		if !a.petMatchesFilter(pet) {
			continue
		}
		out = append(out, pet)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Grade != out[j].Grade {
			return out[i].Grade > out[j].Grade
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func (a *nativeApp) petMatchesFilter(pet nativePet) bool {
	filter := a.petsState.filter
	if len(filter.Values["小屋"]) > 0 && !filter.has("小屋", fallback(pet.BoxName, "未分小屋")) {
		return false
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
	return true
}

func (a *nativeApp) petFilterGroups() []filterGroup {
	if a.pets == nil {
		return nil
	}
	elementCounts := map[string]int{}
	boxCounts := map[string]int{}
	gradeCounts := map[string]int{}
	locked, unlocked := 0, 0
	for _, pet := range a.pets.Pets {
		boxCounts[fallback(pet.BoxName, "未分小屋")]++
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
	boxOptions := make([]filterOption, 0, len(boxCounts))
	for value, count := range boxCounts {
		boxOptions = append(boxOptions, filterOption{Value: value, Label: value, Count: count})
	}
	gradeOptions := make([]filterOption, 0, len(gradeCounts))
	for value, count := range gradeCounts {
		gradeOptions = append(gradeOptions, filterOption{
			Value: value,
			Label: gradeRankText(atoiSafe(value)),
			Count: count,
		})
	}
	return []filterGroup{
		{Key: "元素", Label: "元素", Options: elementOptions},
		{Key: "小屋", Label: "小屋", Options: boxOptions},
		{Key: "评级", Label: "评级", Options: gradeOptions, Single: true},
		{Key: "状态", Label: "状态", Options: []filterOption{
			{Value: "locked", Label: "已锁定", Count: locked},
			{Value: "unlocked", Label: "未锁定", Count: unlocked},
		}, Single: true},
	}
}

func (a *nativeApp) petsPage(c *ui.Context) {
	ui.Column(c).Fill().Padding(14, 36, 22, 36).Gap(12).Children(func() {
		a.petsHeader(c)
		a.petsSummary(c)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Tabs(c, &a.petsState.tab, "仓库", "星结补漏").Width(190)
			ui.Box(c).Grow(1)
			ui.Tabs(c, &a.petsState.collection.mode, "卡片", "列表").Width(132)
			ui.SearchField(c, &a.petsState.query).Width(250).Placeholder("搜索名称、编号")
		})
		if a.pets == nil {
			a.notice(c, "奇波数据没有载入。"+a.errorSuffix(a.petsErr))
			return
		}
		if a.petsState.tab == 1 {
			a.starPage(c)
			return
		}
		a.petsWarehouse(c)
	})
}

func (a *nativeApp) petsWarehouse(c *ui.Context) {
	pets := a.filteredPets()
	if len(pets) == 0 {
		ui.Row(c).Grow(1).MinHeight(0).Gap(18).Padding(0, 0, 0, 0).Clip().Children(func() {
			ui.Box(c).Grow(1).MinWidth(0).MinHeight(0).Clip().Children(func() {
				a.emptyState(c, "没有匹配的奇波。")
			})
			a.petsSidePane(c, pets, detailModel{
				Kicker: "奇波详情",
				Sections: []detailSection{
					{Title: "筛选结果为空", Body: "换一个关键词，或清除上方筛选条件。"},
				},
			})
		})
		return
	}
	visible := false
	for _, pet := range pets {
		if pet.GUID == a.petsState.selected {
			visible = true
			break
		}
	}
	if !visible {
		a.petsState.selected = pets[0].GUID
	}
	model := detailModel{Kicker: "奇波详情", Sections: []detailSection{{Title: "选择一只奇波", Body: "点左侧卡片或列表行查看详情。"}}}
	for i := range pets {
		if pets[i].GUID == a.petsState.selected {
			model = a.petDetailModel(&pets[i])
			break
		}
	}
	width, _ := c.Size()
	available := width - 36 - 36 - 360 - 18
	if available < 260 {
		available = 260
	}
	ui.Row(c).Grow(1).MinHeight(0).Gap(18).Padding(0, 0, 0, 0).Clip().Children(func() {
		ui.Box(c).Grow(1).MinWidth(0).MinHeight(0).Clip().Children(func() {
			a.petsState.collection.render(c, len(pets), 246, 116, available, func(i int) {
				a.petCard(c, &pets[i])
			}, func(i int) {
				a.petListRow(c, &pets[i])
			})
		})
		a.petsSidePane(c, pets, model)
	})
}

func (a *nativeApp) petsSidePane(c *ui.Context, pets []nativePet, model detailModel) {
	ui.Column(c).Width(360).FillHeight().Gap(10).Children(func() {
		a.filterBar(c, a.petFilterGroups(), &a.petsState.filter)
		a.filterTray(c, a.petFilterGroups(), &a.petsState.filter)
		ui.Box(c).Grow(1).MinHeight(0).Clip().Children(func() {
			a.detailPane(c, 360, model)
		})
	})
}

func (a *nativeApp) petsHeader(c *ui.Context) {
	ui.Column(c).Gap(2).Children(func() {
		ui.Text(c, "我的奇波").FontSize(30).Bold().LineHeight(1.15)
		sub := "读自本地导出的奇波数据"
		if a.pets != nil {
			sub = fmt.Sprintf("共 %d 只 · %d 个物种 · %d 个小屋", a.pets.TotalPets, a.pets.UniqueSpecies, a.pets.BoxCount)
		}
		ui.Text(c, sub).FontSize(13).TextColor(a.pal.muted)
	})
}

func (a *nativeApp) petsSummary(c *ui.Context) {
	if a.pets == nil {
		return
	}
	locked := 0
	for _, pet := range a.pets.Pets {
		if pet.IsLock {
			locked++
		}
	}
	ui.Row(c).FillWidth().Gap(10).Children(func() {
		a.statCard(c, "个体", fmt.Sprint(a.pets.TotalPets), "只")
		a.statCard(c, "物种", fmt.Sprint(a.pets.UniqueSpecies), "种")
		a.statCard(c, "小屋", fmt.Sprint(a.pets.BoxCount), "间")
		a.statCard(c, "图鉴", fmt.Sprint(a.pets.PetCatalogCount), "只")
		a.statCard(c, "锁定", fmt.Sprint(locked), "只")
	})
}

func (a *nativeApp) petCard(c *ui.Context, pet *nativePet) {
	selected := a.petsState.selected == pet.GUID
	border := a.pal.line
	if selected {
		border = a.pal.accent
	}
	b := ui.ButtonBase(c).FillWidth().Height(116).Radius(14).Background(a.pal.paper).
		Border(1, border).Padding(0).AlignItems(ui.Stretch).Justify(ui.Start).Children(func() {
		ui.Row(c).Padding(11).Gap(11).AlignItems(ui.Start).Children(func() {
			a.image(c, a.petArt(pet.PetID), 58, 58, nativeInitial(pet.Name))
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Row(c).FillWidth().Children(func() {
					ui.Text(c, pet.Name).FontSize(14).Bold().Ellipsis(pet.Name)
					ui.Box(c).Grow(1)
					ui.Text(c, "Lv."+fmt.Sprint(pet.Lv)).FontSize(11).TextColor(a.pal.muted).Margin(6, 0, 0, 0)
				})
				ui.Text(c, fmt.Sprintf("总评 %s · %s", nativeFloat(pet.Grade), gradeRankText(pet.GradeRank))).
					FontSize(11).TextColor(a.pal.muted)
				ui.Text(c, fmt.Sprintf("%s · 好感 %d", fallback(pet.BoxName, "未分小屋"), pet.FavorLV)).
					FontSize(10).TextColor(a.pal.muted).Ellipsis(pet.BoxName)
				if pet.IsLock {
					a.tag(c, "已锁定", true)
				}
			})
		})
	})
	if b.Hovered() && !selected {
		b.BorderColor(a.pal.muted)
	}
	if b.Clicked() {
		a.petsState.selected = pet.GUID
	}
}

func (a *nativeApp) petListRow(c *ui.Context, pet *nativePet) {
	selected := a.petsState.selected == pet.GUID
	border := a.pal.line
	if selected {
		border = a.pal.accent
	}
	b := ui.ButtonBase(c).FillWidth().Height(74).Radius(12).Background(a.pal.paper).
		Border(1, border).Padding(0, 11).Children(func() {
		ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
			a.image(c, a.petArt(pet.PetID), 46, 46, nativeInitial(pet.Name))
			ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
				ui.Row(c).FillWidth().Children(func() {
					ui.Text(c, pet.Name).FontSize(14).Bold().Grow(1).Ellipsis(pet.Name)
					ui.Text(c, "Lv."+fmt.Sprint(pet.Lv)).FontSize(11).TextColor(a.pal.muted)
				})
				ui.Text(c, fmt.Sprintf("总评 %s · %s · %s", nativeFloat(pet.Grade), gradeRankText(pet.GradeRank), fallback(pet.BoxName, "未分小屋"))).
					FontSize(11).TextColor(a.pal.muted).Ellipsis(pet.BoxName)
			})
			if pet.IsLock {
				a.tag(c, "已锁定", true)
			}
		})
	})
	if b.Hovered() && !selected {
		b.BorderColor(a.pal.muted)
	}
	if b.Clicked() {
		a.petsState.selected = pet.GUID
	}
}

func (a *nativeApp) petDetailPane(c *ui.Context, pets []nativePet) {
	var selected *nativePet
	for i := range pets {
		if pets[i].GUID == a.petsState.selected {
			selected = &pets[i]
			break
		}
	}
	if selected == nil {
		a.detailPane(c, 360, detailModel{Kicker: "奇波详情"})
		return
	}
	a.detailPane(c, 360, a.petDetailModel(selected))
}

func (a *nativeApp) petDetailModel(pet *nativePet) detailModel {
	item := a.catalogItemByID(fmt.Sprint(pet.PetID))
	tags := []string{}
	subtitle := "本地奇波数据"
	if item != nil {
		if item.Number != "" {
			subtitle = "图鉴编号 " + item.Number
		}
		for _, key := range []string{"元素", "阶段"} {
			for _, value := range item.Facets[key] {
				tags = append(tags, value)
				break
			}
		}
	}
	if pet.IsLock {
		tags = append(tags, "已锁定")
	}
	stats := []detailStat{
		{Label: "等级", Value: fmt.Sprintf("Lv.%d", pet.Lv)},
		{Label: "总评", Value: nativeFloat(pet.Grade)},
		{Label: "评级", Value: gradeRankText(pet.GradeRank)},
		{Label: "好感", Value: fmt.Sprintf("%d", pet.FavorLV)},
	}
	sections := []detailSection{
		{
			Title: "基础信息",
			Rows: []detailRow{
				{Label: "所在小屋", Value: fallback(pet.BoxName, "未分小屋")},
				{Label: "奇波编号", Value: fmt.Sprint(pet.PetID)},
				{Label: "移动速度", Value: nativeFloat(pet.Speed)},
				{Label: "骑乘速度", Value: nativeFloat(pet.MountSpeed)},
				{Label: "锁定状态", Value: map[bool]string{true: "已锁定", false: "未锁定"}[pet.IsLock]},
			},
		},
	}
	if item != nil && len(item.Facets) > 0 {
		rows := []detailRow{}
		for _, key := range []string{"元素", "阶段", "种族", "体型", "家园工种", "战斗定位"} {
			if values := item.Facets[key]; len(values) > 0 {
				rows = append(rows, detailRow{Label: key, Value: strings.Join(values, "、")})
			}
		}
		if len(rows) > 0 {
			sections = append(sections, detailSection{Title: "图鉴属性", Rows: rows})
		}
	}
	return detailModel{
		Kicker:   "奇波详情",
		Title:    pet.Name,
		Subtitle: subtitle,
		Art:      a.petArt(pet.PetID),
		Fallback: nativeInitial(pet.Name),
		Tags:     tags,
		Stats:    stats,
		Sections: sections,
	}
}

func (a *nativeApp) starPage(c *ui.Context) {
	rows := []nativePetCatalog{}
	for _, entry := range a.pets.PetCatalog {
		if !entry.StarSoulDone {
			rows = append(rows, entry)
		}
	}
	if len(rows) == 0 {
		a.emptyState(c, "星结补漏没有待补条目。")
		return
	}
	ui.Column(c).Grow(1).Gap(6).Children(func() {
		ui.Text(c, fmt.Sprintf("待补 %d 个图鉴条目", len(rows))).FontSize(13).Bold()
		ui.List(c, &a.petsState.collection.list, len(rows), func(i int) {
			entry := rows[i]
			item := a.catalogItemByID(fmt.Sprint(entry.PetID))
			name := "奇波 " + fmt.Sprint(entry.PetID)
			if item != nil {
				name = item.Name
			}
			ui.Row(c).FillWidth().Height(48).Padding(8, 10).Gap(10).AlignItems(ui.Center).Children(func() {
				a.image(c, func() string {
					if item != nil {
						return nativeCatalogArtPath(*item)
					}
					return ""
				}(), 32, 32, nativeInitial(name))
				ui.Text(c, name).FontSize(13).Bold().Grow(1)
				ui.Text(c, fmt.Sprintf("剩余 %d", entry.StarSoulRemaining)).FontSize(11).TextColor(a.pal.muted)
				ui.Text(c, fmt.Sprintf("已获得 %d", entry.ObtainCount)).FontSize(11).TextColor(a.pal.muted)
			})
		}).Grow(1)
	})
}

func (a *nativeApp) petArt(petID int) string {
	if item := a.catalogItemByID(fmt.Sprint(petID)); item != nil {
		return nativeCatalogArtPath(*item)
	}
	return ""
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

func gradeRankText(rank int) string {
	if rank <= 0 {
		return "未评级"
	}
	return fmt.Sprintf("评级 %d", rank)
}

func atoiSafe(value string) int {
	var n int
	fmt.Sscan(value, &n)
	return n
}
