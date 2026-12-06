package main

import "github.com/egoist/mygo/ui"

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
func (a *nativeApp) detailPane(c *ui.Context, width float32, model detailModel) {
	ui.Column(c).Width(width).FillHeight().Background(a.pal.paper).Border(1, a.pal.line).Radius(16).
		Padding(18).Gap(10).Children(func() {
		if model.Title == "" {
			ui.Text(c, fallback(model.Kicker, "详情")).FontSize(11).TextColor(a.pal.muted)
			ui.Text(c, "选择一项").FontSize(21).Bold()
			ui.Text(c, "点左侧卡片或列表行查看详情。").FontSize(12).TextColor(a.pal.muted)
			return
		}
		a.detailHeader(c, model.Art, model.Title, model.Subtitle, fallback(model.Fallback, nativeInitial(model.Title)))
		if len(model.Tags) > 0 {
			ui.ScrollHorizontal(c).Height(28).Children(func() {
				ui.Row(c).Gap(5).Children(func() {
					for _, tag := range model.Tags {
						a.tag(c, tag, true)
					}
				})
			})
		}
		if len(model.Stats) > 0 {
			ui.Row(c).FillWidth().Gap(7).Children(func() {
				for _, stat := range model.Stats {
					a.detailStat(c, stat.Label, stat.Value)
				}
			})
		}
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).Gap(12).Children(func() {
				for _, section := range model.Sections {
					if section.Title != "" {
						ui.Text(c, section.Title).FontSize(12).Bold()
					}
					if section.Body != "" {
						ui.Text(c, section.Body).FontSize(13).LineHeight(1.55)
					}
					for _, row := range section.Rows {
						ui.Row(c).FillWidth().Gap(8).Children(func() {
							ui.Text(c, row.Label).Width(76).FontSize(11).TextColor(a.pal.muted)
							ui.Text(c, fallback(row.Value, "—")).FontSize(12).Grow(1).LineHeight(1.45)
						})
					}
				}
			})
		})
	})
}
