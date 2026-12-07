package main

import (
	"fmt"
	"sort"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// 星结补漏：按物种统计还差几次星结，分三档折叠展示。
// 数据口径取 pet_catalog 的 star_soul_remaining（游戏内权威值），
// 没有记录的物种按 5 次未星结算，和图鉴全量对齐。

const (
	starBucketOne   = "one"
	starBucketMid   = "mid"
	starBucketNone  = "none"
	starStarMaxOnce = 5
)

type nativeStarState struct {
	sort    string
	onlyOne bool
	open    map[string]bool
	detail  string
}

func newNativeStarState() nativeStarState {
	return nativeStarState{
		sort: "number",
		open: map[string]bool{
			starBucketOne:  true,
			starBucketMid:  true,
			starBucketNone: false,
		},
	}
}

type nativeStarGap struct {
	item  nativeCatalogItem
	count int
	diff  int
}

type nativeStarBucket struct {
	key   string
	title string
	items []nativeStarGap
}

// starGaps 以图鉴全量为准，逐物种算差额；顺手把满 5 次的剔掉。
func (a *nativeApp) starGaps() []nativeStarGap {
	if a.catalog == nil {
		return nil
	}
	records := map[int]*nativePetCatalog{}
	if a.pets != nil {
		for i := range a.pets.PetCatalog {
			record := &a.pets.PetCatalog[i]
			records[record.PetID] = record
		}
	}
	out := make([]nativeStarGap, 0, len(a.catalog.Items))
	for _, item := range a.catalog.Items {
		var id int
		fmt.Sscanf(item.ID, "%d", &id)
		remaining := starStarMaxOnce
		if record, ok := records[id]; ok {
			remaining = record.StarSoulRemaining
		}
		if remaining < 0 {
			remaining = 0
		}
		if remaining > starStarMaxOnce {
			remaining = starStarMaxOnce
		}
		if remaining == 0 {
			continue
		}
		out = append(out, nativeStarGap{item: item, count: starStarMaxOnce - remaining, diff: remaining})
	}
	return out
}

func (a *nativeApp) sortedStarGaps(gaps []nativeStarGap) []nativeStarGap {
	sorted := make([]nativeStarGap, len(gaps))
	copy(sorted, gaps)
	if a.starState.sort == "name" {
		// 旧版用 localeCompare("zh-CN")，这里用中文排序规则对齐拼音顺序。
		coll := collate.New(language.Chinese)
		sort.SliceStable(sorted, func(i, j int) bool {
			return coll.CompareString(sorted[i].item.Name, sorted[j].item.Name) < 0
		})
		return sorted
	}
	sort.SliceStable(sorted, func(i, j int) bool {
		left, right := catalogNumber(sorted[i].item), catalogNumber(sorted[j].item)
		if left == right {
			return sorted[i].item.Name < sorted[j].item.Name
		}
		return left < right
	})
	return sorted
}

// starBuckets 按旧版的三档分组，并遵守「只看差 1 只」的整组过滤。
func (a *nativeApp) starBuckets(gaps []nativeStarGap) []nativeStarBucket {
	buckets := []nativeStarBucket{
		{key: starBucketOne, title: "差 1 只"},
		{key: starBucketMid, title: "差 2–4 只"},
		{key: starBucketNone, title: "差 5 只（还没星结过）"},
	}
	for _, gap := range gaps {
		switch {
		case gap.diff == 1:
			buckets[0].items = append(buckets[0].items, gap)
		case gap.diff >= 2 && gap.diff <= 4:
			buckets[1].items = append(buckets[1].items, gap)
		case gap.diff == 5:
			buckets[2].items = append(buckets[2].items, gap)
		}
	}
	kept := make([]nativeStarBucket, 0, len(buckets))
	for _, bucket := range buckets {
		if len(bucket.items) == 0 {
			continue
		}
		if a.starState.onlyOne && bucket.key != starBucketOne {
			continue
		}
		kept = append(kept, bucket)
	}
	return kept
}

func (a *nativeApp) starPage() {
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.catalog == nil || len(a.catalog.Items) == 0 {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("图鉴数据尚未载入。").Style(s.FontSize(13), s.TextColor(a.pal.muted))
		return
	}
	if a.pets == nil || len(a.pets.PetCatalog) == 0 {
		a.starMissingNotice()
		return
	}

	gaps := a.sortedStarGaps(a.starGaps())
	buckets := a.starBuckets(gaps)
	count, total := 0, 0
	for _, bucket := range buckets {
		count += len(bucket.items)
		for _, gap := range bucket.items {
			total += gap.diff
		}
	}

	ui.Column().Style(s.Width(s.Fill), s.Padding(10, 0, 0, 0), s.Gap(14)).Children(func() {
		a.starHead(count, total)
		if len(buckets) == 0 {
			a.starEmpty()
			return
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			for _, bucket := range buckets {
				a.starGroup(bucket)
			}
		})
	})
}

func (a *nativeApp) starHead(count, total int) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16)).Children(func() {
		ui.Row().Style(s.Grow(1), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(fmt.Sprint(count)).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.ink))
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(" 个物种未满 · 共差 ").Style(s.FontSize(13), s.TextColor(a.pal.muted))
			// TODO(mygo 1.0): .TextColor(a.pal.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(fmt.Sprint(total)).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.ink))
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(" 次星结").Style(s.FontSize(13), s.TextColor(a.pal.muted))
		})

		sortLabel := "图鉴编号"
		if a.starState.sort == "name" {
			sortLabel = "名称"
		}
		before := sortLabel
		// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep sortLabel in a *ui.Signal and pass it
		ui.Select(&sortLabel, []string{"图鉴编号", "名称"}).Style(s.Width(112))
		if sortLabel != before {
			if sortLabel == "名称" {
				a.starState.sort = "name"
			} else {
				a.starState.sort = "number"
			}
		}

		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			a.starCheckbox(&a.starState.onlyOne)
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("只看差 1 只").Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		})
	})
}

// starCheckbox 复刻旧版的 18×18 方框：未勾是半透明描边，勾上是 accent 底加白色对勾。
func (a *nativeApp) starCheckbox(on *bool) {
	value := *on
	b := ui.ButtonBase().Size(18, 18).Style(s.Radius(3), s.Padding(0))
	if value {
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(a.pal.accent).Border(1.5, a.pal.accent)
	} else {
		// TODO(mygo 1.0): .Border is an attribute now: put s.Border(…) in the element's Style, given a signal or a function of the state
		b.Border(1.5, s.RGBA(a.pal.ink.R, a.pal.ink.G, a.pal.ink.B, 0.32))
	}
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		if !value {
			return
		}
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		// 对勾用两根旋转过的短棒拼：短棒走右下，长棒走右上，和旧版的 border 对勾同形。
		bar := func(x, y, w float32, deg float32) {
			p.Transform(ui.Rotation(deg).Around(x, y), func() {
				p.Fill(ui.Rect{X: x - w/2, Y: y - 0.9, W: w, H: 1.8}, a.pal.paper, 0.9)
			})
		}
		bar(cx-2.1, cy+2.4, 4.4, 45)
		bar(cx+1.6, cy-0.2, 7.4, -45)
	})
	// TODO(mygo 1.0): this handler changes *on, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		*on = !value
	})
}

func (a *nativeApp) starGroup(bucket nativeStarBucket) {
	open := a.starState.open[bucket.key]
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
		head := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(40), s.Padding(11, 14), s.Gap(8), s.Align(s.Center), s.Justify(s.Start)).Children(func() {
			ui.Text(bucket.title).Style(s.FontSize(13), s.FontWeight(s.Bold))
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("%d 个物种", len(bucket.items)).Style(s.FontSize(12), s.TextColor(a.pal.muted))
		})
		// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
		if head.Hovered() {
			// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
			head.Background(a.pal.surface)
		}
		// TODO(mygo 1.0): this handler changes a.starState.open[bucket.key], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
		head.OnClick(func() {
			a.starState.open[bucket.key] = !open
		})
		if !open {
			return
		}
		// TODO(mygo 1.0): .Background(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(a.pal.line))
		for i, gap := range bucket.items {
			if i > 0 {
				// TODO(mygo 1.0): .Background(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(a.pal.line))
			}
			a.starRow(gap)
		}
	})
}

func (a *nativeApp) starRow(gap nativeStarGap) {
	item := gap.item
	b := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(48), s.Padding(7, 14), s.Gap(10), s.Align(s.Center)).Children(func() {
		a.image(nativeCatalogArtPath(item), 34, 34, nativeInitial(item.Name))
		ui.Box().Style(s.Width(44), s.NoShrink(true)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(item.Number).Style(s.FontSize(11.5), s.TextColor(a.pal.muted))
		})
		// TODO(mygo 1.0): .Ellipsis(item.Name) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(item.Name).Style(s.FontSize(13.5), s.Grow(1), s.Ellipsis(item.Name))
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("%d/5", gap.count).Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		ui.Box().Style(s.Width(46), s.NoShrink(true), s.Align(s.End)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Textf("差 %d", gap.diff).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
		})
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(a.pal.surface)
	}
	// TODO(mygo 1.0): this handler changes a.starState.detail, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		a.starState.detail = item.ID
	})
}

func (a *nativeApp) starEmpty() {
	text := "所有物种都已星结满 5 次。"
	if a.starState.onlyOne {
		text = "没有只差 1 只的物种。"
	}
	ui.Box().Style(s.Width(s.Fill), s.Padding(40, 16), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(13.5), s.TextColor(a.pal.muted))
	})
}

// starMissingNotice 是「有图鉴、但数据文件里没有 pet_catalog」时的落空提示。
func (a *nativeApp) starMissingNotice() {
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Width(s.Fill), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Padding(28, 22), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Text("还没有星结记录").Style(s.FontSize(14), s.FontWeight(s.Bold))
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("导入含图鉴记录的数据文件后，这里会按物种列出还差几只。").Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
			a.petToolButton("重新读取", 80, false, func() { a.loadLocalData() })
		})
	})
}

// starDetailModal 复用图鉴详情的内容，点行后以弹层展示该物种。
func (a *nativeApp) starDetailModal() {
	if a.starState.detail == "" {
		return
	}
	item := a.catalogItemByID(a.starState.detail)
	if item == nil {
		a.starState.detail = ""
		return
	}
	open := true
	// TODO(mygo 1.0): ui.DialogBase takes a signal in 1.0, not a pointer: keep open in a *ui.Signal and pass it
	ui.DialogBase(&open, func(backdrop, panel ui.Element) {
		backdrop.Background(s.RGBA(0, 0, 0, 0.42))
		panel.Width(440).Height(600).Background(a.pal.paper).Radius(18).Clip().
			AlignItems(s.Stretch).Children(func() {
			// 旧版详情弹窗是「编号 + 关闭」的工具条压在图鉴正文上方。
			ui.Row().Style(s.Width(s.Fill), s.Height(49), s.Padding(0, 18, 0, 12), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("#"+item.Number).Style(s.FontSize(12), s.TextColor(a.pal.muted))
				ui.Box().Style(s.Grow(1))
				close := ui.ButtonBase().Size(28, 28).Style(s.Radius(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text("×").Style(s.FontSize(18), s.TextColor(a.pal.muted))
				})
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if close.Hovered() {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					close.Background(a.pal.hover)
				}
				// TODO(mygo 1.0): this handler changes open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				close.OnClick(func() {
					open = false
				})
			})
			// TODO(mygo 1.0): .Background(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(a.pal.line))
			ui.Column().Style(s.Grow(1), s.Padding(20, 20, 20, 20), s.Gap(10)).Children(func() {
				a.catalogDetailContent(item)
			})
		})
	})
	if !open {
		a.starState.detail = ""
	}
}
