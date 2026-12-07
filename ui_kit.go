package main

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

// searchField 给任何搜索框套上重建后的焦点恢复。root view 会整树重建，
// 没有这层时每输入一个字焦点都会丢，第二次按键就进不来。
func (a *nativeApp) searchField(placeholder string, sig *ui.Signal[string]) *ui.TextInputElement {
	el := ui.SearchField(sig).Placeholder(placeholder)
	if a.searchRefocus == placeholder {
		el.AutoFocus()
	}
	return el
}

// searchBox 是加工/仓库工具条里的搜索框：宽度固定，值写回 target。
// 放在工具条而不是单独一行，搜索和设施、品阶这些筛选才在同一个区域里。
func (a *nativeApp) searchBox(placeholder string, target *string) {
	sig := ui.NewSignal(*target)
	a.searchField(placeholder, sig).Style(s.Width(220))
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
	if selected {
		bg = a.pal.accentSoft
		text = a.pal.accent
	}
	b := motionButton().Style(s.Padding(6, 11), s.Radius(8), s.Background(bg), s.Hover(s.Background(a.pal.hover))).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.TextColor(text))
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
