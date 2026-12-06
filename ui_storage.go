package main

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

var nativeStorageGroupOrder = []string{"食材", "半成品", "矿产", "星结", "种子", "其他"}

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
	if a.storage.selected == "" && len(rows) > 0 {
		a.storage.selected = rows[0].Item.Name
	}

	ui.Column(c).Fill().Padding(14, 36, 22, 36).Gap(14).Children(func() {
		a.storageHeader(c, rows)
		a.storageSummary(c)
		a.storageToolbar(c)
		ui.Row(c).Grow(1).MinHeight(0).Gap(18).Clip().Children(func() {
			ui.Box(c).Grow(1).MinWidth(0).MinHeight(0).Clip().Children(func() {
				switch {
				case len(rows) == 0:
					a.emptyState(c, "没有匹配的物品。")
				case a.storage.mode == 1:
					ui.List(c, &a.storage.list, len(rows), func(i int) {
						a.storageListRow(c, &rows[i])
					}).Grow(1)
				default:
					ui.GridView(c, &a.storage.grid, len(rows), 238, 146, func(i int) {
						a.storageCard(c, &rows[i])
					}).Gap(12).Grow(1)
				}
			})
			a.storageDetail(c, rows)
		})
		if a.inventory != nil {
			ui.Text(c, fmt.Sprintf("数据文件：%s（右上角设置可查看）", nativeMaskPath(a.settings.InventoryJSON))).
				FontSize(11).TextColor(a.pal.muted)
		}
	})
}

func (a *nativeApp) storageHeader(c *ui.Context, rows []nativeStorageRow) {
	ui.Row(c).FillWidth().AlignItems(ui.End).Gap(18).Children(func() {
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, "仓库").FontSize(30).Bold().LineHeight(1.15)
			sub := "读自家园存档"
			if a.inventory != nil {
				sub = fmt.Sprintf("读自 %s · 家园 Lv.%d · 道具 %d 条 + 种子仓 %d 条",
					a.inventory.PlayerName, a.inventory.HomeLV, a.inventory.ItemCount, a.inventory.SeedWarehouseCount)
			}
			ui.Text(c, sub).FontSize(13).TextColor(a.pal.muted)
		})
		ui.SearchField(c, &a.storage.query).Width(280).Placeholder("搜索库存物品")
	})
	_ = rows
}

func (a *nativeApp) storageSummary(c *ui.Context) {
	if a.inventory == nil {
		a.notice(c, "还没有读到库存存档。"+a.errorSuffix(a.inventoryErr))
		return
	}
	total := 0.0
	star := 0.0
	top := ""
	topCount := 0.0
	for _, row := range a.storageRows {
		total += row.Count
		if row.Group == "星结" && strings.Contains(row.Item.Name, "星结卡") {
			star += row.Count
		}
	}
	for _, group := range nativeStorageGroupOrder {
		if a.storageGroups[group] > topCount {
			topCount = a.storageGroups[group]
			top = group
		}
	}
	ui.Row(c).FillWidth().Gap(10).Children(func() {
		a.statCard(c, "物品", a.fmtCount(float64(len(a.storageRows))), "种")
		a.statCard(c, "总件数", a.fmtCount(total), "含种子仓")
		a.statCard(c, "最多用途", fallback(top, "—"), "按件数")
		a.statCard(c, "星结卡", a.fmtCount(star), "件")
		ui.Text(c, "按件数 · 含种子仓").FontSize(11).TextColor(a.pal.muted).Margin(4, 0, 0, 4)
	})
}

func (a *nativeApp) storageToolbar(c *ui.Context) {
	ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
		ui.ScrollHorizontal(c).Grow(1).Height(34).Children(func() {
			ui.Row(c).Gap(6).Children(func() {
				a.chip(c, "全部", a.storage.group == "all", a.fmtCount(a.totalStorageCount()), func() {
					a.storage.group = "all"
				})
				for _, group := range nativeStorageGroupOrder {
					count, ok := a.storageGroups[group]
					if !ok {
						continue
					}
					g := group
					a.chip(c, group+" "+a.fmtCount(count), a.storage.group == g, "", func() {
						a.storage.group = g
					})
				}
			})
		})
		ui.Tabs(c, &a.storage.mode, "卡片", "列表").Width(140)
	})
}

func (a *nativeApp) totalStorageCount() float64 {
	total := 0.0
	for _, row := range a.storageRows {
		total += row.Count
	}
	return total
}

func (a *nativeApp) storageCard(c *ui.Context, row *nativeStorageRow) {
	selected := a.storage.selected == row.Item.Name
	border := a.pal.line
	if selected {
		border = a.pal.accent
	}
	b := ui.ButtonBase(c).FillWidth().Height(138).Radius(15).Background(a.pal.paper).
		Border(1, border).Padding(0).AlignItems(ui.Stretch).Justify(ui.Start).Children(func() {
		ui.Column(c).FillWidth().Children(func() {
			ui.Row(c).Padding(12, 12, 9, 12).Gap(11).AlignItems(ui.Start).Children(func() {
				a.image(c, a.storageIcon(row), 52, 52, nativeInitial(row.Item.Name))
				ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
					ui.Text(c, row.Item.Name).FontSize(15).Bold().Ellipsis(row.Item.Name)
					ui.Text(c, row.Group+seedSuffix(row.FromSeed)).FontSize(11).TextColor(a.pal.muted)
					ui.Text(c, row.Usage).FontSize(11).TextColor(a.pal.muted).Ellipsis(row.Usage)
				})
			})
			ui.Box(c).Grow(1)
			ui.Row(c).Padding(9, 12, 9, 12).BorderWidth(1, 0, 0, 0).BorderColor(a.pal.line).Children(func() {
				ui.Text(c, a.fmtCount(row.Count)+" 件").FontSize(12).Bold()
				ui.Box(c).Grow(1)
				ui.Text(c, "背包").FontSize(10).TextColor(a.pal.muted)
			})
		})
	})
	if b.Hovered() && !selected {
		b.BorderColor(a.pal.muted)
		b.Background(a.pal.paper)
	}
	if b.Clicked() {
		a.storage.selected = row.Item.Name
	}
}

func (a *nativeApp) storageListRow(c *ui.Context, row *nativeStorageRow) {
	selected := a.storage.selected == row.Item.Name
	bg := ui.Transparent
	if selected {
		bg = a.pal.accentSoft
	}
	b := ui.ButtonBase(c).FillWidth().Height(56).Padding(9, 12).Radius(10).Background(bg).Children(func() {
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			a.image(c, a.storageIcon(row), 34, 34, nativeInitial(row.Item.Name))
			ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
				ui.Text(c, row.Item.Name).FontSize(13).Bold().Ellipsis(row.Item.Name)
				ui.Text(c, row.Group+seedSuffix(row.FromSeed)).FontSize(11).TextColor(a.pal.muted)
			})
			ui.Text(c, a.fmtCount(row.Count)).FontSize(13).Bold()
			ui.Text(c, row.Usage).Width(320).FontSize(11).TextColor(a.pal.muted).Ellipsis(row.Usage)
		})
	})
	if b.Hovered() && !selected {
		b.Background(a.pal.hover)
	}
	if b.Clicked() {
		a.storage.selected = row.Item.Name
	}
}

func (a *nativeApp) storageDetail(c *ui.Context, rows []nativeStorageRow) {
	var row *nativeStorageRow
	for i := range rows {
		if rows[i].Item.Name == a.storage.selected {
			row = &rows[i]
			break
		}
	}
	ui.Column(c).Width(350).FillHeight().Background(a.pal.paper).Border(1, a.pal.line).Radius(16).
		Padding(18).Gap(10).Children(func() {
		if row == nil {
			ui.Text(c, "物品详情").FontSize(11).TextColor(a.pal.muted)
			ui.Text(c, "选择一个物品").FontSize(21).Bold()
			ui.Text(c, "点左侧卡片或列表行，查看库存、用途和加工配方。").FontSize(12).TextColor(a.pal.muted)
			return
		}
		a.detailHeader(c, a.storageIcon(row), row.Item.Name, row.Group+seedSuffix(row.FromSeed), nativeInitial(row.Item.Name))
		ui.Row(c).Gap(8).Children(func() {
			a.detailStat(c, "拥有", a.fmtCount(row.Count))
			a.detailStat(c, "稀有度", rarityText(row.Item.Rarity))
			a.detailStat(c, "来源", map[bool]string{true: "种子仓", false: "背包"}[row.FromSeed])
		})
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Gap(12).Children(func() {
				detail := a.inventory.ItemDetails[fmt.Sprint(row.Item.ID)]
				ui.Text(c, "用途").FontSize(12).Bold()
				ui.Text(c, fallback(row.Usage, "—")).FontSize(13)
				ui.Text(c, "说明").FontSize(12).Bold()
				if detail.Desc != "" {
					ui.Text(c, detail.Desc).FontSize(13).LineHeight(1.55)
				}
				if detail.SpecialDesc != "" {
					ui.Text(c, detail.SpecialDesc).FontSize(12).TextColor(a.pal.muted).LineHeight(1.55)
				}
				if detail.Desc == "" && detail.SpecialDesc == "" {
					ui.Text(c, "暂无说明。").FontSize(12).TextColor(a.pal.muted)
				}
				if recipe := a.craftByName[row.Item.Name]; recipe != nil {
					ui.Text(c, "配方 · 上游").FontSize(12).Bold()
					if len(recipe.Materials) == 0 {
						ui.Text(c, "无加工配方，直接获取。").FontSize(12).TextColor(a.pal.muted)
					}
					for _, material := range recipe.Materials {
						have := a.stock[material.Name]
						short := have < material.Quantity
						line := fmt.Sprintf("%s   %s / %s", material.Name, a.fmtCount(have), a.fmtCount(material.Quantity))
						ui.Text(c, line).FontSize(12).TextColor(map[bool]ui.Color{true: a.pal.accent, false: a.pal.ink}[short])
					}
				}
			})
		})
	})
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
	return ""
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
