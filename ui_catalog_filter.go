package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// catalogCollator 按中文拼音给筛选项排序，和旧版资料里的顺序一致。
var catalogCollator = collate.New(language.Chinese)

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
	// 旧版选项按资料里的拼音顺序排，计数只是显示用的数字，不参与排序。
	sort.SliceStable(order, func(i, j int) bool {
		return catalogCollator.CompareString(order[i], order[j]) < 0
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
	// 旧版：选项 > 10 才显示搜索框；没有搜索框时排两列，对决标签永远两列。
	twoColumn := !showSearch || a.catalogState.filterName == "对决标签"
	const innerW float32 = 442 // 480 - 19*2
	_ = showSearch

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

	cols := 1
	if twoColumn {
		cols = 2
	}
	perCol := (len(visible) + cols - 1) / cols
	rowsH := float32(0)
	if perCol > 0 {
		rowsH = float32(perCol)*36 + float32(perCol-1)*5 + 8
	} else {
		rowsH = 40
	}
	if rowsH > 520 {
		rowsH = 520
	}
	panelH := float32(38 + 43 + 60)
	if showSearch {
		panelH += 45
	}
	panelH += rowsH + 4

	panel.Width(480).Height(panelH).Padding(19).Background(a.pal.paper).Radius(18).Clip().
		Shadow(0, 12, 36, 0, ui.RGBA(0, 0, 0, 0.32)).Children(func() {
		ui.Row(c).Width(innerW).Height(30).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Text(c, a.catalogState.filterName).FontSize(20).Bold()
			a.catalogCloseButton(c, func() { a.catalogState.filterOpen = false })
		})

		if showSearch {
			ui.SearchField(c, &a.catalogState.filterQuery).Width(innerW).Placeholder("搜索选项").Margin(9, 0, 0, 0)
		}

		ui.Scroll(c).Width(innerW).Height(rowsH).Margin(13, 0, 0, 0).Children(func() {
			if len(visible) == 0 {
				ui.Text(c, "没有匹配选项").FontSize(12).TextColor(a.pal.muted).Padding(10, 4)
				return
			}
			colW := (innerW - 8 - float32(cols-1)*5) / float32(cols)
			ui.Row(c).Padding(4).Gap(5).AlignItems(ui.Start).Children(func() {
				// 旧版是 CSS grid，逐行填：第 i 个落在第 i%cols 列，不是整列切分。
				for col := 0; col < cols; col++ {
					ui.Column(c).Width(colW).Gap(5).Children(func() {
						for idx := col; idx < len(visible); idx += cols {
							a.catalogFilterOptionRow(c, colW, visible[idx])
						}
					})
				}
			})
		})

		ui.Box(c).Width(innerW).Height(1).Background(a.pal.line).Margin(8, 0, 0, 0)
		ui.Row(c).Width(innerW).Height(38).Margin(13, 0, 0, 0).AlignItems(ui.Center).Gap(8).Children(func() {
			all := a.catalogState.filterDraftAll
			allRow := ui.ButtonBase(c).Height(38).Padding(0, 2).AlignItems(ui.Center).Gap(6).Children(func() {
				a.checkboxGlyph(c, all)
				ui.Text(c, "同时满足所选值").FontSize(12.5).TextColor(a.pal.muted)
			})
			if allRow.Clicked() {
				a.catalogState.filterDraftAll = !all
			}
			if len(a.catalogState.filterDraft) <= 1 {
				a.catalogState.filterDraftAll = false
			}
			ui.Box(c).Grow(1)
			ui.Row(c).Gap(5).Children(func() {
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
	})
}

// catalogFilterOptionRow 是旧版 .catalog-filter-option：36 高、圆角 9、surface 底，
// 选中时换成 accent-soft 底 + accent 字 + 加粗，计数也跟随变 accent。
func (a *nativeApp) catalogFilterOptionRow(c *ui.Context, width float32, option catalogFilterOption) {
	value := option.Value
	checked := a.catalogState.filterDraft[value]
	row := ui.ButtonBase(c).Width(width).Height(36).Padding(7, 9).Radius(9).
		Background(a.pal.surface).AlignItems(ui.Center).Gap(8).Children(func() {
		a.checkboxGlyph(c, checked)
		if checked {
			ui.Text(c, value).FontSize(13).Bold().TextColor(a.pal.accent)
		} else {
			ui.Text(c, value).FontSize(13)
		}
		ui.Box(c).Grow(1)
		countColor := a.pal.muted
		if checked {
			countColor = a.pal.accent
		}
		ui.Text(c, fmt.Sprint(option.Count)).FontSize(12).TextColor(countColor).NoWrap()
	})
	if checked {
		row.Background(a.pal.accentSoft)
	}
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

// catalogCloseButton 是旧版 .close：32 圆、灰底 .11、hover .18、按下缩到 .88，叉是 16px 细描边。
func (a *nativeApp) catalogCloseButton(c *ui.Context, action func()) {
	var btn ui.Element
	btn = ui.ButtonBase(c).Size(32, 32)
	btn.Draw(func(p *ui.Painter, r ui.Rect) {
		scale := float32(1)
		if btn.Pressed() {
			scale = 0.88
		}
		alpha := float32(0.11)
		if btn.Hovered() {
			alpha = 0.18
		}
		size := r.W * scale
		box := ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}
		p.Fill(box, ui.RGBA(128, 128, 128, alpha), size/2)
		a.drawCloseCross(p, box)
	})
	if btn.Clicked() {
		action()
	}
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

// catalogPrimaryButton 是旧版 .primary：padding 10/15、accent-fill 底、白字 600，
// hover 压深到 --accent-hover #922437。
func (a *nativeApp) catalogPrimaryButton(c *ui.Context, label string, action func()) {
	b := ui.ButtonBase(c).Height(38).Padding(0, 15).Radius(8).Background(a.pal.accentFill).
		AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(13).Bold().TextColor(ui.Hex("#ffffff"))
	})
	if b.Hovered() {
		b.Background(ui.Hex("#922437"))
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
	// 旧版 .layout-dialog：宽 min(100%-36px, 540px)、内边距 19、高度自适应（最高 85vh）。
	const (
		panelW  float32 = 540
		innerW  float32 = panelW - 38
		cardW   float32 = innerW
		rowW    float32 = cardW - 26 // 卡片左右各 12 内边距 + 1 边框
		scrollH float32 = 628
	)
	panel.Width(panelW).Height(765).Padding(19).Background(a.pal.paper).Radius(18).Clip().
		Shadow(0, 12, 36, 0, ui.RGBA(0, 0, 0, 0.32)).Children(func() {
		ui.Row(c).Width(innerW).Height(30).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Text(c, "配置筛选项").FontSize(20).Bold()
			// 旧版 .close：32 圆、灰底 .11、hover .18、按下缩到 .88，叉是 16px 细描边 SVG。
			a.catalogCloseButton(c, func() { a.catalogState.configOpen = false })
		})

		ui.Scroll(c).Width(innerW).Height(scrollH).Margin(12, 0, 0, 0).Children(func() {
			// 旧版是一整块 .settings-card：圆角 14、1px 边、纸白底、左右 12 内边距。
			ui.Box(c).Width(cardW).Radius(14).Border(1, a.pal.line).Background(a.pal.surface).
				Padding(0, 12).Children(func() {
				for index := range a.catalogState.configDraft {
					i := index
					item := a.catalogState.configDraft[i]
					if i > 0 {
						ui.Box(c).Width(rowW).Height(1).Background(a.pal.line)
					}
					move := 0
					ui.Row(c).Width(rowW).Height(48).Padding(4, 2).
						AlignItems(ui.Center).Gap(10).Children(func() {
						// 旧版 label 占满剩余宽度：名称靠左、开关贴右，点名称也能切换。
						nameBtn := ui.ButtonBase(c).Grow(1).Height(40).Padding(0).Background(a.pal.surface).
							AlignItems(ui.Center).Justify(ui.Start).Children(func() {
							ui.Text(c, item.Name).FontSize(13)
						})
						if nameBtn.Clicked() {
							a.catalogState.configDraft[i].Visible = !a.catalogState.configDraft[i].Visible
						}
						a.catalogSwitch(c, &a.catalogState.configDraft[i].Visible)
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

		ui.Box(c).Width(innerW).Height(1).Background(a.pal.line).Margin(8, 0, 0, 0)
		ui.Row(c).Width(innerW).Height(38).Margin(10, 0, 0, 0).AlignItems(ui.Center).Gap(8).Children(func() {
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

// drawCloseCross 画旧版 .close 里的 16px 细叉（24 网格、1.75 描边、圆头）。
// 按钮是 32 圆，叉只占中间 16px。
func (a *nativeApp) drawCloseCross(p *ui.Painter, box ui.Rect) {
	icon := box.W * 0.5
	length := icon * 0.707
	thickness := icon * 0.073
	cx, cy := box.X+box.W/2, box.Y+box.H/2
	for _, deg := range []float32{45, -45} {
		p.Transform(ui.Rotation(deg), cx, cy, func() {
			p.Fill(ui.Rect{X: cx - length/2, Y: cy - thickness/2, W: length, H: thickness},
				a.pal.muted, thickness/2)
		})
	}
}

// catalogSwitch 是旧版 input.settings-switch：44×26 胶囊、白色圆点 22、开启填 accent，
// 圆点带投影，按住时圆点拉宽到 28。
func (a *nativeApp) catalogSwitch(c *ui.Context, on *bool) {
	value := *on
	var b ui.Element
	b = ui.ButtonBase(c).Size(44, 26).Radius(13).Padding(0)
	if value {
		b.Background(a.pal.accentFill)
	} else {
		b.Background(ui.RGBA(120, 120, 128, 0.30))
	}
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		pressed := b.Pressed()
		knobW := float32(22)
		if pressed {
			knobW = 28
		}
		x := r.X + 2
		if value {
			x = r.X + r.W - 2 - knobW
		}
		thumb := ui.Rect{X: x, Y: r.Y + 2, W: knobW, H: 22}
		p.Shadow(thumb, 11, 0, 1.5, 4, 0, ui.RGBA(0, 0, 0, 0.28))
		p.Fill(thumb, ui.Hex("#ffffff"), 11)
	})
	if b.Clicked() {
		*on = !value
	}
}


// catalogArrowButton 是旧版 .settings-action：透明底、无边框、accent 字色的 ↑ / ↓；
// 禁用时沿用旧版 button:disabled 的 opacity .35，不是换色。
func (a *nativeApp) catalogArrowButton(c *ui.Context, label, tip string, disabled bool) bool {
	pressed := false
	b := ui.ButtonBase(c).Width(32).Height(30).Radius(8).Background(ui.RGBA(0, 0, 0, 0)).
		AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		text := ui.Text(c, label).FontSize(13).TextColor(a.pal.accent)
		if disabled {
			text.Opacity(0.35)
		}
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
