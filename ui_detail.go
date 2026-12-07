package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type detailRow struct {
	Label string
	Value string
}

type detailSection struct {
	Title string
	Body  string
	Rows  []detailRow
}

type detailStat struct {
	Label string
	Value string
}

type detailModel struct {
	Kicker   string
	Title    string
	Subtitle string
	Art      string
	Fallback string
	Tags     []string
	Stats    []detailStat
	Sections []detailSection
}

// detailPane is the shared right-hand inspector. Pages only build a
// detailModel; they do not reproduce the header, stat tiles or scrolling
// body each time.
func (a *nativeApp) detailPane(width float32, model detailModel) {
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(width), s.Height(s.Fill), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(16), s.Padding(18), s.Gap(10)).Children(func() {
		if model.Title == "" {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(fallback(model.Kicker, "详情")).Style(s.FontSize(11), s.TextColor(a.pal.muted))
			ui.Text("选择一项").Style(s.FontSize(21), s.FontWeight(s.Bold))
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("点左侧卡片或列表行查看详情。").Style(s.FontSize(12), s.TextColor(a.pal.muted))
			return
		}
		a.detailHeader(model.Art, model.Title, model.Subtitle, fallback(model.Fallback, nativeInitial(model.Title)))
		if len(model.Tags) > 0 {
			ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Height(28)).Children(func() {
				ui.Row().Style(s.Gap(5)).Children(func() {
					for _, tag := range model.Tags {
						a.tag(tag, true)
					}
				})
			})
		}
		if len(model.Stats) > 0 {
			ui.Row().Style(s.Width(s.Fill), s.Gap(7)).Children(func() {
				for _, stat := range model.Stats {
					a.detailStat(stat.Label, stat.Value)
				}
			})
		}
		ui.ScrollView().Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				for _, section := range model.Sections {
					if section.Title != "" {
						ui.Text(section.Title).Style(s.FontSize(12), s.FontWeight(s.Bold))
					}
					if section.Body != "" {
						ui.Text(section.Body).Style(s.FontSize(13), s.LineHeight(1.55))
					}
					for _, row := range section.Rows {
						ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
							// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
							ui.Text(row.Label).Style(s.Width(76), s.FontSize(11), s.TextColor(a.pal.muted))
							ui.Text(fallback(row.Value, "—")).Style(s.FontSize(12), s.Grow(1), s.LineHeight(1.45))
						})
					}
				}
			})
		})
	})
}
