package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// catalogDetailDialog 是旧版 #detail-dialog：900 宽、顶部 49 高的工具栏，
// 下面左栏是贴住滚动区的立绘卡，右栏是一列分区内容。
func (a *nativeApp) catalogDetailDialog(panel ui.Element) {
	item := a.catalogItemByID(a.catalogState.selected)
	if item == nil {
		return
	}
	const (
		panelW  float32 = 900
		panelH  float32 = 841
		sideW   float32 = 216
		toolbar float32 = 49
	)
	panel.Width(panelW).Height(panelH).Padding(0).Background(a.pal.paper).Radius(18).Clip().
		Shadow(0, 12, 36, 0, s.RGBA(0, 0, 0, 0.32)).Children(func() {
		// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(panelW), s.Height(toolbar), s.Padding(0, 12, 0, 18), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("图鉴编号 "+item.Number).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.Grow(1))
			a.catalogCloseButton(func() { a.catalogState.detailOpen.Set(false) })
		})

		ui.Row().Style(s.Width(panelW), s.Height(panelH-toolbar), s.Align(s.Start)).Children(func() {
			ui.Box().Style(s.Width(sideW), s.Padding(18, 0, 18, 0)).Children(func() {
				a.catalogDetailHero(item, sideW-18)
			})
			ui.ScrollView().Style(s.Grow(1), s.Height(panelH-toolbar)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(22, 24, 26, 24)).Children(func() {
					a.catalogSectionTitle("进化路线")
					a.catalogDetailEvolutions(item)

					a.catalogDetailFields(item)

					a.catalogDetailCapture(item)

					a.catalogDetailStrength(item)
					a.catalogDetailTeams(item)

					ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Margin(15, 0, 0, 0)).Children(func() {
						a.catalogLink("查看来源详情 ↗", "https://promilia.wiki/pet/"+item.ID, 13)
					})
				})
			})
		})
	})
}

// catalogDetailHero 是左侧贴顶的立绘卡：元素底色大图 + 名称 + 对决标签 + 元素方徽章。
func (a *nativeApp) catalogDetailHero(item *nativeCatalogItem, width float32) {
	element := firstFacet(item, "元素")
	tones := elementPalette(element, a.dark)
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(width), s.Radius(20), s.Background(a.pal.surface), s.Padding(18, 14), s.Gap(14)).Children(func() {
		// TODO(mygo 1.0): .Background(tones.tint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(s.Fill), s.Height(152), s.Radius(14), s.Background(tones.tint), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			a.image(nativeCatalogArtPath(*item), 150, 142, nativeInitial(item.Name))
		})
		ui.Text(item.Name).Style(s.FontSize(23), s.FontWeight(s.Bold), s.NoWrap(true))
		a.cardTags(item.Facets["对决标签"])
		chips := item.Facets["元素"]
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(chips) > 0 {
			ui.Row().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				for _, chip := range chips {
					a.cardElementBadge(chip, elementPalette(chip, a.dark))
				}
			})
		}
	})
}

// catalogLink 是旧版的 externalSource 链接：accent 字，悬停下划线并压深，点击交给系统浏览器。
func (a *nativeApp) catalogLink(label, url string, size float32) {
	if strings.TrimSpace(url) == "" {
		return
	}
	var link ui.Element
	b := ui.ButtonBase().Style(s.Padding(0), s.Background(s.Transparent)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		link = ui.Text(label).Style(s.FontSize(size), s.TextColor(a.pal.accent))
	})
	b.Role(ui.RoleLink)
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		link.TextColor(a.pal.accentFill).Underline()
	}
	b.OnClick(func() {
		_ = (SettingsService{}).OpenExternal(url)
	})
}

func (a *nativeApp) catalogSectionTitle(text string) {
	ui.Text(text).Style(s.FontSize(15), s.FontWeight(s.Bold), s.Margin(0, 0, 9, 0))
}

// catalogDetailEvolutions 画旧版那条横向进化链：节点是立绘 + 名称 + 阶段，
// 中间是 Lv 条件与材料的小箭头；点别的节点直接换到那只奇波。
func (a *nativeApp) catalogDetailEvolutions(item *nativeCatalogItem) {
	chain := a.evolutions[item.ID]
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(chain) < 2 {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("无进化路线（独立形态）").Style(s.FontSize(13), s.TextColor(a.pal.muted), s.Margin(0, 0, 24, 0))
		return
	}
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Padding(8), s.Radius(14), s.Background(a.pal.surface), s.Align(s.Center), s.Gap(6), s.Margin(0, 0, 24, 0)).Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for index, step := range chain {
			target := a.catalogItemByID(step.ID)
			current := step.ID == item.ID
			bg := a.pal.paper
			if current {
				bg = a.pal.accentSoft
			}
			name := "未收录"
			stage := ""
			var art *nativeCatalogItem
			if target != nil {
				name = target.Name
				stage = firstFacet(target, "阶段")
				art = target
			}
			// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			node := ui.ButtonBase().Style(s.Width(112), s.Padding(0), s.Radius(11), s.Background(bg)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(9, 10), s.Gap(3), s.Align(s.Center)).Children(func() {
					if art != nil {
						a.image(nativeCatalogArtPath(*art), 48, 48, nativeInitial(art.Name))
					} else {
						ui.Box().Size(48, 48)
					}
					ui.Text(name).Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.NoWrap(true))
					if stage != "" {
						// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(stage).Style(s.FontSize(10.5), s.TextColor(a.pal.muted), s.NoWrap(true))
					}
				})
			})
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if node.Hovered() && !current && art != nil {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				node.Background(a.pal.hover)
			}
			// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
			if node.Clicked() && !current && art != nil {
				a.catalogState.selected = art.ID
			}
			if index == len(chain)-1 {
				continue
			}
			ui.Column().Style(s.Width(56), s.Gap(2), s.Align(s.Center)).Children(func() {
				if step.Level > 0 {
					// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf("Lv.%d", step.Level).Style(s.FontSize(10), s.FontWeight(s.Bold), s.NoWrap(true), s.Padding(1, 6), s.Radius(999), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(a.pal.paper))
				}
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("→").Style(s.FontSize(14), s.TextColor(a.pal.muted))
				if step.Material != "" {
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Ellipsis(step.Material) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(step.Material).Style(s.FontSize(10), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(step.Material))
				}
			})
		}
	})
}

// catalogDetailFields 是「图鉴资料」：16 个 facet 加上捕捉地图、野外等级、
// 工种评分、牧场每日期望、骑乘速度，两列一格摊开。
func (a *nativeApp) catalogDetailFields(item *nativeCatalogItem) {
	fields := [][2]string{}
	for _, name := range nativeCatalogFacetOrder {
		values := item.Facets[name]
		if len(values) == 0 {
			continue
		}
		fields = append(fields, [2]string{name, strings.Join(values, " · ")})
	}
	if len(item.CaptureRegions) > 0 && item.WildLevel != "" {
		fields = append(fields, [2]string{"野外等级", item.WildLevel})
	}
	if len(item.Labor) > 0 {
		parts := make([]string, 0, len(item.Labor))
		for _, labor := range item.Labor {
			parts = append(parts, fmt.Sprintf("%s %s–%s", labor.Name, trimNumber(labor.Min), trimNumber(labor.Max)))
		}
		fields = append(fields, [2]string{"工种评分", strings.Join(parts, " · ")})
	}
	if len(item.Ranch) > 0 {
		parts := make([]string, 0, len(item.Ranch))
		for _, ranch := range item.Ranch {
			parts = append(parts, fmt.Sprintf("%s %s", ranch.Name, trimNumber(ranch.ExpectedPerDay)))
		}
		fields = append(fields, [2]string{"牧场每日期望", strings.Join(parts, " · ")})
	}
	if item.Mount != nil {
		fields = append(fields, [2]string{"骑乘速度", fmt.Sprintf("%s–%s", trimNumber(item.Mount.Min), trimNumber(item.Mount.Max))})
	}

	a.catalogSectionTitle("图鉴资料")
	// TODO(mygo 1.0): .Background(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Gap(1), s.Radius(14), s.Background(a.pal.line), s.Overflow(s.Clip), s.Margin(0, 0, 24, 0)).
		Children(func() {
			for i := 0; i < len(fields); i += 2 {
				ui.Row().Style(s.Width(s.Fill), s.Gap(1)).Children(func() {
					a.catalogFieldCell(fields[i][0], fields[i][1])
					if i+1 < len(fields) {
						a.catalogFieldCell(fields[i+1][0], fields[i+1][1])
					}
				})
			}
		})
}

func (a *nativeApp) catalogFieldCell(label, value string) {
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Grow(1), s.Background(a.pal.surface), s.Padding(8, 10)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
			ui.Text(value).Style(s.FontSize(13), s.NoWrap(true), s.Ellipsis(value))
		})
	})
}

// catalogDetailStrength 是「强度」分区：协战 / 奇波对决两张卡。
func (a *nativeApp) catalogDetailStrength(item *nativeCatalogItem) bool {
	ratings := a.ratings[item.ID]
	if len(ratings) == 0 {
		return false
	}
	type entry struct {
		label  string
		rating nativeRating
		ok     bool
	}
	entries := []entry{
		{label: "协战", rating: ratings["coop"], ok: ratings["coop"].Tier != ""},
		{label: "奇波对决", rating: ratings["duel"], ok: ratings["duel"].Tier != ""},
	}
	if !entries[0].ok && !entries[1].ok {
		return false
	}
	a.catalogSectionTitle("强度")
	ui.Row().Style(s.Width(s.Fill), s.Gap(9), s.Margin(0, 0, 24, 0), s.Align(s.Start)).Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for _, e := range entries {
			label := e.label
			rating := e.rating
			ok := e.ok
			// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Grow(1), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(10), s.Padding(11, 12), s.Gap(0)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
					ui.Text(label).Style(s.FontSize(13), s.FontWeight(s.Bold))
					if ok {
						a.cardBadgeModel(cardBadgeModel{Text: tierText(label, rating), Tier: rating.Tier})
					} else {
						// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text("暂无").Style(s.FontSize(12), s.TextColor(a.pal.muted))
					}
				})
				if ok {
					if rating.Note != "" {
						ui.Text(rating.Note).Style(s.FontSize(13), s.Margin(6, 0, 0, 0))
					}
					ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Margin(7, 0, 0, 0)).Children(func() {
						// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(rating.Scope).Style(s.FontSize(12), s.TextColor(a.pal.muted))
						a.catalogLink("查看来源 ↗", rating.Source, 12)
					})
				}
			})
		}
	})
	return true
}

// catalogDetailTeams 是「适配队伍」：只列包含这只奇波（或它的可替换位）的队伍。
func (a *nativeApp) catalogDetailTeams(item *nativeCatalogItem) {
	matches := make([]nativeTeam, 0, len(a.teams))
	for _, team := range a.teams {
		for _, slot := range team.Slots {
			if slot.Kibo == item.ID || nativeContains(slot.Alternatives, item.ID) {
				matches = append(matches, team)
				break
			}
		}
	}
	if len(matches) == 0 {
		return
	}
	a.catalogSectionTitle("适配队伍")
	ui.Column().Style(s.Width(s.Fill), s.Gap(9), s.Margin(0, 0, 24, 0)).Children(func() {
		for _, team := range matches {
			a.catalogTeamCard(team, item.ID)
		}
	})
}

func (a *nativeApp) catalogTeamCard(team nativeTeam, currentID string) {
	mode := "协战"
	if team.Mode == "duel" {
		mode = "奇波对决"
	}
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(10), s.Padding(11, 12)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			ui.Text(team.Name).Style(s.FontSize(13), s.FontWeight(s.Bold))
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(mode).Style(s.FontSize(12), s.TextColor(a.pal.muted))
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Margin(8, 0, 8, 0)).Children(func() {
			for _, slot := range team.Slots {
				active := slot.Kibo == currentID || nativeContains(slot.Alternatives, currentID)
				bg := a.pal.surface
				if active {
					bg = a.pal.accentSoft
				}
				slot := slot
				// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Column().Style(s.Grow(1), s.Background(bg), s.Radius(6), s.Padding(7, 8), s.Gap(3)).Children(func() {
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(slot.Character).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.NoWrap(true))
					ui.Text(a.catalogNameByID(slot.Kibo)).Style(s.FontSize(13), s.FontWeight(s.Bold), s.NoWrap(true))
					if len(slot.Alternatives) > 0 {
						names := make([]string, 0, len(slot.Alternatives))
						for _, id := range slot.Alternatives {
							names = append(names, a.catalogNameByID(id))
						}
						// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text("可替换："+strings.Join(names, "、")).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.NoWrap(true))
					}
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			scope := team.Scope
			if team.Mode == "duel" {
				scope += " · 队员为奇波"
			}
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(scope).Style(s.FontSize(12), s.TextColor(a.pal.muted))
			a.catalogLink("查看来源 ↗", team.Source, 12)
		})
	})
}

func (a *nativeApp) catalogNameByID(id string) string {
	if item := a.catalogItemByID(id); item != nil {
		return item.Name
	}
	return "暂无"
}

func firstFacet(item *nativeCatalogItem, name string) string {
	if values := item.Facets[name]; len(values) > 0 {
		return values[0]
	}
	return ""
}

func tierText(label string, rating nativeRating) string {
	text := label + " " + rating.Tier
	if rating.Variant != "" {
		text += " · " + rating.Variant
	}
	return text
}

func catalogRegionLabel(region nativeCatalogRegion) string {
	if len(region.Locations) == 0 {
		return region.Name
	}
	parts := make([]string, 0, len(region.Locations))
	for _, location := range region.Locations {
		parts = append(parts, region.Name+"·"+location)
	}
	return strings.Join(parts, "、")
}

func trimNumber(value float64) string {
	if value == float64(int64(value)) {
		return fmt.Sprintf("%d", int64(value))
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", value), "0"), ".")
}
