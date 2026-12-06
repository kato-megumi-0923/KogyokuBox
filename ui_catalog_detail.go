package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

// catalogDetailDialog 是旧版 #detail-dialog：900 宽、顶部 49 高的工具栏，
// 下面左栏是贴住滚动区的立绘卡，右栏是一列分区内容。
func (a *nativeApp) catalogDetailDialog(c *ui.Context, panel ui.Element) {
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
		Shadow(0, 12, 36, 0, ui.RGBA(0, 0, 0, 0.32)).Children(func() {
		ui.Row(c).Width(panelW).Height(toolbar).Padding(0, 12, 0, 18).
			AlignItems(ui.Center).BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
			ui.Text(c, "图鉴编号 "+item.Number).FontSize(12).TextColor(a.pal.muted).Grow(1)
			a.catalogCloseButton(c, func() { a.catalogState.detailOpen = false })
		})

		ui.Row(c).Width(panelW).Height(panelH-toolbar).AlignItems(ui.Start).Children(func() {
			ui.Box(c).Width(sideW).Padding(18, 0, 18, 0).Children(func() {
				a.catalogDetailHero(c, item, sideW-18)
			})
			ui.Scroll(c).Grow(1).Height(panelH-toolbar).Children(func() {
				ui.Column(c).FillWidth().Padding(22, 24, 26, 24).Children(func() {
					a.catalogSectionTitle(c, "进化路线")
					a.catalogDetailEvolutions(c, item)

					a.catalogDetailFields(c, item)

					a.catalogDetailCapture(c, item)

					a.catalogDetailStrength(c, item)
					a.catalogDetailTeams(c, item)

					ui.Row(c).FillWidth().Justify(ui.End).Margin(15, 0, 0, 0).Children(func() {
						a.catalogLink(c, "查看来源详情 ↗", "https://promilia.wiki/pet/"+item.ID, 13)
					})
				})
			})
		})
	})
}

// catalogDetailHero 是左侧贴顶的立绘卡：元素底色大图 + 名称 + 对决标签 + 元素方徽章。
func (a *nativeApp) catalogDetailHero(c *ui.Context, item *nativeCatalogItem, width float32) {
	element := firstFacet(item, "元素")
	tones := elementPalette(element, a.dark)
	ui.Column(c).Width(width).Radius(20).Background(a.pal.surface).Padding(18, 14).Gap(14).Children(func() {
		ui.Box(c).FillWidth().Height(152).Radius(14).Background(tones.tint).Center().Children(func() {
			a.image(c, nativeCatalogArtPath(*item), 150, 142, nativeInitial(item.Name))
		})
		ui.Text(c, item.Name).FontSize(23).Bold().NoWrap()
		a.cardTags(c, item.Facets["对决标签"])
		chips := item.Facets["元素"]
		if len(chips) > 0 {
			ui.Row(c).FillWidth().Gap(4).Children(func() {
				for _, chip := range chips {
					a.cardElementBadge(c, chip, elementPalette(chip, a.dark))
				}
			})
		}
	})
}

// catalogLink 是旧版的 externalSource 链接：accent 字，悬停下划线并压深，点击交给系统浏览器。
func (a *nativeApp) catalogLink(c *ui.Context, label, url string, size float32) {
	if strings.TrimSpace(url) == "" {
		return
	}
	var link ui.Element
	b := ui.ButtonBase(c).Padding(0).Background(ui.Transparent).Children(func() {
		link = ui.Text(c, label).FontSize(size).TextColor(a.pal.accent)
	})
	b.Role(ui.RoleLink)
	if b.Hovered() {
		link.TextColor(a.pal.accentFill).Underline()
	}
	if b.Clicked() {
		_ = (SettingsService{}).OpenExternal(url)
	}
}

func (a *nativeApp) catalogSectionTitle(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(15).Bold().Margin(0, 0, 9, 0)
}

// catalogDetailEvolutions 画旧版那条横向进化链：节点是立绘 + 名称 + 阶段，
// 中间是 Lv 条件与材料的小箭头；点别的节点直接换到那只奇波。
func (a *nativeApp) catalogDetailEvolutions(c *ui.Context, item *nativeCatalogItem) {
	chain := a.evolutions[item.ID]
	if len(chain) < 2 {
		ui.Text(c, "无进化路线（独立形态）").FontSize(13).TextColor(a.pal.muted).Margin(0, 0, 24, 0)
		return
	}
	ui.Row(c).FillWidth().Padding(8).Radius(14).Background(a.pal.surface).
		AlignItems(ui.Center).Gap(6).Margin(0, 0, 24, 0).Children(func() {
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
			node := ui.ButtonBase(c).Width(112).Padding(9, 10).Radius(11).Background(bg).
				Padding(0).Children(func() {
				ui.Column(c).FillWidth().Padding(9, 10).Gap(3).AlignItems(ui.Center).Children(func() {
					if art != nil {
						a.image(c, nativeCatalogArtPath(*art), 48, 48, nativeInitial(art.Name))
					} else {
						ui.Box(c).Size(48, 48)
					}
					ui.Text(c, name).FontSize(12.5).Bold().NoWrap()
					if stage != "" {
						ui.Text(c, stage).FontSize(10.5).TextColor(a.pal.muted).NoWrap()
					}
				})
			})
			if node.Hovered() && !current && art != nil {
				node.Background(a.pal.hover)
			}
			if node.Clicked() && !current && art != nil {
				a.catalogState.selected = art.ID
			}
			if index == len(chain)-1 {
				continue
			}
			ui.Column(c).Width(56).Gap(2).AlignItems(ui.Center).Children(func() {
				if step.Level > 0 {
					ui.Text(c, fmt.Sprintf("Lv.%d", step.Level)).FontSize(10).Bold().NoWrap().
						Padding(1, 6).Radius(999).Border(1, a.pal.line).Background(a.pal.paper)
				}
				ui.Text(c, "→").FontSize(14).TextColor(a.pal.muted)
				if step.Material != "" {
					ui.Text(c, step.Material).FontSize(10).TextColor(a.pal.muted).NoWrap().Ellipsis(step.Material)
				}
			})
		}
	})
}

// catalogDetailFields 是「图鉴资料」：16 个 facet 加上捕捉地图、野外等级、
// 工种评分、牧场每日期望、骑乘速度，两列一格摊开。
func (a *nativeApp) catalogDetailFields(c *ui.Context, item *nativeCatalogItem) {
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

	a.catalogSectionTitle(c, "图鉴资料")
	ui.Column(c).FillWidth().Gap(1).Radius(14).Background(a.pal.line).Clip().Margin(0, 0, 24, 0).
		Children(func() {
			for i := 0; i < len(fields); i += 2 {
				ui.Row(c).FillWidth().Gap(1).Children(func() {
					a.catalogFieldCell(c, fields[i][0], fields[i][1])
					if i+1 < len(fields) {
						a.catalogFieldCell(c, fields[i+1][0], fields[i+1][1])
					}
				})
			}
		})
}

func (a *nativeApp) catalogFieldCell(c *ui.Context, label, value string) {
	ui.Box(c).Grow(1).Background(a.pal.surface).Padding(8, 10).Children(func() {
		ui.Column(c).FillWidth().Gap(3).Children(func() {
			ui.Text(c, label).FontSize(12).TextColor(a.pal.muted).NoWrap()
			ui.Text(c, value).FontSize(13).NoWrap().Ellipsis(value)
		})
	})
}

// catalogDetailStrength 是「强度」分区：协战 / 奇波对决两张卡。
func (a *nativeApp) catalogDetailStrength(c *ui.Context, item *nativeCatalogItem) bool {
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
	a.catalogSectionTitle(c, "强度")
	ui.Row(c).FillWidth().Gap(9).Margin(0, 0, 24, 0).AlignItems(ui.Start).Children(func() {
		for _, e := range entries {
			label := e.label
			rating := e.rating
			ok := e.ok
			ui.Column(c).Grow(1).Border(1, a.pal.line).Radius(10).Padding(11, 12).Gap(0).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.End).Justify(ui.SpaceBetween).Gap(8).Children(func() {
					ui.Text(c, label).FontSize(13).Bold()
					if ok {
						a.cardBadgeModel(c, cardBadgeModel{Text: tierText(label, rating), Tier: rating.Tier})
					} else {
						ui.Text(c, "暂无").FontSize(12).TextColor(a.pal.muted)
					}
				})
				if ok {
					if rating.Note != "" {
						ui.Text(c, rating.Note).FontSize(13).Margin(6, 0, 0, 0)
					}
					ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Margin(7, 0, 0, 0).Children(func() {
						ui.Text(c, rating.Scope).FontSize(12).TextColor(a.pal.muted)
						a.catalogLink(c, "查看来源 ↗", rating.Source, 12)
					})
				}
			})
		}
	})
	return true
}

// catalogDetailTeams 是「适配队伍」：只列包含这只奇波（或它的可替换位）的队伍。
func (a *nativeApp) catalogDetailTeams(c *ui.Context, item *nativeCatalogItem) {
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
	a.catalogSectionTitle(c, "适配队伍")
	ui.Column(c).FillWidth().Gap(9).Margin(0, 0, 24, 0).Children(func() {
		for _, team := range matches {
			a.catalogTeamCard(c, team, item.ID)
		}
	})
}

func (a *nativeApp) catalogTeamCard(c *ui.Context, team nativeTeam, currentID string) {
	mode := "协战"
	if team.Mode == "duel" {
		mode = "奇波对决"
	}
	ui.Column(c).FillWidth().Border(1, a.pal.line).Radius(10).Padding(11, 12).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.End).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Text(c, team.Name).FontSize(13).Bold()
			ui.Text(c, mode).FontSize(12).TextColor(a.pal.muted)
		})
		ui.Row(c).FillWidth().Gap(6).Margin(8, 0, 8, 0).Children(func() {
			for _, slot := range team.Slots {
				active := slot.Kibo == currentID || nativeContains(slot.Alternatives, currentID)
				bg := a.pal.surface
				if active {
					bg = a.pal.accentSoft
				}
				slot := slot
				ui.Column(c).Grow(1).Background(bg).Radius(6).Padding(7, 8).Gap(3).Children(func() {
					ui.Text(c, slot.Character).FontSize(11).TextColor(a.pal.muted).NoWrap()
					ui.Text(c, a.catalogNameByID(slot.Kibo)).FontSize(13).Bold().NoWrap()
					if len(slot.Alternatives) > 0 {
						names := make([]string, 0, len(slot.Alternatives))
						for _, id := range slot.Alternatives {
							names = append(names, a.catalogNameByID(id))
						}
						ui.Text(c, "可替换："+strings.Join(names, "、")).FontSize(11).TextColor(a.pal.muted).NoWrap()
					}
				})
			}
		})
		ui.Row(c).FillWidth().Justify(ui.SpaceBetween).Children(func() {
			scope := team.Scope
			if team.Mode == "duel" {
				scope += " · 队员为奇波"
			}
			ui.Text(c, scope).FontSize(12).TextColor(a.pal.muted)
			a.catalogLink(c, "查看来源 ↗", team.Source, 12)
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
