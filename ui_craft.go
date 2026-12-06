package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *nativeApp) filteredCraftItems() []*nativeCraftItem {
	if a.crafting == nil {
		return nil
	}
	query := strings.TrimSpace(a.craft.query)
	out := make([]*nativeCraftItem, 0, len(a.crafting.Items))
	for i := range a.crafting.Items {
		item := &a.crafting.Items[i]
		if a.craft.facility != "" && a.craft.facility != "all" {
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
		if query != "" && !strings.Contains(item.Name, query) {
			continue
		}
		out = append(out, item)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Tier != out[j].Tier {
			return out[i].Tier > out[j].Tier
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func (a *nativeApp) craftPage(c *ui.Context) {
	items := a.filteredCraftItems()
	if a.craft.selected == "" && len(items) > 0 {
		a.craft.selected = items[0].ID
	}

	ui.Column(c).Fill().Padding(14, 36, 22, 36).Gap(14).Children(func() {
		a.craftHeader(c)
		a.craftSummary(c)
		a.craftToolbar(c)
		ui.Row(c).Grow(1).MinHeight(0).Gap(18).Clip().Children(func() {
			ui.Box(c).Grow(1).MinWidth(0).MinHeight(0).Clip().Children(func() {
				switch {
				case len(items) == 0:
					a.emptyState(c, "没有匹配的产物，换个设施或关键词。")
				case a.craft.mode == 1:
					ui.List(c, &a.craft.list, len(items), func(i int) {
						a.craftListRow(c, items[i])
					}).Grow(1)
				default:
					ui.GridView(c, &a.craft.grid, len(items), 246, 146, func(i int) {
						a.craftCard(c, items[i])
					}).Gap(12).Grow(1)
				}
			})
			a.craftDetail(c, items)
		})
		if a.crafting != nil {
			ui.Text(c, "加工数据：web/data/crafting.json · 共 "+fmt.Sprint(a.crafting.Count)+" 个产物").
				FontSize(11).TextColor(a.pal.muted)
		}
	})
}

func (a *nativeApp) craftHeader(c *ui.Context) {
	ui.Row(c).FillWidth().AlignItems(ui.End).Gap(18).Children(func() {
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, "加工").FontSize(30).Bold().LineHeight(1.15)
			ui.Text(c, "家园加工设施 · 原生界面").FontSize(13).TextColor(a.pal.muted)
		})
		ui.SearchField(c, &a.craft.query).Width(280).Placeholder("搜索加工产物")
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
	ui.Row(c).FillWidth().Gap(10).Children(func() {
		a.statCard(c, "产物", fmt.Sprint(a.crafting.Count), "个")
		a.statCard(c, "现在能搓", fmt.Sprint(ready), "库存足够")
		a.statCard(c, "缺料", fmt.Sprint(blocked), "至少缺一种")
		a.statCard(c, "加工提速", fmt.Sprintf("%.0f%%", a.settings.CraftSpeedPct), "当前设置")
		ui.Text(c, "按当前库存计算，未计加工队列").FontSize(11).TextColor(a.pal.muted).Margin(4, 0, 0, 4)
	})
}

func (a *nativeApp) craftToolbar(c *ui.Context) {
	ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Center).Children(func() {
		ui.ScrollHorizontal(c).Grow(1).Height(34).Children(func() {
			ui.Row(c).Gap(6).Children(func() {
				a.chip(c, "全部设施", a.craft.facility == "all", "", func() { a.craft.facility = "all" })
				for _, facility := range a.craftFacilities() {
					f := facility
					a.chip(c, f, a.craft.facility == f, "", func() { a.craft.facility = f })
				}
			})
		})
		ui.Select(c, &a.craft.tier, []string{"全部", "5星", "4星", "3星", "2星", "1星"}).Width(92)
		ui.Tabs(c, &a.craft.mode, "卡片", "列表").Width(140)
	})
}

func (a *nativeApp) craftFacilities() []string {
	if a.crafting == nil {
		return nil
	}
	counts := map[string]int{}
	order := []string{}
	for i := range a.crafting.Items {
		for _, facility := range a.crafting.Items[i].Facilities {
			if counts[facility] == 0 {
				order = append(order, facility)
			}
			counts[facility]++
		}
	}
	sort.SliceStable(order, func(i, j int) bool {
		if counts[order[i]] != counts[order[j]] {
			return counts[order[i]] > counts[order[j]]
		}
		return order[i] < order[j]
	})
	return order
}

func (a *nativeApp) craftCard(c *ui.Context, item *nativeCraftItem) {
	selected := a.craft.selected == item.ID
	border := a.pal.line
	if selected {
		border = a.pal.accent
	}
	info := a.craftInfo(item)
	time := a.craftCurrentDuration(item)
	b := ui.ButtonBase(c).FillWidth().Height(138).Radius(15).Background(a.pal.paper).
		Border(1, border).Padding(0).AlignItems(ui.Stretch).Justify(ui.Start).Children(func() {
		ui.Column(c).FillWidth().Children(func() {
			ui.Row(c).Padding(12, 12, 9, 12).Gap(11).AlignItems(ui.Start).Children(func() {
				a.image(c, nativeDataImagePath(item.Image), 52, 52, nativeInitial(item.Name))
				ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
					ui.Text(c, item.Name).FontSize(15).Bold().Ellipsis(item.Name)
					ui.Text(c, nativeJoin(item.Facilities, " · ")).FontSize(11).TextColor(a.pal.muted).Ellipsis(nativeJoin(item.Facilities, " · "))
					ui.Text(c, item.Tier+" · "+fallback(item.Category, "加工")).FontSize(10).TextColor(a.pal.muted)
				})
			})
			ui.Box(c).Grow(1)
			ui.Row(c).Padding(9, 12).BorderWidth(1, 0, 0, 0).BorderColor(a.pal.line).Children(func() {
				ui.Text(c, craftStateText(info)).FontSize(11).Bold().TextColor(a.craftStateColor(info))
				ui.Box(c).Grow(1)
				ui.Text(c, craftFootText(info, time)).FontSize(11).TextColor(a.pal.muted)
			})
		})
	})
	if b.Hovered() && !selected {
		b.BorderColor(a.pal.muted)
	}
	if b.Clicked() {
		a.craft.selected = item.ID
	}
}

func (a *nativeApp) craftListRow(c *ui.Context, item *nativeCraftItem) {
	selected := a.craft.selected == item.ID
	bg := ui.Transparent
	if selected {
		bg = a.pal.accentSoft
	}
	info := a.craftInfo(item)
	b := ui.ButtonBase(c).FillWidth().Height(56).Padding(9, 12).Radius(10).Background(bg).Children(func() {
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			a.image(c, nativeDataImagePath(item.Image), 34, 34, nativeInitial(item.Name))
			ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
				ui.Text(c, item.Name).FontSize(13).Bold().Ellipsis(item.Name)
				ui.Text(c, nativeJoin(item.Facilities, " / ")).FontSize(11).TextColor(a.pal.muted)
			})
			ui.Text(c, craftStateText(info)).Width(50).FontSize(11).Bold().TextColor(a.craftStateColor(info))
			ui.Text(c, craftRoundsText(info)).Width(60).FontSize(12)
			ui.Text(c, fmtDuration(a.craftCurrentDuration(item))).Width(80).FontSize(11).TextColor(a.pal.muted)
			ui.Text(c, priceText(item.SellPrice)).Width(90).FontSize(11).TextColor(a.pal.muted)
		})
	})
	if b.Hovered() && !selected {
		b.Background(a.pal.hover)
	}
	if b.Clicked() {
		a.craft.selected = item.ID
	}
}

func (a *nativeApp) craftDetail(c *ui.Context, items []*nativeCraftItem) {
	var item *nativeCraftItem
	for _, candidate := range items {
		if candidate.ID == a.craft.selected {
			item = candidate
			break
		}
	}
	ui.Column(c).Width(370).FillHeight().Background(a.pal.paper).Border(1, a.pal.line).Radius(16).
		Padding(18).Gap(10).Children(func() {
		if item == nil {
			ui.Text(c, "产物详情").FontSize(11).TextColor(a.pal.muted)
			ui.Text(c, "选择一个产物").FontSize(21).Bold()
			ui.Text(c, "点左侧卡片或列表行，查看配方、说明和上下游。").FontSize(12).TextColor(a.pal.muted)
			return
		}
		a.detailHeader(c, nativeDataImagePath(item.Image), item.Name, item.Tier+" · "+fallback(item.Category, "加工"), nativeInitial(item.Name))
		info := a.craftInfo(item)
		ui.Row(c).Gap(8).Children(func() {
			a.detailStat(c, "最多可做", craftRoundsText(info)+" 轮")
			a.detailStat(c, "单轮耗时", fmtDuration(a.craftCurrentDuration(item)))
			a.detailStat(c, "售价", priceText(item.SellPrice))
		})
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Gap(12).Children(func() {
				ui.Text(c, "配方 · 上游").FontSize(12).Bold()
				if len(item.Materials) == 0 {
					ui.Text(c, "无加工配方，直接获取。").FontSize(12).TextColor(a.pal.muted)
				}
				for _, material := range item.Materials {
					have := a.stock[material.Name]
					short := have < material.Quantity
					ui.Row(c).FillWidth().Padding(6, 8).Background(a.pal.surface).Radius(7).Children(func() {
						ui.Text(c, material.Name).FontSize(12).Grow(1)
						ui.Text(c, a.fmtCount(have)+" / "+a.fmtCount(material.Quantity)).FontSize(11).
							TextColor(map[bool]ui.Color{true: a.pal.accent, false: a.pal.muted}[short])
					})
				}
				ui.Text(c, "用于 · 下游").FontSize(12).Bold()
				uses := a.craftUses(item.Name)
				if len(uses) == 0 {
					ui.Text(c, "暂未被其他加工配方使用。").FontSize(12).TextColor(a.pal.muted)
				}
				for _, use := range uses {
					ui.Text(c, use.Name+"  ·  "+nativeJoin(use.Facilities, " / ")).FontSize(12).TextColor(a.pal.muted)
				}
				if detail, ok := a.inventory.ItemDetails[item.OutputID]; ok {
					ui.Text(c, "说明").FontSize(12).Bold()
					if detail.Desc != "" {
						ui.Text(c, detail.Desc).FontSize(13).LineHeight(1.55)
					}
					if detail.SpecialDesc != "" {
						ui.Text(c, detail.SpecialDesc).FontSize(12).TextColor(a.pal.muted).LineHeight(1.55)
					}
				}
			})
		})
	})
}

func (a *nativeApp) craftUses(name string) []*nativeCraftItem {
	if a.crafting == nil {
		return nil
	}
	out := []*nativeCraftItem{}
	for i := range a.crafting.Items {
		item := &a.crafting.Items[i]
		for _, material := range item.Materials {
			if material.Name == name {
				out = append(out, item)
				break
			}
		}
	}
	return out
}

func (a *nativeApp) craftCurrentDuration(item *nativeCraftItem) float64 {
	if item.Duration <= 0 {
		return 0
	}
	speed := a.settings.CraftSpeedPct
	if speed <= 0 {
		return item.Duration
	}
	return item.Duration / (1 + speed/100)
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

func (a *nativeApp) craftStateColor(info nativeCraftInfo) ui.Color {
	if !info.HasInfo {
		return a.pal.muted
	}
	if info.Rounds > 0 {
		return ui.Hex("#3f8a63")
	}
	return a.pal.accent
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
	if seconds < 60 {
		return fmt.Sprintf("%.0f 秒", seconds)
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
