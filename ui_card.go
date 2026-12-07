package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// cardView 是图鉴卡片的独立组件，对应旧版 .card / renderCard：
// 元素色大图区（双圈装饰 + 编号 + 元素徽章）、名称与阶段、标签、两行摘要。
// 页面只负责把 nativeCatalogItem 折成 cardModel，不再各自拼卡片。

type cardSummaryRow struct {
	Label string
	Value string
}

// cardBadgeModel 是卡片上的一枚强度徽章：T0 用金底，其余用蓝底。
type cardBadgeModel struct {
	Text string
	Tier string
}

type cardModel struct {
	ID       string
	Name     string
	Number   string
	Stage    string
	Element  string
	Art      string
	Fallback string
	Badges   []cardBadgeModel
	Tags     []string
	Summary  []cardSummaryRow
}

const (
	cardArtHeight float32 = 160
	cardHeight    float32 = 292
	cardMinWidth  float32 = 175
)

type elementTint struct {
	tint s.Color
	tone s.Color
}

func elementPalette(element string, dark bool) elementTint {
	light := map[string][2]string{
		"木": {"#e1ebd5", "#436345"},
		"火": {"#f2e1d4", "#904d3d"},
		"水": {"#dfeaf1", "#345d79"},
		"风": {"#dcebe5", "#366b61"},
		"冰": {"#deedf0", "#356b82"},
		"雷": {"#eae1f3", "#635189"},
		"地": {"#eee5d1", "#795c38"},
		"光": {"#f2ead1", "#7c642c"},
		"暗": {"#e6e3ee", "#594c74"},
	}
	darkSet := map[string][2]string{
		"木": {"#263b34", "#a3d8bd"},
		"火": {"#432d2c", "#ffb4a7"},
		"水": {"#253745", "#a7d8f1"},
		"风": {"#263b34", "#a3d8bd"},
		"冰": {"#253745", "#a7d8f1"},
		"雷": {"#382d48", "#d4bcf6"},
		"地": {"#413728", "#ead29e"},
		"光": {"#413728", "#ead29e"},
		"暗": {"#382d48", "#d4bcf6"},
	}
	pair, ok := light[element]
	if dark {
		pair, ok = darkSet[element]
	}
	if !ok {
		if dark {
			return elementTint{tint: s.Hex("#2e2e36"), tone: s.Hex("#dedee8")}
		}
		return elementTint{tint: s.Hex("#e3ebe0"), tone: s.Hex("#4e6b55")}
	}
	return elementTint{tint: s.Hex(pair[0]), tone: s.Hex(pair[1])}
}

func (a *nativeApp) catalogCardModel(item *nativeCatalogItem) cardModel {
	first := func(key string) string {
		if values := item.Facets[key]; len(values) > 0 {
			return values[0]
		}
		return ""
	}
	join := func(key, empty string) string {
		text := nativeJoin(item.Facets[key], " · ")
		if text == "" {
			return empty
		}
		return text
	}
	return cardModel{
		ID:       item.ID,
		Name:     item.Name,
		Number:   item.Number,
		Stage:    join("阶段", ""),
		Element:  first("元素"),
		Art:      nativeCatalogArtPath(*item),
		Fallback: nativeInitial(item.Name),
		Tags:     item.Facets["对决标签"],
		Summary: []cardSummaryRow{
			{Label: "家园", Value: join("家园工种", "—")},
			{Label: "捕捉", Value: join("捕捉地图", "暂无地区")},
		},
	}
}

func (a *nativeApp) cardView(model cardModel, width float32, selected bool, onClick func()) {
	border := a.pal.line
	bg := a.pal.paper
	if selected {
		border = a.pal.accent
	}
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Width(width), s.Height(cardHeight), s.Radius(15), s.Background(bg), s.BorderWidth(1), s.BorderColor(border), s.Padding(0), s.Align(s.Stretch), s.Justify(s.Start), s.Overflow(s.Clip)).Children(func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			a.cardArtwork(model)
			ui.Column().Style(s.Width(s.Fill), s.Padding(12, 13, 13, 13), s.Gap(0)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.End), s.Gap(7)).Children(func() {
					ui.Text(model.Name).Style(s.FontSize(16), s.FontWeight(s.Bold), s.Grow(1), s.MaxLines(1))
					if model.Stage != "" {
						// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(model.Stage).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.NoWrap(true))
					}
				})
				if len(model.Badges) > 0 {
					ui.Row().Style(s.Width(s.Fill), s.Gap(5), s.Padding(5, 0, 0, 0)).Children(func() {
						for _, badge := range model.Badges {
							a.cardBadgeModel(badge)
						}
					})
				}
				a.cardTags(model.Tags)
				a.cardSummary(model.Summary)
			})
		})
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() && !selected {
		// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
		b.BorderColor(a.pal.muted)
	}
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if b.Clicked() && onClick != nil {
		onClick()
	}
}

// cardArtwork 是一整块元素色大图区：底色 + 两圈装饰 + 左上编号与元素徽章 + 居中立绘。
func (a *nativeApp) cardArtwork(model cardModel) {
	tones := elementPalette(model.Element, a.dark)
	// TODO(mygo 1.0): .Background(tones.tint) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Width(s.Fill), s.Height(cardArtHeight), s.Margin(7, 7, 0, 7), s.Radius(10), s.Background(tones.tint), s.Overflow(s.Clip)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H*0.47
			ring := func(size float32, dashed bool, alpha float32) {
				rect := ui.Rect{X: cx - size/2, Y: cy - size/2, W: size, H: size}
				color := s.RGBA(tones.tone.R, tones.tone.G, tones.tone.B, alpha)
				if dashed {
					p.StrokeDashed(rect, color, size/2, 1)
				} else {
					p.Border(rect, color, 1, size/2)
				}
			}
			ring(116, false, 0.26)
			ring(139, true, 0.16)
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(9, 9)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Start)).Children(func() {
				// TODO(mygo 1.0): .TextColor(tones.tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("No. "+model.Number).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(tones.tone))
				ui.Box().Style(s.Grow(1))
				if model.Element != "" {
					a.cardElementBadge(model.Element, tones)
				}
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center), s.Padding(12, 0, 0, 0)).Children(func() {
			a.image(model.Art, 126, 126, model.Fallback)
		})
	})
}

// cardElementBadge 是 23×23 的元素方徽章：淡色底、元素色描边和字。
func (a *nativeApp) cardElementBadge(element string, tones elementTint) {
	label := element
	if runes := []rune(element); len(runes) > 1 {
		label = string(runes[0])
	}
	// TODO(mygo 1.0): .Background(s.RGBA(tones.tone.R, tones.tone.G, tones.tone.B, 0.10)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(s.RGBA(tones.tone.R, tones.tone.G, tones.tone.B, 0.24)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Size(23, 23).Style(s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.Background(s.RGBA(tones.tone.R, tones.tone.G, tones.tone.B, 0.10)), s.BorderWidth(1), s.BorderColor(s.RGBA(tones.tone.R, tones.tone.G, tones.tone.B, 0.24))).Children(func() {
		// TODO(mygo 1.0): .TextColor(tones.tone) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(tones.tone))
	})
}

// cardTags 是对决标签行，旧版会自动换行；原生没有 wrap 布局，超出就裁掉。
func (a *nativeApp) cardTags(tags []string) {
	ui.Row().Style(s.Width(s.Fill), s.Height(22), s.Gap(5), s.Align(s.Center), s.Margin(7, 0, 7, 0), s.Overflow(s.Clip)).Children(func() {
		for _, tag := range tags {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(tag).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.NoWrap(true), s.Padding(3, 6), s.Radius(5), s.Background(a.pal.surface))
		}
	})
}

func (a *nativeApp) cardBadgeModel(badge cardBadgeModel) {
	bg, border, text := s.Hex("#edf3f8"), s.Hex("#cfdde8"), s.Hex("#2b5275")
	if badge.Tier == "T0" {
		bg, border, text = s.Hex("#f7efd5"), s.Hex("#e3d19a"), s.Hex("#7c5f18")
	}
	ui.Text(badge.Text).Style(s.FontSize(11), s.FontWeight(s.Bold), s.NoWrap(true), s.Padding(3, 7), s.Radius(5), s.Background(bg), s.TextColor(text), s.BorderWidth(1), s.BorderColor(border))
}

func (a *nativeApp) cardBadge(text string) {
	a.cardBadgeModel(cardBadgeModel{Text: text})
}

// cardSummary 是卡片底部的两行摘要，上边框分隔，label 灰、值加粗。
func (a *nativeApp) cardSummary(rows []cardSummaryRow) {
	// TODO(mygo 1.0): .Background(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(a.pal.line), s.Margin(7, 0, 0, 0))
	ui.Column().Style(s.Width(s.Fill), s.Gap(3), s.Padding(7, 0, 0, 0)).Children(func() {
		for _, row := range rows {
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(row.Label).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.NoWrap(true))
				// TODO(mygo 1.0): .TextColor(a.pal.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(row.Value).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.ink), s.Grow(1), s.MaxLines(1))
			})
		}
	})
}
