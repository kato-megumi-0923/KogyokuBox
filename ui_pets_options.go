package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 仓库选项弹窗：按 WebView 版 web/index.html 的 settings 对话框 1:1 复刻。
// 尺寸取自 web/style.css：850 宽、min(76vh, 640) 高、面板内边距 18/20/14、
// 侧栏 172、内容区左 20 右 6。
const (
	petOptPanelW  float32 = 850
	petOptPanelH  float32 = 640
	petOptInnerW  float32 = 810
	petOptSidebar float32 = 172
	petOptContent float32 = 638
	petOptInner   float32 = 612
)

// petOptRow 是设置卡片里的一行；label 和 tip 一起参与搜索匹配（tip 相当于
// HTML 里的 title 属性）。
type petOptRow struct {
	label string
	tip   string
	build func(c *ui.Context, first bool)
}

func optMatch(query string, terms ...string) bool {
	if query == "" {
		return true
	}
	for _, term := range terms {
		if term != "" && strings.Contains(strings.ToLower(term), query) {
			return true
		}
	}
	return false
}

func optRowsVisible(rows []petOptRow, query string, force bool) []petOptRow {
	if force {
		return rows
	}
	out := make([]petOptRow, 0, len(rows))
	for _, row := range rows {
		if optMatch(query, row.label, row.tip) {
			out = append(out, row)
		}
	}
	return out
}

// petOptionsPage 画整个弹窗。
func (a *nativeApp) petOptionsPage(panel ui.Element) {
	st := &a.petsOptions
	panel.Width(petOptPanelW).Height(petOptPanelH).Padding(18, 20, 14, 20).
		Background(a.pal.paper).Radius(18).Clip().
		Shadow(0, 12, 36, 0, s.RGBA(0, 0, 0, 0.32)).Children(func() {
		ui.Row().Style(s.Width(petOptInnerW), s.Height(28), s.Margin(0, 0, 12, 0), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text("仓库选项").Style(s.FontSize(20), s.FontWeight(s.Bold))
			closeBtn := ui.ButtonBase().Style(s.Width(32), s.Height(32), s.Radius(16), s.Background(s.RGBA(128, 128, 128, 0.11)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("×").Style(s.FontSize(16), s.TextColor(a.pal.muted))
			})
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if closeBtn.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				closeBtn.Background(s.RGBA(128, 128, 128, 0.18))
			}
			// TODO(mygo 1.0): this handler changes st.open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			closeBtn.OnClick(func() {
				st.open = false
			})
		})

		ui.Row().Style(s.Width(petOptInnerW), s.Height(514)).Children(func() {
			a.petOptionsSidebar()
			a.petOptionsContent()
		})

		a.petOptionsFooter()
	})
}

func (a *nativeApp) petOptionsSidebar() {
	st := &a.petsOptions
	// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(petOptSidebar), s.Height(514), s.Padding(3, 14, 3, 3), s.Gap(10), s.BorderColor(a.pal.line), s.BorderWidth(0, 1, 0, 0)).Children(func() {
		// TODO(mygo 1.0): ui.SearchField takes a signal in 1.0, not a pointer: keep st.query in a *ui.Signal and pass it
		// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.SearchField(&st.query).
			Placeholder("搜索仓库选项").Style(s.Width(155), s.Height(34), s.Radius(8), s.Padding(0, 10), s.Background(a.pal.surface), s.BorderWidth(0), s.FontSize(13))

		ui.Column().Style(s.Gap(3), s.Padding(3)).Children(func() {
			for _, tab := range []struct{ key, label string }{
				{"detail", "详情卡片"},
				{"protection", "放生助手"},
				{"boxes", "免检小屋"},
				{"whitelist", "物种保护白名单"},
			} {
				key := tab.key
				active := st.query == "" && st.tab == key
				item := ui.ButtonBase().Style(s.Width(145), s.Height(36), s.Padding(4, 10), s.Radius(8), s.Align(s.Center)).Children(func() {
					text := ui.Text(tab.label).Style(s.FontSize(13))
					if active {
						// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						text.TextColor(a.pal.accent).Bold()
					} else {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						text.TextColor(a.pal.muted)
					}
				})
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				switch {
				case active:
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					item.Background(a.pal.accentSoft)
				case item.Hovered():
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					item.Background(a.pal.surface)
				}
				// TODO(mygo 1.0): this handler changes st.tab, st.query, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				item.OnClick(func() {
					st.tab = key
					st.query = ""
				})
			}
		})
	})
}

func (a *nativeApp) petOptionsContent() {
	st := &a.petsOptions
	query := strings.ToLower(strings.TrimSpace(st.query))
	ui.ScrollView().Style(s.Width(petOptContent), s.Height(514), s.Padding(4, 6, 10, 20)).Children(func() {
		ui.Column().Style(s.Width(petOptInner)).Children(func() {
			drawn := 0
			if query == "" {
				switch st.tab {
				case "detail":
					a.petOptionsDetailPage(query, true)
				case "protection":
					a.petOptionsProtectionPage(query, true)
				case "boxes":
					a.petOptionsBoxesPage(query, true)
				case "whitelist":
					a.petOptionsWhitelistPage(query, true)
				}
				return
			}
			// 搜索命中多页时按页顺序一起显示，页与页之间留 18。
			for _, page := range []func(*ui.Context, string, bool) bool{
				a.petOptionsDetailPage,
				a.petOptionsProtectionPage,
				a.petOptionsBoxesPage,
				a.petOptionsWhitelistPage,
			} {
				first := drawn == 0
				if page(query, first) {
					drawn++
				}
			}
		})
	})
}

func (a *nativeApp) petOptionsFooter() {
	// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(petOptInnerW), s.Height(46), s.Margin(8, 0, 0, 0), s.Padding(10, 0, 0, 0), s.BorderColor(a.pal.line), s.Align(s.Center), s.Justify(s.SpaceBetween), s.BorderWidth(1, 0, 0, 0)).Children(func() {
		reset := ui.ButtonBase().Style(s.Height(36), s.Padding(0, 7), s.Radius(8), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("恢复默认").Style(s.FontSize(13), s.TextColor(a.pal.muted))
		})
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if reset.Hovered() {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			reset.Background(a.pal.hover)
		}
		reset.OnClick(func() {
			a.petOptionsResetDraft()
		})

		// TODO(mygo 1.0): .Background(a.pal.accentFill) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		save := ui.ButtonBase().Style(s.Height(36), s.Padding(0, 15), s.Radius(8), s.Background(a.pal.accentFill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("保存设置").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.paper))
		})
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if save.Hovered() {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			save.Background(a.pal.accent)
		}
		save.OnClick(func() {
			a.petOptionsSave()
		})
	})
}

// optRowFrame 是设置卡片里一行的外框：左标签、右控件，行间一条分隔线。
func (a *nativeApp) optRowFrame(first bool, label string, control func()) {
	row := ui.Row().Style(s.Width(s.Fill), s.MinHeight(48), s.Padding(4, 2), s.Gap(10), s.Align(s.Center), s.Justify(s.SpaceBetween))
	if !first {
		// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
		row.BorderWidth(1, 0, 0, 0).BorderColor(a.pal.line)
	}
	row.Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(13), s.TextColor(a.pal.ink))
		control()
	})
}

// optCard 画一张分组卡片；返回是否画了东西。
func (a *nativeApp) optCard(rows []petOptRow, query string, force bool, topMargin float32) bool {
	visible := optRowsVisible(rows, query, force)
	if len(visible) == 0 {
		return false
	}
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	card := ui.Column().Style(s.Width(s.Fill), s.Padding(0, 12), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Background(a.pal.surface))
	if topMargin > 0 {
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		card.Margin(topMargin, 0, 0, 0)
	}
	card.Children(func() {
		for i, row := range visible {
			row.build(i == 0)
		}
	})
	return true
}

// optSwitch 是 44×26 的开关：轨道 13 圆角，滑钮 22，开态用 accentFill。
func (a *nativeApp) optSwitch(on *bool) {
	value := *on
	track := ui.ButtonBase().Style(s.Width(44), s.Height(26), s.Radius(13), s.NoShrink(true))
	if value {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		track.Background(a.pal.accentFill)
	} else {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		track.Background(s.RGBA(120, 120, 128, 0.30))
	}
	justify := s.Start
	if value {
		justify = s.End
	}
	track.Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(2), s.Align(s.Center), s.Justify(justify)).Children(func() {
			// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Size(22, 22).Style(s.Radius(11), s.Background(a.pal.paper), s.Shadow(s.BoxShadow{X: 0, Y: 1.5, Blur: 4, Spread: 0, Color: s.RGBA(0, 0, 0, 0.28)}))
		})
	})
	// TODO(mygo 1.0): this handler changes *on, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	track.OnClick(func() {
		*on = !value
	})
}

// optSegmented 是两段式分段控件（展开 / 收起）。
func (a *nativeApp) optSegmented(labels []string, selected *int) {
	track := ui.Row().Style(s.Height(30), s.Padding(3), s.Radius(15), s.Gap(0), s.NoShrink(true), s.Background(s.RGBA(0, 0, 0, 0.055)))
	track.Children(func() {
		for i, label := range labels {
			index := i
			active := *selected == index
			seg := ui.ButtonBase().Style(s.Height(24), s.Padding(4, 9), s.Radius(12), s.Align(s.Center), s.Justify(s.Center))
			if active {
				// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				seg.Background(a.pal.paper).Shadow(0, 1, 4, 0, s.RGBA(0, 0, 0, 0.16))
			}
			seg.Children(func() {
				text := ui.Text(label).Style(s.FontSize(12))
				if active {
					// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					text.TextColor(a.pal.ink).Bold()
				} else {
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					text.TextColor(a.pal.muted)
				}
			})
			// TODO(mygo 1.0): this handler changes *selected, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			seg.OnClick(func() {
				*selected = index
			})
		}
	})
}

// optNumber 是右对齐的小数字框。
func (a *nativeApp) optNumber(text *string) {
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.TextInput(text).Style(s.Width(74), s.Height(30), s.Padding(3, 6), s.Radius(8), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(a.pal.paper), s.FontSize(13))
}

// optPageHeader 画页标题，后面的页在搜索模式下留 18 的上间距。
func (a *nativeApp) optPageHeader(title string, first bool) {
	head := ui.Text(title).Style(s.FontSize(21), s.FontWeight(s.Bold))
	if first {
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		head.Margin(0, 0, 14, 0)
	} else {
		// TODO(mygo 1.0): .Margin is an attribute now: put s.Margin(…) in the element's Style, given a signal or a function of the state
		head.Margin(18, 0, 14, 0)
	}
}

// optH4 是卡片上方的小标题。
func (a *nativeApp) optH4(title string) {
	// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.muted), s.Margin(16, 0, 8, 0))
}

func (a *nativeApp) petOptionsDetailPage(query string, first bool) bool {
	st := &a.petsOptions
	pageMatch := optMatch(query, "详情卡片")

	collapsed := st.config.DetailCollapsed
	baseRows := []petOptRow{{
		label: "卡片默认状态",
		tip:   "打开我的奇波时，默认展开或收起右侧详情卡片。",
		build: func(first bool) {
			a.optRowFrame(first, "卡片默认状态", func() {
				selected := 0
				if collapsed {
					selected = 1
				}
				a.optSegmented([]string{"展开", "收起"}, &selected)
				st.config.DetailCollapsed = selected == 1
			})
		},
	}}

	sectionRows := make([]petOptRow, 0, len(petDetailSectionDefs))
	for _, def := range petDetailSectionDefs {
		key := def.Key
		label := def.Label
		sectionRows = append(sectionRows, petOptRow{
			label: label,
			build: func(first bool) {
				a.optRowFrame(first, label, func() {
					on := st.config.DetailSections[key]
					a.optSwitch(&on)
					st.config.DetailSections[key] = on
				})
			},
		})
	}

	headingMatch := optMatch(query, "默认展开的区块")
	sectionsShown := len(optRowsVisible(sectionRows, query, pageMatch || headingMatch)) > 0
	if !pageMatch && len(optRowsVisible(baseRows, query, false)) == 0 && !sectionsShown {
		return false
	}

	a.optPageHeader("详情卡片", first)
	a.optCard(baseRows, query, pageMatch, 0)
	if sectionsShown {
		if query == "" || pageMatch || headingMatch {
			a.optH4("默认展开的区块")
		}
		a.optCard(sectionRows, query, pageMatch || headingMatch, 0)
	}
	return true
}

func (a *nativeApp) petOptionsProtectionPage(query string, first bool) bool {
	st := &a.petsOptions
	pageMatch := optMatch(query, "放生助手")
	cfg := &st.config

	numberRows := []petOptRow{
		{label: "总评保护门槛", tip: "总评达到此档位的个体获得保护。", build: func(first bool) {
			a.optRowFrame(first, "总评保护门槛", func() { a.optNumber(&st.gradeText) })
		}},
		{label: "工种保护前 N", tip: "按工种评分保护排名靠前的个体。", build: func(first bool) {
			a.optRowFrame(first, "工种保护前 N", func() { a.optNumber(&st.laborText) })
		}},
		{label: "对口天赋前 N", tip: "保护拥有对口家园天赋且排名靠前的个体。", build: func(first bool) {
			a.optRowFrame(first, "对口天赋前 N", func() { a.optNumber(&st.talentText) })
		}},
		{label: "坐骑移速系数（%）", tip: "达到此百分比的可骑乘奇波会获得保护。游戏面板上的骑乘速度是另一项数值。", build: func(first bool) {
			a.optRowFrame(first, "坐骑移速系数（%）", func() { a.optNumber(&st.speedText) })
		}},
	}
	switchRows := []petOptRow{
		{label: "御四家全进化链保护", tip: "保护御四家及其进化链上的所有个体。", build: func(first bool) {
			a.optRowFrame(first, "御四家全进化链保护", func() { a.optSwitch(&cfg.ProtectStarters) })
		}},
		{label: "SS/SSS 资质保护", tip: "保护达到 SS 或 SSS 资质的个体。", build: func(first bool) {
			a.optRowFrame(first, "SS/SSS 资质保护", func() { a.optSwitch(&cfg.ProtectSSDim) })
		}},
		{label: "双 S 资质保护", tip: "保护拥有两项 S 资质的个体。", build: func(first bool) {
			a.optRowFrame(first, "双 S 资质保护", func() { a.optSwitch(&cfg.ProtectDoubleS) })
		}},
		{label: "同种最快坐骑保护", tip: "保留同种可骑乘奇波中移速最快的个体。", build: func(first bool) {
			a.optRowFrame(first, "同种最快坐骑保护", func() { a.optSwitch(&cfg.ProtectFastestPerMount) })
		}},
		{label: "物种独苗保底", tip: "每个物种至少保留一只。", build: func(first bool) {
			a.optRowFrame(first, "物种独苗保底", func() { a.optSwitch(&cfg.KeepOnePerSpecies) })
		}},
	}

	summaryVisible := optMatch(query, "当前生效规则")
	if !pageMatch && len(optRowsVisible(numberRows, query, false)) == 0 &&
		len(optRowsVisible(switchRows, query, false)) == 0 && !summaryVisible {
		return false
	}

	a.optPageHeader("放生助手", first)
	a.optCard(numberRows, query, pageMatch, 0)
	a.optCard(switchRows, query, pageMatch, 12)
	if summaryVisible {
		a.optSummaryCard(pageMatch)
	}
	return true
}

// optSummaryCard 是「当前生效规则」那一块：点一行展开摘要。
func (a *nativeApp) optSummaryCard(force bool) {
	st := &a.petsOptions
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, 12), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Background(a.pal.surface), s.Margin(12, 0, 0, 0)).Children(func() {
		head := ui.ButtonBase().Style(s.Width(s.Fill), s.Padding(13, 0), s.Radius(12), s.Align(s.Center)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text("当前生效规则").Style(s.FontSize(13), s.Grow(1))
				chevron := "⌄"
				if st.summaryOpen {
					chevron = "⌃"
				}
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(chevron).Style(s.FontSize(12), s.TextColor(a.pal.muted))
			})
		})
		// TODO(mygo 1.0): this handler changes st.summaryOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		head.OnClick(func() {
			st.summaryOpen = !st.summaryOpen
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if st.summaryOpen {
			rankNames := map[string]string{}
			if a.pets != nil {
				rankNames = a.pets.ComprehensionRank
			}
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(releaseConfigSummary(st.config, rankNames)).Style(s.FontSize(13), s.TextColor(a.pal.muted), s.Margin(2, 0, 8, 0), s.LineHeight(1.5))
		}
	})
}

func (a *nativeApp) petOptionsBoxesPage(query string, first bool) bool {
	st := &a.petsOptions
	pageMatch := optMatch(query, "免检小屋")
	boxes := a.petBoxNames()

	rows := make([]petOptRow, 0, len(boxes))
	for _, name := range boxes {
		box := name
		label := fmt.Sprintf("%s（%d 只）", box, a.petBoxCount(box))
		rows = append(rows, petOptRow{label: label, tip: "开启后，该小屋中的所有个体都会获得硬保护。", build: func(first bool) {
			a.optRowFrame(first, label, func() {
				on := st.exempt[box]
				a.optSwitch(&on)
				if on != st.exempt[box] {
					st.exempt[box] = on
					st.exemptReset = false
				}
			})
		}})
	}

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if len(rows) == 0 {
		if !pageMatch {
			return false
		}
		a.optPageHeader("免检小屋", first)
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("载入仓库数据后即可设置免检小屋。").Style(s.FontSize(13), s.TextColor(a.pal.muted), s.Margin(6, 0, 0, 0))
		return true
	}
	if !pageMatch && len(optRowsVisible(rows, query, false)) == 0 {
		return false
	}
	a.optPageHeader("免检小屋", first)
	if !a.optCard(rows, query, pageMatch, 0) {
		return false
	}
	return true
}

func (a *nativeApp) petOptionsWhitelistPage(query string, first bool) bool {
	st := &a.petsOptions
	pageMatch := optMatch(query, "物种保护白名单", "添加保护物种", "物种名称或编号")
	if !pageMatch && query != "" {
		return false
	}

	a.optPageHeader("物种保护白名单", first)
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, 12), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Background(a.pal.surface)).Children(func() {
		a.optRowFrame(true, "添加保护物种", func() {
			// TODO(mygo 1.0): ui.SearchField takes a signal in 1.0, not a pointer: keep st.speciesQuery in a *ui.Signal and pass it
			// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.SearchField(&st.speciesQuery).
				Placeholder("物种名称或编号").Style(s.Width(230), s.Height(32), s.Radius(8), s.Padding(0, 10), s.Background(a.pal.paper), s.FontSize(13))
		})

		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if q := strings.ToLower(strings.TrimSpace(st.speciesQuery)); q != "" {
			matches := a.petSpeciesMatches(q)
			ui.Column().Style(s.Width(s.Fill), s.Gap(1), s.Padding(0, 2, 8, 2)).Children(func() {
				if len(matches) == 0 {
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("没有匹配的物种").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.Padding(5, 8))
				}
				for _, item := range matches {
					id := item.id
					protected := st.whitelistHas(id)
					label := item.name
					note := item.number
					if protected {
						note = "已保护"
					} else if note != "" {
						note = "No. " + note
					}
					row := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(32), s.Padding(7, 8), s.Radius(9), s.Align(s.Center)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
							ui.Text(label).Style(s.FontSize(13), s.Grow(1))
							// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(note).Style(s.FontSize(11), s.TextColor(a.pal.muted))
						})
					})
					// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
					if !protected && row.Hovered() {
						// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
						row.Background(a.pal.hover)
					}
					// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
					if !protected && row.Clicked() {
						st.whitelist = append(st.whitelist, id)
						st.speciesQuery = ""
					}
				}
			})
		}

		// 白名单标签：横向滚动一行，和详情卡里的判定依据同一套做法。
		ui.Column().Style(s.Width(s.Fill), s.Padding(0, 2, 10, 2)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(st.whitelist) == 0 {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("暂无自选保护物种").Style(s.FontSize(12), s.TextColor(a.pal.muted))
				return
			}
			ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Height(26)).Children(func() {
				ui.Row().Style(s.Gap(6)).Children(func() {
					// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					for _, id := range st.whitelist {
						species := id
						// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						chip := ui.Row().Style(s.Height(26), s.Padding(0, 3, 0, 10), s.Radius(13), s.Background(a.pal.paper), s.Align(s.Center)).Children(func() {
							ui.Text(a.petSpeciesName(species)).Style(s.FontSize(12))
							remove := ui.ButtonBase().Size(18, 18).Style(s.Radius(9), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
								// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
								ui.Text("×").Style(s.FontSize(13), s.TextColor(a.pal.muted))
							})
							// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
							if remove.Hovered() {
								// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
								remove.Background(a.pal.hover)
							}
							remove.OnClick(func() {
								st.removeWhitelist(species)
							})
						})
						_ = chip
					}
				})
			})
		})
	})
	return true
}

func (st *nativePetsOptionsState) whitelistHas(id int) bool {
	for _, current := range st.whitelist {
		if current == id {
			return true
		}
	}
	return false
}

func (st *nativePetsOptionsState) removeWhitelist(id int) {
	out := st.whitelist[:0]
	for _, current := range st.whitelist {
		if current != id {
			out = append(out, current)
		}
	}
	st.whitelist = out
}

type petSpeciesMatch struct {
	id     int
	name   string
	number string
}

// petSpeciesMatches 在本地图鉴里按名称、编号、ID 搜物种。
func (a *nativeApp) petSpeciesMatches(query string) []petSpeciesMatch {
	out := []petSpeciesMatch{}
	if a.catalog == nil {
		return out
	}
	query = strings.TrimPrefix(query, "no.")
	query = strings.TrimPrefix(query, "no ")
	for _, item := range a.catalog.Items {
		name := strings.ToLower(item.Name)
		number := strings.ToLower(item.Number)
		if strings.Contains(name, query) || strings.Contains(number, query) || item.ID == query {
			id, err := strconv.Atoi(item.ID)
			if err != nil {
				continue
			}
			out = append(out, petSpeciesMatch{id: id, name: item.Name, number: item.Number})
			if len(out) >= 30 {
				break
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].number < out[j].number })
	return out
}

func (a *nativeApp) petSpeciesName(id int) string {
	if item := a.catalogItemByID(strconv.Itoa(id)); item != nil && item.Name != "" {
		return item.Name
	}
	if a.pets != nil {
		for _, species := range a.pets.SpeciesCounts {
			if species.PetID == id && species.Name != "" {
				return species.Name
			}
		}
	}
	return fmt.Sprintf("物种 %d", id)
}

// petBoxNames 按小屋序号返回所有小屋名（去重）。
func (a *nativeApp) petBoxNames() []string {
	return a.petBoxes()
}

func (a *nativeApp) petBoxCount(name string) int {
	count := 0
	if a.pets != nil {
		for _, pet := range a.pets.Pets {
			if strings.TrimSpace(pet.BoxName) == name {
				count++
			}
		}
	}
	return count
}

// openPetOptions 打开弹窗：把已保存配置拷进草稿。
func (a *nativeApp) openPetOptions() {
	cfg := a.releaseConfig
	st := &a.petsOptions
	st.config = cfg
	st.config.ExemptBoxes = append([]string{}, cfg.ExemptBoxes...)
	st.config.WhitelistSpeciesIDs = append([]int{}, cfg.WhitelistSpeciesIDs...)
	st.config.DetailSections = copyBoolMap(cfg.DetailSections)
	st.whitelist = append([]int{}, cfg.WhitelistSpeciesIDs...)
	st.exempt = map[string]bool{}
	for _, box := range a.petBoxNames() {
		st.exempt[box] = releaseBoxExempt(box, cfg)
	}
	st.exemptReset = false
	st.query = ""
	st.speciesQuery = ""
	st.summaryOpen = false
	st.tab = "detail"
	st.gradeText = strconv.Itoa(cfg.MinGradeRank)
	st.laborText = strconv.Itoa(cfg.LaborTopN)
	st.talentText = strconv.Itoa(cfg.MatchedTalentLaborTopN)
	st.speedText = trimFloat(cfg.MinMountSpeedCoeff / 100)
	st.open = true
}

// petOptionsResetDraft 是「恢复默认」：只改草稿，点保存才落盘。
func (a *nativeApp) petOptionsResetDraft() {
	st := &a.petsOptions
	defaults := defaultReleaseConfig()
	st.config = defaults
	st.config.DetailSections = copyBoolMap(defaults.DetailSections)
	st.whitelist = nil
	st.exempt = map[string]bool{}
	for _, box := range a.petBoxNames() {
		st.exempt[box] = releaseBoxExempt(box, defaults)
	}
	st.exemptReset = true
	st.gradeText = strconv.Itoa(defaults.MinGradeRank)
	st.laborText = strconv.Itoa(defaults.LaborTopN)
	st.talentText = strconv.Itoa(defaults.MatchedTalentLaborTopN)
	st.speedText = trimFloat(defaults.MinMountSpeedCoeff / 100)
}

func clampInt(text string, lo, hi, fallback int) int {
	value, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil {
		return fallback
	}
	if value < lo {
		return lo
	}
	if value > hi {
		return hi
	}
	return value
}

// petOptionsSave 把草稿写盘、重算判定、关窗。
func (a *nativeApp) petOptionsSave() {
	st := &a.petsOptions
	cfg := st.config
	cfg.MinGradeRank = clampInt(st.gradeText, 1, 9, cfg.MinGradeRank)
	cfg.LaborTopN = clampInt(st.laborText, 1, 50, cfg.LaborTopN)
	cfg.MatchedTalentLaborTopN = clampInt(st.talentText, 1, 50, cfg.MatchedTalentLaborTopN)
	if speed, err := strconv.ParseFloat(strings.TrimSpace(st.speedText), 64); err == nil {
		if speed < 100 {
			speed = 100
		}
		if speed > 200 {
			speed = 200
		}
		cfg.MinMountSpeedCoeff = speed * 100
	}
	cfg.WhitelistSpeciesIDs = append([]int{}, st.whitelist...)
	cfg.DetailSections = copyBoolMap(st.config.DetailSections)

	if st.exemptReset {
		cfg.ExemptBoxes = nil
	} else {
		checked := []string{}
		for _, box := range a.petBoxNames() {
			if st.exempt[box] {
				checked = append(checked, box)
			}
		}
		// 和关键词自动匹配结果一致时存 null，以后改关键词也能跟着变。
		auto := []string{}
		for _, box := range a.petBoxNames() {
			if releaseBoxExempt(box, defaultReleaseConfig()) {
				auto = append(auto, box)
			}
		}
		same := len(checked) == len(auto)
		if same {
			for _, name := range checked {
				found := false
				for _, other := range auto {
					if name == other {
						found = true
						break
					}
				}
				if !found {
					same = false
					break
				}
			}
		}
		if same {
			cfg.ExemptBoxes = nil
		} else {
			cfg.ExemptBoxes = checked
		}
	}

	a.releaseConfig = cfg
	_ = saveReleaseConfig(cfg)
	a.recomputeRelease()
	a.petsState.sections = copyBoolMap(cfg.DetailSections)
	a.petsState.detailOpen = !cfg.DetailCollapsed
	st.open = false
}

func copyBoolMap(src map[string]bool) map[string]bool {
	out := make(map[string]bool, len(src))
	for key, value := range src {
		out[key] = value
	}
	return out
}
