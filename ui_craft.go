package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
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

func (a *nativeApp) craftPage() {
	c := ui.Current()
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

	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	width, _ := c.Size()
	detailMaxHeight := a.detailPanelMaxHeight()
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

	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(14, craftPagePad, 48, craftPagePad), s.Gap(14)).Children(func() {
			a.craftHeader()
			a.craftSummary()
			a.craftToolbar()
			ui.Row().Style(s.Width(s.Fill), s.Gap(craftDetailGap), s.Align(s.Start)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					switch {
					case a.crafting == nil:
						a.craftEmptyNotice(fallback(a.errorSuffix(a.craftingErr), "加工数据没有载入。"))
					case len(items) == 0:
						a.craftEmptyNotice("没有匹配的产物，换个设施或关键词。")
					case a.craft.mode == 1:
						a.craftTable(items, leftWidth)
					default:
						a.craftCardGrid(items, columns, cardWidth)
					}
				})
				if a.craft.detailOpen {
					a.craftDetail(items, detailWidth, detailMaxHeight)
				}
			})
		})
	})
}

func (a *nativeApp) craftEmptyNotice(message string) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(24, 0), s.Gap(6)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("—").Style(s.FontSize(24), s.TextColor(a.pal.muted))
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(message).Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
	})
}

func (a *nativeApp) craftHeader() {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.End), s.Padding(4, 0, 0, 0)).Children(func() {
		// TODO(mygo 1.0): ui.SearchField takes a signal in 1.0, not a pointer: keep a.craft.query in a *ui.Signal and pass it
		ui.SearchField(&a.craft.query).Placeholder("搜索产物或材料").Style(s.Width(280))
	})
}

func (a *nativeApp) craftSummary() {
	if a.crafting == nil {
		a.notice("加工数据没有载入。" + a.errorSuffix(a.craftingErr))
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
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16), s.Padding(8, 14), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(12), s.Background(a.pal.paper), s.Overflow(s.Clip)).Children(func() {
		a.craftStat(fmt.Sprint(len(a.crafting.Items)), "个产物", false)
		a.craftStat(fmt.Sprint(ready), "现在能搓", false)
		a.craftStat(fmt.Sprint(blocked), "缺料", false)
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("%d 个设施 · 按设施分组", len(a.craftFacilityCounts())).
			Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis("按设施分组"), s.Grow(1))
		speed := a.settings.CraftSpeedPct
		text := fmt.Sprintf("%.0f%%", speed)
		if a.settings.CraftTimeReductPct > 0 {
			text = fmt.Sprintf("-%.0f%%", a.settings.CraftTimeReductPct)
		}
		ui.Row().Style(s.Align(s.Baseline), s.Gap(6)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("加工提速").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
			// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(text).Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
		})
	})
}

func (a *nativeApp) craftStat(value, label string, accent bool) {
	ui.Row().Style(s.Align(s.Baseline), s.Gap(6)).Children(func() {
		text := ui.Text(value).Style(s.FontSize(15), s.FontWeight(s.Bold))
		if accent {
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			text.TextColor(a.pal.accent)
		}
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
	})
	// TODO(mygo 1.0): .Background(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Width(1), s.Height(16), s.Background(a.pal.line))
}

func (a *nativeApp) craftToolbar() {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.Height(32)).Children(func() {
			ui.Row().Style(s.Gap(6)).Children(func() {
				a.craftChip("全部设施 "+fmt.Sprint(len(a.itemsOrEmpty())), a.craft.facility == "" || a.craft.facility == "all" || a.craft.facility == "全部设施", func() {
					a.craft.facility = "all"
				})
				for _, facility := range a.craftFacilityCounts() {
					f := facility
					a.craftChip(fmt.Sprintf("%s %d", f.Name, f.Count), a.craft.facility == f.Name, func() {
						a.craft.facility = f.Name
					})
				}
			})
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("品阶").Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.NoWrap(true))
			// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep a.craft.tier in a *ui.Signal and pass it
			ui.Select(&a.craft.tier, []string{"全部", "1星", "2星", "3星", "4星", "5星"}).Style(s.FontSize(12.5))
		})
		a.homeSegmented(&a.craft.mode, []string{"卡片", "列表"})
	})
}

func (a *nativeApp) itemsOrEmpty() []nativeCraftItem {
	if a.crafting == nil {
		return nil
	}
	return a.crafting.Items
}

// craftChip 是加工页的设施胶囊：比仓库略小一号。
func (a *nativeApp) craftChip(label string, selected bool, action func()) {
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
	// TODO(mygo 1.0): .Background(background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Padding(5, 9), s.Radius(999), s.Background(background), s.BorderWidth(1), s.BorderColor(border)).Children(func() {
		// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		text := ui.Text(label).Style(s.FontSize(12), s.TextColor(color), s.NoWrap(true))
		if bold {
			// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
			text.Bold()
		}
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() && !selected {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
		b.BorderColor(a.pal.accent).Background(a.pal.surface)
	}
	b.OnClick(func() {
		action()
	})
}

func (a *nativeApp) craftCardGrid(items []*nativeCraftItem, columns int, cardWidth float32) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(craftCardGap)).Children(func() {
		for start := 0; start < len(items); start += columns {
			begin := start
			ui.Row().Style(s.Width(s.Fill), s.Gap(craftCardGap)).Children(func() {
				for i := begin; i < begin+columns && i < len(items); i++ {
					a.craftCard(items[i], cardWidth)
				}
			})
		}
	})
}

func (a *nativeApp) craftCard(item *nativeCraftItem, width float32) {
	selected := a.craft.selected == item.ID
	border := a.pal.line
	background := a.pal.paper
	if selected {
		border = a.pal.accent
		background = a.pal.accentSoft
	}
	info := a.craftInfo(item)
	time := a.craftTimeInfo(item)
	// TODO(mygo 1.0): .Background(background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Width(width), s.Height(craftCardHeight), s.Radius(12), s.Background(background), s.BorderWidth(1), s.BorderColor(border), s.Padding(12), s.Align(s.Stretch), s.Justify(s.Start)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				a.image(nativeDataImagePath(item.Image), 38, 38, nativeInitial(item.Name))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
					// TODO(mygo 1.0): .Ellipsis(item.Name) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(item.Name).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.Ellipsis(item.Name))
					facility := nativeJoin(item.Facilities, " · ")
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Ellipsis(fallback(facility, "—")) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(fallback(facility, "—")).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(fallback(facility, "—")), s.MaxWidth(width-84))
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				a.craftStatePill(info)
				ui.Box().Style(s.Grow(1))
				stats := craftFootText(info, time.Current)
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Ellipsis(stats) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(stats).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(stats), s.MaxWidth(width-116))
			})
		})
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() && !selected {
		// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
		b.BorderColor(mixColor(a.pal.muted, a.pal.line, 0.35))
	}
	// TODO(mygo 1.0): this handler changes a.craft.selected, a.craft.detailOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		a.craft.selected = item.ID
		a.craft.detailOpen = true
	})
}

func (a *nativeApp) craftStatePill(info nativeCraftInfo) {
	text := craftStateText(info)
	background := a.pal.surface
	color := a.pal.muted
	if info.HasInfo && info.Rounds <= 0 {
		background = a.pal.accentSoft
		color = a.pal.accent
	}
	// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(text).Style(s.FontSize(10.5), s.TextColor(color), s.NoWrap(true), s.Padding(1, 7), s.Radius(999), s.Background(background))
}

// craftTable 是五列列表：产物 / 设施 / 可做 / 单轮耗时 / 交易站价。
func (a *nativeApp) craftTable(items []*nativeCraftItem, width float32) {
	nameWidth := width * 0.42
	facilityWidth := width * 0.26
	remain := width - nameWidth - facilityWidth
	roundsWidth := remain * 0.30
	durationWidth := remain * 0.34
	priceWidth := remain - roundsWidth - durationWidth

	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
		// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Row().Style(s.Width(s.Fill), s.Height(41), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			a.craftHeaderCell("产物", nameWidth, false)
			a.craftHeaderCell("设施", facilityWidth, false)
			a.craftHeaderCell("可做", roundsWidth, true)
			a.craftHeaderCell("单轮耗时", durationWidth, true)
			a.craftHeaderCell("交易站价", priceWidth, true)
		})
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			for _, item := range items {
				a.craftTableRow(item, nameWidth, facilityWidth, roundsWidth, durationWidth, priceWidth)
			}
		})
	})
}

func (a *nativeApp) craftHeaderCell(label string, width float32, right bool) {
	ui.Box().Style(s.Width(width), s.Padding(0, 14)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		text := ui.Text(label).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.muted), s.NoWrap(true))
		if right {
			// TODO(mygo 1.0): .TextAlign is an attribute now: put s.TextAlign(…) in the element's Style, given a signal or a function of the state
			text.TextAlign(s.End)
		}
	})
}

func (a *nativeApp) craftTableRow(item *nativeCraftItem, nameWidth, facilityWidth, roundsWidth, durationWidth, priceWidth float32) {
	selected := a.craft.selected == item.ID
	background := a.pal.paper
	if selected {
		background = mixColor(a.pal.accentSoft, a.pal.paper, 0.7)
	}
	info := a.craftInfo(item)
	time := a.craftTimeInfo(item)
	// TODO(mygo 1.0): .Background(background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Width(s.Fill), s.Padding(0), s.Background(background), s.BorderColor(a.pal.line), s.Align(s.Stretch), s.Justify(s.Start), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Box().Style(s.Width(nameWidth), s.Padding(11, 14), s.Overflow(s.Clip)).Children(func() {
			ui.Row().Style(s.Gap(9), s.Align(s.Center)).Children(func() {
				a.image(nativeDataImagePath(item.Image), 26, 26, nativeInitial(item.Name))
				ui.Column().Style(s.MinWidth(0), s.Gap(2)).Children(func() {
					titleColor := a.pal.ink
					if selected {
						titleColor = a.pal.accent
					}
					// TODO(mygo 1.0): .TextColor(titleColor) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					// TODO(mygo 1.0): .Ellipsis(item.Name) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(item.Name).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(titleColor), s.Ellipsis(item.Name))
					sub := nativeJoin([]string{item.Tier, item.Category}, " · ")
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(fallback(sub, "—")).Style(s.FontSize(11), s.TextColor(a.pal.muted))
				})
			})
		})
		ui.Box().Style(s.Width(facilityWidth), s.Padding(11, 14)).Children(func() {
			facility := nativeJoin(item.Facilities, " / ")
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Ellipsis(fallback(facility, "—")) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(fallback(facility, "—")).Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(fallback(facility, "—")), s.MaxWidth(facilityWidth-28))
		})
		ui.Box().Style(s.Width(roundsWidth), s.Padding(11, 14)).Children(func() {
			text := ui.Text(craftRoundsText(info)).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
			if info.HasInfo && info.Rounds == 0 {
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				text.TextColor(a.pal.accent)
			}
		})
		ui.Box().Style(s.Width(durationWidth), s.Padding(11, 14)).Children(func() {
			ui.Text(fmtDuration(time.Current)).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
		})
		ui.Box().Style(s.Width(priceWidth), s.Padding(11, 14)).Children(func() {
			ui.Text(priceText(item.SellPrice)).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
		})
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() && !selected {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(a.pal.hover)
	}
	// TODO(mygo 1.0): this handler changes a.craft.selected, a.craft.detailOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		a.craft.selected = item.ID
		a.craft.detailOpen = true
	})
}

func (a *nativeApp) craftDetail(items []*nativeCraftItem, width, maxHeight float32) {
	var item *nativeCraftItem
	for _, candidate := range items {
		if candidate.ID == a.craft.selected {
			item = candidate
			break
		}
	}
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.ScrollView().Style(s.Width(width), s.MaxHeight(maxHeight), s.Position(s.Sticky), s.Top(12), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(16), s.Overflow(s.Clip)).Children(func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Padding(12, 16), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("产物详情").Style(s.FontSize(12), s.TextColor(a.pal.muted))
				ui.Box().Style(s.Grow(1))
				a.detailCloseButton(func() {
					a.craft.selected = ""
					a.craft.detailOpen = false
				})
			})
			if item == nil {
				ui.Column().Style(s.Justify(s.Center), s.Gap(8), s.Padding(24, 16)).Children(func() {
					ui.Text("选择一个产物").Style(s.FontSize(18), s.FontWeight(s.Bold))
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("点左侧卡片或列表行，查看配方、说明和直接上下游。").Style(s.FontSize(12), s.TextColor(a.pal.muted))
				})
				return
			}
			ui.Column().Style(s.Width(s.Fill), s.Padding(14, 16, 16, 16), s.Gap(14)).Children(func() {
				a.craftDetailHead(item)
				a.craftDetailStats(item)
				a.craftDetailMaterials(item, items)
				a.craftDetailDesc(item)
				a.craftDetailUses(item, items)
			})
		})
	})
}

func (a *nativeApp) craftDetailHead(item *nativeCraftItem) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(12)).Children(func() {
		a.image(nativeDataImagePath(item.Image), 56, 56, nativeInitial(item.Name))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(item.Name).Style(s.FontSize(20), s.FontWeight(s.Bold), s.LineHeight(1.25))
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(4), s.Margin(5, 0, 0, 0)).Children(func() {
				if item.Tier != "" {
					a.craftDetailTag(item.Tier, false)
				}
				if item.Category != "" {
					a.craftDetailTag(item.Category, false)
				}
				for _, facility := range item.Facilities {
					a.craftDetailTag(facility, true)
				}
			})
		})
	})
}

func (a *nativeApp) craftDetailTag(text string, quiet bool) {
	background := a.pal.surface
	border := s.Transparent
	if quiet {
		background = s.Transparent
		border = a.pal.line
	}
	// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(background) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(text).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.NoWrap(true), s.Padding(1, 7), s.Radius(999), s.Background(background), s.BorderWidth(1), s.BorderColor(border))
}

func (a *nativeApp) craftDetailStats(item *nativeCraftItem) {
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
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for start := 0; start < len(stats); start += 3 {
			begin := start
			ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				for i := begin; i < begin+3 && i < len(stats); i++ {
					a.craftDetailStat(stats[i][0], stats[i][1], i == 3)
				}
			})
		}
	})
}

func (a *nativeApp) craftDetailStat(label, value string, accent bool) {
	ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(s.Fill), s.Padding(8, 9), s.Gap(3), s.Background(a.pal.surface), s.Radius(10)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(10.5), s.TextColor(a.pal.muted), s.NoWrap(true))
			text := ui.Text(value).Style(s.FontSize(14), s.FontWeight(s.Bold), s.LineHeight(1.35))
			if accent {
				// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
				text.TextColor(a.pal.accent)
			}
		})
	})
}

func (a *nativeApp) craftDetailSectionHead(title, count string) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
		ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold))
		if count != "" {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(count).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.NoWrap(true))
		}
	})
}

func (a *nativeApp) craftDetailSectionBlock(body func()) {
	// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.BorderColor(a.pal.line), s.Padding(14, 0, 0, 0), s.Gap(8), s.BorderWidth(1, 0, 0, 0)).Children(body)
}

func (a *nativeApp) craftDetailMaterials(item *nativeCraftItem, items []*nativeCraftItem) {
	count := ""
	if len(item.Materials) > 0 {
		count = fmt.Sprintf("%d 种材料", len(item.Materials))
	}
	a.craftDetailSectionBlock(func() {
		a.craftDetailSectionHead("配方 · 上游", count)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(item.Materials) == 0 {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("无加工配方，直接获取。").Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.Padding(7, 0))
			return
		}
		for i := range item.Materials {
			a.craftMaterialRow(item.Materials[i], i == len(item.Materials)-1, items)
		}
	})
}

func (a *nativeApp) craftMaterialRow(material nativeMaterial, last bool, items []*nativeCraftItem) {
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
	// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	row := ui.ButtonBase().Style(s.Width(s.Fill), s.Padding(7, 0), s.Background(s.Transparent), s.BorderColor(a.pal.line), s.Align(s.Center), s.Gap(9), s.BorderWidth(0, 0, borderWidth, 0)).Children(func() {
		a.image(a.storageImageByName(material.Name), 28, 28, nativeInitial(material.Name))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(material.Name).Style(s.FontSize(12.5), s.FontWeight(s.Bold))
			// TODO(mygo 1.0): .TextColor(map[bool]s.Color{true: a.pal.accent, false: a.pal.muted}[short]) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(sub).Style(s.FontSize(10.5), s.TextColor(map[bool]s.Color{true: a.pal.accent, false: a.pal.muted}[short]))
		})
		ui.Row().Style(s.Align(s.Baseline), s.Gap(2)).Children(func() {
			haveColor := a.pal.ink
			if short {
				haveColor = a.pal.accent
			}
			// TODO(mygo 1.0): .TextColor(haveColor) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(a.fmtCount(have)).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(haveColor))
			// TODO(mygo 1.0): .TextColor(countColor) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(" / "+a.fmtCount(need)).Style(s.FontSize(11.5), s.TextColor(countColor))
		})
	})
	if recipe == nil {
		// TODO(mygo 1.0): .Cursor is an attribute now: put s.Cursor(…) in the element's Style, given a signal or a function of the state
		row.Cursor(s.CursorDefault)
		return
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if row.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.58))
	}
	row.OnClick(func() {
		a.jumpCraftTarget(recipe.ID, items)
	})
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

func (a *nativeApp) craftDetailDesc(item *nativeCraftItem) {
	detail := a.inventory.ItemDetails[item.OutputID]
	a.craftDetailSectionBlock(func() {
		a.craftDetailSectionHead("说明", "")
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if detail.Desc != "" {
			ui.Text(detail.Desc).Style(s.FontSize(12.5), s.LineHeight(1.65))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if detail.SpecialDesc != "" {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(detail.SpecialDesc).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.LineHeight(1.65), s.Padding(0, 0, 0, 9), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 0, 2))
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if detail.Desc == "" && detail.SpecialDesc == "" {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("暂无说明。").Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.Padding(7, 0))
		}
	})
}

func (a *nativeApp) craftDetailUses(item *nativeCraftItem, items []*nativeCraftItem) {
	uses := a.craftUses(item.Name)
	cookUses := a.cookingUses(item.Name)
	count := ""
	if len(uses)+len(cookUses) > 0 {
		count = fmt.Sprintf("%d 条配方", len(uses)+len(cookUses))
	}
	a.craftDetailSectionBlock(func() {
		a.craftDetailSectionHead("用于 · 下游", count)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(uses)+len(cookUses) == 0 {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("暂未被加工或烹饪配方使用。").Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.Padding(7, 0))
			return
		}
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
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
			// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.ButtonBase().Style(s.Width(s.Fill), s.Padding(7, 0), s.Background(s.Transparent), s.BorderColor(a.pal.line), s.Align(s.Center), s.Gap(9), s.BorderWidth(0, 0, borderWidth, 0)).Children(func() {
				a.image(nativeDataImagePath(recipe.Image), 28, 28, nativeInitial(recipe.Name))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(recipe.Name).Style(s.FontSize(12.5), s.FontWeight(s.Bold))
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(fallback(nativeJoin(recipe.Facilities, " · "), "加工")).Style(s.FontSize(10.5), s.TextColor(a.pal.muted))
				})
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("×"+a.fmtCount(quantity)).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.NoWrap(true))
				stateColor := a.pal.muted
				if info.HasInfo && info.Rounds <= 0 {
					stateColor = a.pal.accent
				}
				// TODO(mygo 1.0): .TextColor(stateColor) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(craftStateText(info)).Style(s.FontSize(11), s.TextColor(stateColor), s.Width(34), s.TextAlign(s.End))
			})
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if row.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				row.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.58))
			}
			row.OnClick(func() {
				a.jumpCraftTarget(recipe.ID, items)
			})
		}
		// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		for i, use := range cookUses {
			cook := use
			borderWidth := float32(1)
			if i == len(cookUses)-1 {
				borderWidth = float32(0)
			}
			// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			row := ui.ButtonBase().Style(s.Width(s.Fill), s.Padding(7, 0), s.Background(s.Transparent), s.BorderColor(a.pal.line), s.Align(s.Center), s.Gap(9), s.BorderWidth(0, 0, borderWidth, 0)).Children(func() {
				a.image(nativeDataImagePath(cook.Food.Image), 28, 28, nativeInitial(cook.Food.Name))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(cook.Food.Name).Style(s.FontSize(12.5), s.FontWeight(s.Bold))
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("烹饪 · "+cook.Food.Category).Style(s.FontSize(10.5), s.TextColor(a.pal.muted))
				})
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("×"+a.fmtCount(cook.Quantity)).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.NoWrap(true))
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("料理").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.NoWrap(true), s.Padding(2, 7), s.Radius(999), s.Background(a.pal.surface))
			})
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if row.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				row.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.58))
			}
			row.OnClick(func() {
				a.openDishByID(cook.Food.ID)
			})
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
