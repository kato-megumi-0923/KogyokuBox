package app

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

// craftFacilityFade 复刻 main 设施栏右侧的 60px 渐隐；按视口宽度取比例，
// 1260 宽时约 56px。
var craftFacilityFade = ui.LinearGradient{Angle: 90, Stops: []ui.GradientStop{
	{Color: s.RGB(0, 0, 0), At: 0},
	{Color: s.RGB(0, 0, 0), At: 0.9},
	{Color: s.Transparent, At: 1},
}}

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
			a.craft.detailOpen.Set(false)
		}
	}

	width := c.Size().Get().Width
	detailMaxHeight := a.detailPanelMaxHeight()
	avail := width - craftPagePad*2
	detailWidth := width * 0.30
	if detailWidth < craftDetailMin {
		detailWidth = craftDetailMin
	}
	if detailWidth > craftDetailMax {
		detailWidth = craftDetailMax
	}
	stacked := width <= 900
	leftWidth := avail
	if a.craft.detailOpen.Get() && !stacked {
		leftWidth = avail - detailWidth - craftDetailGap
	}
	columns := int((leftWidth + craftCardGap) / (craftCardMin + craftCardGap))
	if columns < 1 {
		columns = 1
	}
	cardWidth := (leftWidth - float32(columns-1)*craftCardGap) / float32(columns)

	ui.ScrollView().TrackScroll(a.scrollState("page:craft")).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(14, craftPagePad, 48, craftPagePad), s.Gap(14)).Children(func() {
			a.craftSummary()
			a.craftToolbar()
			listBody := func() {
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
			}
			if stacked {
				ui.Column().Style(s.Width(s.Fill), s.Gap(craftDetailGap)).Children(func() {
					listBody()
					if a.craft.detailOpen.Get() {
						a.craftDetail(items, leftWidth, detailMaxHeight, true)
					}
				})
			} else {
				ui.Row().Style(s.Width(s.Fill), s.Gap(craftDetailGap), s.Align(s.Start)).Children(func() {
					ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(listBody)
					if a.craft.detailOpen.Get() {
						a.craftDetail(items, detailWidth, detailMaxHeight, false)
					}
				})
			}
		})
	})
}

func (a *nativeApp) craftEmptyNotice(message string) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(24, 0), s.Gap(6)).Children(func() {
		ui.Text("—").Style(s.FontSize(24), s.TextColor(a.pal.muted))
		ui.Text(message).Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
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
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16), s.Padding(8, 14), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(12), s.Background(a.pal.paper), s.Overflow(s.Clip)).Children(func() {
		a.craftStat(a.fmtCount(float64(len(a.crafting.Items))), "个产物", false)
		a.craftStat(a.fmtCount(float64(ready)), "现在能搓", false)
		a.craftStat(a.fmtCount(float64(blocked)), "缺料", false)
		ui.Textf("%d 个设施 · 按设施分组", len(a.craftFacilityCounts())).
			Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis("按设施分组"), s.Grow(1))
		speed := a.settings.CraftSpeedPct
		text := fmt.Sprintf("%s%%", a.fmtCount(speed))
		speedTip := "按加工提速比例显示"
		if a.settings.CraftTimeReductPct > 0 {
			text = fmt.Sprintf("-%s%%", a.fmtCount(a.settings.CraftTimeReductPct))
			speedTip = "按加工耗时减少比例显示"
		}
		ui.Row().Style(s.Align(s.Baseline), s.Gap(6)).Children(func() {
			ui.Text("加工提速").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
			ui.Text(text).Style(s.FontSize(15), s.FontWeight(s.Bold), s.TextColor(a.pal.accent)).Tooltip(speedTip)
		})
	})
}

func (a *nativeApp) craftStat(value, label string, accent bool) {
	ui.Row().Style(s.Align(s.Baseline), s.Gap(6)).Children(func() {
		attrs := []s.Attr{s.FontSize(15), s.FontWeight(s.Bold)}
		if accent {
			attrs = append(attrs, s.TextColor(a.pal.accent))
		}
		ui.Text(value).Style(attrs...)
		ui.Text(label).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
	})
	ui.Box().Style(s.Width(1), s.Height(16), s.Background(a.pal.line))
}

func (a *nativeApp) craftToolbar() {
	ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Overflow(s.ClipX), s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
			a.craftChip("全部设施 "+fmt.Sprint(len(a.itemsOrEmpty())), a.craft.facility == "" || a.craft.facility == "all" || a.craft.facility == "全部设施", func() {
				a.craft.facility = "all"
				a.invalidate()
			})
			a.craftFacilityRail()
		})
		ui.Row().Style(s.NoShrink(true), s.Align(s.Center), s.Gap(8)).Children(func() {
			a.searchBox("搜索产物或材料", &a.craft.query)
			ui.Text("品阶").Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.NoWrap(true))
			a.craftTierMenu()
		})
		a.homeSegmentedPick(&a.craft.mode, []string{"卡片", "列表"}, func(index, _ int) {
			a.craft.mode = index
			modeName := "cards"
			if index == 1 {
				modeName = "list"
			}
			if a.settings.CraftView != modeName {
				a.settings.CraftView = modeName
				_ = (SettingsService{}).Save(a.settings)
			}
			a.invalidate()
		})
	})
}

// craftTierMenu 是品阶单选：沿用我的奇波同款下拉，弹层与触发按钮同宽。
func (a *nativeApp) craftTierMenu() {
	options := []string{"全部", "1星", "2星", "3星", "4星", "5星"}
	width := petSelectButtonWidth(a.craft.tier, 12.5, 11, 62, 0)
	a.petSelectMenu(a.craft.tier, options, petSelectConfig{
		Width:    width,
		FontSize: 12.5,
		Active:   a.craft.tier != "" && a.craft.tier != "全部",
		Label:    "craft-tier-trigger",
	}, func(value string) {
		a.craft.tier = value
		a.craft.tierOpen = false
		a.invalidate()
	})
}

// craftFacilityRail 是「全部设施」之后的设施胶囊横排。滚动条不再显示，
// 直接按住任意设施名称左右拖动；全部设施固定在最左边，不参与滚动。
func (a *nativeApp) craftFacilityRail() {
	drag := ui.NewSignal(ui.Point{})
	scroll := ui.NewScrollState()
	var scroller ui.Element
	opts := ui.DraggableOptions{
		Axis:      s.Horizontal,
		Animation: ui.Snappy,
		OnDragEnd: func(velocity ui.Point) {
			offset := drag.Peek().X
			max := scroll.MaxX()
			base := scroll.X() - offset
			if base < 0 {
				base = 0
			}
			if base > max {
				base = max
			}
			target := base
			// 甩一下时按 main / iOS 的减速曲线继续滑一段；不甩就停在松手处。
			if velocity.X < -20 || velocity.X > 20 {
				target = ui.Project(base, -velocity.X)
			}
			if target < 0 {
				target = 0
			}
			if target > max {
				target = max
			}
			drag.Set(ui.Point{})
			scroller.ScrollTo(target, 0, ui.Snappy)
		},
	}
	ui.ScrollView().Ref(&scroller).TrackScroll(scroll).Scrollbars(false).
		Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0), s.Height(32)).
		Mask(ui.Mask{Image: craftFacilityFade}).Children(func() {
		ui.Row().Style(s.Gap(6)).Children(func() {
			for _, facility := range a.craftFacilityCounts() {
				f := facility
				chip := a.craftChip(fmt.Sprintf("%s %d", f.Name, f.Count), a.craft.facility == f.Name, func() {
					a.craft.facility = f.Name
					a.invalidate()
				})
				chip.Draggable(drag, opts)
			}
		})
	})
}

func (a *nativeApp) itemsOrEmpty() []nativeCraftItem {
	if a.crafting == nil {
		return nil
	}
	return a.crafting.Items
}

// craftChip 是加工页的设施胶囊：比仓库略小一号。
func (a *nativeApp) craftChip(label string, selected bool, action func()) ui.Element {
	background := a.pal.paper
	border := a.pal.line
	color := a.pal.muted
	bold := false
	if selected {
		background = s.RGBA(0, 0, 0, 0)
		border = s.RGBA(0, 0, 0, 0)
		color = a.pal.accent
		bold = true
	}
	b := motionButton().Style(s.Padding(5, 9), s.Radius(999), s.Background(background), s.BorderWidth(1), s.BorderColor(border), s.Position(s.Relative))
	if !selected {
		// 悬浮只给中性反馈；accent 留给选中态，避免鼠标一移过去就像已经选中。
		b = b.Style(s.Hover(s.Background(a.pal.surface), s.BorderColor(a.pal.muted)))
	}
	b = b.Group().Children(func() {
		if selected {
			a.selectionPill("craft-facility", 999, a.pal.accentSoft, selectionPillMotion,
				s.BorderWidth(1), s.BorderColor(a.pal.accent),
				s.GroupHover(s.Background(mixColor(a.pal.accent, a.pal.accentSoft, 0.10))))
		}
		attrs := []s.Attr{s.FontSize(12), s.TextColor(color), s.NoWrap(true)}
		if bold {
			attrs = append(attrs, s.FontWeight(s.Bold))
		}
		ui.Text(label).Style(attrs...)
	})
	b.OnClick(func() {
		action()
	})
	return b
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
	cardAttrs := []s.Attr{
		ui.Animate(cardHoverMotion),
		s.Width(width), s.Height(craftCardHeight), s.Radius(12), s.Background(background),
		s.BorderWidth(1), s.BorderColor(border), s.Padding(12),
		s.Align(s.Stretch), s.Justify(s.Start),
		s.Pressed(s.Scale(0.985)),
	}
	if selected {
		cardAttrs = append(cardAttrs, s.Translate(0, -1), s.Shadow(s.BoxShadow{Y: 4, Blur: 14, Color: s.RGBA(189, 53, 75, 0.14)}))
	} else {
		cardAttrs = append(cardAttrs, s.Hover(s.BorderColor(mixColor(a.pal.muted, a.pal.line, 0.35)), s.Shadow(s.BoxShadow{Y: 4, Blur: 14, Color: s.RGBA(22, 22, 31, 0.08)})))
	}
	b := ui.ButtonBase().Style(cardAttrs...).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				a.image(nativeDataImagePath(item.Image), 38, 38, nativeInitial(item.Name))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
					ui.Text(item.Name).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.Ellipsis(item.Name))
					facility := nativeJoin(item.Facilities, " · ")
					ui.Text(fallback(facility, "—")).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(fallback(facility, "—")), s.MaxWidth(width-84))
				})
			})
			ui.Box().Style(s.Width(s.Fill), s.Position(s.Relative)).Children(func() {
				a.craftStatePill(info)
				stats := craftFootText(info, time.Current)
				ui.Text(stats).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.NoWrap(true), s.Position(s.Absolute), s.Right(0), s.Top(0))
			})
		})
	})
	b.OnClick(func() {
		changed := a.craft.selected != item.ID || !a.craft.detailOpen.Get()
		a.craft.selected = item.ID
		a.craft.detailOpen.Set(true)
		if changed {
			a.playPanelEnter()
		}
		a.invalidate()
	})
	if a.craft.revealID == item.ID {
		a.craft.revealID = ""
		b.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, Animation: &ui.Smooth})
	}
}

func (a *nativeApp) craftStatePill(info nativeCraftInfo) {
	text := craftStateText(info)
	background := a.pal.surface
	color := a.pal.muted
	if info.HasInfo && info.Rounds <= 0 {
		background = a.pal.accentSoft
		color = a.pal.accent
	}
	ui.Text(text).Style(s.FontSize(10.5), s.TextColor(color), s.NoWrap(true), s.AlignSelf(s.Start), s.Padding(1, 7), s.Radius(999), s.Background(background))
}

// craftTable 是五列列表：产物 / 设施 / 可做 / 单轮耗时 / 交易站价。
func (a *nativeApp) craftTable(items []*nativeCraftItem, width float32) {
	nameWidth := width * 0.42
	facilityWidth := width * 0.26
	remain := width - nameWidth - facilityWidth
	roundsWidth := remain * 0.30
	durationWidth := remain * 0.34
	priceWidth := remain - roundsWidth - durationWidth

	ui.Column().Style(s.Width(s.Fill), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(41), s.Position(s.Sticky), s.Top(0), s.ZIndex(1), s.Background(a.pal.paper), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			a.craftHeaderCell("产物", nameWidth, false)
			a.craftHeaderCell("设施", facilityWidth, false)
			a.craftHeaderCell("可做", roundsWidth, true)
			a.craftHeaderCell("单轮耗时", durationWidth, true)
			a.craftHeaderCell("交易站价", priceWidth, true)
		})
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			for i, item := range items {
				a.craftTableRow(item, nameWidth, facilityWidth, roundsWidth, durationWidth, priceWidth, i == len(items)-1)
			}
		})
	})
}

func (a *nativeApp) craftHeaderCell(label string, width float32, right bool) {
	ui.Box().Style(s.Width(width), s.Padding(0, 14)).Children(func() {
		attrs := []s.Attr{s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.muted), s.NoWrap(true)}
		if right {
			attrs = append(attrs, s.TextAlign(s.End))
		}
		ui.Text(label).Style(attrs...)
	})
}

func (a *nativeApp) craftTableRow(item *nativeCraftItem, nameWidth, facilityWidth, roundsWidth, durationWidth, priceWidth float32, last bool) {
	selected := a.craft.selected == item.ID
	background := a.pal.paper
	if selected {
		background = mixColor(a.pal.accentSoft, a.pal.paper, 0.7)
	}
	info := a.craftInfo(item)
	time := a.craftTimeInfo(item)
	rowAttrs := []s.Attr{s.Width(s.Fill), s.Padding(0), s.Background(background), s.BorderColor(a.pal.line), s.Align(s.Stretch), s.Justify(s.Start), s.BorderWidth(0, 0, borderBottom(last), 0)}
	if !selected {
		rowAttrs = append(rowAttrs, s.Hover(s.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.55))))
	}
	b := ui.ButtonBase().Style(rowAttrs...).Children(func() {
		ui.Box().Style(s.Width(nameWidth), s.Padding(11, 14), s.Overflow(s.Clip)).Children(func() {
			ui.Row().Style(s.Gap(9), s.Align(s.Center)).Children(func() {
				a.image(nativeDataImagePath(item.Image), 26, 26, nativeInitial(item.Name))
				ui.Column().Style(s.MinWidth(0), s.Gap(2)).Children(func() {
					titleColor := a.pal.ink
					if selected {
						titleColor = a.pal.accent
					}
					ui.Text(item.Name).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(titleColor), s.Ellipsis(item.Name))
					sub := nativeJoin([]string{item.Tier, item.Category}, " · ")
					ui.Text(fallback(sub, "—")).Style(s.FontSize(11), s.TextColor(a.pal.muted))
				})
			})
		})
		ui.Box().Style(s.Width(facilityWidth), s.Padding(11, 14)).Children(func() {
			facility := nativeJoin(item.Facilities, " / ")
			ui.Text(fallback(facility, "—")).Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(fallback(facility, "—")), s.MaxWidth(facilityWidth-28))
		})
		ui.Box().Style(s.Width(roundsWidth), s.Padding(11, 14)).Children(func() {
			attrs := []s.Attr{s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true)}
			if info.HasInfo && info.Rounds == 0 {
				attrs = append(attrs, s.TextColor(a.pal.accent))
			}
			ui.Text(craftRoundsText(info)).Style(attrs...)
		})
		ui.Box().Style(s.Width(durationWidth), s.Padding(11, 14)).Children(func() {
			el := ui.Text(fmtDuration(time.Current)).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
			if time.Base > 0 {
				el.Tooltip("初始 " + fmtDuration(time.Base))
			}
		})
		ui.Box().Style(s.Width(priceWidth), s.Padding(11, 14)).Children(func() {
			el := ui.Text(priceText(item.SellPrice)).Style(s.FontSize(13), s.TextAlign(s.End), s.NoWrap(true))
			if item.SellPrice != nil && *item.SellPrice > 0 {
				el.Tooltip("交易站挂牌卖价")
			}
		})
	})
	b.OnClick(func() {
		changed := a.craft.selected != item.ID || !a.craft.detailOpen.Get()
		a.craft.selected = item.ID
		a.craft.detailOpen.Set(true)
		if changed {
			a.playPanelEnter()
		}
		a.invalidate()
	})
	if a.craft.revealID == item.ID {
		a.craft.revealID = ""
		b.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, Animation: &ui.Smooth})
	}
}

func (a *nativeApp) craftDetail(items []*nativeCraftItem, width, maxHeight float32, stacked bool) {
	ui.Shortcut(0, ui.KeyEscape, func() {
		if a.page.Peek() == nativePageCraft && a.craft.detailOpen.Peek() && !a.settingsOpen.Peek() {
			a.craft.selected = ""
			a.craft.detailOpen.Set(false)
			a.invalidate()
		}
	})
	var item *nativeCraftItem
	for _, candidate := range items {
		if candidate.ID == a.craft.selected {
			item = candidate
			break
		}
	}
	detailKey := "craft-detail:empty"
	if item != nil {
		detailKey = "craft-detail:" + item.ID
	}
	panelAttrs := []s.Attr{
		s.Width(width),
		s.Background(a.pal.paper),
		s.BorderWidth(1),
		s.BorderColor(a.pal.line),
		s.Radius(16),
		s.Overflow(s.Clip),
		a.panelEnterStyle(),
	}
	if !stacked {
		panelAttrs = append(panelAttrs, s.MaxHeight(maxHeight), s.Position(s.Sticky), s.Top(12))
	}
	ui.Column().Style(panelAttrs...).Label("craft-detail-panel").Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(12, 16), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text("产物详情").Style(s.FontSize(12), s.TextColor(a.pal.muted))
			ui.Box().Style(s.Grow(1))
			a.detailCloseButton(func() {
				a.craft.selected = ""
				a.craft.detailOpen.Set(false)
				a.invalidate()
			})
		})
		if item == nil {
			ui.Column().Style(s.Justify(s.Center), s.Gap(8), s.Padding(24, 16)).Children(func() {
				ui.Text("选择一个产物").Style(s.FontSize(18), s.FontWeight(s.Bold))
				ui.Text("点左侧卡片或列表行，查看配方、说明和直接上下游。").Style(s.FontSize(12), s.TextColor(a.pal.muted))
			})
			return
		}
		body := func() {
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(14, 16, 16, 16), s.Gap(14)).Children(func() {
				a.craftDetailHead(item)
				a.craftDetailStats(item)
				a.craftDetailMaterials(item, items)
				a.craftDetailDesc(item)
				a.craftDetailUses(item, items)
			})
		}
		if stacked {
			body()
		} else {
			ui.ScrollView().TrackScroll(a.scrollState(detailKey)).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(body)
		}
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
	currentTip := "按当前加工提速折算"
	if time.Reduction > 0 {
		currentTip = fmt.Sprintf("初始 %s，耗时减少 %s%%", fmtDuration(time.Base), a.fmtCount(time.Reduction))
	}
	stats := [][3]string{
		{"拥有", a.fmtCount(own), ""},
		{"售价", priceText(item.SellPrice), "交易站挂牌卖价"},
		{"单轮产出", "×" + a.fmtCount(outputQty), ""},
		{"当前耗时", fmtDuration(time.Current), currentTip},
		{"初始耗时", fmtDuration(time.Base), ""},
		{"最多可做", rounds, ""},
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		for start := 0; start < len(stats); start += 3 {
			begin := start
			ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
				for i := begin; i < begin+3 && i < len(stats); i++ {
					a.craftDetailStat(stats[i][0], stats[i][1], stats[i][2], i == 3)
				}
			})
		}
	})
}

func (a *nativeApp) craftDetailStat(label, value, tip string, accent bool) {
	ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8, 9), s.Gap(3), s.Background(a.pal.surface), s.Radius(10)).Children(func() {
			ui.Text(label).Style(s.FontSize(10.5), s.TextColor(a.pal.muted), s.NoWrap(true))
			attrs := []s.Attr{s.FontSize(14), s.FontWeight(s.Bold), s.LineHeight(1.35)}
			if accent {
				attrs = append(attrs, s.TextColor(a.pal.accent))
			}
			el := ui.Text(value).Style(attrs...)
			if tip != "" {
				el.Tooltip(tip)
			}
		})
	})
}

func (a *nativeApp) craftDetailSectionHead(title, count string) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
		ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold))
		if count != "" {
			ui.Text(count).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.NoWrap(true))
		}
	})
}

func (a *nativeApp) craftDetailSectionBlock(body func()) {
	ui.Column().Style(s.Width(s.Fill), s.BorderColor(a.pal.line), s.Padding(14, 0, 0, 0), s.Gap(8), s.BorderWidth(1, 0, 0, 0)).Children(body)
}

func (a *nativeApp) craftDetailMaterials(item *nativeCraftItem, items []*nativeCraftItem) {
	count := ""
	if len(item.Materials) > 0 {
		count = fmt.Sprintf("%d 种材料", len(item.Materials))
	}
	a.craftDetailSectionBlock(func() {
		a.craftDetailSectionHead("配方 · 上游", count)
		if len(item.Materials) == 0 {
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
	storageRow := a.storageRowByName(material.Name)
	clickable := recipe != nil || storageRow != nil
	cursor := s.CursorDefault
	if clickable {
		cursor = s.CursorPointer
	}
	borderWidth := float32(1)
	if last {
		borderWidth = float32(0)
	}
	rowAttrs := []s.Attr{
		s.Width(s.Fill), s.Padding(7, 4), s.Radius(9), s.Background(s.Transparent),
		s.BorderColor(a.pal.line), s.Align(s.Center), s.Gap(9), s.BorderWidth(0, 0, borderWidth, 0), s.Cursor(cursor),
	}
	if clickable {
		rowAttrs = append(rowAttrs, s.Hover(s.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.58))), ui.Animate(buttonPressMotion), s.Pressed(s.Scale(0.992)))
	}
	row := ui.ButtonBase().Style(rowAttrs...).Children(func() {
		a.image(a.storageImageByName(material.Name), 28, 28, nativeInitial(material.Name))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(material.Name).Style(s.FontSize(12.5), s.FontWeight(s.Bold))
			ui.Text(sub).Style(s.FontSize(10.5), s.TextColor(map[bool]s.Color{true: a.pal.accent, false: a.pal.muted}[short]))
		})
		ui.Row().Style(s.Align(s.Baseline), s.Gap(2)).Children(func() {
			haveColor := a.pal.ink
			if short {
				haveColor = a.pal.accent
			}
			ui.Text(a.fmtCount(have)).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(haveColor))
			ui.Text(" / "+a.fmtCount(need)).Style(s.FontSize(11.5), s.TextColor(countColor))
		})
	})
	switch {
	case recipe != nil:
		row.Tooltip("查看 " + recipe.Name)
		row.OnClick(func() {
			a.jumpCraftTarget(recipe.ID, items)
		})
	case storageRow != nil:
		row.Tooltip("在仓库页查看 " + material.Name)
		row.OnClick(func() {
			a.openStorageItemByName(material.Name)
		})
	}
}

// openStorageItemByName 从加工详情跳到仓库中的同名物品；被搜索或分组藏住时先清筛选。
func (a *nativeApp) openStorageItemByName(name string) {
	if a.storageRowByName(name) == nil {
		return
	}
	visible := false
	for _, row := range a.filteredStorageRows() {
		if row.Item.Name == name {
			visible = true
			break
		}
	}
	if !visible {
		a.storage.query = ""
		a.storage.group = "all"
	}
	a.storage.selected = name
	a.storage.revealName = name
	a.storage.detailOpen.Set(true)
	a.setPage(nativePageStorage)
}

// jumpCraftTarget 在目标仍可见时只切换选中；被筛掉才清筛选后跳转。
func (a *nativeApp) jumpCraftTarget(id string, items []*nativeCraftItem) {
	for _, item := range items {
		if item.ID == id {
			if a.craft.selected != id {
				a.craft.selected = id
				a.playPanelEnter()
			}
			a.craft.revealID = id
			a.invalidate()
			return
		}
	}
	a.jumpToCraftItem(id)
}

func (a *nativeApp) craftDetailDesc(item *nativeCraftItem) {
	var detail nativeItemDetail
	if a.inventory != nil {
		detail = a.inventory.ItemDetails[item.OutputID]
	}
	a.craftDetailSectionBlock(func() {
		a.craftDetailSectionHead("说明", "")
		if detail.Desc != "" {
			ui.Text(detail.Desc).Style(s.FontSize(12.5), s.LineHeight(1.65))
		}
		if detail.SpecialDesc != "" {
			ui.Text(detail.SpecialDesc).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.LineHeight(1.65), s.Padding(0, 0, 0, 9), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 0, 2))
		}
		if detail.Desc == "" && detail.SpecialDesc == "" {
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
		if len(uses)+len(cookUses) == 0 {
			ui.Text("暂未被加工或烹饪配方使用。").Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.Padding(7, 0))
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
			row := ui.ButtonBase().Style(s.Width(s.Fill), s.Padding(7, 4), s.Radius(9), s.Background(s.Transparent), s.BorderColor(a.pal.line), s.Align(s.Center), s.Gap(9), s.BorderWidth(0, 0, borderWidth, 0), s.Cursor(s.CursorPointer), s.Hover(s.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.58))), ui.Animate(buttonPressMotion), s.Pressed(s.Scale(0.992))).Tooltip("查看 " + recipe.Name).Children(func() {
				a.image(nativeDataImagePath(recipe.Image), 28, 28, nativeInitial(recipe.Name))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(recipe.Name).Style(s.FontSize(12.5), s.FontWeight(s.Bold))
					ui.Text(fallback(nativeJoin(recipe.Facilities, " · "), "加工")).Style(s.FontSize(10.5), s.TextColor(a.pal.muted))
				})
				ui.Text("×"+a.fmtCount(quantity)).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.NoWrap(true))
				stateColor := a.pal.muted
				if info.HasInfo && info.Rounds <= 0 {
					stateColor = a.pal.accent
				}
				ui.Text(craftStateText(info)).Style(s.FontSize(11), s.TextColor(stateColor), s.Width(34), s.TextAlign(s.End))
			})
			row.OnClick(func() {
				a.jumpCraftTarget(recipe.ID, items)
			})
		}
		for i, use := range cookUses {
			cook := use
			borderWidth := float32(1)
			if i == len(cookUses)-1 {
				borderWidth = float32(0)
			}
			cookSub := nativeJoin([]string{"烹饪", cook.Food.Category}, " · ")
			row := ui.ButtonBase().Style(s.Width(s.Fill), s.Padding(7, 4), s.Radius(9), s.Background(s.Transparent), s.BorderColor(a.pal.line), s.Align(s.Center), s.Gap(9), s.BorderWidth(0, 0, borderWidth, 0), s.Cursor(s.CursorPointer), s.Hover(s.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.58))), ui.Animate(buttonPressMotion), s.Pressed(s.Scale(0.992))).Tooltip("在烹饪页查看 " + cook.Food.Name).Children(func() {
				a.image(nativeDataImagePath(cook.Food.Image), 28, 28, nativeInitial(cook.Food.Name))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(cook.Food.Name).Style(s.FontSize(12.5), s.FontWeight(s.Bold))
					ui.Text(cookSub).Style(s.FontSize(10.5), s.TextColor(a.pal.muted))
				})
				ui.Text("×"+a.fmtCount(cook.Quantity)).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.NoWrap(true))
				ui.Text("料理").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.NoWrap(true), s.Padding(2, 7), s.Radius(999), s.Background(a.pal.surface))
			})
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
