package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

const (
	craftCardMin    = 180
	craftCardGap    = 10
	craftCardHeight = 104
	craftDetailGap  = 14
	craftDetailMin  = 320
	craftDetailMax  = 380
	craftPagePad    = 36
)

type craftFacilityCount struct {
	Name  string
	Count int
}

func (a *nativeApp) craftFacilityCounts() []craftFacilityCount {
	if a.crafting == nil {
		return nil
	}
	counts := map[string]int{}
	for i := range a.crafting.Items {
		for _, facility := range a.crafting.Items[i].Facilities {
			counts[facility]++
		}
	}
	out := make([]craftFacilityCount, 0, len(counts))
	for name, count := range counts {
		out = append(out, craftFacilityCount{Name: name, Count: count})
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func (a *nativeApp) filteredCraftItems() []*nativeCraftItem {
	if a.crafting == nil {
		return nil
	}
	query := strings.TrimSpace(a.craft.query)
	rank := map[string]int{}
	for i, facility := range a.craftFacilityCounts() {
		rank[facility.Name] = i
	}
	out := make([]*nativeCraftItem, 0, len(a.crafting.Items))
	for i := range a.crafting.Items {
		item := &a.crafting.Items[i]
		if a.craft.facility != "" && a.craft.facility != "all" && a.craft.facility != "全部设施" {
			found := false
			for _, facility := range item.Facilities {
				if facility == a.craft.facility {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		if !nativeTierMatches(item.Tier, a.craft.tier) {
			continue
		}
		if query != "" {
			matched := strings.Contains(item.Name, query)
			if !matched {
				for _, material := range item.Materials {
					if strings.Contains(material.Name, query) {
						matched = true
						break
					}
				}
			}
			if !matched {
				continue
			}
		}
		out = append(out, item)
	}
	sort.SliceStable(out, func(i, j int) bool {
		left, right := out[i], out[j]
		leftRank, leftOK := rank[firstCraftFacility(left)]
		rightRank, rightOK := rank[firstCraftFacility(right)]
		if !leftOK {
			leftRank = 999
		}
		if !rightOK {
			rightRank = 999
		}
		if leftRank != rightRank {
			return leftRank < rightRank
		}
		leftTier := tierNumber(left.Tier)
		rightTier := tierNumber(right.Tier)
		if leftTier != rightTier {
			return leftTier > rightTier
		}
		return left.Name < right.Name
	})
	return out
}

func firstCraftFacility(item *nativeCraftItem) string {
	if len(item.Facilities) == 0 {
		return ""
	}
	return item.Facilities[0]
}

func tierNumber(tier string) int {
	runes := []rune(tier)
	if len(runes) == 0 {
		return 0
	}
	value, _ := strconv.Atoi(string(runes[0]))
	return value
}

func (a *nativeApp) craftPage(c *ui.Context) {
	items := a.filteredCraftItems()
	if a.craft.selected != "" {
		visible := false
		for _, item := range items {
			if item.ID == a.craft.selected {
				visible = true
				break
			}
		}
		if !visible {
			a.craft.selected = ""
			a.craft.detailOpen = false
		}
	}

	width, pageHeight := c.Size()
	detailMaxHeight := detailPanelMaxHeight(pageHeight)
	avail := width - craftPagePad*2
	detailWidth := width * 0.30
	if detailWidth < craftDetailMin {
		detailWidth = craftDetailMin
	}
	if detailWidth > craftDetailMax {
		detailWidth = craftDetailMax
	}
	leftWidth := avail
	if a.craft.detailOpen {
		leftWidth = avail - detailWidth - craftDetailGap
	}
	columns := int((leftWidth + craftCardGap) / (craftCardMin + craftCardGap))
	if columns < 1 {
		columns = 1
	}
	cardWidth := (leftWidth - float32(columns-1)*craftCardGap) / float32(columns)

	ui.Scroll(c).Fill().Children(func() {
		ui.Column(c).FillWidth().Padding(14, craftPagePad, 48, craftPagePad).Gap(14).Children(func() {
			a.craftHeader(c)
			a.craftSummary(c)
			a.craftToolbar(c)
			ui.Row(c).FillWidth().Gap(craftDetailGap).AlignItems(ui.Start).Children(func() {
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					switch {
					case a.crafting == nil:
						a.craftEmptyNotice(c, fallback(a.errorSuffix(a.craftingErr), "加工数据没有载入。"))
					case len(items) == 0:
						a.craftEmptyNotice(c, "没有匹配的产物，换个设施或关键词。")
					case a.craft.mode == 1:
						a.craftTable(c, items, leftWidth)
					default:
						a.craftCardGrid(c, items, columns, cardWidth)
					}
				})
				if a.craft.detailOpen {
					a.craftDetail(c, items, detailWidth, detailMaxHeight)
				}
			})
		})
	})
}

func (a *nativeApp) craftEmptyNotice(c *ui.Context, message string) {
	ui.Column(c).FillWidth().Padding(24, 0).Gap(6).Children(func() {
		ui.Text(c, "—").FontSize(24).TextColor(a.pal.muted)
		ui.Text(c, message).FontSize(12.5).TextColor(a.pal.muted)
	})
}

func (a *nativeApp) craftHeader(c *ui.Context) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(24).Padding(4, 0, 0, 0).Children(func() {
		ui.Column(c).Grow(1).Gap(4).Children(func() {
			ui.Text(c, "加工").FontSize(26).Bold().LineHeight(1.2)
			sub := "家园加工设施 · 数据加载中…"
			if a.crafting != nil {
				who := "未读到存档"
				if a.inventory != nil {
					who = fallback(a.inventory.PlayerName, "存档")
				}
				sub = fmt.Sprintf("家园加工设施 · 配方 %d 条 · 库存 %s", len(a.crafting.Items), who)
			}
			ui.Text(c, sub).FontSize(12.5).TextColor(a.pal.muted)
		})
		ui.SearchField(c, &a.craft.query).Width(280).Placeholder("搜索产物或材料")
	})
}

func (a *nativeApp) craftSummary(c *ui.Context) {
	if a.crafting == nil {
		a.notice(c, "加工数据没有载入。"+a.errorSuffix(a.craftingErr))
		return
	}
	ready, blocked := 0, 0
	for i := range a.crafting.Items {
		info := a.craftInfo(&a.crafting.Items[i])
		if !info.HasInfo {
			continue
		}
		if info.Rounds > 0 {
			ready++
		} else {
			blocked++
		}
	}
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(16).Padding(8, 14).
		Border(1, a.pal.line).Radius(12).Background(a.pal.paper).Clip().Children(func() {
		a.craftStat(c, fmt.Sprint(len(a.crafting.Items)), "个产物", false)
		a.craftStat(c, fmt.Sprint(ready), "现在能搓", false)
		a.craftStat(c, fmt.Sprint(blocked), "缺料", false)
		ui.Text(c, fmt.Sprintf("%d 个设施 · 按设施分组", len(a.craftFacilityCounts()))).
			FontSize(12).TextColor(a.pal.muted).NoWrap().Ellipsis("按设施分组").Grow(1)
		speed := a.settings.CraftSpeedPct
		text := fmt.Sprintf("%.0f%%", speed)
		if a.settings.CraftTimeReductPct > 0 {
			text = fmt.Sprintf("-%.0f%%", a.settings.CraftTimeReductPct)
		}
		ui.Row(c).AlignItems(ui.Baseline).Gap(6).Children(func() {
			ui.Text(c, "加工提速").FontSize(12).TextColor(a.pal.muted).NoWrap()
			ui.Text(c, text).FontSize(15).Bold().TextColor(a.pal.accent)
		})
	})
}

func (a *nativeApp) craftStat(c *ui.Context, value, label string, accent bool) {
	ui.Row(c).AlignItems(ui.Baseline).Gap(6).Children(func() {
		text := ui.Text(c, value).FontSize(15).Bold()
		if accent {
			text.TextColor(a.pal.accent)
		}
		ui.Text(c, label).FontSize(12).TextColor(a.pal.muted).NoWrap()
	})
	ui.Box(c).Width(1).Height(16).Background(a.pal.line)
}

func (a *nativeApp) craftToolbar(c *ui.Context) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
		ui.ScrollHorizontal(c).Grow(1).Height(32).Children(func() {
			ui.Row(c).Gap(6).Children(func() {
				a.craftChip(c, "全部设施 "+fmt.Sprint(len(a.itemsOrEmpty())), a.craft.facility == "" || a.craft.facility == "all" || a.craft.facility == "全部设施", func() {
					a.craft.facility = "all"
				})
				for _, facility := range a.craftFacilityCounts() {
					f := facility
					a.craftChip(c, fmt.Sprintf("%s %d", f.Name, f.Count), a.craft.facility == f.Name, func() {
						a.craft.facility = f.Name
					})
				}
			})
		})
		ui.Row(c).AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, "品阶").FontSize(12.5).TextColor(a.pal.muted).NoWrap()
			ui.Select(c, &a.craft.tier, []string{"全部", "1星", "2星", "3星", "4星", "5星"}).FontSize(12.5)
		})
		a.homeSegmented(c, &a.craft.mode, []string{"卡片", "列表"})
	})
}

func (a *nativeApp) itemsOrEmpty() []nativeCraftItem {
	if a.crafting == nil {
		return nil
	}
	return a.crafting.Items
}

// craftChip 是加工页的设施胶囊：比仓库略小一号。
func (a *nativeApp) craftChip(c *ui.Context, label string, selected bool, action func()) {
	background := a.pal.paper
	border := a.pal.line
	color := a.pal.muted
	bold := false
	if selected {
		background = a.pal.accentSoft
		border = a.pal.accent
		color = a.pal.accent
		bold = true
	}
	b := ui.ButtonBase(c).Padding(5, 9).Radius(999).Background(background).Border(1, border).Children(func() {
		text := ui.Text(c, label).FontSize(12).TextColor(color).NoWrap()
		if bold {
			text.Bold()
		}
	})
	if b.Hovered() && !selected {
		b.BorderColor(a.pal.accent).Background(a.pal.surface)
	}
	if b.Clicked() {
		action()
	}
}

func (a *nativeApp) craftCardGrid(c *ui.Context, items []*nativeCraftItem, columns int, cardWidth float32) {
	ui.Column(c).FillWidth().Gap(craftCardGap).Children(func() {
		for start := 0; start < len(items); start += columns {
			begin := start
			ui.Row(c).FillWidth().Gap(craftCardGap).Children(func() {
				for i := begin; i < begin+columns && i < len(items); i++ {
					a.craftCard(c, items[i], cardWidth)
				}
			})
		}
	})
}

func (a *nativeApp) craftCard(c *ui.Context, item *nativeCraftItem, width float32) {
	selected := a.craft.selected == item.ID
	border := a.pal.line
	background := a.pal.paper
	if selected {
		border = a.pal.accent
		background = a.pal.accentSoft
	}
	info := a.craftInfo(item)
	time := a.craftTimeInfo(item)
	b := ui.ButtonBase(c).Width(width).Height(craftCardHeight).Radius(12).Background(background).
		Border(1, border).Padding(12).AlignItems(ui.Stretch).Justify(ui.Start).Children(func() {
		ui.Column(c).FillWidth().FillHeight().Justify(ui.SpaceBetween).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
				a.image(c, nativeDataImagePath(item.Image), 38, 38, nativeInitial(item.Name))
				ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
					ui.Text(c, item.Name).FontSize(13.5).Bold().Ellipsis(item.Name)
					facility := nativeJoin(item.Facilities, " · ")
					ui.Text(c, fallback(facility, "—")).FontSize(11.5).TextColor(a.pal.muted).NoWrap().
						Ellipsis(fallback(facility, "—")).MaxWidth(width - 84)
				})
			})
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				a.craftStatePill(c, info)
				ui.Box(c).Grow(1)
				stats := craftFootText(info, time.Current)
				ui.Text(c, stats).FontSize(11.5).TextColor(a.pal.muted).NoWrap().
					Ellipsis(stats).MaxWidth(width - 116)
			})
		})
	})
	if b.Hovered() && !selected {
		b.BorderColor(mixColor(a.pal.muted, a.pal.line, 0.35))
	}
	if b.Clicked() {
		a.craft.selected = item.ID
		a.craft.detailOpen = true
	}
}

func (a *nativeApp) craftStatePill(c *ui.Context, info nativeCraftInfo) {
	text := craftStateText(info)
	background := a.pal.surface
	color := a.pal.muted
	if info.HasInfo && info.Rounds <= 0 {
		background = a.pal.accentSoft
		color = a.pal.accent
	}
	ui.Text(c, text).FontSize(10.5).TextColor(color).NoWrap().Padding(1, 7).Radius(999).Background(background)
}

// craftTable 是五列列表：产物 / 设施 / 可做 / 单轮耗时 / 交易站价。
func (a *nativeApp) craftTable(c *ui.Context, items []*nativeCraftItem, width float32) {
	nameWidth := width * 0.42
	facilityWidth := width * 0.26
	remain := width - nameWidth - facilityWidth
	roundsWidth := remain * 0.30
	durationWidth := remain * 0.34
	priceWidth := remain - roundsWidth - durationWidth

	ui.Column(c).FillWidth().Background(a.pal.paper).Border(1, a.pal.line).
		Radius(14).Clip().Children(func() {
		ui.Row(c).FillWidth().Height(41).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
			a.craftHeaderCell(c, "产物", nameWidth, false)
			a.craftHeaderCell(c, "设施", facilityWidth, false)
			a.craftHeaderCell(c, "可做", roundsWidth, true)
			a.craftHeaderCell(c, "单轮耗时", durationWidth, true)
			a.craftHeaderCell(c, "交易站价", priceWidth, true)
		})
		ui.Column(c).FillWidth().Children(func() {
			for _, item := range items {
				a.craftTableRow(c, item, nameWidth, facilityWidth, roundsWidth, durationWidth, priceWidth)
			}
		})
	})
}

func (a *nativeApp) craftHeaderCell(c *ui.Context, label string, width float32, right bool) {
	ui.Box(c).Width(width).Padding(0, 14).Children(func() {
		text := ui.Text(c, label).FontSize(12).Bold().TextColor(a.pal.muted).NoWrap()
		if right {
			text.TextAlign(ui.End)
		}
	})
}

func (a *nativeApp) craftTableRow(c *ui.Context, item *nativeCraftItem, nameWidth, facilityWidth, roundsWidth, durationWidth, priceWidth float32) {
	selected := a.craft.selected == item.ID
	background := a.pal.paper
	if selected {
		background = mixColor(a.pal.accentSoft, a.pal.paper, 0.7)
	}
	info := a.craftInfo(item)
	time := a.craftTimeInfo(item)
	b := ui.ButtonBase(c).FillWidth().Padding(0).Background(background).
		BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).AlignItems(ui.Stretch).Justify(ui.Start).Children(func() {
		ui.Box(c).Width(nameWidth).Padding(11, 14).Clip().Children(func() {
			ui.Row(c).Gap(9).AlignItems(ui.Center).Children(func() {
				a.image(c, nativeDataImagePath(item.Image), 26, 26, nativeInitial(item.Name))
				ui.Column(c).MinWidth(0).Gap(2).Children(func() {
					titleColor := a.pal.ink
					if selected {
						titleColor = a.pal.accent
					}
					ui.Text(c, item.Name).FontSize(13).Bold().TextColor(titleColor).Ellipsis(item.Name)
					sub := nativeJoin([]string{item.Tier, item.Category}, " · ")
					ui.Text(c, fallback(sub, "—")).FontSize(11).TextColor(a.pal.muted)
				})
			})
		})
		ui.Box(c).Width(facilityWidth).Padding(11, 14).Children(func() {
			facility := nativeJoin(item.Facilities, " / ")
			ui.Text(c, fallback(facility, "—")).FontSize(12.5).TextColor(a.pal.muted).NoWrap().
				Ellipsis(fallback(facility, "—")).MaxWidth(facilityWidth - 28)
		})
		ui.Box(c).Width(roundsWidth).Padding(11, 14).Children(func() {
			text := ui.Text(c, craftRoundsText(info)).FontSize(13).TextAlign(ui.End).NoWrap()
			if info.HasInfo && info.Rounds == 0 {
				text.TextColor(a.pal.accent)
			}
		})
		ui.Box(c).Width(durationWidth).Padding(11, 14).Children(func() {
			ui.Text(c, fmtDuration(time.Current)).FontSize(13).TextAlign(ui.End).NoWrap()
		})
		ui.Box(c).Width(priceWidth).Padding(11, 14).Children(func() {
			ui.Text(c, priceText(item.SellPrice)).FontSize(13).TextAlign(ui.End).NoWrap()
		})
	})
	if b.Hovered() && !selected {
		b.Background(a.pal.hover)
	}
	if b.Clicked() {
		a.craft.selected = item.ID
		a.craft.detailOpen = true
	}
}

func (a *nativeApp) craftDetail(c *ui.Context, items []*nativeCraftItem, width, maxHeight float32) {
	var item *nativeCraftItem
	for _, candidate := range items {
		if candidate.ID == a.craft.selected {
			item = candidate
			break
		}
	}
	ui.Column(c).Width(width).MaxHeight(maxHeight).Sticky().Top(12).Background(a.pal.paper).Border(1, a.pal.line).Radius(16).
		Clip().Children(func() {
		ui.Row(c).FillWidth().Padding(12, 16).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
			ui.Text(c, "产物详情").FontSize(12).TextColor(a.pal.muted)
			ui.Box(c).Grow(1)
			a.detailCloseButton(c, func() {
				a.craft.selected = ""
				a.craft.detailOpen = false
			})
		})
		if item == nil {
			ui.Column(c).Grow(1).Justify(ui.Center).Gap(8).Padding(24, 16).Children(func() {
				ui.Text(c, "选择一个产物").FontSize(18).Bold()
				ui.Text(c, "点左侧卡片或列表行，查看配方、说明和直接上下游。").FontSize(12).TextColor(a.pal.muted)
			})
			return
		}
		ui.Scroll(c).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Padding(14, 16, 16, 16).Gap(14).Children(func() {
				a.craftDetailHead(c, item)
				a.craftDetailStats(c, item)
				a.craftDetailMaterials(c, item, items)
				a.craftDetailDesc(c, item)
				a.craftDetailUses(c, item, items)
			})
		})
	})
}

func (a *nativeApp) craftDetailHead(c *ui.Context, item *nativeCraftItem) {
	ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(12).Children(func() {
		a.image(c, nativeDataImagePath(item.Image), 56, 56, nativeInitial(item.Name))
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, item.Name).FontSize(20).Bold().LineHeight(1.25)
			ui.Row(c).FillWidth().Wrap().Gap(4).Margin(5, 0, 0, 0).Children(func() {
				if item.Tier != "" {
					a.craftDetailTag(c, item.Tier, false)
				}
				if item.Category != "" {
					a.craftDetailTag(c, item.Category, false)
				}
				for _, facility := range item.Facilities {
					a.craftDetailTag(c, facility, true)
				}
			})
		})
	})
}

func (a *nativeApp) craftDetailTag(c *ui.Context, text string, quiet bool) {
	background := a.pal.surface
	border := ui.Transparent
	if quiet {
		background = ui.Transparent
		border = a.pal.line
	}
	ui.Text(c, text).FontSize(11).TextColor(a.pal.muted).NoWrap().Padding(1, 7).
		Radius(999).Background(background).Border(1, border)
}

func (a *nativeApp) craftDetailStats(c *ui.Context, item *nativeCraftItem) {
	info := a.craftInfo(item)
	time := a.craftTimeInfo(item)
	own := a.stock[item.Name]
	outputQty := item.OutputQty
	if outputQty <= 0 {
		outputQty = 1
	}
	rounds := "—"
	if info.HasInfo {
		rounds = craftRoundsText(info) + " 轮"
	}
	stats := [][2]string{
		{"拥有", a.fmtCount(own)},
		{"售价", priceText(item.SellPrice)},
		{"单轮产出", "×" + a.fmtCount(outputQty)},
		{"当前耗时", fmtDuration(time.Current)},
		{"初始耗时", fmtDuration(time.Base)},
		{"最多可做", rounds},
	}
	ui.Column(c).FillWidth().Gap(6).Children(func() {
		for start := 0; start < len(stats); start += 3 {
			begin := start
			ui.Row(c).FillWidth().Gap(6).Children(func() {
				for i := begin; i < begin+3 && i < len(stats); i++ {
					a.craftDetailStat(c, stats[i][0], stats[i][1], i == 3)
				}
			})
		}
	})
}

func (a *nativeApp) craftDetailStat(c *ui.Context, label, value string, accent bool) {
	ui.Box(c).Grow(1).MinWidth(0).Children(func() {
		ui.Column(c).FillWidth().Padding(8, 9).Gap(3).Background(a.pal.surface).Radius(10).Children(func() {
			ui.Text(c, label).FontSize(10.5).TextColor(a.pal.muted).NoWrap()
			text := ui.Text(c, value).FontSize(14).Bold().LineHeight(1.35)
			if accent {
				text.TextColor(a.pal.accent)
			}
		})
	})
}

func (a *nativeApp) craftDetailSectionHead(c *ui.Context, title, count string) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
		ui.Text(c, title).FontSize(13).Bold()
		if count != "" {
			ui.Text(c, count).FontSize(11).TextColor(a.pal.muted).NoWrap()
		}
	})
}

func (a *nativeApp) craftDetailSectionBlock(c *ui.Context, body func()) {
	ui.Column(c).FillWidth().BorderWidth(1, 0, 0, 0).BorderColor(a.pal.line).
		Padding(14, 0, 0, 0).Gap(8).Children(body)
}

func (a *nativeApp) craftDetailMaterials(c *ui.Context, item *nativeCraftItem, items []*nativeCraftItem) {
	count := ""
	if len(item.Materials) > 0 {
		count = fmt.Sprintf("%d 种材料", len(item.Materials))
	}
	a.craftDetailSectionBlock(c, func() {
		a.craftDetailSectionHead(c, "配方 · 上游", count)
		if len(item.Materials) == 0 {
			ui.Text(c, "无加工配方，直接获取。").FontSize(12.5).TextColor(a.pal.muted).Padding(7, 0)
			return
		}
		for i := range item.Materials {
			a.craftMaterialRow(c, item.Materials[i], i == len(item.Materials)-1, items)
		}
	})
}

func (a *nativeApp) craftMaterialRow(c *ui.Context, material nativeMaterial, last bool, items []*nativeCraftItem) {
	have := a.stock[material.Name]
	need := material.Quantity
	short := have < need
	sub := "库存足够"
	if short {
		sub = "缺 " + a.fmtCount(need-have)
	}
	countColor := a.pal.muted
	if short {
		countColor = a.pal.accent
	}
	recipe := a.craftByName[material.Name]
	borderWidth := float32(1)
	if last {
		borderWidth = float32(0)
	}
	row := ui.ButtonBase(c).FillWidth().Padding(7, 0).Background(ui.Transparent).
		BorderWidth(0, 0, borderWidth, 0).BorderColor(a.pal.line).AlignItems(ui.Center).Gap(9).Children(func() {
		a.image(c, a.storageImageByName(material.Name), 28, 28, nativeInitial(material.Name))
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, material.Name).FontSize(12.5).Bold()
			ui.Text(c, sub).FontSize(10.5).TextColor(map[bool]ui.Color{true: a.pal.accent, false: a.pal.muted}[short])
		})
		ui.Row(c).AlignItems(ui.Baseline).Gap(2).Children(func() {
			haveColor := a.pal.ink
			if short {
				haveColor = a.pal.accent
			}
			ui.Text(c, a.fmtCount(have)).FontSize(11.5).Bold().TextColor(haveColor)
			ui.Text(c, " / "+a.fmtCount(need)).FontSize(11.5).TextColor(countColor)
		})
	})
	if recipe == nil {
		row.Cursor(ui.CursorDefault)
		return
	}
	if row.Hovered() {
		row.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.58))
	}
	if row.Clicked() {
		a.jumpCraftTarget(recipe.ID, items)
	}
}

// jumpCraftTarget 在目标仍可见时只切换选中；被筛掉才清筛选后跳转。
func (a *nativeApp) jumpCraftTarget(id string, items []*nativeCraftItem) {
	for _, item := range items {
		if item.ID == id {
			a.craft.selected = id
			return
		}
	}
	a.jumpToCraftItem(id)
}

func (a *nativeApp) craftDetailDesc(c *ui.Context, item *nativeCraftItem) {
	detail := a.inventory.ItemDetails[item.OutputID]
	a.craftDetailSectionBlock(c, func() {
		a.craftDetailSectionHead(c, "说明", "")
		if detail.Desc != "" {
			ui.Text(c, detail.Desc).FontSize(12.5).LineHeight(1.65)
		}
		if detail.SpecialDesc != "" {
			ui.Text(c, detail.SpecialDesc).FontSize(12).TextColor(a.pal.muted).LineHeight(1.65).
				Padding(0, 0, 0, 9).BorderWidth(0, 0, 0, 2).BorderColor(a.pal.line)
		}
		if detail.Desc == "" && detail.SpecialDesc == "" {
			ui.Text(c, "暂无说明。").FontSize(12.5).TextColor(a.pal.muted).Padding(7, 0)
		}
	})
}

func (a *nativeApp) craftDetailUses(c *ui.Context, item *nativeCraftItem, items []*nativeCraftItem) {
	uses := a.craftUses(item.Name)
	cookUses := a.cookingUses(item.Name)
	count := ""
	if len(uses)+len(cookUses) > 0 {
		count = fmt.Sprintf("%d 条配方", len(uses)+len(cookUses))
	}
	a.craftDetailSectionBlock(c, func() {
		a.craftDetailSectionHead(c, "用于 · 下游", count)
		if len(uses)+len(cookUses) == 0 {
			ui.Text(c, "暂未被加工或烹饪配方使用。").FontSize(12.5).TextColor(a.pal.muted).Padding(7, 0)
			return
		}
		for i, use := range uses {
			recipe := use
			last := i == len(uses)-1 && len(cookUses) == 0
			borderWidth := float32(1)
			if last {
				borderWidth = float32(0)
			}
			quantity := 0.0
			for _, material := range recipe.Materials {
				if material.Name == item.Name {
					quantity = material.Quantity
					break
				}
			}
			info := a.craftInfo(recipe)
			row := ui.ButtonBase(c).FillWidth().Padding(7, 0).Background(ui.Transparent).
				BorderWidth(0, 0, borderWidth, 0).BorderColor(a.pal.line).AlignItems(ui.Center).Gap(9).Children(func() {
				a.image(c, nativeDataImagePath(recipe.Image), 28, 28, nativeInitial(recipe.Name))
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, recipe.Name).FontSize(12.5).Bold()
					ui.Text(c, fallback(nativeJoin(recipe.Facilities, " · "), "加工")).FontSize(10.5).TextColor(a.pal.muted)
				})
				ui.Text(c, "×"+a.fmtCount(quantity)).FontSize(11.5).TextColor(a.pal.muted).NoWrap()
				stateColor := a.pal.muted
				if info.HasInfo && info.Rounds <= 0 {
					stateColor = a.pal.accent
				}
				ui.Text(c, craftStateText(info)).FontSize(11).TextColor(stateColor).Width(34).TextAlign(ui.End)
			})
			if row.Hovered() {
				row.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.58))
			}
			if row.Clicked() {
				a.jumpCraftTarget(recipe.ID, items)
			}
		}
		for i, use := range cookUses {
			cook := use
			borderWidth := float32(1)
			if i == len(cookUses)-1 {
				borderWidth = float32(0)
			}
			row := ui.ButtonBase(c).FillWidth().Padding(7, 0).Background(ui.Transparent).
				BorderWidth(0, 0, borderWidth, 0).BorderColor(a.pal.line).AlignItems(ui.Center).Gap(9).Children(func() {
				a.image(c, nativeDataImagePath(cook.Food.Image), 28, 28, nativeInitial(cook.Food.Name))
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, cook.Food.Name).FontSize(12.5).Bold()
					ui.Text(c, "烹饪 · "+cook.Food.Category).FontSize(10.5).TextColor(a.pal.muted)
				})
				ui.Text(c, "×"+a.fmtCount(cook.Quantity)).FontSize(11.5).TextColor(a.pal.muted).NoWrap()
				ui.Text(c, "料理").FontSize(11).TextColor(a.pal.muted).NoWrap().Padding(2, 7).
					Radius(999).Background(a.pal.surface)
			})
			if row.Hovered() {
				row.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.58))
			}
			if row.Clicked() {
				a.openDishByID(cook.Food.ID)
			}
		}
	})
}

type craftTime struct {
	Base      float64
	Current   float64
	Reduction float64
	Speed     float64
}

func (a *nativeApp) craftTimeInfo(item *nativeCraftItem) craftTime {
	base := item.Duration
	if base < 0 {
		base = 0
	}
	reduction := a.settings.CraftTimeReductPct
	if reduction < 0 {
		reduction = 0
	}
	speed := a.settings.CraftSpeedPct
	if speed < 0 {
		speed = 0
	}
	current := base
	if item.CurrentDuration > 0 {
		current = item.CurrentDuration
	} else if reduction > 0 {
		current = base * (1 - reduction/100)
	} else if speed > 0 {
		current = base / (1 + speed/100)
	}
	return craftTime{Base: base, Current: current, Reduction: reduction, Speed: speed}
}

func (a *nativeApp) craftCurrentDuration(item *nativeCraftItem) float64 {
	return a.craftTimeInfo(item).Current
}

// craftUses 返回把该材料当配方的加工产物，按配方名排序。
func (a *nativeApp) craftUses(name string) []*nativeCraftItem {
	if a.crafting == nil || name == "" {
		return nil
	}
	out := make([]*nativeCraftItem, 0, 2)
	for i := range a.crafting.Items {
		item := &a.crafting.Items[i]
		for _, material := range item.Materials {
			if material.Name == name {
				out = append(out, item)
				break
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func craftStateText(info nativeCraftInfo) string {
	if !info.HasInfo {
		return "无配方"
	}
	if info.Rounds > 0 {
		return "可做"
	}
	return "缺料"
}

func craftRoundsText(info nativeCraftInfo) string {
	if !info.HasInfo {
		return "—"
	}
	return nativeFloat(info.Rounds)
}

func craftFootText(info nativeCraftInfo, duration float64) string {
	if info.HasInfo && info.Rounds > 0 {
		return craftRoundsText(info) + " 轮 · " + fmtDuration(duration)
	}
	return "单轮 " + fmtDuration(duration)
}

func fmtDuration(seconds float64) string {
	if seconds <= 0 {
		return "—"
	}
	if seconds < 1 {
		return "<1 秒"
	}
	if seconds < 60 {
		whole := int(seconds)
		if whole < 1 {
			whole = 1
		}
		return fmt.Sprintf("%d 秒", whole)
	}
	minutes := int(seconds) / 60
	rest := int(seconds) % 60
	if rest == 0 {
		return fmt.Sprintf("%d 分", minutes)
	}
	return fmt.Sprintf("%d 分 %d 秒", minutes, rest)
}

func priceText(price *float64) string {
	if price == nil {
		return "—"
	}
	return nativeFloat(*price) + " 币"
}
