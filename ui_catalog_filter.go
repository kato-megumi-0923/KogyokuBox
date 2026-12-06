package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
)

// catalogOpenFilter 打开某个 facet 的筛选弹窗：把已选条件克隆成草稿，取消不改原状态。
func (a *nativeApp) catalogOpenFilter(name string) {
	draft := map[string]bool{}
	for value, on := range a.catalogState.selection[name] {
		if on {
			draft[value] = true
		}
	}
	a.catalogState.filterName = name
	a.catalogState.filterDraft = draft
	a.catalogState.filterDraftAll = a.catalogState.allOf[name]
	a.catalogState.filterQuery = ""
	a.catalogState.filterList = ui.ListState{}
	a.catalogState.filterOpen = true
}

// catalogFilterOption 是弹窗里的一行：取值与它当前的命中数量。
type catalogFilterOption struct {
	Value string
	Count int
}

// catalogFilterOptions 按旧版口径统计：数量与结果列表同源，排除掉本 facet 自己的选择。
func (a *nativeApp) catalogFilterOptions(name string) []catalogFilterOption {
	terms := catalogTerms(a.catalogState.query)
	counts := map[string]int{}
	order := []string{}
	for _, item := range a.catalogScopeRows() {
		if !catalogMatches(&item, terms, a.catalogState.selection, a.catalogState.allOf, name) {
			continue
		}
		for _, value := range item.Facets[name] {
			if counts[value] == 0 {
				order = append(order, value)
			}
			counts[value]++
		}
	}
	// 已选但当前范围里没有取值的项也要留在列表里，否则用户没法取消它。
	for value := range a.catalogState.filterDraft {
		if counts[value] == 0 && !nativeContains(order, value) {
			order = append(order, value)
		}
	}
	sort.SliceStable(order, func(i, j int) bool {
		if counts[order[i]] != counts[order[j]] {
			return counts[order[i]] > counts[order[j]]
		}
		return order[i] < order[j]
	})
	out := make([]catalogFilterOption, 0, len(order))
	for _, value := range order {
		out = append(out, catalogFilterOption{Value: value, Count: counts[value]})
	}
	return out
}

func (a *nativeApp) catalogFilterDialog(c *ui.Context, panel ui.Element) {
	options := a.catalogFilterOptions(a.catalogState.filterName)
	showSearch := len(options) > 10
	const (
		innerW = 504
		innerH = 664
	)
	scrollH := float32(innerH - 30 - 10 - 50)
	if showSearch {
		scrollH = innerH - 30 - 48 - 10 - 50
	}
	_ = innerH
	panel.Width(540).Height(700).Padding(18).Background(a.pal.paper).Radius(18).Clip().
		Shadow(0, 12, 36, 0, ui.RGBA(0, 0, 0, 0.32)).Children(func() {
		ui.Row(c).Width(innerW).Height(30).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Text(c, a.catalogState.filterName).FontSize(20).Bold()
			closeBtn := ui.ButtonBase(c).Width(30).Height(30).Radius(15).AlignItems(ui.Center).Justify(ui.Center).
				Background(ui.RGBA(128, 128, 128, 0.11)).Children(func() {
				ui.Text(c, "×").FontSize(15).TextColor(a.pal.muted)
			})
			if closeBtn.Hovered() {
				closeBtn.Background(ui.RGBA(128, 128, 128, 0.18))
			}
			if closeBtn.Clicked() {
				a.catalogState.filterOpen = false
			}
		})

		if showSearch {
			ui.SearchField(c, &a.catalogState.filterQuery).Width(innerW).Placeholder("搜索选项").Margin(12, 0, 0, 0)
		}

		query := ""
		if showSearch {
			query = lowerTrim(a.catalogState.filterQuery)
		}
		visible := make([]catalogFilterOption, 0, len(options))
		for _, option := range options {
			if query != "" && !containsText(option.Value, query) {
				continue
			}
			visible = append(visible, option)
		}
		ui.Scroll(c).Width(innerW).Height(scrollH).Margin(10, 0, 0, 0).Children(func() {
			ui.Column(c).Width(innerW).Gap(2).Children(func() {
				if len(visible) == 0 {
					ui.Text(c, "没有匹配选项").FontSize(12).TextColor(a.pal.muted).Padding(10, 4)
				}
				for _, option := range visible {
					value := option.Value
					checked := a.catalogState.filterDraft[value]
					row := ui.ButtonBase(c).Width(innerW).Height(38).Padding(0, 10).Radius(8).Background(a.pal.paper).
						AlignItems(ui.Center).Gap(10).Children(func() {
						a.checkboxGlyph(c, checked)
						ui.Text(c, value).FontSize(13)
						ui.Box(c).Grow(1)
						ui.Text(c, fmt.Sprint(option.Count)).FontSize(11).TextColor(a.pal.muted)
					})
					if row.Hovered() {
						row.Background(a.pal.hover)
					}
					if row.Clicked() {
						if a.catalogState.filterDraft[value] {
							delete(a.catalogState.filterDraft, value)
						} else {
							a.catalogState.filterDraft[value] = true
						}
					}
				}
			})
		})

		ui.Row(c).Width(innerW).Height(38).Margin(12, 0, 0, 0).AlignItems(ui.Center).Gap(8).Children(func() {
			all := a.catalogState.filterDraftAll
			allRow := ui.ButtonBase(c).Height(38).Padding(0, 4).AlignItems(ui.Center).Gap(8).Children(func() {
				a.checkboxGlyph(c, all)
				ui.Text(c, "同时满足所选值").FontSize(13)
			})
			if allRow.Clicked() {
				a.catalogState.filterDraftAll = !all
			}
			if len(a.catalogState.filterDraft) <= 1 {
				a.catalogState.filterDraftAll = false
			}
			ui.Box(c).Grow(1)
			a.catalogQuietButton(c, "清空选择", func() {
				a.catalogState.filterDraft = map[string]bool{}
				a.catalogState.filterDraftAll = false
			})
			a.catalogPrimaryButton(c, "应用筛选", func() {
				name := a.catalogState.filterName
				if len(a.catalogState.filterDraft) == 0 {
					delete(a.catalogState.selection, name)
					delete(a.catalogState.allOf, name)
				} else {
					a.catalogState.selection[name] = a.catalogState.filterDraft
					if a.catalogState.filterDraftAll {
						a.catalogState.allOf[name] = true
					} else {
						delete(a.catalogState.allOf, name)
					}
				}
				a.catalogState.filterOpen = false
			})
		})
	})
}

// catalogCheckbox 是同一套方框的可点击版本，供配置筛选的开关行使用。
func (a *nativeApp) catalogCheckbox(c *ui.Context, on *bool) {
	value := *on
	box := ui.ButtonBase(c).Size(18, 18).Radius(3).Padding(0)
	if value {
		box.Background(a.pal.accent).Border(1.5, a.pal.accent)
	} else {
		box.Border(1.5, ui.RGBA(a.pal.ink.R, a.pal.ink.G, a.pal.ink.B, 0.32))
	}
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if !value {
			return
		}
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		bar := func(x, y, w float32, deg float32) {
			p.Transform(ui.Rotation(deg), x, y, func() {
				p.Fill(ui.Rect{X: x - w/2, Y: y - 0.9, W: w, H: 1.8}, a.pal.paper, 0.9)
			})
		}
		bar(cx-2.1, cy+2.4, 4.4, 45)
		bar(cx+1.6, cy-0.2, 7.4, -45)
	})
	if box.Clicked() {
		*on = !value
	}
}

// checkboxGlyph 是和星结页同款的 18×18 方框，这里只负责画，交互交给外层行。
func (a *nativeApp) checkboxGlyph(c *ui.Context, on bool) {
	box := ui.Box(c).Size(18, 18).Radius(3)
	if on {
		box.Background(a.pal.accent).Border(1.5, a.pal.accent)
	} else {
		box.Border(1.5, ui.RGBA(a.pal.ink.R, a.pal.ink.G, a.pal.ink.B, 0.32))
	}
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		if !on {
			return
		}
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		bar := func(x, y, w float32, deg float32) {
			p.Transform(ui.Rotation(deg), x, y, func() {
				p.Fill(ui.Rect{X: x - w/2, Y: y - 0.9, W: w, H: 1.8}, a.pal.paper, 0.9)
			})
		}
		bar(cx-2.1, cy+2.4, 4.4, 45)
		bar(cx+1.6, cy-0.2, 7.4, -45)
	})
}

func (a *nativeApp) catalogPrimaryButton(c *ui.Context, label string, action func()) {
	b := ui.ButtonBase(c).Height(36).Padding(0, 16).Radius(8).Background(a.pal.accentFill).
		AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(13).Bold().TextColor(ui.Hex("#ffffff"))
	})
	if b.Hovered() {
		b.Background(a.pal.accent)
	}
	if b.Clicked() {
		action()
	}
}

// catalogConfigDialog 是「配置筛选项」：每个 facet 一行，控制显隐和顺序。
func (a *nativeApp) catalogConfigDialog(c *ui.Context, panel ui.Element) {
	if a.catalogState.configDraft == nil {
		a.catalogState.configDraft = append([]nativeCatalogFacet(nil), a.catalogState.layout...)
	}
	const (
		innerW = 484
		scrollH float32 = 572
	)
	panel.Width(520).Height(700).Padding(18).Background(a.pal.paper).Radius(18).Clip().
		Shadow(0, 12, 36, 0, ui.RGBA(0, 0, 0, 0.32)).Children(func() {
		ui.Row(c).Width(innerW).Height(30).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Text(c, "配置筛选项").FontSize(20).Bold()
			closeBtn := ui.ButtonBase(c).Width(30).Height(30).Radius(15).AlignItems(ui.Center).Justify(ui.Center).
				Background(ui.RGBA(128, 128, 128, 0.11)).Children(func() {
				ui.Text(c, "×").FontSize(15).TextColor(a.pal.muted)
			})
			if closeBtn.Hovered() {
				closeBtn.Background(ui.RGBA(128, 128, 128, 0.18))
			}
			if closeBtn.Clicked() {
				a.catalogState.configOpen = false
			}
		})

		ui.Scroll(c).Width(innerW).Height(scrollH).Margin(12, 0, 0, 0).Children(func() {
			ui.Column(c).Width(innerW).Gap(2).Children(func() {
				for index := range a.catalogState.configDraft {
					i := index
					item := a.catalogState.configDraft[i]
					move := 0
					ui.Row(c).Width(innerW).Height(40).Padding(0, 8).Radius(8).
						AlignItems(ui.Center).Gap(8).Children(func() {
						a.catalogCheckbox(c, &a.catalogState.configDraft[i].Visible)
						ui.Text(c, item.Name).FontSize(13)
						ui.Box(c).Grow(1)
						if a.catalogArrowButton(c, "↑", "上移"+item.Name, i == 0) {
							move = -1
						}
						if a.catalogArrowButton(c, "↓", "下移"+item.Name, i == len(a.catalogState.configDraft)-1) {
							move = 1
						}
					})
					if move != 0 {
						a.catalogState.configDraft[i], a.catalogState.configDraft[i+move] = a.catalogState.configDraft[i+move], a.catalogState.configDraft[i]
					}
				}
			})
		})

		ui.Row(c).Width(innerW).Height(38).Margin(12, 0, 0, 0).AlignItems(ui.Center).Gap(8).Children(func() {
			a.catalogQuietButton(c, "恢复默认", func() {
				a.catalogState.configDraft = defaultCatalogLayout()
			})
			ui.Box(c).Grow(1)
			a.catalogPrimaryButton(c, "保存布局", func() {
				a.catalogState.layout = append([]nativeCatalogFacet(nil), a.catalogState.configDraft...)
				for _, facet := range a.catalogState.layout {
					if !facet.Visible {
						delete(a.catalogState.selection, facet.Name)
						delete(a.catalogState.allOf, facet.Name)
					}
				}
				saveCatalogLayout(a.catalogState.layout)
				a.catalogState.configOpen = false
			})
		})
	})
}

func (a *nativeApp) catalogArrowButton(c *ui.Context, label, tip string, disabled bool) bool {
	bg := a.pal.paper
	if disabled {
		bg = a.pal.surface
	}
	pressed := false
	b := ui.ButtonBase(c).Width(26).Height(26).Radius(6).Border(1, a.pal.line).Background(bg).
		AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		color := a.pal.ink
		if disabled {
			color = a.pal.muted
		}
		ui.Text(c, label).FontSize(12).TextColor(color)
	})
	if b.Hovered() && !disabled {
		b.Background(a.pal.hover)
	}
	if b.Clicked() && !disabled {
		pressed = true
	}
	_ = tip
	return pressed
}

func lowerTrim(text string) string {
	out := make([]rune, 0, len(text))
	for _, r := range text {
		if r == ' ' || r == '\t' || r == '\n' {
			continue
		}
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		out = append(out, r)
	}
	return string(out)
}

func containsText(text, query string) bool {
	return len(query) == 0 || strings.Contains(strings.ToLower(text), query)
}
