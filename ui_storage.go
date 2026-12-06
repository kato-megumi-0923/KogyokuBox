package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
)

var nativeStorageGroupOrder = []string{"食材", "半成品", "矿产", "星结", "种子", "其他"}

const (
	storageCardMin    = 180
	storageCardGap    = 10
	storageDetailGap  = 14
	storageDetailMin  = 320
	storageDetailMax  = 380
	storagePagePad    = 36
	storageCardHeight = 96
)

func (a *nativeApp) filteredStorageRows() []nativeStorageRow {
	query := strings.TrimSpace(a.storage.query)
	out := make([]nativeStorageRow, 0, len(a.storageRows))
	for _, row := range a.storageRows {
		if a.storage.group != "" && a.storage.group != "all" && row.Group != a.storage.group {
			continue
		}
		if query != "" && !strings.Contains(row.Item.Name, query) {
			continue
		}
		out = append(out, row)
	}
	return out
}

func (a *nativeApp) storagePage(c *ui.Context) {
	rows := a.filteredStorageRows()
	if a.storage.selected != "" {
		visible := false
		for i := range rows {
			if rows[i].Item.Name == a.storage.selected {
				visible = true
				break
			}
		}
		if !visible {
			a.storage.selected = ""
			a.storage.detailOpen = false
		}
	}

	width, pageHeight := c.Size()
	detailMaxHeight := detailPanelMaxHeight(pageHeight)
	avail := width - storagePagePad*2
	detailWidth := width * 0.30
	if detailWidth < storageDetailMin {
		detailWidth = storageDetailMin
	}
	if detailWidth > storageDetailMax {
		detailWidth = storageDetailMax
	}
	leftWidth := avail
	if a.storage.detailOpen {
		leftWidth = avail - detailWidth - storageDetailGap
	}
	columns := int((leftWidth + storageCardGap) / (storageCardMin + storageCardGap))
	if columns < 1 {
		columns = 1
	}
	cardWidth := (leftWidth - float32(columns-1)*storageCardGap) / float32(columns)

	ui.Scroll(c).Fill().Children(func() {
		ui.Column(c).FillWidth().Padding(14, storagePagePad, 48, storagePagePad).Gap(16).Children(func() {
			a.storageHeader(c)
			a.storageSummary(c)
			a.storageToolbar(c)
			ui.Row(c).FillWidth().Gap(storageDetailGap).AlignItems(ui.Start).Children(func() {
				ui.Box(c).Grow(1).MinWidth(0).Children(func() {
					switch {
					case a.inventory == nil:
						a.storageEmptyNotice(c, a.storageEmptyMessage())
					case len(rows) == 0:
						a.storageEmptyNotice(c, "没有匹配的物品。")
					case a.storage.mode == 1:
						a.storageTable(c, rows, leftWidth)
					default:
						a.storageGrid(c, rows, columns, cardWidth)
					}
				})
				if a.storage.detailOpen {
					a.storageDetail(c, rows, detailWidth, detailMaxHeight)
				}
			})
		})
	})
}

func (a *nativeApp) storageHeader(c *ui.Context) {
	ui.Row(c).FillWidth().AlignItems(ui.End).Gap(24).Padding(8, 0, 0, 0).Children(func() {
		ui.Column(c).Grow(1).Gap(4).Children(func() {
			ui.Text(c, "仓库").FontSize(26).Bold().LineHeight(1.2)
			sub := "读自家园存档 · 数据加载中…"
			if a.inventory != nil {
				sub = fmt.Sprintf("读自 %s · 家园 Lv.%d · 道具 %d 条 + 种子仓 %d 条",
					fallback(a.inventory.PlayerName, "存档"), a.inventory.HomeLV, a.inventory.ItemCount, a.inventory.SeedWarehouseCount)
			}
			ui.Text(c, sub).FontSize(12.5).TextColor(a.pal.muted)
		})
		ui.SearchField(c, &a.storage.query).Width(280).Placeholder("搜索库存物品")
	})
}

// storageSummary 是旧版那条概览横条：数值 + 标签，中间竖线分隔。
func (a *nativeApp) storageSummary(c *ui.Context) {
	total := 0.0
	star := 0.0
	for _, row := range a.storageRows {
		total += row.Count
		if row.Group == "星结" && strings.Contains(row.Item.Name, "星结卡") {
			star += row.Count
		}
	}
	top := ""
	counts := map[string]float64{}
	for _, row := range a.storageRows {
		counts[row.Group] += row.Count
	}
	groups := []string{}
	for _, group := range nativeStorageGroupOrder {
		if _, ok := counts[group]; ok {
			groups = append(groups, group)
		}
	}
	sort.SliceStable(groups, func(i, j int) bool { return counts[groups[i]] > counts[groups[j]] })
	if len(groups) > 0 {
		top = groups[0]
	}

	kinds := "—"
	totalText := "—"
	topText := "—"
	starText := "—"
	if a.inventory != nil {
		kinds = a.fmtCount(float64(len(a.storageRows)))
		totalText = a.fmtCount(total)
		topText = fallback(top, "—")
		starText = a.fmtCount(star)
	}

	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(16).Padding(8, 14).
		Border(1, a.pal.line).Radius(12).Background(a.pal.paper).Clip().Children(func() {
		a.storageStat(c, kinds, "种物品")
		a.storageStat(c, totalText, "总件数")
		a.storageStat(c, topText, "最多用途")
		a.storageStat(c, starText, "星结卡")
		ui.Text(c, "按件数 · 含种子仓").FontSize(12).TextColor(a.pal.muted).NoWrap().Ellipsis("按件数 · 含种子仓").Grow(1)
	})
}

func (a *nativeApp) storageStat(c *ui.Context, value, label string) {
	ui.Row(c).AlignItems(ui.Baseline).Gap(6).Children(func() {
		ui.Text(c, value).FontSize(15).Bold()
		ui.Text(c, label).FontSize(12).TextColor(a.pal.muted).NoWrap()
	})
	ui.Box(c).Width(1).Height(16).Background(a.pal.line)
}

func (a *nativeApp) storageToolbar(c *ui.Context) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
		ui.ScrollHorizontal(c).Grow(1).Height(32).Children(func() {
			ui.Row(c).Gap(6).Children(func() {
				a.storageChip(c, "全部 "+a.fmtCount(a.totalStorageCount()), a.storage.group == "" || a.storage.group == "all", func() {
					a.storage.group = "all"
				})
				for _, group := range nativeStorageGroupOrder {
					count, ok := a.storageGroups[group]
					if !ok {
						continue
					}
					g := group
					a.storageChip(c, group+" "+a.fmtCount(count), a.storage.group == g, func() {
						a.storage.group = g
					})
				}
			})
		})
		a.storageSegmented(c)
	})
}

// storageChip 复刻家园页的胶囊 chip：纸白底、细边、选中 accent-soft。
func (a *nativeApp) storageChip(c *ui.Context, label string, selected bool, action func()) {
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
	b := ui.ButtonBase(c).Padding(5, 11).Radius(999).Background(background).Border(1, border).Children(func() {
		text := ui.Text(c, label).FontSize(12.5).TextColor(color).NoWrap()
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

func (a *nativeApp) storageSegmented(c *ui.Context) {
	a.homeSegmented(c, &a.storage.mode, []string{"卡片", "列表"})
}

// homeSegmented 是加工 / 仓库共用的「卡片 / 列表」分段控件。
func (a *nativeApp) homeSegmented(c *ui.Context, mode *int, labels []string) {
	ui.Row(c).Background(a.pal.paper).Border(1, a.pal.line).Radius(12).Padding(3).Gap(2).
		AlignItems(ui.Center).AlignSelf(ui.Start).Children(func() {
		for i, label := range labels {
			index := i
			selected := *mode == index
			textColor := a.pal.muted
			background := ui.Transparent
			if selected {
				textColor = a.pal.accent
				background = a.pal.accentSoft
			}
			b := ui.ButtonBase(c).Padding(10, 14).Radius(9).Background(background).Children(func() {
				text := ui.Text(c, label).FontSize(13).TextColor(textColor).NoWrap()
				if selected {
					text.Bold()
				}
			})
			if b.Hovered() && !selected {
				b.Background(a.pal.surface)
			}
			if b.Clicked() {
				*mode = index
			}
		}
	})
}

func (a *nativeApp) totalStorageCount() float64 {
	total := 0.0
	for _, row := range a.storageRows {
		total += row.Count
	}
	return total
}

func (a *nativeApp) storageEmptyMessage() string {
	if a.inventoryErr != nil && strings.TrimSpace(a.inventoryErr.Error()) != "" {
		return a.inventoryErr.Error()
	}
	return "还没有读到库存存档。"
}

func (a *nativeApp) storageEmptyNotice(c *ui.Context, message string) {
	ui.Column(c).FillWidth().Padding(24, 0).Gap(6).Children(func() {
		ui.Text(c, "—").FontSize(24).TextColor(a.pal.muted)
		ui.Text(c, message).FontSize(12.5).TextColor(a.pal.muted)
	})
}

func (a *nativeApp) storageGrid(c *ui.Context, rows []nativeStorageRow, columns int, cardWidth float32) {
	ui.Column(c).FillWidth().Gap(storageCardGap).Children(func() {
		for start := 0; start < len(rows); start += columns {
			begin := start
			ui.Row(c).FillWidth().Gap(storageCardGap).Children(func() {
				for i := begin; i < begin+columns && i < len(rows); i++ {
					a.storageCard(c, &rows[i], cardWidth)
				}
			})
		}
	})
}

func (a *nativeApp) storageCard(c *ui.Context, row *nativeStorageRow, width float32) {
	selected := a.storage.selected == row.Item.Name
	border := a.pal.line
	background := a.pal.paper
	if selected {
		border = a.pal.accent
		background = a.pal.accentSoft
	}
	b := ui.ButtonBase(c).Width(width).Height(storageCardHeight).Radius(12).Background(background).
		Border(1, border).Padding(12).AlignItems(ui.Stretch).Justify(ui.Start).Children(func() {
		ui.Column(c).FillWidth().FillHeight().Justify(ui.SpaceBetween).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
				a.image(c, a.storageIcon(row), 38, 38, nativeInitial(row.Item.Name))
				ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
					ui.Text(c, row.Item.Name).FontSize(13.5).Bold().Ellipsis(row.Item.Name)
					ui.Text(c, row.Group+seedSuffix(row.FromSeed)).FontSize(11.5).TextColor(a.pal.muted).Ellipsis(row.Group + seedSuffix(row.FromSeed))
				})
			})
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, a.fmtCount(row.Count)+" 件").FontSize(12).Bold().NoWrap()
				ui.Box(c).Grow(1)
				ui.Text(c, storageEllipsis(fallback(row.Usage, "—"), width-106, 11)).FontSize(11).TextColor(a.pal.muted).NoWrap()
			})
		})
	})
	if b.Hovered() && !selected {
		b.BorderColor(a.pal.line)
		b.Background(a.pal.hover)
	}
	if b.Clicked() {
		a.storage.selected = row.Item.Name
		a.storage.detailOpen = true
	}
}

// storageTable 是「列表」视图：物品 / 用途分组 / 数量 / 能用来做什么。
func (a *nativeApp) storageTable(c *ui.Context, rows []nativeStorageRow, width float32) {
	nameWidth := width * 0.36
	groupWidth := width * 0.14
	countWidth := width * 0.12
	usageWidth := width - nameWidth - groupWidth - countWidth - 56

	ui.Column(c).FillWidth().Background(a.pal.paper).Border(1, a.pal.line).
		Radius(14).Clip().Children(func() {
		ui.Row(c).FillWidth().Height(41).Padding(0).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
			a.storageHeaderCell(c, "物品", nameWidth, false)
			a.storageHeaderCell(c, "用途分组", groupWidth, false)
			a.storageHeaderCell(c, "数量", countWidth, true)
			a.storageHeaderCell(c, "能用来做什么", usageWidth, false)
		})
		ui.Column(c).FillWidth().Children(func() {
			for i := range rows {
				a.storageTableRow(c, &rows[i], nameWidth, groupWidth, countWidth, usageWidth)
			}
		})
	})
}

func (a *nativeApp) storageHeaderCell(c *ui.Context, label string, width float32, right bool) {
	ui.Box(c).Width(width).Padding(0, 14).Children(func() {
		text := ui.Text(c, label).FontSize(12).TextColor(a.pal.muted).NoWrap()
		if right {
			text.TextAlign(ui.End)
		}
	})
}

func (a *nativeApp) storageTableRow(c *ui.Context, row *nativeStorageRow, nameWidth, groupWidth, countWidth, usageWidth float32) {
	selected := a.storage.selected == row.Item.Name
	background := a.pal.paper
	if selected {
		background = mixColor(a.pal.accentSoft, a.pal.paper, 0.7)
	}
	b := ui.ButtonBase(c).FillWidth().Padding(0).Background(background).
		BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).AlignItems(ui.Stretch).Justify(ui.Start).Children(func() {
		ui.Box(c).Width(nameWidth).Padding(11, 14).Clip().Children(func() {
			ui.Row(c).Gap(9).AlignItems(ui.Center).Children(func() {
				a.image(c, a.storageIcon(row), 26, 26, nativeInitial(row.Item.Name))
				ui.Column(c).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, row.Item.Name).FontSize(13).Bold().Ellipsis(row.Item.Name)
					ui.Text(c, map[bool]string{true: "种子仓", false: "背包"}[row.FromSeed]).FontSize(11).TextColor(a.pal.muted)
				})
			})
		})
		ui.Box(c).Width(groupWidth).Padding(11, 14).Children(func() {
			ui.Text(c, row.Group+seedSuffix(row.FromSeed)).FontSize(12.5).TextColor(a.pal.muted).NoWrap()
		})
		ui.Box(c).Width(countWidth).Padding(11, 14).Children(func() {
			ui.Text(c, a.fmtCount(row.Count)).FontSize(13).TextAlign(ui.End)
		})
		ui.Box(c).Width(usageWidth).Padding(11, 14).Clip().Children(func() {
			text := storageEllipsis(fallback(row.Usage, "—"), usageWidth-28, 12.5)
			ui.Text(c, text).FontSize(12.5).TextColor(a.pal.muted).NoWrap()
		})
	})
	if b.Hovered() && !selected {
		b.Background(a.pal.hover)
	}
	if b.Clicked() {
		a.storage.selected = row.Item.Name
		a.storage.detailOpen = true
	}
}

func (a *nativeApp) storageDetail(c *ui.Context, rows []nativeStorageRow, width, maxHeight float32) {
	var row *nativeStorageRow
	for i := range rows {
		if rows[i].Item.Name == a.storage.selected {
			row = &rows[i]
			break
		}
	}
	ui.Column(c).Width(width).MaxHeight(maxHeight).Sticky().Top(12).Background(a.pal.paper).Border(1, a.pal.line).Radius(16).
		Clip().Children(func() {
		ui.Row(c).FillWidth().Padding(12, 16).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
			ui.Text(c, "物品详情").FontSize(12).TextColor(a.pal.muted)
			ui.Box(c).Grow(1)
			a.detailCloseButton(c, func() {
				a.storage.selected = ""
				a.storage.detailOpen = false
			})
		})
		if row == nil {
			ui.Column(c).Grow(1).Justify(ui.Center).Gap(8).Padding(24, 16).Children(func() {
				ui.Text(c, "选择一个物品").FontSize(18).Bold()
				ui.Text(c, "点左侧卡片或列表行，查看库存、说明和直接上下游。").FontSize(12).TextColor(a.pal.muted)
			})
			return
		}
		ui.Scroll(c).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Padding(14, 16, 16, 16).Gap(14).Children(func() {
				a.storageDetailHead(c, row)
				a.storageDetailStats(c, row)
				a.storageDetailDesc(c, row)
				a.storageDetailUsage(c, row)
				a.storageDetailUpstream(c, row, rows)
				a.storageDetailDownstream(c, row, rows)
			})
		})
	})
}

func (a *nativeApp) storageDetailHead(c *ui.Context, row *nativeStorageRow) {
	ui.Row(c).FillWidth().AlignItems(ui.Start).Gap(12).Children(func() {
		a.image(c, a.storageIcon(row), 56, 56, nativeInitial(row.Item.Name))
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, row.Item.Name).FontSize(20).Bold().LineHeight(1.25)
			ui.Row(c).FillWidth().Wrap().Gap(4).Margin(5, 0, 0, 0).Children(func() {
				a.storageDetailTag(c, fallback(row.Group, "其他"), false)
				if row.Item.Rarity > 0 {
					a.storageDetailTag(c, fmt.Sprintf("%d 星", row.Item.Rarity), false)
				}
				if row.FromSeed {
					a.storageDetailTag(c, "种子仓", true)
				}
			})
		})
	})
}

func (a *nativeApp) storageDetailTag(c *ui.Context, text string, quiet bool) {
	background := a.pal.surface
	border := ui.Transparent
	if quiet {
		background = ui.Transparent
		border = a.pal.line
	}
	ui.Text(c, text).FontSize(11).TextColor(a.pal.muted).NoWrap().Padding(1, 7).
		Radius(999).Background(background).Border(1, border)
}

func (a *nativeApp) storageDetailStats(c *ui.Context, row *nativeStorageRow) {
	have := a.stock[row.Item.Name]
	if have <= 0 {
		have = row.Count
	}
	ui.Row(c).FillWidth().Gap(6).Children(func() {
		a.storageDetailStat(c, "拥有", a.fmtCount(have))
		a.storageDetailStat(c, "用途分组", fallback(row.Group, "—"))
		a.storageDetailStat(c, "稀有度", rarityText(row.Item.Rarity))
	})
}

func (a *nativeApp) storageDetailStat(c *ui.Context, label, value string) {
	ui.Box(c).Grow(1).MinWidth(0).Children(func() {
		ui.Column(c).FillWidth().Padding(8, 9).Gap(3).Background(a.pal.surface).Radius(10).Children(func() {
			ui.Text(c, label).FontSize(10.5).TextColor(a.pal.muted).NoWrap()
			ui.Text(c, value).FontSize(14).Bold().LineHeight(1.35)
		})
	})
}

func (a *nativeApp) storageSection(c *ui.Context, title, count string) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
		ui.Text(c, title).FontSize(13).Bold()
		if count != "" {
			ui.Text(c, count).FontSize(11).TextColor(a.pal.muted).NoWrap()
		}
	})
}

func (a *nativeApp) storageSectionBlock(c *ui.Context, body func()) {
	ui.Column(c).FillWidth().BorderWidth(1, 0, 0, 0).BorderColor(a.pal.line).
		Padding(14, 0, 0, 0).Gap(8).Children(body)
}

func (a *nativeApp) storageDetailDesc(c *ui.Context, row *nativeStorageRow) {
	detail := a.inventory.ItemDetails[fmt.Sprint(row.Item.ID)]
	craft := a.craftByName[row.Item.Name]
	if detail.Desc == "" && detail.SpecialDesc == "" && craft != nil {
		if fallbackDetail, ok := a.inventory.ItemDetails[craft.OutputID]; ok {
			detail = fallbackDetail
		}
	}
	food := a.foodByName(row.Item.Name)
	a.storageSectionBlock(c, func() {
		a.storageSection(c, "说明", "")
		if detail.Desc != "" {
			ui.Text(c, detail.Desc).FontSize(12.5).LineHeight(1.65)
		}
		if detail.SpecialDesc != "" {
			ui.Text(c, detail.SpecialDesc).FontSize(12).TextColor(a.pal.muted).LineHeight(1.65).
				Padding(0, 0, 0, 9).BorderWidth(0, 0, 0, 2).BorderColor(a.pal.line)
		}
		if food != nil && len(food.Sources) > 0 {
			ui.Text(c, "来源："+strings.Join(food.Sources, " · ")).FontSize(12).TextColor(a.pal.muted).LineHeight(1.65).
				Padding(0, 0, 0, 9).BorderWidth(0, 0, 0, 2).BorderColor(a.pal.line)
		}
		if detail.Desc == "" && detail.SpecialDesc == "" && (food == nil || len(food.Sources) == 0) {
			ui.Text(c, "暂无说明。").FontSize(12.5).TextColor(a.pal.muted).Padding(7, 0)
		}
	})
}

func (a *nativeApp) storageDetailUsage(c *ui.Context, row *nativeStorageRow) {
	a.storageSectionBlock(c, func() {
		a.storageSection(c, "用途", "")
		ui.Text(c, fallback(row.Usage, "—")).FontSize(12.5).LineHeight(1.6)
		if row.FromSeed {
			ui.Text(c, "这是种子仓里的种子，可在家园田里播种。").FontSize(12.5).TextColor(a.pal.muted)
		}
	})
}

func (a *nativeApp) storageDetailUpstream(c *ui.Context, row *nativeStorageRow, rows []nativeStorageRow) {
	materials := []nativeMaterial{}
	craft := a.craftByName[row.Item.Name]
	food := a.foodByName(row.Item.Name)
	if craft != nil {
		materials = craft.Materials
	} else if food != nil && len(food.Recipes) > 0 {
		for _, requirement := range food.Recipes[0].Required {
			materials = append(materials, nativeMaterial{Name: requirement.Name, Quantity: requirement.Quantity})
		}
	}
	count := ""
	if len(materials) > 0 {
		count = fmt.Sprintf("%d 种材料", len(materials))
	}
	a.storageSectionBlock(c, func() {
		a.storageSection(c, "配方 · 上游", count)
		if len(materials) == 0 {
			message := "基础材料，没有可追溯的加工配方。"
			switch {
			case row.FromSeed:
				message = "种子 · 播种获取。"
			case len(a.cookingUses(row.Item.Name)) > 0:
				message = "基础食材，没有加工配方，可直接用于烹饪。"
			}
			ui.Text(c, message).FontSize(12.5).TextColor(a.pal.muted).Padding(7, 0)
			return
		}
		for _, material := range materials {
			a.storageMaterialRow(c, material, rows)
		}
	})
}

func (a *nativeApp) storageMaterialRow(c *ui.Context, material nativeMaterial, rows []nativeStorageRow) {
	have := a.stock[material.Name]
	short := have < material.Quantity
	countColor := a.pal.muted
	if short {
		countColor = a.pal.accent
	}
	clickable := a.storageRowByName(material.Name) != nil
	container := ui.ButtonBase(c).FillWidth().Padding(7, 0).Background(ui.Transparent).
		BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).AlignItems(ui.Center).Gap(9).Children(func() {
		a.image(c, a.storageImageByName(material.Name), 28, 28, nativeInitial(material.Name))
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, material.Name).FontSize(12.5).Bold()
			sub := "库存足够"
			if short {
				sub = "缺 " + a.fmtCount(material.Quantity-have)
			}
			ui.Text(c, sub).FontSize(10.5).TextColor(map[bool]ui.Color{true: a.pal.accent, false: a.pal.muted}[short])
		})
		ui.Row(c).AlignItems(ui.Baseline).Gap(2).Children(func() {
			ui.Text(c, a.fmtCount(have)).FontSize(11.5).Bold().TextColor(countColor)
			ui.Text(c, " / "+a.fmtCount(material.Quantity)).FontSize(11.5).TextColor(countColor)
		})
	})
	if !clickable {
		container.Cursor(ui.CursorDefault)
		return
	}
	if container.Hovered() {
		container.Background(a.pal.hover)
	}
	if container.Clicked() {
		a.storage.selected = material.Name
		a.storage.detailOpen = true
	}
}

type storageCookUse struct {
	Food     nativeFood
	Quantity float64
}

func (a *nativeApp) cookingUses(name string) []storageCookUse {
	if a.homestead == nil {
		return nil
	}
	out := []storageCookUse{}
	seen := map[string]bool{}
	for _, food := range a.homestead.Foods {
		if food.ID == "" || seen[food.ID] {
			continue
		}
		for _, recipe := range food.Recipes {
			for _, requirement := range recipe.Required {
				if requirement.Name != name {
					continue
				}
				seen[food.ID] = true
				out = append(out, storageCookUse{Food: food, Quantity: requirement.Quantity})
				break
			}
			if seen[food.ID] {
				break
			}
		}
	}
	return out
}

func (a *nativeApp) storageDetailDownstream(c *ui.Context, row *nativeStorageRow, rows []nativeStorageRow) {
	uses := a.craftUses(row.Item.Name)
	cookUses := a.cookingUses(row.Item.Name)
	count := ""
	if len(uses)+len(cookUses) > 0 {
		count = fmt.Sprintf("%d 条配方", len(uses)+len(cookUses))
	}
	a.storageSectionBlock(c, func() {
		a.storageSection(c, "用于 · 下游", count)
		if len(uses)+len(cookUses) == 0 {
			ui.Text(c, "没有直接下游，可能是成品或收藏品。").FontSize(12.5).TextColor(a.pal.muted).Padding(7, 0)
			return
		}
		for _, use := range uses {
			quantity := 0.0
			for _, material := range use.Materials {
				if material.Name == row.Item.Name {
					quantity = material.Quantity
					break
				}
			}
			craftUse := use
			b := ui.ButtonBase(c).FillWidth().Padding(7, 0).Background(ui.Transparent).
				BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).AlignItems(ui.Center).Gap(9).Children(func() {
				a.image(c, nativeDataImagePath(craftUse.Image), 28, 28, nativeInitial(craftUse.Name))
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, craftUse.Name).FontSize(12.5).Bold()
					ui.Text(c, fallback(nativeJoin(craftUse.Facilities, " · "), "加工")).FontSize(10.5).TextColor(a.pal.muted)
				})
				ui.Text(c, "×"+a.fmtCount(quantity)).FontSize(11.5).TextColor(a.pal.muted).NoWrap()
				ui.Text(c, "加工").FontSize(11).TextColor(a.pal.muted).Width(34).TextAlign(ui.End)
			})
			if b.Hovered() {
				b.Background(a.pal.hover)
			}
			if b.Clicked() {
				a.jumpToCraftItem(craftUse.ID)
			}
		}
		for _, use := range cookUses {
			cook := use
			c := ui.ButtonBase(c).FillWidth().Padding(7, 0).Background(ui.Transparent).
				BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).AlignItems(ui.Center).Gap(9).Children(func() {
				a.image(c, nativeDataImagePath(cook.Food.Image), 28, 28, nativeInitial(cook.Food.Name))
				ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, cook.Food.Name).FontSize(12.5).Bold()
					ui.Text(c, "烹饪 · "+cook.Food.Category).FontSize(10.5).TextColor(a.pal.muted)
				})
				ui.Text(c, "×"+a.fmtCount(cook.Quantity)).FontSize(11.5).TextColor(a.pal.muted).NoWrap()
				ui.Text(c, "料理").FontSize(11).TextColor(a.pal.muted).NoWrap().Padding(2, 7).
					Radius(999).Background(a.pal.surface)
			})
			if c.Hovered() {
				c.Background(a.pal.hover)
			}
			if c.Clicked() {
				a.openDishByID(cook.Food.ID)
			}
		}
	})
}

func (a *nativeApp) storageRowByName(name string) *nativeStorageRow {
	for i := range a.storageRows {
		if a.storageRows[i].Item.Name == name {
			return &a.storageRows[i]
		}
	}
	return nil
}

func (a *nativeApp) foodByName(name string) *nativeFood {
	if a.homestead == nil {
		return nil
	}
	for i := range a.homestead.Foods {
		if a.homestead.Foods[i].Name == name {
			return &a.homestead.Foods[i]
		}
	}
	return nil
}

// storageImageByName 给上下游行找图标：库存详情 → 加工产物图 → 料理图。
func (a *nativeApp) storageImageByName(name string) string {
	if row := a.storageRowByName(name); row != nil {
		if image := a.storageIcon(row); image != "" {
			return image
		}
	}
	if recipe := a.craftByName[name]; recipe != nil {
		if path := nativeDataImagePath(recipe.Image); path != "" {
			return path
		}
	}
	if food := a.foodByName(name); food != nil {
		if path := nativeDataImagePath(food.Image); path != "" {
			return path
		}
	}
	return ""
}

func (a *nativeApp) storageIcon(row *nativeStorageRow) string {
	if a.inventory != nil {
		if detail, ok := a.inventory.ItemDetails[fmt.Sprint(row.Item.ID)]; ok {
			if path := nativeItemIconPath(detail.Icon); path != "" {
				return path
			}
		}
	}
	if recipe := a.craftByName[row.Item.Name]; recipe != nil {
		if path := nativeDataImagePath(recipe.Image); path != "" {
			return path
		}
	}
	if food := a.foodByName(row.Item.Name); food != nil {
		if path := nativeDataImagePath(food.Image); path != "" {
			return path
		}
	}
	return ""
}

// jumpToCraftItem 从仓库详情跳到加工页的同名产物，先把会把它藏起来的筛选清掉。
func (a *nativeApp) jumpToCraftItem(id string) {
	item := a.craftByID(id)
	if item == nil {
		return
	}
	visible := false
	for _, candidate := range a.filteredCraftItems() {
		if candidate.ID == id {
			visible = true
			break
		}
	}
	if !visible {
		a.craft.query = ""
		a.craft.facility = "all"
		a.craft.tier = "all"
	}
	a.craft.selected = id
	a.craft.detailOpen = true
	a.setPage(nativePageCraft)
}

func (a *nativeApp) craftByID(id string) *nativeCraftItem {
	if a.crafting == nil {
		return nil
	}
	for i := range a.crafting.Items {
		if a.crafting.Items[i].ID == id {
			return &a.crafting.Items[i]
		}
	}
	return nil
}

// storageEllipsis 按可用宽度裁到最后一个完整字符，补省略号。
func storageEllipsis(text string, maxWidth, fontSize float32) string {
	if maxWidth <= 0 {
		return text
	}
	runes := []rune(text)
	used := float32(0)
	cut := len(runes)
	for i, r := range runes {
		width := fontSize
		if r < 128 {
			width = fontSize * 0.58
		}
		if used+width > maxWidth {
			cut = i
			break
		}
		used += width
	}
	if cut >= len(runes) {
		return text
	}
	if cut > 0 {
		cut--
	}
	return string(runes[:cut]) + "…"
}

func seedSuffix(fromSeed bool) string {
	if fromSeed {
		return " · 种子仓"
	}
	return ""
}

func rarityText(rarity int) string {
	if rarity <= 0 {
		return "—"
	}
	return fmt.Sprintf("%d 星", rarity)
}

func fallback(value, other string) string {
	if value == "" {
		return other
	}
	return value
}
