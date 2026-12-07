package main

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	guideGridGap = 12
	guideMinCard = 320
	guideColumns = 3
)

// catalogGuideContent 是「家园配置」分区：上面是劳作 / 牧场两个 tab，下面是内容网格。
func (a *nativeApp) catalogGuideContent() {
	c := ui.Current()
	if a.guides == nil {
		a.catalogPanelPlaceholder("家园配置")
		return
	}
	owned := a.guideOwnedCounts()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	width, _ := c.Size()
	avail := width - 80
	columns := int((avail + guideGridGap) / (guideMinCard + guideGridGap))
	if columns < 1 {
		columns = 1
	}
	if columns > 4 {
		columns = 4
	}
	cardWidth := (avail - float32(columns-1)*guideGridGap) / float32(columns)
	ui.ScrollView().Style(s.Grow(1)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(14), s.Padding(16, 0, 36, 0)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
				a.catalogSegmented(&a.catalogState.guideTab, []catalogSegment{
					{Label: a.guides.Homestead.Title},
					{Label: a.guideRanchLabel()},
				})
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if status := a.guideHomeStatus(); status != "" {
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(status).Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
				}
			})
			if a.catalogState.guideTab == 1 {
				a.guideRanchContent(owned, columns, cardWidth)
				return
			}
			a.guideHomesteadContent(owned, columns, cardWidth)
		})
	})
}

// guideRanchLabel 把牧场上限拼进 tab 文案，旧版就是这么写的。
func (a *nativeApp) guideRanchLabel() string {
	ranch := a.guides.Ranch
	if a.pets == nil {
		return ranch.Title
	}
	_, observed, _ := a.guideRanchOccupancy()
	if limit := exportedStationLimit(a.pets.PastureLimit, observed); limit > 0 {
		return fmt.Sprintf("%s（%d+1）", ranch.Title, limit)
	}
	if observed > 0 {
		return fmt.Sprintf("%s（≥%d 个产出位）", ranch.Title, observed)
	}
	return ranch.Title
}

func (a *nativeApp) guideHomeStatus() string {
	if a.pets == nil {
		return ""
	}
	parts := []string{}
	if a.pets.HomeLV > 0 {
		parts = append(parts, fmt.Sprintf("家园 Lv.%d", a.pets.HomeLV))
	}
	limit := 0
	used := -1
	if a.pets.HomeStationedCount >= 0 && a.pets.HomeLaborLimit > 0 {
		used = a.pets.HomeStationedCount
	}
	if limit == 0 {
		if l := exportedStationLimit(a.pets.HomeLaborLimit, 0); l > 0 {
			limit = l
		} else if l := exportedStationLimit(a.pets.HomeStationedLimit, 0); l > 0 {
			limit = l
		}
	}
	if limit > 0 {
		if used >= 0 {
			parts = append(parts, fmt.Sprintf("驻扎 %d/%d", used, limit))
		} else {
			parts = append(parts, fmt.Sprintf("驻扎上限 %d 只", limit))
		}
	}
	return strings.Join(parts, " · ")
}

func exportedStationLimit(value, minimum int) int {
	if value > 0 && value >= minimum {
		return value
	}
	return 0
}

// guideOwnedCounts 统计每种奇波在仓库里的个体数，用来挂「已有 N」。
func (a *nativeApp) guideOwnedCounts() map[int]int {
	out := map[int]int{}
	if a.pets == nil {
		return out
	}
	for _, pet := range a.pets.Pets {
		out[pet.PetID]++
	}
	return out
}

// guideRanchOccupancy 读牧场记录：产出位数量、观察到的最大位次、采集位是否已驻。
func (a *nativeApp) guideRanchOccupancy() (used int, observed int, collector bool) {
	if a.pets == nil || len(a.pets.Ranches) == 0 {
		return 0, 0, false
	}
	ranch := a.pets.Ranches[0]
	used = len(ranch.ProductPets)
	observed = used
	for _, slot := range ranch.ProductPets {
		if slot.Slot > observed {
			observed = slot.Slot
		}
	}
	collector = ranch.HarvestPetGUID != "" && ranch.HarvestPetGUID != "0"
	return
}

func (a *nativeApp) guideOverview(title string, paragraphs, pills []string) {
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(16), s.Background(a.pal.paper), s.Padding(16, 18), s.Gap(8)).Children(func() {
		ui.Text(title).Style(s.FontSize(18), s.FontWeight(s.Bold))
		for _, text := range paragraphs {
			if strings.TrimSpace(text) == "" {
				continue
			}
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.LineHeight(1.55))
		}
		if len(pills) > 0 {
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Margin(2, 0, 0, 0)).Children(func() {
				for _, text := range pills {
					// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Background(a.pal.accentSoft) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(text).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.accent), s.Padding(4, 10), s.Radius(999), s.Background(a.pal.accentSoft))
				}
			})
		}
	})
}

// guideGrid 按固定列数排卡片，最后一行补空位撑住宽度。
func (a *nativeApp) guideGrid(cards []func(*ui.Context), columns int, cardWidth float32) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(guideGridGap)).Children(func() {
		for i := 0; i < len(cards); i += columns {
			ui.Row().Style(s.Width(s.Fill), s.Gap(guideGridGap), s.Align(s.Stretch)).Children(func() {
				end := i + columns
				if end > len(cards) {
					end = len(cards)
				}
				for _, card := range cards[i:end] {
					card := card
					ui.Box().Style(s.Width(cardWidth)).Children(func() { card() })
				}
				for fill := end; fill < i+columns; fill++ {
					ui.Box().Style(s.Width(cardWidth))
				}
			})
		}
	})
}

func (a *nativeApp) guideCard(collector bool, body func()) {
	border := a.pal.line
	background := a.pal.paper
	if collector {
		border = mixColor(a.pal.accent, a.pal.line, 0.42)
		background = mixColor(a.pal.accentSoft, a.pal.paper, 0.32)
	}
	// TODO(mygo 1.0): .Border(border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(border), s.Radius(14), s.Background(background), s.Padding(14, 16), s.Gap(10)).Children(body)
}

func mixColor(over, under s.Color, weight float32) s.Color {
	blend := func(a, b uint8) uint8 { return uint8(float32(a)*weight + float32(b)*(1-weight)) }
	return s.RGBA(blend(over.R, under.R), blend(over.G, under.G), blend(over.B, under.B), 1)
}

func (a *nativeApp) guideCardHead(title, note, badge string, accentBadge bool) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Align(s.End), s.Gap(8), s.Overflow(s.Clip)).Children(func() {
			ui.Text(title).Style(s.FontSize(15), s.FontWeight(s.Bold), s.NoWrap(true))
			if note != "" {
				// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(note).Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(a.pal.accent), s.NoWrap(true))
			}
		})
		if badge != "" {
			a.guideBadge(badge, accentBadge)
		}
	})
}

func (a *nativeApp) guideBadge(text string, accent bool) {
	background := a.pal.surface
	color := a.pal.muted
	if accent {
		background = a.pal.accentSoft
		color = a.pal.accent
	}
	// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(text).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(color), s.NoWrap(true), s.Padding(2, 8), s.Radius(999), s.Background(background))
}

func (a *nativeApp) guideKibos(ids []string, owned map[int]int) {
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(6)).Children(func() {
		for _, id := range ids {
			a.guideKibo(id, owned)
		}
	})
}

// guideKibo 是一颗物种按钮：立绘 + 名字 + 绿色「已有 N」，点开图鉴详情。
func (a *nativeApp) guideKibo(id string, owned map[int]int) {
	item := a.catalogItemByID(id)
	if item == nil {
		return
	}
	count := owned[item.PetIDValue()]
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	button := ui.ButtonBase().Style(s.Padding(4, 9, 4, 5), s.Radius(10), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(a.pal.surface), s.Align(s.Center), s.Gap(6)).Children(func() {
		a.image(nativeCatalogArtPath(*item), 28, 28, nativeInitial(item.Name))
		ui.Text(item.Name).Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.NoWrap(true))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if count > 0 {
			ui.Textf("已有 %d", count).Style(s.FontSize(10.5), s.FontWeight(s.Bold), s.NoWrap(true), s.TextColor(s.Hex("#2f6b47")), s.Padding(1, 5), s.Radius(5), s.Background(s.Hex("#e4f0e8")))
		}
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if button.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
		button.BorderColor(a.pal.accent).Background(a.pal.accentSoft)
	}
	// TODO(mygo 1.0): this handler changes a.catalogState.selected, a.catalogState.detailOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	button.OnClick(func() {
		a.catalogState.selected = id
		a.catalogState.detailOpen.Set(true)
	})
}

// PetIDValue 把图鉴 id 转成数字，用来查仓库持有数。
func (item nativeCatalogItem) PetIDValue() int {
	value, _ := strconv.Atoi(item.ID)
	return value
}

func (a *nativeApp) guideReason(text string) {
	if text == "" {
		return
	}
	// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(text).Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.LineHeight(1.55))
}

func (a *nativeApp) guideMetrics(rows [][2]string) {
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Background(a.pal.surface), s.Radius(9), s.Padding(8, 10), s.Gap(4)).Children(func() {
		for _, row := range rows {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Baseline), s.Gap(8)).Children(func() {
				ui.Box().Style(s.Width(56)).Children(func() {
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(row[0]).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.NoWrap(true))
				})
				// TODO(mygo 1.0): .Ellipsis(row[1]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(row[1]).Style(s.FontSize(12), s.Grow(1), s.NoWrap(true), s.Ellipsis(row[1]))
			})
		}
	})
}

// ---------------------------------------------------------------- 牧场 tab

func (a *nativeApp) guideRanchContent(owned map[int]int, columns int, cardWidth float32) {
	ranch := a.guides.Ranch
	used, observed, collectorUsed := a.guideRanchOccupancy()
	limit := 0
	if a.pets != nil {
		limit = exportedStationLimit(a.pets.PastureLimit, observed)
	}
	slots := limit
	if slots == 0 {
		slots = observed
	}
	if slots == 0 {
		slots = len(ranch.Groups) * 3
	}
	plan := a.guideRanchPlan(ranch.Groups, slots)

	hasRanch := a.pets != nil && len(a.pets.Ranches) > 0
	capacity := ""
	switch {
	case limit > 0 && hasRanch:
		capacity = fmt.Sprintf("产出位已驻扎 %d/%d 只", used, limit)
	case limit > 0:
		capacity = fmt.Sprintf("产出位上限 %d 只", limit)
	case hasRanch:
		capacity = fmt.Sprintf("产出位已驻扎 %d 只 · 上限未导出", used)
		if observed > 0 {
			capacity += fmt.Sprintf("（至少 %d 位）", observed)
		}
	default:
		capacity = "载入牧场记录后显示驻扎数量，当前为基础参考配置。"
	}
	productCount := 0
	seen := map[string]bool{}
	for _, allocation := range plan {
		if allocation.Count == 0 {
			continue
		}
		for _, product := range allocation.Products {
			if !seen[product.Name] {
				seen[product.Name] = true
				productCount++
			}
		}
	}
	pills := []string{fmt.Sprintf("%d 个基础位 · 覆盖 %d 种产物", planBase(plan), productCount)}
	if flex := planFlex(plan); flex > 0 {
		pills = append(pills, fmt.Sprintf("%d 个弹性位 · 默认分给奶、蛋、原石、蜜汁", flex))
	}
	pills = append(pills, "日产按图鉴基础产量计算")

	collectorBadge := "全牧场提效"
	if hasRanch {
		collectorBadge = fmt.Sprintf("采集位 %d/1", boolToInt(collectorUsed))
	}

	a.guideOverview(a.guideRanchLabel(), []string{capacity}, pills)

	// 采集位在 main 里是 guide-content 的直接子卡，横跨整行；只有排班卡进网格。
	a.guideCard(true, func() {
		a.guideCardHead(ranch.Collector.Title, "", collectorBadge, true)
		a.guideKibos(ranch.Collector.Kibos, owned)
		a.guideReason(ranch.Collector.Reason)
	})
	cards := make([]func(*ui.Context), 0, len(plan))
	for _, allocation := range plan {
		allocation := allocation
		cards = append(cards, func() {
			badge := fmt.Sprintf("%d 只", allocation.Count)
			if allocation.Extra > 0 {
				badge = fmt.Sprintf("%d 只（含弹性 +%d）", allocation.Count, allocation.Extra)
			}
			a.guideCard(false, func() {
				a.guideCardHead(allocation.Group.Name, "", badge, false)
				a.guideKibos(allocation.Group.Kibos, owned)
				a.guideMetrics([][2]string{
					{"单只日产", guideDailyText(allocation.Products, 1)},
					{"合计日产", guideDailyText(allocation.Products, allocation.Count)},
				})
				a.guideReason(allocation.Group.Reason)
			})
		})
	}
	a.guideGrid(cards, columns, cardWidth)
}

type guideRanchAllocation struct {
	Group    nativeRanchGroup
	Count    int
	Extra    int
	Products []nativeCatalogRanch
}

func (a *nativeApp) guideRanchPlan(groups []nativeRanchGroup, slots int) []guideRanchAllocation {
	base := slots
	if max := len(groups) * 3; base > max {
		base = max
	}
	flex := slots - base
	allocations := make([]guideRanchAllocation, len(groups))
	for i, group := range groups {
		count := base / len(groups)
		if i < base%len(groups) {
			count++
		}
		var products []nativeCatalogRanch
		for _, id := range group.Kibos {
			if item := a.catalogItemByID(id); item != nil && len(item.Ranch) > 0 {
				products = item.Ranch
				break
			}
		}
		allocations[i] = guideRanchAllocation{Group: group, Count: count, Products: products}
	}
	flexIndexes := []int{}
	for i, allocation := range allocations {
		if allocation.Group.Flex {
			flexIndexes = append(flexIndexes, i)
		}
	}
	if len(flexIndexes) > 0 {
		for i := 0; i < flex; i++ {
			index := flexIndexes[i%len(flexIndexes)]
			allocations[index].Count++
			allocations[index].Extra++
		}
	}
	return allocations
}

func planBase(plan []guideRanchAllocation) int {
	base := 0
	for _, allocation := range plan {
		base += allocation.Count - allocation.Extra
	}
	return base
}

func planFlex(plan []guideRanchAllocation) int {
	flex := 0
	for _, allocation := range plan {
		flex += allocation.Extra
	}
	return flex
}

func guideDailyText(products []nativeCatalogRanch, factor int) string {
	if len(products) == 0 {
		return "暂无数据"
	}
	parts := make([]string, 0, len(products))
	for _, product := range products {
		parts = append(parts, fmt.Sprintf("%s %s", product.Name, trimNumber(product.ExpectedPerDay*float64(factor))))
	}
	return strings.Join(parts, " · ")
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// ------------------------------------------------------------- 劳作 tab

func (a *nativeApp) guideHomesteadContent(owned map[int]int, columns int, cardWidth float32) {
	guide := a.guides.Homestead
	hasInventory := a.pets != nil && len(a.pets.Pets) > 0
	paragraph := "载入「我的奇波」数据后，可按工种评分和对口天赋推荐仓库个体。"
	if hasInventory {
		paragraph = "优先用存档配表换算基础效果，缺项用内置参考表。总效率计入该场景适用的天赋，未计入心得、建筑加成和配方取整。返料和饱腹单列。"
	}
	paragraphs := []string{paragraph}
	if !hasInventory {
		paragraphs = append(paragraphs, guide.Summary)
	}
	a.guideOverview(guide.Title, paragraphs, nil)

	cards := make([]func(*ui.Context), 0, len(guide.Jobs))
	for _, job := range guide.Jobs {
		job := job
		cards = append(cards, func() {
			a.guideJobCard(job, owned, hasInventory)
		})
	}
	a.guideGrid(cards, columns, cardWidth)
}

func (a *nativeApp) guideJobCard(job nativeHomesteadJob, owned map[int]int, hasInventory bool) {
	a.guideCard(false, func() {
		a.guideCardHead(job.Job, job.DeploymentNote, "评分 "+job.Range, false)
		if hasInventory {
			a.guideCandidates(job)
			a.guideJobReference(job, owned)
			return
		}
		a.guideKibos(job.Kibos, owned)
		a.guideReason(job.Reason)
	})
}

// guideJobReference 是旧版的「物种参考」details，默认收起。
func (a *nativeApp) guideJobReference(job nativeHomesteadJob, owned map[int]int) {
	key := job.Job + "|reference"
	open := a.catalogState.guideOpen != nil && a.catalogState.guideOpen[key]
	arrow := "▸"
	if open {
		arrow = "▾"
	}
	head := ui.ButtonBase().Style(s.Padding(0), s.Background(s.Transparent), s.Justify(s.Start)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(arrow+" 物种参考").Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
	})
	// TODO(mygo 1.0): this handler changes a.catalogState.guideOpen, a.catalogState.guideOpen[key], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	head.OnClick(func() {
		if a.catalogState.guideOpen == nil {
			a.catalogState.guideOpen = map[string]bool{}
		}
		a.catalogState.guideOpen[key] = !open
	})
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if open {
		ui.Column().Style(s.Width(s.Fill), s.Gap(7), s.Margin(7, 0, 0, 0)).Children(func() {
			a.guideKibos(job.Kibos, owned)
			a.guideReason(job.Reason)
		})
	}
}

// guideCandidates 选出当前产出场景下效率最高的 3 只，并允许切换场景。
func (a *nativeApp) guideCandidates(job nativeHomesteadJob) {
	candidates := a.guideJobCandidates(job)
	if len(candidates) == 0 {
		a.guideReason("仓库暂无该工种的个体。")
		return
	}
	targets := job.OutputTargets
	target := targets[0]
	if a.catalogState.guideTarget != nil {
		if id, ok := a.catalogState.guideTarget[job.LaborID]; ok {
			for _, candidate := range targets {
				if candidate.ID == id {
					target = candidate
					break
				}
			}
		}
	}
	// 当前选中的场景放在第一个，排序后取前 3。
	render := func(active nativeOutputTarget) {
		ranked := make([]guideCandidateOutput, 0, len(candidates))
		for _, candidate := range candidates {
			output := a.guideOutput(candidate, active.ID, active.Field)
			ranked = append(ranked, guideCandidateOutput{Candidate: candidate, Output: output})
		}
		sort.SliceStable(ranked, func(i, j int) bool {
			left, right := ranked[i].Output.Total, ranked[j].Output.Total
			if math.IsNaN(left) {
				left = -1
			}
			if math.IsNaN(right) {
				right = -1
			}
			return left > right
		})
		limit := 3
		if len(ranked) < limit {
			limit = len(ranked)
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
			for _, row := range ranked[:limit] {
				a.guideCandidateRow(row)
			}
		})
	}

	if len(targets) == 1 {
		label := targets[0].Label
		if targets[0].Field == "AccessoryTimeReduct" {
			label += " · 锻造先锋单列，叠加规则待核"
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
			render(targets[0])
		})
		return
	}

	labels := make([]string, 0, len(targets))
	for _, target := range targets {
		labels = append(labels, target.Label)
	}
	current := target.Label
	before := current
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Row().Style(s.Width(s.Fill)).Children(func() {
			// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep current in a *ui.Signal and pass it
			ui.Select(&current, labels).Style(s.FontSize(12.5))
		})
		render(target)
	})
	if current != before {
		for _, candidate := range targets {
			if candidate.Label == current {
				if a.catalogState.guideTarget == nil {
					a.catalogState.guideTarget = map[int]int{}
				}
				a.catalogState.guideTarget[job.LaborID] = candidate.ID
				break
			}
		}
	}
}

type guideCandidate struct {
	Pet     nativePet
	Grade   int
	Talents []guideTalent
}

type guideTalent struct {
	ID      int
	Name    string
	Level   int
	LaborID int
	Effect  *guideTalentEffect
}

type guideTalentEffect struct {
	Kind    string
	Label   string
	Percent float64
}

type guideOutput struct {
	Base     float64
	Total    float64
	Label    string
	RateInfo string
	HasBase  bool
	HasTotal bool
}

type guideCandidateOutput struct {
	Candidate guideCandidate
	Output    guideOutput
}

var guidePercentPattern = regexp.MustCompile(`(\d+(?:\.\d+)?)\s*[%％]`)

// guideTalentEffect 从天赋描述里认效果，旧版同样只认百分比与关键词。
func parseGuideTalentEffect(desc string) *guideTalentEffect {
	match := guidePercentPattern.FindStringSubmatch(desc)
	if match == nil {
		return nil
	}
	percent, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return nil
	}
	kind := ""
	label := ""
	switch {
	case strings.Contains(desc, "返还"):
		kind, label = "refund", "返料"
	case strings.Contains(desc, "双倍产物") || (strings.Contains(desc, "产物") && strings.Contains(desc, "翻倍")):
		kind, label = "double", "双倍"
	case strings.Contains(desc, "饱腹值消耗"):
		kind, label = "satiety", "饱腹消耗 −"
	case strings.Contains(desc, "所需时间") || strings.Contains(desc, "间隔时间"):
		kind, label = "time", "耗时 −"
	}
	if kind == "" {
		return nil
	}
	return &guideTalentEffect{Kind: kind, Label: label, Percent: percent}
}

func (a *nativeApp) guideJobCandidates(job nativeHomesteadJob) []guideCandidate {
	if a.pets == nil {
		return nil
	}
	out := []guideCandidate{}
	for _, pet := range a.pets.Pets {
		grade := 0
		for _, labor := range pet.Labor {
			if labor.LaborID == job.LaborID {
				grade = labor.LaborGrade
				break
			}
		}
		if grade <= 0 {
			continue
		}
		talents := []guideTalent{}
		for _, raw := range pet.TalentIDs {
			talent, ok := a.pets.HomeTalents[strconv.FormatInt(raw, 10)]
			if !ok || talent.Level <= 0 {
				continue
			}
			laborID := talentPrefixToLabor[int(raw)/10000]
			if laborID != job.LaborID {
				continue
			}
			talents = append(talents, guideTalent{
				ID:      int(raw),
				Name:    talent.Name,
				Level:   talent.Level,
				LaborID: laborID,
				Effect:  parseGuideTalentEffect(talent.Desc),
			})
		}
		sort.SliceStable(talents, func(i, j int) bool { return talents[i].Level > talents[j].Level })
		out = append(out, guideCandidate{Pet: pet, Grade: grade, Talents: talents})
	}
	sort.SliceStable(out, func(i, j int) bool {
		left, right := out[i], out[j]
		if left.Grade != right.Grade {
			return left.Grade > right.Grade
		}
		leftEffect := hasGuideEffect(left.Talents)
		rightEffect := hasGuideEffect(right.Talents)
		if leftEffect != rightEffect {
			return leftEffect
		}
		if left.Pet.Grade != right.Pet.Grade {
			return left.Pet.Grade > right.Pet.Grade
		}
		if left.Pet.BoxIndex != right.Pet.BoxIndex {
			return left.Pet.BoxIndex < right.Pet.BoxIndex
		}
		return left.Pet.BoxSlot < right.Pet.BoxSlot
	})
	return out
}

func hasGuideEffect(talents []guideTalent) bool {
	for _, talent := range talents {
		if talent.Effect != nil {
			return true
		}
	}
	return false
}

// guideOutput 复刻旧版的效率换算：评分减免 × 对口天赋，双倍按期望叠乘。
func (a *nativeApp) guideOutput(candidate guideCandidate, target int, field string) guideOutput {
	out := guideOutput{}
	raw := -1
	source := ""
	if a.pets != nil {
		if byField, ok := a.pets.LaborEfficiency[strconv.Itoa(candidate.Grade)]; ok {
			if value, ok := byField[field]; ok && value >= 0 && value < 10000 {
				raw = value
				source = "存档配表"
			}
		}
	}
	if raw < 0 && a.outputRates != nil {
		if values, ok := a.outputRates.BasisPointsByScore[field]; ok && candidate.Grade > 0 && candidate.Grade <= len(values) {
			raw = values[candidate.Grade-1]
			source = "内置参考表"
		}
	}
	hasRate := raw >= 0
	if hasRate {
		out.RateInfo = fmt.Sprintf("%s = %d · %.2f%%（%s）", field, raw, float64(raw)/100, source)
	}
	if field != "maturity" && !hasRate {
		return out
	}
	scoreEffect := float64(raw) / 10000
	if field == "SeedRecycle" || field == "SeedHarvest" {
		out.Total = scoreEffect
		out.HasTotal = true
		if field == "SeedRecycle" {
			out.Label = "省种概率 +"
		} else {
			out.Label = "获种概率 +"
		}
		return out
	}

	timeReduction := 0.0
	doubleChance := 0.0
	divisor := 10000
	if target >= 10000 {
		divisor = 100
	}
	for _, talent := range candidate.Talents {
		if talent.Effect == nil || target != talent.ID/divisor {
			continue
		}
		rate := talent.Effect.Percent / 100
		if talent.Effect.Kind == "time" && rate < 1 && rate > timeReduction {
			timeReduction = rate
		}
		if talent.Effect.Kind == "double" && rate <= 1 && rate > doubleChance {
			doubleChance = rate
		}
	}
	if field == "maturity" {
		if timeReduction >= 1 {
			return out
		}
		out.Total = 1/(1-timeReduction) - 1
		out.HasTotal = true
		out.Label = "成熟阶段 +"
		return out
	}
	baseTime := 1 - scoreEffect
	if baseTime <= 0 {
		return out
	}
	remaining := baseTime
	switch field {
	case "WaterTimeReduct":
		remaining = baseTime - timeReduction
	case "AccessoryTimeReduct":
		remaining = baseTime
	default:
		remaining = baseTime * (1 - timeReduction)
	}
	out.Base = 1/baseTime - 1
	out.HasBase = true
	if remaining > 0 {
		out.Total = (1+doubleChance)/remaining - 1
		out.HasTotal = true
	}
	out.Label = "总效率 +"
	return out
}

func (a *nativeApp) guideCandidateRow(row guideCandidateOutput) {
	candidate := row.Candidate
	pet := candidate.Pet
	name := strings.TrimSpace(pet.Name)
	item := a.catalogItemByID(strconv.Itoa(pet.PetID))
	if name == "" && item != nil {
		name = item.Name
	}
	if name == "" {
		name = fmt.Sprintf("物种 %d", pet.PetID)
	}
	house := strings.TrimSpace(pet.BoxName)
	if house == "" && pet.BoxIndex > 0 {
		house = fmt.Sprintf("奇波小屋%d号", pet.BoxIndex)
	}
	location := house
	if location == "" {
		location = "未放入小屋"
	}
	if pet.BoxSlot > 0 {
		location += fmt.Sprintf(" · %d 号位", pet.BoxSlot)
	}
	building := ""
	if a.pets != nil {
		building = a.pets.BuildNames[strconv.FormatInt(pet.WorkBuildID, 10)]
	}
	if building == "" {
		if pet.RanchBlockID > 0 {
			building = "牧场"
		} else if pet.WorkBuildID > 0 || pet.InHomeHub {
			building = "劳作"
		}
	}
	if building != "" {
		location += " · " + building
	}
	species := ""
	if item != nil && item.Name != name {
		species = item.Name
	}
	if species != "" {
		location = species + " · " + location
	}

	totalText := "效果待核"
	if row.Output.HasTotal {
		totalText = fmt.Sprintf("%s%.2f%%", row.Output.Label, row.Output.Total*100)
	}
	scoreText := fmt.Sprintf("评分 %d", candidate.Grade)
	if row.Output.HasBase {
		scoreText += fmt.Sprintf(" · 基础 +%d%%", int(math.Floor(row.Output.Base*100+1e-7)))
	}

	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	button := ui.ButtonBase().Style(s.Width(s.Fill), s.Padding(7, 9), s.Radius(9), s.Background(a.pal.surface), s.BorderWidth(1), s.BorderColor(s.Transparent), s.Align(s.Start), s.Gap(7)).Children(func() {
		ui.Box().Style(s.Width(32), s.Height(34)).Children(func() {
			if item != nil {
				a.image(nativeCatalogArtPath(*item), 32, 34, nativeInitial(name))
			}
		})
		ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Justify(s.SpaceBetween), s.Gap(7)).Children(func() {
				// TODO(mygo 1.0): .Ellipsis(name) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(name).Style(s.FontSize(13), s.FontWeight(s.Bold), s.Grow(1), s.Ellipsis(name))
				ui.Column().Style(s.Gap(0), s.Align(s.End)).Children(func() {
					ui.Text(totalText).Style(s.FontSize(13), s.FontWeight(s.Bold), s.NoWrap(true))
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(scoreText).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.NoWrap(true))
				})
			})
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Ellipsis(location) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(location).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(location))
			if len(candidate.Talents) > 0 {
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(4)).Children(func() {
					for _, talent := range candidate.Talents {
						text := fmt.Sprintf("%s Lv.%d", talent.Name, talent.Level)
						if talent.Effect != nil {
							text += fmt.Sprintf(" · %s %g%%", talent.Effect.Label, talent.Effect.Percent)
						}
						ui.Text(text).Style(s.FontSize(10.5), s.FontWeight(s.Bold), s.TextColor(s.Hex("#2f6b47")), s.NoWrap(true), s.Padding(1, 5), s.Radius(5), s.Background(s.Hex("#e4f0e8")))
					}
				})
			}
		})
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if button.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
		button.BorderColor(a.pal.accent).Background(a.pal.accentSoft)
	}
	button.OnClick(func() {
		a.jumpToPetGUID(pet.GUID)
	})
}

// jumpToPetGUID 跳回「我的奇波」，先清掉会把这只藏起来的筛选。
func (a *nativeApp) jumpToPetGUID(guid string) {
	if guid == "" {
		return
	}
	a.petsState.tab = 0
	a.petsState.query = ""
	a.petsState.assignment = ""
	a.petsState.release = ""
	a.petsState.box = ""
	a.petsState.filter = newFilterState()
	a.petsState.detailOpen = true
	a.petsState.selected = guid
	a.setPage(nativePagePets)
}
