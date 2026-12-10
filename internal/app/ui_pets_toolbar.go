package app

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type petMenuChoice struct {
	Value string
	Label string
}

var (
	iconSparkle   = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l2.2 6.2L20.5 12l-6.3 2.8L12 21l-2.2-6.2L3.5 12l6.3-2.8z"/></svg>`))
	iconHouse     = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 10.5L12 3l9 7.5"/><path d="M5 9.5V20a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V9.5"/><path d="M9.5 21v-6h5v6"/></svg>`))
	iconShield    = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3l7 3v5c0 5-3.2 8.4-7 10-3.8-1.6-7-5-7-10V6l7-3z"/></svg>`))
	iconBriefcase = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="7" width="18" height="13" rx="2"/><path d="M8 7V5a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/><path d="M3 12h18"/></svg>`))
	iconSort      = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M7 4v16"/><path d="M3 8l4-4 4 4"/><path d="M17 20V4"/><path d="M13 16l4 4 4-4"/></svg>`))
)

var petElementChoices = []petMenuChoice{
	{"火", "火"}, {"水", "水"}, {"冰", "冰"}, {"风", "风"}, {"木", "木"},
	{"地", "地"}, {"雷", "雷"}, {"光", "光"}, {"暗", "暗"}, {"无", "无"},
}

var petAssignmentChoices = []petMenuChoice{
	{"home", "劳作"}, {"home-idle", "劳作·无业"}, {"ranch", "牧场"}, {"unassigned", "未派驻"},
}

var petReleaseChoices = []petMenuChoice{
	{"", "全部"}, {"safe_release", "放心放生"}, {"fodder_optional", "狗粮备选"},
	{"value_protect", "建议保留"}, {"hard_protect", "硬保护"},
}

func (a *nativeApp) petsToolbar() {
	c := ui.Current()
	toolbarWidth := c.Size().Get().Width - 84
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(toolbarWidth), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			querySig := ui.NewSignal(a.petsState.query)
			a.searchField("搜索名称、编号或词条", querySig, s.Basis(216), s.MinWidth(150), s.MaxWidth(216), s.Shrink(1), s.Height(38))
			ui.Effect(func() {
				if v := querySig.Get(); v != a.petsState.query {
					a.petsState.query = v
					a.invalidateSearch("搜索名称、编号或词条")
				}
			})

			if a.petsState.filter.Values["元素"] == nil {
				a.petsState.filter.Values["元素"] = map[string]bool{}
			}
			a.petMultiToolbarMenu("pet-element", "全部元素", petElementChoices, a.petsState.filter.Values["元素"])

			a.petHouseToolbarMenu()

			a.petReleaseToolbarMenu()

			if a.petsState.assignments == nil {
				a.petsState.assignments = map[string]bool{}
			}
			a.petMultiToolbarMenu("pet-assignment", "全部派驻状态", petAssignmentChoices, a.petsState.assignments)

			if !a.petCardsShowEmptySlots() {
				a.petSortToolbarMenu()
			}

			filterCount := a.petFilterChipCount()
			filterLabel := "筛选"
			if filterCount > 0 {
				filterLabel = fmt.Sprintf("筛选 (%d)", filterCount)
			}
			if len(a.pets.Pets) == 0 {
				a.petDisabledButton(filterLabel)
			} else {
				a.petToolButton(filterLabel, filterCount > 0, func() {
					a.petsState.filterDraft = a.petsState.filter.clone()
					a.petsState.filterOpen.Set(true)
				})
			}
			a.petQuietButton("重置", func() {
				a.petsState.query = ""
				a.petsState.filter.clear()
				a.petsState.release = ""
				a.petsState.assignments = map[string]bool{}
				a.petsState.sort = "box"
				if boxes := a.petBoxes(); len(boxes) > 0 {
					a.setPetHouse(boxes[0])
				}
				a.petsState.collection.lastN = -1
				a.invalidate()
			})
			if len(a.pets.Pets) > 0 {
				if a.petsState.selected == "" {
					a.petDisabledButton("展开详情")
				} else {
					detailLabel := "展开详情"
					if a.petsState.detailOpen {
						detailLabel = "收起详情"
					}
					a.petToolButton(detailLabel, false, func() {
						a.petsState.detailOpen = !a.petsState.detailOpen
						if a.petsState.detailOpen {
							a.playPetDetailEnter(10, 0, 0.55)
						} else {
							a.playPetCardsFade()
						}
						a.invalidate()
					})
				}
			}
			// 插件供数时没有文件可盯，「实时」只在 JSON 数据源下出现。
			if !a.petPluginSnapshot {
				ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
					a.petLiveButton()
				})
			}
		})
		a.petFilterChips()
		a.petSourceLine()
	})
}

type petFilterChip struct {
	Label  string
	Remove func()
}

func sortedPetValues(values map[string]bool, order []string) []string {
	out := []string{}
	if len(order) > 0 {
		for _, value := range order {
			if values[value] {
				out = append(out, value)
			}
		}
		return out
	}
	for value := range values {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func (a *nativeApp) petFilterChipList() []petFilterChip {
	f := &a.petsState.filter
	chips := []petFilterChip{}
	if high := atoiSafe(f.High); high > 0 {
		chips = append(chips, petFilterChip{
			Label:  fmt.Sprintf("至少 %d 项 S+", high),
			Remove: func() { f.High = "" },
		})
	}
	if favor := atoiSafe(f.Favor); favor > 0 {
		chips = append(chips, petFilterChip{
			Label:  fmt.Sprintf("好感 ≥ Lv.%d", favor),
			Remove: func() { f.Favor = "" },
		})
	}
	for _, name := range petSixFilterNames {
		name := name
		grades := f.Six[name]
		if len(grades) == 0 {
			continue
		}
		selected := sortedPetValues(grades, petGradeChoicesDesc)
		chips = append(chips, petFilterChip{
			Label:  name + " " + strings.Join(selected, "、"),
			Remove: func() { delete(f.Six, name) },
		})
	}
	if len(f.Values["工种"]) > 0 {
		names := sortedPetValues(f.Values["工种"], nil)
		label := strings.Join(names, "、")
		if score := atoiSafe(f.LaborScore); score > 0 {
			label += fmt.Sprintf(" ≥ %d", score)
		}
		chips = append(chips, petFilterChip{
			Label: label,
			Remove: func() {
				delete(f.Values, "工种")
				f.LaborScore = ""
			},
		})
	}
	if len(f.Values["天赋"]) > 0 {
		names := sortedPetValues(f.Values["天赋"], nil)
		label := strings.Join(names, "、")
		if level := atoiSafe(f.TalentLv); level > 0 {
			label += fmt.Sprintf(" ≥ Lv.%d", level)
		}
		chips = append(chips, petFilterChip{
			Label: label,
			Remove: func() {
				delete(f.Values, "天赋")
				f.TalentLv = ""
			},
		})
	}
	if len(f.Values["骑乘"]) > 0 {
		chips = append(chips, petFilterChip{
			Label:  strings.Join(sortedPetValues(f.Values["骑乘"], nil), "、"),
			Remove: func() { delete(f.Values, "骑乘") },
		})
	}
	if speed := atoiSafe(f.Speed); speed > 0 {
		chips = append(chips, petFilterChip{
			Label:  fmt.Sprintf("骑乘速度 ≥ %d", speed),
			Remove: func() { f.Speed = "" },
		})
	}
	if len(f.Values["特殊"]) > 0 {
		variant := []string{}
		others := []string{}
		for _, kind := range sortedPetValues(f.Values["特殊"], []string{"星彩", "异色", "闪光"}) {
			if kind == "星彩" || kind == "异色" {
				variant = append(variant, kind)
			} else {
				others = append(others, kind)
			}
		}
		parts := []string{}
		if len(variant) > 0 {
			parts = append(parts, strings.Join(variant, "/"))
		}
		parts = append(parts, others...)
		join := " 或 "
		if f.SpecialAll {
			join = " 且 "
		}
		chips = append(chips, petFilterChip{
			Label: strings.Join(parts, join),
			Remove: func() {
				delete(f.Values, "特殊")
				f.SpecialAll = false
			},
		})
	}
	return chips
}

func (a *nativeApp) petFilterChipCount() int {
	return len(a.petFilterChipList())
}

func (a *nativeApp) petFilterChips() {
	chips := a.petFilterChipList()
	if len(chips) == 0 {
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(6), s.Align(s.Center), s.Margin(2, 0, 0, 0)).Children(func() {
		for _, chip := range chips {
			chip := chip
			button := motionButton().Style(s.Height(28), s.Padding(5, 10), s.Radius(8), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(a.pal.paper), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(a.pal.hover))).Children(func() {
				ui.Text(chip.Label+" ×").Style(s.FontSize(12), s.TextColor(a.pal.ink), s.NoWrap(true))
			})
			button.OnClick(func() {
				chip.Remove()
				a.petsState.collection.lastN = -1
				a.invalidate()
			})
		}
		if len(chips) > 1 {
			clear := motionButton().Style(s.Height(28), s.Padding(5, 10), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(a.pal.hover))).Children(func() {
				ui.Text("清空全部").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
			})
			clear.OnClick(func() {
				a.petsState.filter.clear()
				a.petsState.collection.lastN = -1
				a.invalidate()
			})
		}
	})
}

func (a *nativeApp) petToolButton(label string, active bool, action func()) {
	bg := a.pal.paper
	border := a.pal.line
	textColor := a.pal.ink
	attrs := []s.Attr{s.Width(petToolbarButtonWidth(label)), s.Height(38), s.Padding(0, 11), s.Radius(8), s.BorderWidth(1), s.Align(s.Center), s.Justify(s.Center)}
	if active {
		bg = a.pal.accentSoft
		border = a.pal.accent
		textColor = a.pal.accent
	} else {
		attrs = append(attrs, s.Hover(s.Background(a.pal.hover)))
	}
	attrs = append(attrs, s.Background(bg), s.BorderColor(border))
	b := motionButton().Style(attrs...).Children(func() {
		weight := s.FontWeight(400)
		if active {
			weight = s.FontWeight(s.Bold)
		}
		ui.Text(label).Style(s.FontSize(12.5), s.TextColor(textColor), s.NoWrap(true), s.Ellipsis(label), weight)
	})
	b.OnClick(func() {
		action()
	})
}

func (a *nativeApp) petDisabledButton(label string) {
	ui.Box().Style(s.Width(petToolbarButtonWidth(label)), s.Height(38), s.Padding(0, 11), s.Radius(8), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Align(s.Center), s.Justify(s.Center), s.Opacity(0.45)).Children(func() {
		ui.Text(label).Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(label))
	})
}

func (a *nativeApp) petQuietButton(label string, action func()) {
	b := motionButton().Style(s.Width(petToolbarButtonWidth(label)), s.Height(38), s.Radius(8), s.Background(s.RGBA(0, 0, 0, 0)), s.BorderWidth(1), s.BorderColor(s.RGBA(0, 0, 0, 0)), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(a.pal.hover))).Children(func() {
		ui.Text(label).Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis(label))
	})
	b.OnClick(func() {
		action()
	})
}

// petToolbarButtonWidth 对应旧版 .outline/.quiet 的内容宽度：左右各 11px。
func petToolbarButtonWidth(label string) float32 {
	return max32(nativeCatalogMeasureText(label, 12.5)+28, 42)
}

// petToolbarMenuWidth 为 Linear 风格左侧 14px 语义图标 + 文字留足宽度，不再挂右侧下拉箭头。
func petToolbarMenuWidth(label string, dot, selectFilter bool) float32 {
	width := nativeCatalogMeasureText(label, 12.5) + 48
	if dot {
		width += 4
	}
	if selectFilter {
		width = max32(width, 126)
	}
	return min32(width, 190)
}

func (a *nativeApp) petToolbarIcon(icon *ui.SVG, active bool) {
	color := a.pal.muted
	if active {
		color = a.pal.accent
	}
	ui.Icon(icon).Style(s.Width(14), s.Height(14), s.NoShrink(true), s.TextColor(color))
}

// petToolbarPopover 是工具条上的通用弹层：触发按钮按内容宽，面板
// 取 max(触发按钮宽, 最长选项内容宽)；传入 onClear 且处于激活态时，右侧直接提供一键清除按钮。
func (a *nativeApp) petToolbarPopover(key string, width, panelWidth, height float32, active, disabled bool, onClear func(), summary func(), rows func(float32)) {
	open := a.petsState.filterDraft.Open == key
	poppedSig := ui.NewSignal(open)
	bg, border := a.pal.paper, a.pal.line
	if active {
		bg, border = a.pal.accentSoft, a.pal.accent
	} else if open {
		bg = a.pal.hover
	}
	opacity := float32(1)
	if disabled {
		opacity = 0.45
	}
	showClear := active && !disabled && onClear != nil
	if showClear {
		width += 24
	}
	var anchor ui.Element
	var trigger ui.Element
	if showClear {
		anchor = ui.Row().Style(
			s.Width(width), s.Height(38), s.Padding(0, 6, 0, 11), s.Radius(8),
			s.Background(bg), s.BorderWidth(1), s.BorderColor(border),
			s.Align(s.Center), s.Gap(4), s.Opacity(opacity),
		).Children(func() {
			trigger = motionButton().Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.Overflow(s.Clip), s.Background(s.Transparent), s.Align(s.Center), s.Justify(s.Start)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0), s.Overflow(s.Clip)).Children(summary)
			})
			clearBtn := closeButton().Label("清除筛选").Style(
				s.Width(22), s.Height(22), s.Radius(11), s.NoShrink(true),
				s.Background(s.Transparent), s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(s.RGBA(189, 53, 75, 0.14))),
			).Children(func() {
				ui.Icon(iconClose).Style(s.Width(12), s.Height(12), s.TextColor(a.pal.accent))
			})
			clearBtn.OnClick(func() {
				a.petsState.filterDraft.Open = ""
				poppedSig.Set(false)
				onClear()
				a.invalidate()
			})
		})
	} else {
		triggerAttrs := []s.Attr{
			s.Width(width), s.Height(38), s.Padding(0, 11), s.Radius(8),
			s.Background(bg), s.BorderWidth(1), s.BorderColor(border),
			s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(9), s.Opacity(opacity),
		}
		if disabled {
			triggerAttrs = append(triggerAttrs, s.Cursor(s.CursorDefault))
			trigger = ui.ButtonBase().Style(triggerAttrs...)
		} else {
			if !active {
				triggerAttrs = append(triggerAttrs, s.Hover(s.Background(a.pal.hover)))
			}
			trigger = motionButton().Style(triggerAttrs...)
		}
		trigger.Children(func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Justify(s.Start)).Children(func() {
				ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(summary)
			})
		})
		anchor = trigger
	}
	trigger.OnClick(func() {
		if disabled {
			return
		}
		next := !poppedSig.Get()
		if next {
			a.petsState.filterDraft.Open = key
			a.petsPopoverAnimate = key
		} else {
			a.petsState.filterDraft.Open = ""
			a.petsPopoverAnimate = ""
		}
		poppedSig.Set(next)
	})
	ui.PopoverBase(anchor, poppedSig, func(panel ui.Element) {
		panelWidth = max32(panelWidth, width)
		viewHeight := min32(height, 240)
		panelAttrs := []s.Attr{s.Width(panelWidth)}
		if a.petsPopoverAnimate == key {
			panelAttrs = append(panelAttrs, popoverEnter(false)...)
			a.petsPopoverAnimate = ""
		}
		panel.Style(panelAttrs...).Label("pet-toolbar-popover")
		a.glassPopoverCard(panelWidth, 1, func() {
			ui.ScrollView().TrackScroll(a.scrollState("popover:"+key)).Style(s.Width(panelWidth-10), s.Height(viewHeight), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(panelWidth-10), s.Height(height), s.Gap(1)).Children(func() {
					rows(panelWidth - 10)
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: 5, EdgeMargin: 8})
	ui.Effect(func() {
		if !poppedSig.Get() && a.petsState.filterDraft.Open == key {
			a.petsState.filterDraft.Open = ""
		}
	})
}

// petSelectDot 是旧版 .pets-select-option::before 的小圆点。
func (a *nativeApp) petSelectDot(selected bool) {
	color := a.pal.muted
	if selected {
		color = a.pal.accent
	}
	dot := ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true), s.BorderWidth(1), s.BorderColor(color))
	if selected {
		dot.Style(s.Background(color))
	}
	dot.Children(func() {})
}

// petReleaseDot 是旧版 .release-dot 的彩色圆点；全部档位是空心圆。
func (a *nativeApp) petReleaseDot(tier string) {
	color := a.petReleaseColor(tier)
	if tier == "" {
		ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true), s.BorderWidth(1), s.BorderColor(a.pal.muted))
		return
	}
	ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true), s.Background(color))
}

func (a *nativeApp) petReleaseColor(tier string) s.Color {
	dark := a.dark
	switch tier {
	case "safe_release":
		if dark {
			return s.Hex("#74c99b")
		}
		return s.Hex("#3f8f61")
	case "fodder_optional":
		if dark {
			return s.Hex("#e0b061")
		}
		return s.Hex("#b57f24")
	case "value_protect":
		if dark {
			return s.Hex("#8fb6e3")
		}
		return s.Hex("#47719e")
	case "hard_protect":
		if dark {
			return s.Hex("#a4a4ae")
		}
		return s.Hex("#8b8b94")
	}
	return a.pal.muted
}

// petSelectOptionRow 是房屋/排序菜单的一行：圆点 + 名称 + 右侧计数。
func (a *nativeApp) petSelectOptionRow(width float32, label, count string, selected, disabled bool, pick func()) {
	bg := s.RGBA(0, 0, 0, 0)
	textColor := a.pal.ink
	countColor := a.pal.muted
	if selected {
		bg = a.pal.accentSoft
		textColor = a.pal.accent
		countColor = a.pal.accent
	}
	opacity := float32(1)
	if disabled {
		opacity = 0.45
	}
	rowAttrs := []s.Attr{s.Width(width), s.MinHeight(32), s.Padding(7, 9), s.Radius(9), s.Gap(8), s.Align(s.Center), s.Background(bg), s.Opacity(opacity)}
	if disabled {
		rowAttrs = append(rowAttrs, s.Cursor(s.CursorDefault))
	} else {
		rowAttrs = append(rowAttrs, s.Cursor(s.CursorPointer))
		if !selected {
			rowAttrs = append(rowAttrs, s.Hover(s.Background(a.pal.hover)))
		}
	}
	labelAttrs := []s.Attr{s.FontSize(13), s.TextColor(textColor), s.Grow(1), s.MinWidth(0), s.Ellipsis(label)}
	if selected {
		labelAttrs = append(labelAttrs, s.FontWeight(s.Bold))
	}
	row := ui.ButtonBase().Style(rowAttrs...).Unselectable()
	row.Children(func() {
		a.petSelectDot(selected)
		ui.Text(label).Style(labelAttrs...)
		if count != "" {
			ui.Text(count).Style(s.FontSize(12), s.TextColor(countColor), s.NoWrap(true))
		}
	})
	row.OnClick(func() {
		if !disabled {
			pick()
		}
	})
}

// petReleaseOptionRow 是放生评估菜单的一行：彩色圆点 + 名称 + (数量)，不带勾。
func (a *nativeApp) petReleaseOptionRow(width float32, tier, label string, count int, selected bool, pick func()) {
	bg := s.RGBA(0, 0, 0, 0)
	textColor := a.pal.ink
	if selected {
		bg = a.pal.accentSoft
		textColor = a.pal.accent
	}
	rowAttrs := []s.Attr{s.Width(width), s.MinHeight(32), s.Padding(7, 9), s.Radius(9), s.Gap(8), s.Align(s.Center), s.Background(bg), s.Cursor(s.CursorPointer)}
	labelAttrs := []s.Attr{s.FontSize(13), s.TextColor(textColor), s.Grow(1), s.MinWidth(0)}
	if selected {
		labelAttrs = append(labelAttrs, s.FontWeight(s.Bold))
	} else {
		rowAttrs = append(rowAttrs, s.Hover(s.Background(a.pal.hover)))
	}
	row := ui.ButtonBase().Style(rowAttrs...).Unselectable()
	row.Children(func() {
		a.petReleaseDot(tier)
		ui.Text(label).Style(labelAttrs...)
		countColor := a.pal.muted
		if selected {
			countColor = a.pal.accent
		}
		ui.Textf("(%d)", count).Style(s.FontSize(12), s.TextColor(countColor), s.NoWrap(true))
	})
	row.OnClick(func() {
		pick()
	})
}

// petMultiToolbarMenu 是工具条上的多选菜单：摘要按选项顺序拼接，弹层是勾选行。
func (a *nativeApp) petMultiToolbarMenu(key, emptyLabel string, choices []petMenuChoice, selected map[string]bool) {
	if selected == nil {
		selected = map[string]bool{}
	}
	names := []string{}
	for _, choice := range choices {
		if selected[choice.Value] {
			names = append(names, choice.Label)
		}
	}
	summary := emptyLabel
	if n := len(names); n == 1 {
		summary = names[0]
	} else if n > 1 {
		joined := strings.Join(names, "、")
		if len([]rune(joined)) <= 5 {
			summary = joined
		} else if len([]rune(names[0])) == 1 && len([]rune(names[1])) == 1 {
			if n == 2 {
				summary = names[0] + "、" + names[1]
			} else {
				summary = fmt.Sprintf("%s、%s +%d", names[0], names[1], n-2)
			}
		} else {
			summary = fmt.Sprintf("%s +%d", names[0], n-1)
		}
	}
	width := petToolbarMenuWidth(summary, false, false)
	panelWidth := width
	for _, choice := range choices {
		panelWidth = max32(panelWidth, nativeCatalogMeasureText(choice.Label, 13)+52)
	}
	height := float32(len(choices)*33 + 2)
	a.petToolbarPopover(key, width, panelWidth, height, len(names) > 0, false, func() {
		for value := range selected {
			delete(selected, value)
		}
		a.petsState.collection.lastN = -1
	}, func() {
		active := len(names) > 0
		color := a.pal.ink
		if active {
			color = a.pal.accent
		}
		icon := iconSparkle
		if key == "pet-assignment" {
			icon = iconBriefcase
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
			a.petToolbarIcon(icon, active)
			textAttrs := []s.Attr{s.FontSize(12.5), s.TextColor(color), s.NoWrap(true), s.Ellipsis(summary)}
			if active {
				textAttrs = append(textAttrs, s.FontWeight(s.Bold))
			}
			ui.Text(summary).Style(textAttrs...)
		})
	}, func(rowWidth float32) {
		for _, choice := range choices {
			choice := choice
			a.petFilterOptionRow(rowWidth, choice.Label, selected[choice.Value], false, func() {
				if selected[choice.Value] {
					delete(selected, choice.Value)
				} else {
					selected[choice.Value] = true
				}
			})
		}
	})
}

func (a *nativeApp) petReleaseTierCounts() map[string]int {
	counts := map[string]int{}
	if a.pets != nil {
		for _, pet := range a.pets.Pets {
			tier, _, _ := a.petRelease(pet)
			if tier != "" {
				counts[tier]++
			}
		}
	}
	return counts
}

// petReleaseToolbarMenu 是主菜单：触发文字显示档位和数量，行内是彩点 + 名称 + 数量。
func (a *nativeApp) petReleaseToolbarMenu() {
	counts := a.petReleaseTierCounts()
	total := 0
	if a.pets != nil {
		total = len(a.pets.Pets)
	}
	label := "放生评估"
	if a.petsState.release != "" {
		for _, choice := range petReleaseChoices {
			if choice.Value == a.petsState.release {
				label = fmt.Sprintf("%s (%d)", choice.Label, counts[a.petsState.release])
				break
			}
		}
	}
	width := petToolbarMenuWidth(label, a.petsState.release != "", false)
	panelWidth := width
	for _, choice := range petReleaseChoices {
		count := total
		if choice.Value != "" {
			count = counts[choice.Value]
		}
		rowWidth := nativeCatalogMeasureText(choice.Label, 13) + nativeCatalogMeasureText(fmt.Sprintf("(%d)", count), 12) + 48
		panelWidth = max32(panelWidth, rowWidth)
	}
	height := float32(len(petReleaseChoices)*33 + 2)
	a.petToolbarPopover("pet-release", width, panelWidth, height, a.petsState.release != "", a.pets == nil || len(a.pets.Pets) == 0, func() {
		a.petsState.release = ""
		a.petsState.collection.lastN = -1
	}, func() {
		active := a.petsState.release != ""
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
			if active {
				a.petReleaseDot(a.petsState.release)
			} else {
				a.petToolbarIcon(iconShield, false)
			}
			color := a.pal.ink
			textAttrs := []s.Attr{s.FontSize(12.5), s.NoWrap(true), s.Ellipsis(label)}
			if active {
				color = a.pal.accent
				textAttrs = append(textAttrs, s.FontWeight(s.Bold))
			}
			textAttrs = append(textAttrs, s.TextColor(color))
			ui.Text(label).Style(textAttrs...)
		})
	}, func(rowWidth float32) {
		for _, choice := range petReleaseChoices {
			choice := choice
			count := total
			if choice.Value != "" {
				count = counts[choice.Value]
			}
			a.petReleaseOptionRow(rowWidth, choice.Value, choice.Label, count, a.petsState.release == choice.Value, func() {
				a.petsState.release = choice.Value
				if choice.Value != "" && !a.petCardsShowEmptySlots() {
					a.setPetHouse("")
				}
				a.petsState.filterDraft.Open = ""
				a.petsState.collection.lastN = -1
				a.invalidate()
			})
		}
	})
}

// petHouseReleaseCounts 单次遍历统计全部与每间小屋符合当前放生档位的数量。
func (a *nativeApp) petHouseReleaseCounts() (int, map[string]int) {
	byBox := map[string]int{}
	if a.pets == nil || a.petsState.release == "" {
		return 0, byBox
	}
	total := 0
	for _, pet := range a.pets.Pets {
		tier, _, _ := a.petRelease(pet)
		if tier == a.petsState.release {
			total++
			byBox[fallback(pet.BoxName, "未分小屋")]++
		}
	}
	return total, byBox
}

func petHouseMatchesQuery(index int, name, query string) bool {
	if query == "" {
		return true
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return true
	}
	if strings.Contains(strings.ToLower(name), q) {
		return true
	}
	if index > 0 {
		num := fmt.Sprintf("%d", index)
		padded := fmt.Sprintf("%02d", index)
		if strings.Contains(num, q) || strings.Contains(padded, q) || strings.Contains(num+"号", q) {
			return true
		}
	}
	return false
}

func (a *nativeApp) petHouseToolbarMenu() {
	infos := a.petBoxInfos()
	if len(infos) == 0 {
		return
	}
	type houseEntry struct {
		Index   int
		Value   string
		Label   string
		Count   string
		Trigger string
	}
	releaseTotal, releaseByBox := a.petHouseReleaseCounts()
	entries := make([]houseEntry, 0, len(infos)+1)
	allCount := ""
	allTrigger := "全部小屋"
	if a.petsState.release != "" {
		scope := "含"
		if a.petsState.release == "safe_release" {
			scope = "可放"
		}
		allCount = fmt.Sprintf("%s %d 只", scope, releaseTotal)
		allTrigger = "全部小屋 · " + allCount
	}
	entries = append(entries, houseEntry{Index: 0, Value: "", Label: "全部小屋", Count: allCount, Trigger: allTrigger})
	selectedLabel := allTrigger
	for i, info := range infos {
		label := info.Name
		count := ""
		trigger := info.Name
		if a.petsState.release != "" {
			scope := "含"
			if a.petsState.release == "safe_release" {
				scope = "可放"
			}
			count = fmt.Sprintf("%s %d 只", scope, releaseByBox[info.Name])
			trigger = info.Name + " · " + count
		} else {
			count = fmt.Sprintf("%d/%d", info.Count, info.Limit)
			trigger = info.Name + " · " + count
		}
		entries = append(entries, houseEntry{Index: i + 1, Value: info.Name, Label: label, Count: count, Trigger: trigger})
		if info.Name == a.petsState.box {
			selectedLabel = trigger
		}
	}
	width := petToolbarMenuWidth(selectedLabel, false, true)
	panelWidth := max32(width, 224)
	for _, entry := range entries {
		panelWidth = max32(panelWidth, nativeCatalogMeasureText(entry.Label, 13)+nativeCatalogMeasureText(entry.Count, 12)+48)
	}
	open := a.petsState.filterDraft.Open == "pet-house"
	poppedSig := ui.NewSignal(open)
	bg := a.pal.paper
	if open {
		bg = a.pal.hover
	}
	trigger := motionButton().Style(
		s.Width(width), s.Height(38), s.Padding(0, 11), s.Radius(8),
		s.Background(bg), s.BorderWidth(1), s.BorderColor(a.pal.line),
		s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(9),
		s.Hover(s.Background(a.pal.hover)),
	).Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
			a.petToolbarIcon(iconHouse, false)
			ui.Text(selectedLabel).Style(s.FontSize(12.5), s.TextColor(a.pal.ink), s.NoWrap(true), s.Ellipsis(selectedLabel))
		})
	})
	trigger.OnClick(func() {
		next := !poppedSig.Get()
		if next {
			a.petsState.filterDraft.Open = "pet-house"
			a.petsPopoverAnimate = "pet-house"
		} else {
			a.petsState.filterDraft.Open = ""
			a.petsPopoverAnimate = ""
		}
		poppedSig.Set(next)
	})
	ui.PopoverBase(trigger, poppedSig, func(panel ui.Element) {
		panelAttrs := []s.Attr{s.Width(panelWidth)}
		if a.petsPopoverAnimate == "pet-house" {
			panelAttrs = append(panelAttrs, popoverEnter(false)...)
			a.petsPopoverAnimate = ""
		}
		panel.Style(panelAttrs...).Label("pet-toolbar-popover")
		querySig := ui.NewSignal("")
		innerW := panelWidth - 10
		a.glassPopoverCard(panelWidth, 5, func() {
			a.searchField("搜索小屋", querySig, s.Width(innerW), s.Height(32), s.Radius(9), s.Padding(0, 6, 0, 9))
			ui.Dynamic(func() {
				q := strings.TrimSpace(querySig.Get())
				filtered := make([]houseEntry, 0, len(entries))
				for _, entry := range entries {
					if q == "" || petHouseMatchesQuery(entry.Index, entry.Label, q) {
						filtered = append(filtered, entry)
					}
				}
				if len(filtered) == 0 {
					ui.Box().Style(s.Width(innerW), s.Height(40), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text("没有匹配的小屋").Style(s.FontSize(12), s.TextColor(a.pal.muted))
					})
					return
				}
				listHeight := float32(len(filtered)*33 + 2)
				viewHeight := min32(listHeight, 320)
				ui.ScrollView().TrackScroll(a.scrollState("popover:pet-house")).Style(s.Width(innerW), s.Height(viewHeight), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(innerW), s.Height(listHeight), s.Gap(1)).Children(func() {
						for _, entry := range filtered {
							entry := entry
							a.petSelectOptionRow(innerW, entry.Label, entry.Count, a.petsState.box == entry.Value, false, func() {
								a.petsState.filterDraft.Open = ""
								poppedSig.Set(false)
								a.switchPetHouse(entry.Value, 0)
							})
						}
					})
				})
			})
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: 5, EdgeMargin: 8})
	ui.Effect(func() {
		if !poppedSig.Get() && a.petsState.filterDraft.Open == "pet-house" {
			a.petsState.filterDraft.Open = ""
		}
	})
}

func (a *nativeApp) petSortToolbarMenu() {
	laborEnabled := len(a.petsState.filter.Values["工种"]) == 1
	if a.petsState.sort == "labor" && !laborEnabled {
		a.petsState.sort = "box"
	}
	type sortEntry struct {
		Value    string
		Label    string
		Disabled bool
	}
	entries := []sortEntry{
		{"box", "小屋顺序", false},
		{"grade", "总评降序", false},
		{"level", "等级降序", false},
		{"number", "图鉴编号", false},
		{"favor", "好感等级降序", false},
		{"speed", "骑乘速度降序", false},
		{"labor", "所选工种评分降序", !laborEnabled},
	}
	label := "小屋顺序"
	for _, entry := range entries {
		if entry.Value == a.petsState.sort {
			label = entry.Label
			break
		}
	}
	width := petToolbarMenuWidth(label, false, true)
	panelWidth := width
	for _, entry := range entries {
		panelWidth = max32(panelWidth, nativeCatalogMeasureText(entry.Label, 13)+42)
	}
	height := float32(len(entries)*33 + 2)
	a.petToolbarPopover("pet-sort", width, panelWidth, height, false, false, nil, func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
			a.petToolbarIcon(iconSort, false)
			ui.Text(label).Style(s.FontSize(12.5), s.TextColor(a.pal.ink), s.NoWrap(true), s.Ellipsis(label))
		})
	}, func(rowWidth float32) {
		for _, entry := range entries {
			entry := entry
			a.petSelectOptionRow(rowWidth, entry.Label, "", a.petsState.sort == entry.Value, entry.Disabled, func() {
				a.petsState.sort = entry.Value
				a.petsState.filterDraft.Open = ""
				a.petsState.collection.lastN = -1
				a.invalidate()
			})
		}
	})
}

func (a *nativeApp) petHouseButton(label string, disabled bool, action func()) {
	opacity := float32(1)
	attrs := []s.Attr{s.Width(42), s.Height(40), s.Radius(9), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Align(s.Center), s.Justify(s.Center)}
	var b ui.Element
	if disabled {
		opacity = 0.4
		attrs = append(attrs, s.Opacity(opacity), s.Cursor(s.CursorDefault))
		b = ui.ButtonBase().Style(attrs...)
	} else {
		attrs = append(attrs, s.Opacity(opacity), s.Hover(s.Background(a.pal.hover)))
		b = motionButton().Style(attrs...)
	}
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(24), s.TextColor(a.pal.ink))
	})
	b.OnClick(func() {
		if !disabled {
			action()
		}
	})
}

// petLiveButton 是工具条上的「实时」开关，对应旧版 .quiet.pets-live：
// 无边框、透明底、muted 文字；开启时 accent-soft 底 + accent 字，圆点转绿并带脉冲。
func (a *nativeApp) petLiveButton() {
	on := a.petsState.live
	text := a.pal.muted
	bg := s.RGBA(0, 0, 0, 0)
	attrs := []s.Attr{s.Height(38), s.Radius(8), s.Padding(0, 12, 0, 6), s.BorderWidth(1), s.BorderColor(s.RGBA(0, 0, 0, 0)), s.Align(s.Center), s.Justify(s.Center)}
	if on {
		text = a.pal.accent
		bg = a.pal.accentSoft
	} else {
		attrs = append(attrs, s.Hover(s.Background(a.pal.hover)))
	}
	attrs = append(attrs, s.Background(bg))
	b := motionButton().Style(attrs...).Children(func() {
		ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
			a.petLiveDot(on)
			ui.Text("实时").Style(s.FontSize(12.5), s.TextColor(text), s.NoWrap(true))
		})
	})
	b.OnClick(func() {
		a.setPetsLive(!on)
	})
}

// petLiveDot 画 7px 状态点；开启时外加一圈从 0 扩到 6px 再淡出的脉冲光晕，
// 对应 .live-dot 上的 box-shadow 动画与 @keyframes live-pulse（2s ease-out）。
// 只通过局部信号重绘这颗 19×19 的圆点，不再每 16ms 调 a.invalidate() 重建整页，
// 避免频繁重建把按钮点击吞掉或拖卡主线程。
func (a *nativeApp) petLiveDot(on bool) {
	const box = 19
	tick := ui.NewSignal(0)
	ui.Dynamic(func() {
		_ = tick.Get()
		c := ui.Current()
		liveNow := a.petsState.live
		ui.Box().Style(s.Width(box), s.Height(box), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			if liveNow {
				phase := float32(time.Since(a.livePulseStart).Seconds() / 2)
				phase -= float32(math.Floor(float64(phase)))
				// 0→70% 扩散并淡出；70→100% 两端都是透明，不用画。
				if phase < 0.7 {
					q := cssEaseOut(phase / 0.7)
					radius := 3.5 + 6*q
					p.Fill(ui.Rect{X: cx - radius, Y: cy - radius, W: radius * 2, H: radius * 2},
						s.RGBA(63, 138, 99, 0.33*(1-q)), radius)
				}
			}
			p.Fill(ui.Rect{X: cx - 3.5, Y: cy - 3.5, W: 7, H: 7}, a.liveDotColor(liveNow), 3.5)
		})
		if liveNow || time.Since(a.liveDotAt) < 250*time.Millisecond {
			c.After(16*time.Millisecond, func() {
				if a.petsState.live || time.Since(a.liveDotAt) < 250*time.Millisecond {
					tick.Update(func(v int) int { return v + 1 })
				}
			})
		}
	})
}

// liveDotColor 让圆点底色按 .live-dot 的 transition .2s ease-out 过渡，而不是硬切。
func (a *nativeApp) liveDotColor(on bool) s.Color {
	from, to := s.Hex("#b4c1b6"), s.Hex("#3f8a63")
	if !on {
		from, to = to, from
	}
	k := float32(time.Since(a.liveDotAt).Seconds() / 0.2)
	if k >= 1 {
		return to
	}
	k = cssEaseOut(k)
	mix := func(f, t uint8) uint8 {
		return uint8(float32(f) + (float32(t)-float32(f))*k)
	}
	return s.RGBA(mix(from.R, to.R), mix(from.G, to.G), mix(from.B, to.B), float32(mix(from.A, to.A))/255)
}

// cssEaseOut 求 CSS ease-out（cubic-bezier(0,0,.58,1)）在 t 处的进度。
