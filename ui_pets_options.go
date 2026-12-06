package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

// 仓库选项弹窗：按 WebView 版 web/index.html 的 settings 对话框 1:1 复刻。
// 尺寸取自 web/style.css：850 宽、min(76vh, 640) 高、面板内边距 18/20/14、
// 侧栏 172、内容区左 20 右 6。
const (
	petOptPanelW  float32 = 850
	petOptPanelH  float32 = 640
	petOptInnerW  float32 = 810
	petOptSidebar float32 = 172
	petOptContent float32 = 638
	petOptInner   float32 = 612
)

// petOptRow 是设置卡片里的一行；label 和 tip 一起参与搜索匹配（tip 相当于
// HTML 里的 title 属性）。
type petOptRow struct {
	label string
	tip   string
	build func(c *ui.Context, first bool)
}

func optMatch(query string, terms ...string) bool {
	if query == "" {
		return true
	}
	for _, term := range terms {
		if term != "" && strings.Contains(strings.ToLower(term), query) {
			return true
		}
	}
	return false
}

func optRowsVisible(rows []petOptRow, query string, force bool) []petOptRow {
	if force {
		return rows
	}
	out := make([]petOptRow, 0, len(rows))
	for _, row := range rows {
		if optMatch(query, row.label, row.tip) {
			out = append(out, row)
		}
	}
	return out
}

// petOptionsPage 画整个弹窗。
func (a *nativeApp) petOptionsPage(c *ui.Context, panel ui.Element) {
	st := &a.petsOptions
	panel.Width(petOptPanelW).Height(petOptPanelH).Padding(18, 20, 14, 20).
		Background(a.pal.paper).Radius(18).Clip().
		Shadow(0, 12, 36, 0, ui.RGBA(0, 0, 0, 0.32)).Children(func() {

		ui.Row(c).Width(petOptInnerW).Height(28).Margin(0, 0, 12, 0).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Text(c, "仓库选项").FontSize(20).Bold()
			closeBtn := ui.ButtonBase(c).Width(32).Height(32).Radius(16).
				Background(ui.RGBA(128, 128, 128, 0.11)).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, "×").FontSize(16).TextColor(a.pal.muted)
			})
			if closeBtn.Hovered() {
				closeBtn.Background(ui.RGBA(128, 128, 128, 0.18))
			}
			if closeBtn.Clicked() {
				st.open = false
			}
		})

		ui.Row(c).Width(petOptInnerW).Height(514).Children(func() {
			a.petOptionsSidebar(c)
			a.petOptionsContent(c)
		})

		a.petOptionsFooter(c)
	})
}

func (a *nativeApp) petOptionsSidebar(c *ui.Context) {
	st := &a.petsOptions
	ui.Column(c).Width(petOptSidebar).Height(514).Padding(3, 14, 3, 3).Gap(10).
		BorderWidth(0, 1, 0, 0).BorderColor(a.pal.line).Children(func() {

		ui.SearchField(c, &st.query).Width(155).Height(34).Radius(8).Padding(0, 10).
			Background(a.pal.surface).BorderWidth(0).FontSize(13).Placeholder("搜索仓库选项")

		ui.Column(c).Gap(3).Padding(3).Children(func() {
			for _, tab := range []struct{ key, label string }{
				{"detail", "详情卡片"},
				{"protection", "放生助手"},
				{"boxes", "免检小屋"},
				{"whitelist", "物种保护白名单"},
			} {
				key := tab.key
				active := st.query == "" && st.tab == key
				item := ui.ButtonBase(c).Width(145).Height(36).Padding(4, 10).Radius(8).
					AlignItems(ui.Center).Children(func() {
					text := ui.Text(c, tab.label).FontSize(13)
					if active {
						text.TextColor(a.pal.accent).Bold()
					} else {
						text.TextColor(a.pal.muted)
					}
				})
				switch {
				case active:
					item.Background(a.pal.accentSoft)
				case item.Hovered():
					item.Background(a.pal.surface)
				}
				if item.Clicked() {
					st.tab = key
					st.query = ""
				}
			}
		})
	})
}

func (a *nativeApp) petOptionsContent(c *ui.Context) {
	st := &a.petsOptions
	query := strings.ToLower(strings.TrimSpace(st.query))
	ui.Scroll(c).Width(petOptContent).Height(514).Padding(4, 6, 10, 20).Children(func() {
		ui.Column(c).Width(petOptInner).Children(func() {
			drawn := 0
			if query == "" {
				switch st.tab {
				case "detail":
					a.petOptionsDetailPage(c, query, true)
				case "protection":
					a.petOptionsProtectionPage(c, query, true)
				case "boxes":
					a.petOptionsBoxesPage(c, query, true)
				case "whitelist":
					a.petOptionsWhitelistPage(c, query, true)
				}
				return
			}
			// 搜索命中多页时按页顺序一起显示，页与页之间留 18。
			for _, page := range []func(*ui.Context, string, bool) bool{
				a.petOptionsDetailPage,
				a.petOptionsProtectionPage,
				a.petOptionsBoxesPage,
				a.petOptionsWhitelistPage,
			} {
				first := drawn == 0
				if page(c, query, first) {
					drawn++
				}
			}
		})
	})
}

func (a *nativeApp) petOptionsFooter(c *ui.Context) {
	ui.Row(c).Width(petOptInnerW).Height(46).Margin(8, 0, 0, 0).Padding(10, 0, 0, 0).
		BorderWidth(1, 0, 0, 0).BorderColor(a.pal.line).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {

		reset := ui.ButtonBase(c).Height(36).Padding(0, 7).Radius(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "恢复默认").FontSize(13).TextColor(a.pal.muted)
		})
		if reset.Hovered() {
			reset.Background(a.pal.hover)
		}
		if reset.Clicked() {
			a.petOptionsResetDraft()
		}

		save := ui.ButtonBase(c).Height(36).Padding(0, 15).Radius(8).
			Background(a.pal.accentFill).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			ui.Text(c, "保存设置").FontSize(13).Bold().TextColor(a.pal.paper)
		})
		if save.Hovered() {
			save.Background(a.pal.accent)
		}
		if save.Clicked() {
			a.petOptionsSave()
		}
	})
}

// optRowFrame 是设置卡片里一行的外框：左标签、右控件，行间一条分隔线。
func (a *nativeApp) optRowFrame(c *ui.Context, first bool, label string, control func()) {
	row := ui.Row(c).FillWidth().MinHeight(48).Padding(4, 2).Gap(10).
		AlignItems(ui.Center).Justify(ui.SpaceBetween)
	if !first {
		row.BorderWidth(1, 0, 0, 0).BorderColor(a.pal.line)
	}
	row.Children(func() {
		ui.Text(c, label).FontSize(13).TextColor(a.pal.ink)
		control()
	})
}

// optCard 画一张分组卡片；返回是否画了东西。
func (a *nativeApp) optCard(c *ui.Context, rows []petOptRow, query string, force bool, topMargin float32) bool {
	visible := optRowsVisible(rows, query, force)
	if len(visible) == 0 {
		return false
	}
	card := ui.Column(c).FillWidth().Padding(0, 12).Border(1, a.pal.line).Radius(14).
		Background(a.pal.surface)
	if topMargin > 0 {
		card.Margin(topMargin, 0, 0, 0)
	}
	card.Children(func() {
		for i, row := range visible {
			row.build(c, i == 0)
		}
	})
	return true
}

// optSwitch 是 44×26 的开关：轨道 13 圆角，滑钮 22，开态用 accentFill。
func (a *nativeApp) optSwitch(c *ui.Context, on *bool) {
	value := *on
	track := ui.ButtonBase(c).Width(44).Height(26).Radius(13).Shrink(0)
	if value {
		track.Background(a.pal.accentFill)
	} else {
		track.Background(ui.RGBA(120, 120, 128, 0.30))
	}
	justify := ui.Start
	if value {
		justify = ui.End
	}
	track.Children(func() {
		ui.Row(c).Fill().Padding(2).AlignItems(ui.Center).Justify(justify).Children(func() {
			ui.Box(c).Size(22, 22).Radius(11).Background(a.pal.paper).
				Shadow(0, 1.5, 4, 0, ui.RGBA(0, 0, 0, 0.28))
		})
	})
	if track.Clicked() {
		*on = !value
	}
}

// optSegmented 是两段式分段控件（展开 / 收起）。
func (a *nativeApp) optSegmented(c *ui.Context, labels []string, selected *int) {
	track := ui.Row(c).Height(30).Padding(3).Radius(15).Gap(0).Shrink(0).
		Background(ui.RGBA(0, 0, 0, 0.055))
	track.Children(func() {
		for i, label := range labels {
			index := i
			active := *selected == index
			seg := ui.ButtonBase(c).Height(24).Padding(4, 9).Radius(12).AlignItems(ui.Center).Justify(ui.Center)
			if active {
				seg.Background(a.pal.paper).Shadow(0, 1, 4, 0, ui.RGBA(0, 0, 0, 0.16))
			}
			seg.Children(func() {
				text := ui.Text(c, label).FontSize(12)
				if active {
					text.TextColor(a.pal.ink).Bold()
				} else {
					text.TextColor(a.pal.muted)
				}
			})
			if seg.Clicked() {
				*selected = index
			}
		}
	})
}

// optNumber 是右对齐的小数字框。
func (a *nativeApp) optNumber(c *ui.Context, text *string) {
	ui.TextInput(c, text).Width(74).Height(30).Padding(3, 6).Radius(8).
		Border(1, a.pal.line).Background(a.pal.paper).FontSize(13)
}

// optPageHeader 画页标题，后面的页在搜索模式下留 18 的上间距。
func (a *nativeApp) optPageHeader(c *ui.Context, title string, first bool) {
	head := ui.Text(c, title).FontSize(21).Bold()
	if first {
		head.Margin(0, 0, 14, 0)
	} else {
		head.Margin(18, 0, 14, 0)
	}
}

// optH4 是卡片上方的小标题。
func (a *nativeApp) optH4(c *ui.Context, title string) {
	ui.Text(c, title).FontSize(13).Bold().TextColor(a.pal.muted).Margin(16, 0, 8, 0)
}

func (a *nativeApp) petOptionsDetailPage(c *ui.Context, query string, first bool) bool {
	st := &a.petsOptions
	pageMatch := optMatch(query, "详情卡片")

	collapsed := st.config.DetailCollapsed
	baseRows := []petOptRow{{
		label: "卡片默认状态",
		tip:   "打开我的奇波时，默认展开或收起右侧详情卡片。",
		build: func(c *ui.Context, first bool) {
			a.optRowFrame(c, first, "卡片默认状态", func() {
				selected := 0
				if collapsed {
					selected = 1
				}
				a.optSegmented(c, []string{"展开", "收起"}, &selected)
				st.config.DetailCollapsed = selected == 1
			})
		},
	}}

	sectionRows := make([]petOptRow, 0, len(petDetailSectionDefs))
	for _, def := range petDetailSectionDefs {
		key := def.Key
		label := def.Label
		sectionRows = append(sectionRows, petOptRow{
			label: label,
			build: func(c *ui.Context, first bool) {
				a.optRowFrame(c, first, label, func() {
					on := st.config.DetailSections[key]
					a.optSwitch(c, &on)
					st.config.DetailSections[key] = on
				})
			},
		})
	}

	headingMatch := optMatch(query, "默认展开的区块")
	sectionsShown := len(optRowsVisible(sectionRows, query, pageMatch || headingMatch)) > 0
	if !pageMatch && len(optRowsVisible(baseRows, query, false)) == 0 && !sectionsShown {
		return false
	}

	a.optPageHeader(c, "详情卡片", first)
	a.optCard(c, baseRows, query, pageMatch, 0)
	if sectionsShown {
		if query == "" || pageMatch || headingMatch {
			a.optH4(c, "默认展开的区块")
		}
		a.optCard(c, sectionRows, query, pageMatch || headingMatch, 0)
	}
	return true
}

func (a *nativeApp) petOptionsProtectionPage(c *ui.Context, query string, first bool) bool {
	st := &a.petsOptions
	pageMatch := optMatch(query, "放生助手")
	cfg := &st.config

	numberRows := []petOptRow{
		{label: "总评保护门槛", tip: "总评达到此档位的个体获得保护。", build: func(c *ui.Context, first bool) {
			a.optRowFrame(c, first, "总评保护门槛", func() { a.optNumber(c, &st.gradeText) })
		}},
		{label: "工种保护前 N", tip: "按工种评分保护排名靠前的个体。", build: func(c *ui.Context, first bool) {
			a.optRowFrame(c, first, "工种保护前 N", func() { a.optNumber(c, &st.laborText) })
		}},
		{label: "对口天赋前 N", tip: "保护拥有对口家园天赋且排名靠前的个体。", build: func(c *ui.Context, first bool) {
			a.optRowFrame(c, first, "对口天赋前 N", func() { a.optNumber(c, &st.talentText) })
		}},
		{label: "坐骑移速系数（%）", tip: "达到此百分比的可骑乘奇波会获得保护。游戏面板上的骑乘速度是另一项数值。", build: func(c *ui.Context, first bool) {
			a.optRowFrame(c, first, "坐骑移速系数（%）", func() { a.optNumber(c, &st.speedText) })
		}},
	}
	switchRows := []petOptRow{
		{label: "御四家全进化链保护", tip: "保护御四家及其进化链上的所有个体。", build: func(c *ui.Context, first bool) {
			a.optRowFrame(c, first, "御四家全进化链保护", func() { a.optSwitch(c, &cfg.ProtectStarters) })
		}},
		{label: "SS/SSS 资质保护", tip: "保护达到 SS 或 SSS 资质的个体。", build: func(c *ui.Context, first bool) {
			a.optRowFrame(c, first, "SS/SSS 资质保护", func() { a.optSwitch(c, &cfg.ProtectSSDim) })
		}},
		{label: "双 S 资质保护", tip: "保护拥有两项 S 资质的个体。", build: func(c *ui.Context, first bool) {
			a.optRowFrame(c, first, "双 S 资质保护", func() { a.optSwitch(c, &cfg.ProtectDoubleS) })
		}},
		{label: "同种最快坐骑保护", tip: "保留同种可骑乘奇波中移速最快的个体。", build: func(c *ui.Context, first bool) {
			a.optRowFrame(c, first, "同种最快坐骑保护", func() { a.optSwitch(c, &cfg.ProtectFastestPerMount) })
		}},
		{label: "物种独苗保底", tip: "每个物种至少保留一只。", build: func(c *ui.Context, first bool) {
			a.optRowFrame(c, first, "物种独苗保底", func() { a.optSwitch(c, &cfg.KeepOnePerSpecies) })
		}},
	}

	summaryVisible := optMatch(query, "当前生效规则")
	if !pageMatch && len(optRowsVisible(numberRows, query, false)) == 0 &&
		len(optRowsVisible(switchRows, query, false)) == 0 && !summaryVisible {
		return false
	}

	a.optPageHeader(c, "放生助手", first)
	a.optCard(c, numberRows, query, pageMatch, 0)
	a.optCard(c, switchRows, query, pageMatch, 12)
	if summaryVisible {
		a.optSummaryCard(c, pageMatch)
	}
	return true
}

// optSummaryCard 是「当前生效规则」那一块：点一行展开摘要。
func (a *nativeApp) optSummaryCard(c *ui.Context, force bool) {
	st := &a.petsOptions
	ui.Column(c).FillWidth().Padding(0, 12).Border(1, a.pal.line).Radius(14).
		Background(a.pal.surface).Margin(12, 0, 0, 0).Children(func() {
		head := ui.ButtonBase(c).FillWidth().Padding(13, 0).Radius(12).AlignItems(ui.Center).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, "当前生效规则").FontSize(13).Grow(1)
				chevron := "⌄"
				if st.summaryOpen {
					chevron = "⌃"
				}
				ui.Text(c, chevron).FontSize(12).TextColor(a.pal.muted)
			})
		})
		if head.Clicked() {
			st.summaryOpen = !st.summaryOpen
		}
		if st.summaryOpen {
			rankNames := map[string]string{}
			if a.pets != nil {
				rankNames = a.pets.ComprehensionRank
			}
			ui.Text(c, releaseConfigSummary(st.config, rankNames)).FontSize(13).
				TextColor(a.pal.muted).Margin(2, 0, 8, 0).LineHeight(1.5)
		}
	})
}

func (a *nativeApp) petOptionsBoxesPage(c *ui.Context, query string, first bool) bool {
	st := &a.petsOptions
	pageMatch := optMatch(query, "免检小屋")
	boxes := a.petBoxNames()

	rows := make([]petOptRow, 0, len(boxes))
	for _, name := range boxes {
		box := name
		label := fmt.Sprintf("%s（%d 只）", box, a.petBoxCount(box))
		rows = append(rows, petOptRow{label: label, tip: "开启后，该小屋中的所有个体都会获得硬保护。", build: func(c *ui.Context, first bool) {
			a.optRowFrame(c, first, label, func() {
				on := st.exempt[box]
				a.optSwitch(c, &on)
				if on != st.exempt[box] {
					st.exempt[box] = on
					st.exemptReset = false
				}
			})
		}})
	}

	if len(rows) == 0 {
		if !pageMatch {
			return false
		}
		a.optPageHeader(c, "免检小屋", first)
		ui.Text(c, "载入仓库数据后即可设置免检小屋。").FontSize(13).TextColor(a.pal.muted).Margin(6, 0, 0, 0)
		return true
	}
	if !pageMatch && len(optRowsVisible(rows, query, false)) == 0 {
		return false
	}
	a.optPageHeader(c, "免检小屋", first)
	if !a.optCard(c, rows, query, pageMatch, 0) {
		return false
	}
	return true
}

func (a *nativeApp) petOptionsWhitelistPage(c *ui.Context, query string, first bool) bool {
	st := &a.petsOptions
	pageMatch := optMatch(query, "物种保护白名单", "添加保护物种", "物种名称或编号")
	if !pageMatch && query != "" {
		return false
	}

	a.optPageHeader(c, "物种保护白名单", first)
	ui.Column(c).FillWidth().Padding(0, 12).Border(1, a.pal.line).Radius(14).
		Background(a.pal.surface).Children(func() {

		a.optRowFrame(c, true, "添加保护物种", func() {
			ui.SearchField(c, &st.speciesQuery).Width(230).Height(32).Radius(8).Padding(0, 10).
				Background(a.pal.paper).FontSize(13).Placeholder("物种名称或编号")
		})

		if q := strings.ToLower(strings.TrimSpace(st.speciesQuery)); q != "" {
			matches := a.petSpeciesMatches(q)
			ui.Column(c).FillWidth().Gap(1).Padding(0, 2, 8, 2).Children(func() {
				if len(matches) == 0 {
					ui.Text(c, "没有匹配的物种").FontSize(12).TextColor(a.pal.muted).Padding(5, 8)
				}
				for _, item := range matches {
					id := item.id
					protected := st.whitelistHas(id)
					label := item.name
					note := item.number
					if protected {
						note = "已保护"
					} else if note != "" {
						note = "No. " + note
					}
					row := ui.ButtonBase(c).FillWidth().Height(32).Padding(7, 8).Radius(9).
						AlignItems(ui.Center).Children(func() {
						ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
							ui.Text(c, label).FontSize(13).Grow(1)
							ui.Text(c, note).FontSize(11).TextColor(a.pal.muted)
						})
					})
					if !protected && row.Hovered() {
						row.Background(a.pal.hover)
					}
					if !protected && row.Clicked() {
						st.whitelist = append(st.whitelist, id)
						st.speciesQuery = ""
					}
				}
			})
		}

		// 白名单标签：横向滚动一行，和详情卡里的判定依据同一套做法。
		ui.Column(c).FillWidth().Padding(0, 2, 10, 2).Children(func() {
			if len(st.whitelist) == 0 {
				ui.Text(c, "暂无自选保护物种").FontSize(12).TextColor(a.pal.muted)
				return
			}
			ui.ScrollHorizontal(c).Height(26).Children(func() {
				ui.Row(c).Gap(6).Children(func() {
					for _, id := range st.whitelist {
						species := id
						chip := ui.Row(c).Height(26).Padding(0, 3, 0, 10).Radius(13).
							Background(a.pal.paper).AlignItems(ui.Center).Children(func() {
							ui.Text(c, a.petSpeciesName(species)).FontSize(12)
							remove := ui.ButtonBase(c).Size(18, 18).Radius(9).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
								ui.Text(c, "×").FontSize(13).TextColor(a.pal.muted)
							})
							if remove.Hovered() {
								remove.Background(a.pal.hover)
							}
							if remove.Clicked() {
								st.removeWhitelist(species)
							}
						})
						_ = chip
					}
				})
			})
		})
	})
	return true
}

func (st *nativePetsOptionsState) whitelistHas(id int) bool {
	for _, current := range st.whitelist {
		if current == id {
			return true
		}
	}
	return false
}

func (st *nativePetsOptionsState) removeWhitelist(id int) {
	out := st.whitelist[:0]
	for _, current := range st.whitelist {
		if current != id {
			out = append(out, current)
		}
	}
	st.whitelist = out
}

type petSpeciesMatch struct {
	id     int
	name   string
	number string
}

// petSpeciesMatches 在本地图鉴里按名称、编号、ID 搜物种。
func (a *nativeApp) petSpeciesMatches(query string) []petSpeciesMatch {
	out := []petSpeciesMatch{}
	if a.catalog == nil {
		return out
	}
	query = strings.TrimPrefix(query, "no.")
	query = strings.TrimPrefix(query, "no ")
	for _, item := range a.catalog.Items {
		name := strings.ToLower(item.Name)
		number := strings.ToLower(item.Number)
		if strings.Contains(name, query) || strings.Contains(number, query) || item.ID == query {
			id, err := strconv.Atoi(item.ID)
			if err != nil {
				continue
			}
			out = append(out, petSpeciesMatch{id: id, name: item.Name, number: item.Number})
			if len(out) >= 30 {
				break
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].number < out[j].number })
	return out
}

func (a *nativeApp) petSpeciesName(id int) string {
	if item := a.catalogItemByID(strconv.Itoa(id)); item != nil && item.Name != "" {
		return item.Name
	}
	if a.pets != nil {
		for _, species := range a.pets.SpeciesCounts {
			if species.PetID == id && species.Name != "" {
				return species.Name
			}
		}
	}
	return fmt.Sprintf("物种 %d", id)
}

// petBoxNames 按小屋序号返回所有小屋名（去重）。
func (a *nativeApp) petBoxNames() []string {
	if a.pets == nil {
		return nil
	}
	seen := map[string]int{}
	names := []string{}
	for _, pet := range a.pets.Pets {
		name := strings.TrimSpace(pet.BoxName)
		if name == "" {
			continue
		}
		if _, ok := seen[name]; !ok {
			seen[name] = pet.BoxIndex
			names = append(names, name)
		}
	}
	sort.SliceStable(names, func(i, j int) bool { return seen[names[i]] < seen[names[j]] })
	return names
}

func (a *nativeApp) petBoxCount(name string) int {
	count := 0
	if a.pets != nil {
		for _, pet := range a.pets.Pets {
			if strings.TrimSpace(pet.BoxName) == name {
				count++
			}
		}
	}
	return count
}

// openPetOptions 打开弹窗：把已保存配置拷进草稿。
func (a *nativeApp) openPetOptions() {
	cfg := a.releaseConfig
	st := &a.petsOptions
	st.config = cfg
	st.config.ExemptBoxes = append([]string{}, cfg.ExemptBoxes...)
	st.config.WhitelistSpeciesIDs = append([]int{}, cfg.WhitelistSpeciesIDs...)
	st.config.DetailSections = copyBoolMap(cfg.DetailSections)
	st.whitelist = append([]int{}, cfg.WhitelistSpeciesIDs...)
	st.exempt = map[string]bool{}
	for _, box := range a.petBoxNames() {
		st.exempt[box] = releaseBoxExempt(box, cfg)
	}
	st.exemptReset = false
	st.query = ""
	st.speciesQuery = ""
	st.summaryOpen = false
	st.tab = "detail"
	st.gradeText = strconv.Itoa(cfg.MinGradeRank)
	st.laborText = strconv.Itoa(cfg.LaborTopN)
	st.talentText = strconv.Itoa(cfg.MatchedTalentLaborTopN)
	st.speedText = trimFloat(cfg.MinMountSpeedCoeff / 100)
	st.open = true
}

// petOptionsResetDraft 是「恢复默认」：只改草稿，点保存才落盘。
func (a *nativeApp) petOptionsResetDraft() {
	st := &a.petsOptions
	defaults := defaultReleaseConfig()
	st.config = defaults
	st.config.DetailSections = copyBoolMap(defaults.DetailSections)
	st.whitelist = nil
	st.exempt = map[string]bool{}
	for _, box := range a.petBoxNames() {
		st.exempt[box] = releaseBoxExempt(box, defaults)
	}
	st.exemptReset = true
	st.gradeText = strconv.Itoa(defaults.MinGradeRank)
	st.laborText = strconv.Itoa(defaults.LaborTopN)
	st.talentText = strconv.Itoa(defaults.MatchedTalentLaborTopN)
	st.speedText = trimFloat(defaults.MinMountSpeedCoeff / 100)
}

func clampInt(text string, lo, hi, fallback int) int {
	value, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil {
		return fallback
	}
	if value < lo {
		return lo
	}
	if value > hi {
		return hi
	}
	return value
}

// petOptionsSave 把草稿写盘、重算判定、关窗。
func (a *nativeApp) petOptionsSave() {
	st := &a.petsOptions
	cfg := st.config
	cfg.MinGradeRank = clampInt(st.gradeText, 1, 9, cfg.MinGradeRank)
	cfg.LaborTopN = clampInt(st.laborText, 1, 50, cfg.LaborTopN)
	cfg.MatchedTalentLaborTopN = clampInt(st.talentText, 1, 50, cfg.MatchedTalentLaborTopN)
	if speed, err := strconv.ParseFloat(strings.TrimSpace(st.speedText), 64); err == nil {
		if speed < 100 {
			speed = 100
		}
		if speed > 200 {
			speed = 200
		}
		cfg.MinMountSpeedCoeff = speed * 100
	}
	cfg.WhitelistSpeciesIDs = append([]int{}, st.whitelist...)
	cfg.DetailSections = copyBoolMap(st.config.DetailSections)

	if st.exemptReset {
		cfg.ExemptBoxes = nil
	} else {
		checked := []string{}
		for _, box := range a.petBoxNames() {
			if st.exempt[box] {
				checked = append(checked, box)
			}
		}
		// 和关键词自动匹配结果一致时存 null，以后改关键词也能跟着变。
		auto := []string{}
		for _, box := range a.petBoxNames() {
			if releaseBoxExempt(box, defaultReleaseConfig()) {
				auto = append(auto, box)
			}
		}
		same := len(checked) == len(auto)
		if same {
			for _, name := range checked {
				found := false
				for _, other := range auto {
					if name == other {
						found = true
						break
					}
				}
				if !found {
					same = false
					break
				}
			}
		}
		if same {
			cfg.ExemptBoxes = nil
		} else {
			cfg.ExemptBoxes = checked
		}
	}

	a.releaseConfig = cfg
	_ = saveReleaseConfig(cfg)
	a.recomputeRelease()
	a.petsState.sections = copyBoolMap(cfg.DetailSections)
	a.petsState.detailOpen = !cfg.DetailCollapsed
	st.open = false
}

func copyBoolMap(src map[string]bool) map[string]bool {
	out := make(map[string]bool, len(src))
	for key, value := range src {
		out[key] = value
	}
	return out
}
