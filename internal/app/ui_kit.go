package app

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// main 的按钮按下是 scale .96，240ms ease-out。
// 这里只做位移动画，不接颜色过渡：一级页切换会重建顶栏和页面里的按钮，
// 新节点若带颜色过渡会从默认白底淡入，切页时闪一下白。
var buttonPressMotion = &ui.Transition{
	Animation: ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseOut},
	Pose:      true,
}

func motionButton() ui.Element {
	return ui.ButtonBase().Style(ui.Animate(buttonPressMotion), s.Pressed(s.Scale(0.96)))
}

// main 的关闭按钮按下是 .88，比普通按钮压得更深。
func closeButton() ui.Element {
	return ui.ButtonBase().Style(ui.Animate(buttonPressMotion), s.Pressed(s.Scale(0.88)))
}

// 选中块照 main 的 tab-indicator / seg-indicator：240ms
// cubic-bezier(.22, 1, .36, 1)，位置和尺寸一起滑动。
var selectionPillMotion = ui.Animation{
	Duration: 240 * time.Millisecond,
	Ease:     ui.CubicBezier(.22, 1, .36, 1),
}

// 设置里的分段块是 280ms pane-ease。
var settingsSegmentMotion = ui.Animation{
	Duration: 280 * time.Millisecond,
	Ease:     ui.CubicBezier(.22, .8, .24, 1),
}

// main 的下拉弹层：240ms ease-out，opacity 0 → 1，位移 8px、
// scale .97 → 1；向下弹从 -8px 起，向上弹从 +8px 起，原点贴住触发按钮。
var popoverMotion = &ui.Transition{
	Animation: ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseOut},
}

func popoverEnter(up bool) []s.Attr {
	travel := float32(-8)
	origin := float32(0)
	if up {
		travel = 8
		origin = 1
	}
	return []s.Attr{
		ui.Animate(popoverMotion),
		s.Origin(0.5, origin),
		s.Enter(s.Opacity(0), s.Translate(0, travel), s.Scale(0.97)),
		s.Exit(s.Opacity(0), s.Translate(0, travel), s.Scale(0.97)),
	}
}

var (
	primaryButtonHover  = s.Hex("#922437")
	pillIndicatorShadow = s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: s.RGBA(21, 21, 34, 0.08)}

	dialogBackdropMotion = &ui.Transition{
		Animation:    ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut},
		Opacity:      true,
		ExitDuration: 150 * time.Millisecond,
		ExitEase:     ui.CubicBezier(.4, 0, 1, 1),
	}
	dialogPanelMotion = &ui.Transition{
		Animation:    ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.CubicBezier(.22, 1, .36, 1)},
		Pose:         true,
		Opacity:      true,
		ExitDuration: 160 * time.Millisecond,
		ExitEase:     ui.CubicBezier(.4, 0, 1, 1),
	}
	switchTrackMotion = &ui.Transition{
		Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: ui.EaseOut},
		Pose:      true,
	}
)

func styleDialogBackdrop(backdrop ui.Element) {
	backdrop.Style(
		s.Background(s.RGBA(0, 0, 0, 0.42)),
		ui.Animate(dialogBackdropMotion),
		s.Enter(s.Opacity(0)),
		s.Exit(s.Opacity(0)),
	)
}

func styleDialogPanelMotion(panel ui.Element) {
	panel.Style(
		ui.Animate(dialogPanelMotion),
		s.Enter(s.Opacity(0), s.Translate(0, 6), s.Scale(0.98)),
		s.Exit(s.Opacity(0), s.Translate(0, 6), s.Scale(0.98)),
	)
}

func settingsSegColors(dark bool, pal nativePalette) (track, thumb s.Color) {
	if dark {
		return s.RGBA(255, 255, 255, 0.07), s.RGBA(255, 255, 255, 0.17)
	}
	return s.RGBA(0, 0, 0, 0.055), pal.paper
}

type selectionPillKey string

func (a *nativeApp) selectionPill(key string, radius float32, color s.Color, motion ui.Animation, extra ...s.Attr) ui.Element {
	attrs := []s.Attr{
		s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
		s.Background(color), s.Radius(radius),
		ui.Animate(&ui.Transition{Animation: motion, Match: selectionPillKey(key), ScaleContent: true}),
	}
	attrs = append(attrs, extra...)
	return ui.Box().Style(attrs...)
}

// selectionPillStatic 是首次挂载用的静态药丸：不做共享元素过渡，
// 免得后出现的控件从窗口原点缩放「飞进来」。
func (a *nativeApp) selectionPillStatic(radius float32, color s.Color, extra ...s.Attr) ui.Element {
	attrs := []s.Attr{
		s.Position(s.Absolute), s.Left(0), s.Top(0), s.Right(0), s.Bottom(0),
		s.Background(color), s.Radius(radius),
	}
	attrs = append(attrs, extra...)
	return ui.Box().Style(attrs...)
}

var iconSearch = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><circle cx="11" cy="11" r="7"/><path d="M20 20l-3.5-3.5"/></svg>`))

// searchField 是全站统一的桌面搜索框（macOS / Linear 风格）：
// 柔和微灰底 + 极淡描边 + 14px 轻线条淡灰放大镜 + 输入后右侧出现一键清空按钮，
// 并保留整树重建后的焦点恢复。
func (a *nativeApp) searchField(placeholder string, sig *ui.Signal[string], extra ...s.Attr) {
	borderColor := s.RGBA(0, 0, 0, 0.08)
	hoverBorder := s.RGBA(0, 0, 0, 0.16)
	if a.dark {
		borderColor = s.RGBA(255, 255, 255, 0.09)
		hoverBorder = s.RGBA(255, 255, 255, 0.18)
	}
	shellAttrs := []s.Attr{
		s.Height(36), s.Radius(10), s.Padding(0, 8, 0, 11), s.Gap(8),
		s.Align(s.Center), s.Background(a.pal.surface),
		s.BorderWidth(1), s.BorderColor(borderColor),
		s.Hover(s.BorderColor(hoverBorder)),
	}
	shellAttrs = append(shellAttrs, extra...)
	iconColor := s.RGBA(a.pal.muted.R, a.pal.muted.G, a.pal.muted.B, 0.72)
	ui.Row().Style(shellAttrs...).Children(func() {
		ui.Icon(iconSearch).Style(s.Width(14), s.Height(14), s.NoShrink(true), s.TextColor(iconColor))
		el := ui.TextInput(sig).Placeholder(placeholder).Style(
			s.Grow(1), s.MinWidth(0), s.Height(s.Fill),
			s.Padding(0), s.BorderWidth(0), s.Background(s.Transparent),
			s.FontSize(12.5), s.TextColor(a.pal.ink),
		)
		if a.searchRefocus == placeholder {
			el.AutoFocus()
		}
		if sig.Peek() != "" {
			clearBtn := closeButton().Label("清空搜索").Style(
				s.Width(20), s.Height(20), s.Radius(10), s.NoShrink(true),
				s.Background(s.Transparent), s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(a.pal.hover)),
			).Children(func() {
				ui.Icon(iconClose).Style(s.Width(11), s.Height(11), s.TextColor(a.pal.muted))
			})
			clearBtn.OnClick(func() {
				sig.Set("")
			})
		}
	})
}

// searchBox 是加工/仓库工具条里的搜索框：宽度固定，值写回 target。
// 放在工具条而不是单独一行，搜索和设施、品阶这些筛选才在同一个区域里。
func (a *nativeApp) searchBox(placeholder string, target *string) {
	sig := ui.NewSignal(*target)
	a.searchField(placeholder, sig, s.Width(220), s.Height(38))
	ui.Effect(func() {
		if v := sig.Get(); v != *target {
			*target = v
			a.invalidateSearch(placeholder)
		}
	})
}

func (a *nativeApp) fmtCount(v float64) string {
	if v == 0 {
		return "0"
	}
	negative := v < 0
	if negative {
		v = -v
	}
	rounded := math.Round(v)
	var text string
	if math.Abs(v-rounded) < 0.05 {
		text = strconv.FormatInt(int64(rounded), 10)
	} else {
		text = strconv.FormatFloat(v, 'f', 1, 64)
	}
	if dot := strings.IndexByte(text, '.'); dot >= 0 {
		head, tail := text[:dot], text[dot:]
		return sign(negative) + thousands(head) + tail
	}
	return sign(negative) + thousands(text)
}

func sign(negative bool) string {
	if negative {
		return "-"
	}
	return ""
}

func thousands(text string) string {
	if len(text) <= 3 {
		return text
	}
	out := make([]byte, 0, len(text)+len(text)/3)
	first := len(text) % 3
	if first == 0 {
		first = 3
	}
	out = append(out, text[:first]...)
	for i := first; i < len(text); i += 3 {
		out = append(out, ',')
		out = append(out, text[i:i+3]...)
	}
	return string(out)
}

func (a *nativeApp) statCard(label, value, sub string) {
	ui.Column().Style(s.MinWidth(132), s.Padding(10, 14), s.Gap(1), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(12)).Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.TextColor(a.pal.muted))
		ui.Text(value).Style(s.FontSize(20), s.FontWeight(s.Bold), s.LineHeight(1.15))
		if sub != "" {
			ui.Text(sub).Style(s.FontSize(10), s.TextColor(a.pal.muted))
		}
	})
}

func (a *nativeApp) chip(label string, selected bool, extra string, action func()) {
	bg := a.pal.surface
	text := a.pal.muted
	attrs := []s.Attr{s.Padding(6, 11), s.Radius(8)}
	textAttrs := []s.Attr{s.FontSize(12)}
	if selected {
		bg = a.pal.accentSoft
		text = a.pal.accent
		textAttrs = append(textAttrs, s.FontWeight(s.Bold))
	} else {
		attrs = append(attrs, s.Hover(s.Background(a.pal.hover)))
	}
	attrs = append(attrs, s.Background(bg))
	textAttrs = append(textAttrs, s.TextColor(text))
	b := motionButton().Style(attrs...).Children(func() {
		ui.Text(label).Style(textAttrs...)
	})
	b.OnClick(func() {
		action()
	})
	_ = extra
}

func (a *nativeApp) emptyState(message string) {
	ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text("—").Style(s.FontSize(28), s.TextColor(a.pal.muted))
			ui.Text(message).Style(s.FontSize(13), s.TextColor(a.pal.muted))
		})
	})
}

func (a *nativeApp) notice(message string) {
	ui.Text(message).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.Padding(9, 12), s.Background(a.pal.surface), s.Radius(8))
}

func (a *nativeApp) errorSuffix(err error) string {
	if err == nil {
		return ""
	}
	return " " + err.Error()
}

func (a *nativeApp) detailHeader(iconPath, name, sub, fallback string) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
		a.image(iconPath, 60, 60, fallback)
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text("详情").Style(s.FontSize(10), s.TextColor(a.pal.muted))
			ui.Text(name).Style(s.FontSize(20), s.FontWeight(s.Bold), s.Ellipsis(name))
			if sub != "" {
				ui.Text(sub).Style(s.FontSize(11), s.TextColor(a.pal.muted))
			}
		})
	})
}

func (a *nativeApp) detailStat(label, value string) {
	ui.Column().Style(s.MinWidth(90), s.Padding(8, 10), s.Gap(1), s.Background(a.pal.surface), s.Radius(9)).Children(func() {
		ui.Text(label).Style(s.FontSize(10), s.TextColor(a.pal.muted))
		ui.Text(value).Style(s.FontSize(13), s.FontWeight(s.Bold), s.Ellipsis(value))
	})
}

func (a *nativeApp) sectionTitle(title, note string) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.End)).Children(func() {
		ui.Text(title).Style(s.FontSize(16), s.FontWeight(s.Bold))
		ui.Box().Style(s.Grow(1))
		if note != "" {
			ui.Text(note).Style(s.FontSize(11), s.TextColor(a.pal.muted))
		}
	})
}

func (a *nativeApp) tag(text string, quiet bool) {
	bg := a.pal.surface
	color := a.pal.muted
	if !quiet {
		bg = a.pal.accentSoft
		color = a.pal.accent
	}
	ui.Box().Style(s.Padding(3, 6), s.Background(bg), s.Radius(5)).Children(func() {
		ui.Text(text).Style(s.FontSize(10), s.TextColor(color))
	})
}

func nativeJoin(values []string, sep string) string {
	if len(values) == 0 {
		return ""
	}
	return strings.Join(values, sep)
}

func nativeFloat(value float64) string {
	if value == math.Trunc(value) {
		return fmt.Sprintf("%.0f", value)
	}
	return fmt.Sprintf("%.1f", value)
}
