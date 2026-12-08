package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// petSelectConfig 描述一个「我的奇波」样式下拉的尺寸与状态。
type petSelectConfig struct {
	Width    float32
	Height   float32
	FontSize float32
	PadX     float32
	Active   bool
	// Align 是弹层相对触发按钮的水平对齐方式。
	Align s.Alignment
}

// petSelectWidth 按最长选项量触发按钮宽度，公式与我的奇波工具条一致：
// 文本 + 箭头(10) + 间距(9) + 左右内边距 + 边框。
func petSelectWidth(labels []string, fontSize, padX, min, max float32) float32 {
	width := min
	for _, label := range labels {
		if w := nativeCatalogMeasureText(label, fontSize) + 10 + 9 + padX*2 + 2; w > width {
			width = w
		}
	}
	if max > 0 && width > max {
		width = max
	}
	return width
}

// petSelectMenu 是「我的奇波」同款单选下拉：38 高的自绘触发按钮，
// 240ms 淡入位移动画，选中行浅红底、红字和圆点，不使用原生下拉的勾。
func (a *nativeApp) petSelectMenu(current string, options []string, cfg petSelectConfig, pick func(string)) {
	if cfg.Height == 0 {
		cfg.Height = 38
	}
	if cfg.FontSize == 0 {
		cfg.FontSize = 13
	}
	if cfg.PadX == 0 {
		cfg.PadX = 11
	}
	width := cfg.Width
	if width <= 0 {
		width = petSelectWidth(options, cfg.FontSize, cfg.PadX, 140, 240)
	}

	open := ui.NewSignal(false)
	bg, border := a.pal.paper, a.pal.line
	if cfg.Active {
		bg, border = a.pal.accentSoft, a.pal.accent
	}
	trigger := motionButton().Style(
		s.Width(width), s.Height(cfg.Height), s.Padding(0, cfg.PadX), s.Radius(8),
		s.Background(bg), s.BorderWidth(1), s.BorderColor(border),
		s.Hover(s.Background(a.pal.hover)),
	).Label("pet-select-trigger").Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(9)).Children(func() {
			color := a.pal.ink
			if cfg.Active {
				color = a.pal.accent
			}
			ui.Text(current).Style(s.FontSize(cfg.FontSize), s.TextColor(color), s.Grow(1), s.MinWidth(0), s.Ellipsis(current), s.NoWrap(true))
			a.petChevron(open.Get())
		})
	})
	trigger.OnClick(func() {
		open.Set(!open.Get())
	})

	panelWidth := width
	innerWidth := panelWidth - 10
	panelHeight := float32(len(options))*33 + 10
	viewHeight := min32(panelHeight, 240)

	align := cfg.Align
	if align == 0 {
		align = s.Center
	}
	// 弹层始终与触发按钮同宽：选项过长时在行内省略，避免不同 DPI 下
	// 量出来的面板比按钮窄或宽一截，左右留白不一致。
	place := ui.Placement{Side: ui.SideBottom, Align: align, Offset: 5, EdgeMargin: 8, MatchWidth: true}
	ui.PopoverBase(trigger, open, func(panel ui.Element) {
		panel.Style(append([]s.Attr{s.Width(panelWidth)}, popoverEnter(false)...)...).Label("pet-select-popover")
		ui.Column().Style(
			s.Width(s.Fill), s.Padding(5), s.Gap(1), s.Margin(4, 0, 0, 0), s.Radius(14),
			s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Overflow(s.Clip),
			s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 26, Spread: 0, Color: s.RGBA(0, 0, 0, 0.20)}),
		).Children(func() {
			ui.ScrollView().Style(s.Width(innerWidth), s.Height(viewHeight), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(innerWidth), s.Height(panelHeight), s.Gap(1)).Children(func() {
					for _, option := range options {
						value := option
						selected := current == value
						rowBG := s.RGBA(0, 0, 0, 0)
						textColor := a.pal.ink
						if selected {
							rowBG = a.pal.accentSoft
							textColor = a.pal.accent
						}
						row := ui.ButtonBase().Style(
							s.Width(innerWidth), s.MinHeight(32), s.Padding(7, 9), s.Radius(9), s.Gap(8),
							s.Align(s.Center), s.Background(rowBG), s.Cursor(s.CursorPointer), s.Hover(s.Background(a.pal.hover)),
						).Children(func() {
							a.petSelectDot(selected)
							ui.Text(value).Style(s.FontSize(cfg.FontSize), s.TextColor(textColor), s.Grow(1), s.MinWidth(0), s.Ellipsis(value), s.NoWrap(true))
						})
						row.OnClick(func() {
							open.Set(false)
							if value != current {
								pick(value)
							}
						})
					}
				})
			})
		})
	}, place)
}
