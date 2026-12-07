package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// nativeElementCounter 是旧版硬编码的克制表：攻击属性 → 克制目标 / 被克制来源。
var nativeElementCounter = []struct {
	Element string
	Strong  []string
	Weak    []string
}{
	{"火", []string{"木", "冰"}, []string{"地", "水"}},
	{"水", []string{"火", "地"}, []string{"木", "雷"}},
	{"冰", []string{"木", "雷"}, []string{"火", "风"}},
	{"风", []string{"地", "冰"}, []string{"木", "雷"}},
	{"木", []string{"风", "水"}, []string{"火", "冰"}},
	{"地", []string{"火", "雷"}, []string{"风", "水"}},
	{"雷", []string{"风", "水"}, []string{"地", "冰"}},
	{"光", []string{"暗"}, nil},
	{"暗", []string{"光"}, nil},
	{"无", nil, nil},
}

// catalogCounterTable 是「属性克制」分区：一张 10 行的克制表。
func (a *nativeApp) catalogCounterTable() {
	ui.Column().Style(s.Width(s.Fill), s.MaxWidth(960), s.Padding(0, 0, 44, 0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Padding(14, 0, 0, 0), s.Margin(0, 0, 16, 0)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(12)).Children(func() {
				ui.Text("属性克制").Style(s.FontSize(30), s.FontWeight(s.Bold))
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("奇波对决").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.LetterSpacing(1.4), s.Margin(0, 0, 2, 0))
			})
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("按技能的攻击属性查行：中间是打出 ×1.33 的目标，右侧是受到 ×0.67 的来源。").
				Style(s.FontSize(13), s.TextColor(a.pal.muted))
		})

		// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Background(a.pal.paper), s.Overflow(s.Clip), s.Margin(0, 0, 12, 0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				a.counterHeaderRow()
				for index, row := range nativeElementCounter {
					a.counterRow(row.Element, row.Strong, row.Weak, index == len(nativeElementCounter)-1)
				}
			})
		})

		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("其余组合 ×1.00 · 光暗互打时，双方伤害均为 ×1.33").
			Style(s.FontSize(12), s.TextColor(a.pal.muted))
	})
}

func (a *nativeApp) counterHeaderRow() {
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Width(s.Fill), s.Padding(9, 14), s.Background(a.pal.surface), s.Gap(10), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Box().Style(s.Width(96)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("攻击属性").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
		})
		ui.Row().Style(s.Grow(1), s.Gap(0)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("克制目标").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("×1.33").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Margin(0, 0, 0, 3))
		})
		ui.Row().Style(s.Grow(1), s.Gap(0)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("被目标克制").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("×0.67").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Margin(0, 0, 0, 3))
		})
	})
}

func (a *nativeApp) counterRow(element string, strong, weak []string, last bool) {
	row := ui.Row().Style(s.Width(s.Fill), s.Padding(9, 14), s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Width(96), s.Align(s.Center)).Children(func() {
			a.counterPill(element)
		})
		ui.Box().Style(s.Grow(1)).Children(func() {
			a.counterPills(strong)
		})
		ui.Box().Style(s.Grow(1)).Children(func() {
			a.counterPills(weak)
		})
	})
	if !last {
		// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
		row.BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line)
	}
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if row.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Background(a.pal.hover)
	}
}

func (a *nativeApp) counterPills(elements []string) {
	if len(elements) == 0 {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("—").Style(s.FontSize(13), s.TextColor(a.pal.muted))
		return
	}
	ui.Row().Style(s.Gap(5)).Children(func() {
		for _, element := range elements {
			a.counterPill(element)
		}
	})
}

// counterPill 是 26 高的元素胶囊：元素色描边与字，底色是浅色底再混白一半。
func (a *nativeApp) counterPill(element string) {
	tones := elementPalette(element, a.dark)
	mix := func(v uint8) uint8 { return uint8(float32(v)*0.52 + 255*0.48) }
	// TODO(mygo 1.0): .Background(s.RGBA(mix(tones.tint.R), mix(tones.tint.G), mix(tones.tint.B), 1)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(s.RGBA(tones.tone.R, tones.tone.G, tones.tone.B, 0.24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Height(26), s.MinWidth(30), s.Radius(7), s.Align(s.Center), s.Justify(s.Center), s.Padding(0, 8), s.Background(s.RGBA(mix(tones.tint.R), mix(tones.tint.G), mix(tones.tint.B), 1)), s.BorderWidth(1), s.BorderColor(s.RGBA(tones.tone.R, tones.tone.G, tones.tone.B, 0.24))).Children(func() {
		// TODO(mygo 1.0): .TextColor(tones.tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(element).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(tones.tone), s.NoWrap(true))
	})
}
