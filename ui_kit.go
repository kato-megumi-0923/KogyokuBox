package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.MinWidth(132), s.Padding(10, 14), s.Gap(1), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(12)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(11), s.TextColor(a.pal.muted))
		ui.Text(value).Style(s.FontSize(20), s.FontWeight(s.Bold), s.LineHeight(1.15))
		if sub != "" {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Padding(6, 11), s.Radius(8), s.Background(bg), s.Hover(s.Background(a.pal.hover))).Children(func() {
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
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("—").Style(s.FontSize(28), s.TextColor(a.pal.muted))
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(message).Style(s.FontSize(13), s.TextColor(a.pal.muted))
		})
	})
}

func (a *nativeApp) notice(message string) {
	// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("详情").Style(s.FontSize(10), s.TextColor(a.pal.muted))
			ui.Text(name).Style(s.FontSize(20), s.FontWeight(s.Bold), s.Ellipsis(name))
			if sub != "" {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(sub).Style(s.FontSize(11), s.TextColor(a.pal.muted))
			}
		})
	})
}

func (a *nativeApp) detailStat(label, value string) {
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.MinWidth(90), s.Padding(8, 10), s.Gap(1), s.Background(a.pal.surface), s.Radius(9)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(10), s.TextColor(a.pal.muted))
		ui.Text(value).Style(s.FontSize(13), s.FontWeight(s.Bold), s.Ellipsis(value))
	})
}

func (a *nativeApp) sectionTitle(title, note string) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.End)).Children(func() {
		ui.Text(title).Style(s.FontSize(16), s.FontWeight(s.Bold))
		ui.Box().Style(s.Grow(1))
		if note != "" {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Padding(3, 6), s.Background(bg), s.Radius(5)).Children(func() {
		// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
