package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
)

var nativeCatalogFacetOrder = []string{
	"元素", "对决标签", "阶段", "家园工种", "战斗定位", "获得印记", "消耗印记",
	"捕捉地图", "骑乘类型", "种族", "体型", "异色", "特殊", "牧场产物", "击杀掉落", "奇波类型",
}

func (a *nativeApp) catalogElements() []string {
	if a.catalog == nil {
		return nil
	}
	seen := map[string]bool{}
	out := []string{}
	for _, item := range a.catalog.Items {
		for _, value := range item.Facets["元素"] {
			if !seen[value] {
				seen[value] = true
				out = append(out, value)
			}
		}
	}
	sort.Strings(out)
	return out
}

func (a *nativeApp) filteredCatalogItems() []nativeCatalogItem {
	if a.catalog == nil {
		return nil
	}
	query := strings.TrimSpace(a.catalogState.query)
	out := make([]nativeCatalogItem, 0, len(a.catalog.Items))
	for _, item := range a.catalog.Items {
		if a.catalogState.element != "" {
			found := false
			for _, value := range item.Facets["元素"] {
				if value == a.catalogState.element {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		if query != "" && !strings.Contains(item.Name, query) && !strings.Contains(item.Number, query) {
			continue
		}
		out = append(out, item)
	}
	sort.SliceStable(out, func(i, j int) bool {
		return catalogNumber(out[i]) < catalogNumber(out[j])
	})
	return out
}

func catalogNumber(item nativeCatalogItem) int {
	var n int
	fmt.Sscanf(item.Number, "%d", &n)
	return n
}

func (a *nativeApp) catalogPage(c *ui.Context) {
	items := a.filteredCatalogItems()
	ui.Column(c).Fill().Padding(14, 36, 22, 36).Gap(14).Children(func() {
		a.catalogHeader(c, len(items))
		a.catalogToolbar(c)
		ui.Row(c).Grow(1).MinHeight(0).Gap(18).Clip().Children(func() {
			ui.Box(c).Grow(1).MinWidth(0).MinHeight(0).Clip().Children(func() {
				if len(items) == 0 {
					a.emptyState(c, "没有匹配的奇波。")
					return
				}
				ui.Scroll(c).Grow(1).Children(func() {
					// The native scroll layer starts its content at the page origin;
					// keep the grid below the fixed header/toolbar.
					ui.Box(c).Height(190)
					ui.Grid(c).Columns(5).Gap(12).Children(func() {
						for i := range items {
							a.catalogCard(c, &items[i])
						}
					})
				})
			})
			a.catalogDetail(c, items)
		})
		if a.catalog != nil {
			ui.Text(c, fmt.Sprintf("图鉴数据：web/data/catalog.json · 共 %d 只奇波", len(a.catalog.Items))).
				FontSize(11).TextColor(a.pal.muted)
		}
	})
}

func (a *nativeApp) catalogHeader(c *ui.Context, count int) {
	ui.Row(c).FillWidth().AlignItems(ui.End).Gap(18).Children(func() {
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, "奇波图鉴").FontSize(30).Bold().LineHeight(1.15)
			ui.Text(c, fmt.Sprintf("共 %d 只 · 当前显示 %d 只", func() int {
				if a.catalog == nil {
					return 0
				}
				return len(a.catalog.Items)
			}(), count)).FontSize(13).TextColor(a.pal.muted)
		})
		ui.SearchField(c, &a.catalogState.query).Width(280).Placeholder("搜索奇波名称、编号")
	})
}

func (a *nativeApp) catalogToolbar(c *ui.Context) {
	ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
		ui.ScrollHorizontal(c).Grow(1).Height(32).Children(func() {
			ui.Row(c).Gap(6).Children(func() {
				a.chip(c, "全部元素", a.catalogState.element == "", "", func() { a.catalogState.element = "" })
				for _, element := range a.catalogElements() {
					e := element
					a.chip(c, e, a.catalogState.element == e, "", func() { a.catalogState.element = e })
				}
			})
		})
		ui.Text(c, "原生图鉴 · 筛选与详情将持续补齐").FontSize(11).TextColor(a.pal.muted)
	})
}

func (a *nativeApp) catalogCard(c *ui.Context, item *nativeCatalogItem) {
	selected := a.catalogState.selected == item.ID
	border := a.pal.line
	if selected {
		border = a.pal.accent
	}
	b := ui.ButtonBase(c).FillWidth().Height(218).Radius(15).Background(a.pal.paper).
		Border(1, border).Padding(0).AlignItems(ui.Stretch).Justify(ui.Start).Children(func() {
		ui.Column(c).FillWidth().Children(func() {
			ui.Box(c).Height(124).FillWidth().Background(a.pal.surface).Children(func() {
				ui.Box(c).Fill().Center().Children(func() {
					a.image(c, nativeCatalogArtPath(*item), 108, 108, nativeInitial(item.Name))
				})
			})
			ui.Column(c).Padding(10, 11).Gap(2).Children(func() {
				ui.Row(c).FillWidth().Children(func() {
					ui.Text(c, item.Name).FontSize(14).Bold().Ellipsis(item.Name)
					ui.Box(c).Grow(1)
					ui.Text(c, "#"+item.Number).FontSize(10).TextColor(a.pal.muted)
				})
				ui.Text(c, nativeJoin(item.Facets["元素"], " · ")+"  "+nativeJoin(item.Facets["阶段"], " · ")).
					FontSize(10).TextColor(a.pal.muted)
				ui.Text(c, nativeJoin(item.Facets["家园工种"], " · ")).FontSize(10).TextColor(a.pal.muted).Ellipsis(nativeJoin(item.Facets["家园工种"], " · "))
			})
		})
	})
	if b.Hovered() && !selected {
		b.BorderColor(a.pal.muted)
	}
	if b.Clicked() {
		a.catalogState.selected = item.ID
	}
}

func (a *nativeApp) catalogDetail(c *ui.Context, items []nativeCatalogItem) {
	var item *nativeCatalogItem
	for i := range items {
		if items[i].ID == a.catalogState.selected {
			item = &items[i]
			break
		}
	}
	ui.Column(c).Width(330).FillHeight().Background(a.pal.paper).Border(1, a.pal.line).Radius(16).
		Padding(18).Gap(10).Children(func() {
		if item == nil {
			ui.Text(c, "奇波详情").FontSize(11).TextColor(a.pal.muted)
			ui.Text(c, "选择一只奇波").FontSize(21).Bold()
			ui.Text(c, "查看属性、标签、家园工种和获取信息。").FontSize(12).TextColor(a.pal.muted)
			return
		}
		a.catalogDetailContent(c, item)
	})
}

// catalogDetailContent 是图鉴详情的正文，图鉴侧栏和星结补漏的弹层共用。
func (a *nativeApp) catalogDetailContent(c *ui.Context, item *nativeCatalogItem) {
	a.detailHeader(c, nativeCatalogArtPath(*item), item.Name, "#"+item.Number, nativeInitial(item.Name))
	ui.Scroll(c).Grow(1).Children(func() {
		ui.Column(c).Gap(10).Children(func() {
			for _, key := range nativeCatalogFacetOrder {
				values := item.Facets[key]
				if len(values) == 0 {
					continue
				}
				ui.Column(c).Gap(3).Children(func() {
					ui.Text(c, key).FontSize(10).TextColor(a.pal.muted)
					ui.Text(c, nativeJoin(values, " · ")).FontSize(12).LineHeight(1.45)
				})
			}
		})
	})
}
