package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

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

func (a *nativeApp) statCard(c *ui.Context, label, value, sub string) {
	ui.Column(c).MinWidth(132).Padding(10, 14).Gap(1).Background(a.pal.paper).Border(1, a.pal.line).Radius(12).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(a.pal.muted)
		ui.Text(c, value).FontSize(20).Bold().LineHeight(1.15)
		if sub != "" {
			ui.Text(c, sub).FontSize(10).TextColor(a.pal.muted)
		}
	})
}

func (a *nativeApp) chip(c *ui.Context, label string, selected bool, extra string, action func()) {
	bg := a.pal.surface
	text := a.pal.muted
	if selected {
		bg = a.pal.accentSoft
		text = a.pal.accent
	}
	b := ui.ButtonBase(c).Padding(6, 11).Radius(8).Background(bg).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(text)
	})
	if b.Hovered() && !selected {
		b.Background(a.pal.hover)
	}
	if b.Clicked() {
		action()
	}
	_ = extra
}

func (a *nativeApp) emptyState(c *ui.Context, message string) {
	ui.Box(c).Fill().Center().Children(func() {
		ui.Column(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, "—").FontSize(28).TextColor(a.pal.muted)
			ui.Text(c, message).FontSize(13).TextColor(a.pal.muted)
		})
	})
}

func (a *nativeApp) notice(c *ui.Context, message string) {
	ui.Text(c, message).FontSize(12).TextColor(a.pal.muted).Padding(9, 12).Background(a.pal.surface).Radius(8)
}

func (a *nativeApp) errorSuffix(err error) string {
	if err == nil {
		return ""
	}
	return " " + err.Error()
}

func (a *nativeApp) detailHeader(c *ui.Context, iconPath, name, sub, fallback string) {
	ui.Row(c).FillWidth().Gap(12).AlignItems(ui.Start).Children(func() {
		a.image(c, iconPath, 60, 60, fallback)
		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, "详情").FontSize(10).TextColor(a.pal.muted)
			ui.Text(c, name).FontSize(20).Bold().Ellipsis(name)
			if sub != "" {
				ui.Text(c, sub).FontSize(11).TextColor(a.pal.muted)
			}
		})
	})
}

func (a *nativeApp) detailStat(c *ui.Context, label, value string) {
	ui.Column(c).MinWidth(90).Padding(8, 10).Gap(1).Background(a.pal.surface).Radius(9).Children(func() {
		ui.Text(c, label).FontSize(10).TextColor(a.pal.muted)
		ui.Text(c, value).FontSize(13).Bold().Ellipsis(value)
	})
}

func (a *nativeApp) sectionTitle(c *ui.Context, title, note string) {
	ui.Row(c).FillWidth().AlignItems(ui.End).Children(func() {
		ui.Text(c, title).FontSize(16).Bold()
		ui.Box(c).Grow(1)
		if note != "" {
			ui.Text(c, note).FontSize(11).TextColor(a.pal.muted)
		}
	})
}

func (a *nativeApp) tag(c *ui.Context, text string, quiet bool) {
	bg := a.pal.surface
	color := a.pal.muted
	if !quiet {
		bg = a.pal.accentSoft
		color = a.pal.accent
	}
	ui.Box(c).Padding(3, 6).Background(bg).Radius(5).Children(func() {
		ui.Text(c, text).FontSize(10).TextColor(color)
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
