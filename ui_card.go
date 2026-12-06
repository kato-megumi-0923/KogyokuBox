package main

import (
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
	tint ui.Color
	tone ui.Color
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
			return elementTint{tint: ui.Hex("#2e2e36"), tone: ui.Hex("#dedee8")}
		}
		return elementTint{tint: ui.Hex("#e3ebe0"), tone: ui.Hex("#4e6b55")}
	}
	return elementTint{tint: ui.Hex(pair[0]), tone: ui.Hex(pair[1])}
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

func (a *nativeApp) cardView(c *ui.Context, model cardModel, width float32, selected bool, onClick func()) {
	border := a.pal.line
	bg := a.pal.paper
	if selected {
		border = a.pal.accent
	}
	b := ui.ButtonBase(c).Width(width).Height(cardHeight).Radius(15).Background(bg).Border(1, border).
		Padding(0).AlignItems(ui.Stretch).Justify(ui.Start).Clip().Children(func() {
		ui.Column(c).FillWidth().Children(func() {
			a.cardArtwork(c, model)
			ui.Column(c).FillWidth().Padding(12, 13, 13, 13).Gap(0).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.End).Gap(7).Children(func() {
					ui.Text(c, model.Name).FontSize(16).Bold().Grow(1).MaxLines(1)
					if model.Stage != "" {
						ui.Text(c, model.Stage).FontSize(11).TextColor(a.pal.muted).NoWrap()
					}
				})
				if len(model.Badges) > 0 {
					ui.Row(c).FillWidth().Gap(5).Padding(5, 0, 0, 0).Children(func() {
						for _, badge := range model.Badges {
							a.cardBadgeModel(c, badge)
						}
					})
				}
				a.cardTags(c, model.Tags)
				a.cardSummary(c, model.Summary)
			})
		})
	})
	if b.Hovered() && !selected {
		b.BorderColor(a.pal.muted)
	}
	if b.Clicked() && onClick != nil {
		onClick()
	}
}

// cardArtwork 是一整块元素色大图区：底色 + 两圈装饰 + 左上编号与元素徽章 + 居中立绘。
func (a *nativeApp) cardArtwork(c *ui.Context, model cardModel) {
	tones := elementPalette(model.Element, a.dark)
	ui.Box(c).FillWidth().Height(cardArtHeight).Margin(7, 7, 0, 7).Radius(10).
		Background(tones.tint).Clip().Children(func() {
		ui.Box(c).Fill().Draw(func(p *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H*0.47
			ring := func(size float32, dashed bool, alpha float32) {
				rect := ui.Rect{X: cx - size/2, Y: cy - size/2, W: size, H: size}
				color := ui.RGBA(tones.tone.R, tones.tone.G, tones.tone.B, alpha)
				if dashed {
					p.StrokeDashed(rect, color, size/2, 1)
				} else {
					p.Stroke(rect, color, size/2, 1)
				}
			}
			ring(116, false, 0.26)
			ring(139, true, 0.16)
		})
		ui.Box(c).Fill().Padding(9, 9).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Start).Children(func() {
				ui.Text(c, "No. "+model.Number).FontSize(11).Bold().TextColor(tones.tone)
				ui.Box(c).Grow(1)
				if model.Element != "" {
					a.cardElementBadge(c, model.Element, tones)
				}
			})
		})
		ui.Box(c).Fill().Center().Padding(12, 0, 0, 0).Children(func() {
			a.image(c, model.Art, 126, 126, model.Fallback)
		})
	})
}

// cardElementBadge 是 23×23 的元素方徽章：淡色底、元素色描边和字。
func (a *nativeApp) cardElementBadge(c *ui.Context, element string, tones elementTint) {
	label := element
	if runes := []rune(element); len(runes) > 1 {
		label = string(runes[0])
	}
	ui.Box(c).Size(23, 23).Radius(6).Center().
		Background(ui.RGBA(tones.tone.R, tones.tone.G, tones.tone.B, 0.10)).
		Border(1, ui.RGBA(tones.tone.R, tones.tone.G, tones.tone.B, 0.24)).Children(func() {
		ui.Text(c, label).FontSize(11).Bold().TextColor(tones.tone)
	})
}

// cardTags 是对决标签行，旧版会自动换行；原生没有 wrap 布局，超出就裁掉。
func (a *nativeApp) cardTags(c *ui.Context, tags []string) {
	ui.Row(c).FillWidth().Height(22).Gap(5).AlignItems(ui.Center).Margin(7, 0, 7, 0).Clip().Children(func() {
		for _, tag := range tags {
			ui.Text(c, tag).FontSize(11).TextColor(a.pal.muted).NoWrap().
				Padding(3, 6).Radius(5).Background(a.pal.surface)
		}
	})
}

func (a *nativeApp) cardBadgeModel(c *ui.Context, badge cardBadgeModel) {
	bg, border, text := ui.Hex("#edf3f8"), ui.Hex("#cfdde8"), ui.Hex("#2b5275")
	if badge.Tier == "T0" {
		bg, border, text = ui.Hex("#f7efd5"), ui.Hex("#e3d19a"), ui.Hex("#7c5f18")
	}
	ui.Text(c, badge.Text).FontSize(11).Bold().NoWrap().Padding(3, 7).Radius(5).
		Background(bg).TextColor(text).Border(1, border)
}

func (a *nativeApp) cardBadge(c *ui.Context, text string) {
	a.cardBadgeModel(c, cardBadgeModel{Text: text})
}

// cardSummary 是卡片底部的两行摘要，上边框分隔，label 灰、值加粗。
func (a *nativeApp) cardSummary(c *ui.Context, rows []cardSummaryRow) {
	ui.Box(c).FillWidth().Height(1).Background(a.pal.line).Margin(7, 0, 0, 0)
	ui.Column(c).FillWidth().Gap(3).Padding(7, 0, 0, 0).Children(func() {
		for _, row := range rows {
			ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, row.Label).FontSize(11).TextColor(a.pal.muted).NoWrap()
				ui.Text(c, row.Value).FontSize(11).Bold().TextColor(a.pal.ink).Grow(1).MaxLines(1)
			})
		}
	})
}
