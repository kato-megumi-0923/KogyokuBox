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
	// 卡片换成了图鉴那套大图卡，列数按可用宽度算：旧版是 auto-fill minmax(175px)。
	width, _ := c.Size()
	avail := width - 72 - 348
	const gap float32 = 12
	columns := int((avail + gap) / (cardMinWidth + gap))
	if columns < 2 {
		columns = 2
	}
	if columns > 6 {
		columns = 6
	}
	cardWidth := (avail - float32(columns-1)*gap) / float32(columns)
	ui.Column(c).Fill().Padding(14, 36, 22, 36).Gap(14).Children(func() {
		a.catalogHeader(c, len(items))
		a.catalogToolbar(c)
		ui.Row(c).Grow(1).FillHeight().MinHeight(0).Gap(18).Children(func() {
			// 和「我的奇波」同样的三层：Row > Column > 滚动区。
			// Row 里 Grow 是横向的，高度必须显式 FillHeight，否则列高等于内容高，
			// 滚动区会被竖直居中，首行永远在视口外。
			ui.Column(c).Grow(1).FillHeight().MinHeight(0).MinWidth(0).Clip().Children(func() {
				if len(items) == 0 {
					a.emptyState(c, "没有匹配的奇波。")
					return
				}
				a.catalogGrid(c, items, columns, cardWidth, gap)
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

func (a *nativeApp) catalogCard(c *ui.Context, item *nativeCatalogItem, width float32) {
	model := a.catalogCardModel(item)
	a.cardView(c, model, width, a.catalogState.selected == item.ID, func() {
		a.catalogState.selected = item.ID
	})
}

// catalogGrid 按行铺卡片。用 Scroll 而不是虚拟 List：List 量到的高度是整窗，
// 在自己的容器里会被上下居中，首行美术区就被顶出去了。
func (a *nativeApp) catalogGrid(c *ui.Context, items []nativeCatalogItem, columns int, cardWidth, gap float32) {
	ui.Scroll(c).Grow(1).Children(func() {
		ui.Column(c).FillWidth().Gap(gap).Padding(2, 0, 10, 0).Children(func() {
			for start := 0; start < len(items); start += columns {
				begin := start
				ui.Row(c).FillWidth().Gap(gap).Children(func() {
					for i := begin; i < begin+columns && i < len(items); i++ {
						a.catalogCard(c, &items[i], cardWidth)
					}
				})
			}
		})
	})
}

// catalogListRow 是窄窗口时的列表行形态，交给共享列表用；图鉴目前用不到，
// 但 collectionView 要求两种形态都能画，先给一行最简信息。
func (a *nativeApp) catalogListRow(c *ui.Context, item *nativeCatalogItem) {
	ui.Row(c).FillWidth().Height(48).Gap(10).AlignItems(ui.Center).Children(func() {
		a.image(c, nativeCatalogArtPath(*item), 34, 34, nativeInitial(item.Name))
		ui.Text(c, item.Name).FontSize(13).Bold().Grow(1)
		ui.Text(c, "#"+item.Number).FontSize(11).TextColor(a.pal.muted)
	})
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
