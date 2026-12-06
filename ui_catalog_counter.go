package main

import (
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
func (a *nativeApp) catalogCounterTable(c *ui.Context) {
	ui.Column(c).FillWidth().MaxWidth(960).Padding(0, 0, 44, 0).Children(func() {
		ui.Column(c).FillWidth().Gap(6).Padding(14, 0, 0, 0).Margin(0, 0, 16, 0).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.End).Gap(12).Children(func() {
				ui.Text(c, "属性克制").FontSize(30).Bold()
				ui.Text(c, "奇波对决").FontSize(12).TextColor(a.pal.muted).LetterSpacing(1.4).Margin(0, 0, 2, 0)
			})
			ui.Text(c, "按技能的攻击属性查行：中间是打出 ×1.33 的目标，右侧是受到 ×0.67 的来源。").
				FontSize(13).TextColor(a.pal.muted)
		})

		ui.Box(c).FillWidth().Border(1, a.pal.line).Radius(14).Background(a.pal.paper).
			Clip().Margin(0, 0, 12, 0).Children(func() {
			ui.Column(c).FillWidth().Children(func() {
				a.counterHeaderRow(c)
				for index, row := range nativeElementCounter {
					a.counterRow(c, row.Element, row.Strong, row.Weak, index == len(nativeElementCounter)-1)
				}
			})
		})

		ui.Text(c, "其余组合 ×1.00 · 光暗互打时，双方伤害均为 ×1.33").
			FontSize(12).TextColor(a.pal.muted)
	})
}

func (a *nativeApp) counterHeaderRow(c *ui.Context) {
	ui.Row(c).FillWidth().Padding(9, 14).Background(a.pal.surface).Gap(10).
		BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line).Children(func() {
		ui.Box(c).Width(96).Children(func() {
			ui.Text(c, "攻击属性").FontSize(12).TextColor(a.pal.muted).NoWrap()
		})
		ui.Row(c).Grow(1).Gap(0).Children(func() {
			ui.Text(c, "克制目标").FontSize(12).TextColor(a.pal.muted).NoWrap()
			ui.Text(c, "×1.33").FontSize(11).TextColor(a.pal.muted).Margin(0, 0, 0, 3)
		})
		ui.Row(c).Grow(1).Gap(0).Children(func() {
			ui.Text(c, "被目标克制").FontSize(12).TextColor(a.pal.muted).NoWrap()
			ui.Text(c, "×0.67").FontSize(11).TextColor(a.pal.muted).Margin(0, 0, 0, 3)
		})
	})
}

func (a *nativeApp) counterRow(c *ui.Context, element string, strong, weak []string, last bool) {
	row := ui.Row(c).FillWidth().Padding(9, 14).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Row(c).Width(96).AlignItems(ui.Center).Children(func() {
			a.counterPill(c, element)
		})
		ui.Box(c).Grow(1).Children(func() {
			a.counterPills(c, strong)
		})
		ui.Box(c).Grow(1).Children(func() {
			a.counterPills(c, weak)
		})
	})
	if !last {
		row.BorderWidth(0, 0, 1, 0).BorderColor(a.pal.line)
	}
	if row.Hovered() {
		row.Background(a.pal.hover)
	}
}

func (a *nativeApp) counterPills(c *ui.Context, elements []string) {
	if len(elements) == 0 {
		ui.Text(c, "—").FontSize(13).TextColor(a.pal.muted)
		return
	}
	ui.Row(c).Gap(5).Children(func() {
		for _, element := range elements {
			a.counterPill(c, element)
		}
	})
}

// counterPill 是 26 高的元素胶囊：元素色描边与字，底色是浅色底再混白一半。
func (a *nativeApp) counterPill(c *ui.Context, element string) {
	tones := elementPalette(element, a.dark)
	mix := func(v uint8) uint8 { return uint8(float32(v)*0.52 + 255*0.48) }
	ui.Box(c).Height(26).MinWidth(30).Radius(7).Center().Padding(0, 8).
		Background(ui.RGBA(mix(tones.tint.R), mix(tones.tint.G), mix(tones.tint.B), 1)).
		Border(1, ui.RGBA(tones.tone.R, tones.tone.G, tones.tone.B, 0.24)).Children(func() {
		ui.Text(c, element).FontSize(12).Bold().TextColor(tones.tone).NoWrap()
	})
}
