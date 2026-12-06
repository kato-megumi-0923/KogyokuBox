package main

import (
	"fmt"
	"sort"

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

func (a *nativeApp) starPage(c *ui.Context) {
	if a.catalog == nil || len(a.catalog.Items) == 0 {
		ui.Text(c, "图鉴数据尚未载入。").FontSize(13).TextColor(a.pal.muted)
		return
	}
	if a.pets == nil || len(a.pets.PetCatalog) == 0 {
		a.starMissingNotice(c)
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

	ui.Column(c).FillWidth().Padding(10, 0, 0, 0).Gap(14).Children(func() {
		a.starHead(c, count, total)
		if len(buckets) == 0 {
			a.starEmpty(c)
			return
		}
		ui.Scroll(c).Grow(1).Children(func() {
			ui.Column(c).FillWidth().Gap(10).Children(func() {
				for _, bucket := range buckets {
					a.starGroup(c, bucket)
				}
			})
		})
	})
}

func (a *nativeApp) starHead(c *ui.Context, count, total int) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(16).Children(func() {
		ui.Row(c).Grow(1).AlignItems(ui.Center).Children(func() {
			ui.Text(c, fmt.Sprint(count)).FontSize(13).Bold().TextColor(a.pal.ink)
			ui.Text(c, " 个物种未满 · 共差 ").FontSize(13).TextColor(a.pal.muted)
			ui.Text(c, fmt.Sprint(total)).FontSize(13).Bold().TextColor(a.pal.ink)
			ui.Text(c, " 次星结").FontSize(13).TextColor(a.pal.muted)
		})

		sortLabel := "图鉴编号"
		if a.starState.sort == "name" {
			sortLabel = "名称"
		}
		before := sortLabel
		ui.Select(c, &sortLabel, []string{"图鉴编号", "名称"}).Width(112)
		if sortLabel != before {
			if sortLabel == "名称" {
				a.starState.sort = "name"
			} else {
				a.starState.sort = "number"
			}
		}

		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			a.starCheckbox(c, &a.starState.onlyOne)
			ui.Text(c, "只看差 1 只").FontSize(12.5).TextColor(a.pal.muted)
		})
	})
}

// starCheckbox 复刻旧版的 18×18 方框：未勾是半透明描边，勾上是 accent 底加白色对勾。
func (a *nativeApp) starCheckbox(c *ui.Context, on *bool) {
	value := *on
	b := ui.ButtonBase(c).Size(18, 18).Radius(3).Padding(0)
	if value {
		b.Background(a.pal.accent).Border(1.5, a.pal.accent)
	} else {
		b.Border(1.5, ui.RGBA(a.pal.ink.R, a.pal.ink.G, a.pal.ink.B, 0.32))
	}
	b.Draw(func(p *ui.Painter, r ui.Rect) {
		if !value {
			return
		}
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		// 对勾用两根旋转过的短棒拼：短棒走右下，长棒走右上，和旧版的 border 对勾同形。
		bar := func(x, y, w float32, deg float32) {
			p.Transform(ui.Rotation(deg), x, y, func() {
				p.Fill(ui.Rect{X: x - w/2, Y: y - 0.9, W: w, H: 1.8}, a.pal.paper, 0.9)
			})
		}
		bar(cx-2.1, cy+2.4, 4.4, 45)
		bar(cx+1.6, cy-0.2, 7.4, -45)
	})
	if b.Clicked() {
		*on = !value
	}
}

func (a *nativeApp) starGroup(c *ui.Context, bucket nativeStarBucket) {
	open := a.starState.open[bucket.key]
	ui.Column(c).FillWidth().Background(a.pal.paper).Border(1, a.pal.line).Radius(14).Clip().Children(func() {
		head := ui.ButtonBase(c).FillWidth().Height(40).Padding(11, 14).Gap(8).
			AlignItems(ui.Center).Justify(ui.Start).Children(func() {
			ui.Text(c, bucket.title).FontSize(13).Bold()
			ui.Text(c, fmt.Sprintf("%d 个物种", len(bucket.items))).FontSize(12).TextColor(a.pal.muted)
		})
		if head.Hovered() {
			head.Background(a.pal.surface)
		}
		if head.Clicked() {
			a.starState.open[bucket.key] = !open
		}
		if !open {
			return
		}
		ui.Box(c).FillWidth().Height(1).Background(a.pal.line)
		for i, gap := range bucket.items {
			if i > 0 {
				ui.Box(c).FillWidth().Height(1).Background(a.pal.line)
			}
			a.starRow(c, gap)
		}
	})
}

func (a *nativeApp) starRow(c *ui.Context, gap nativeStarGap) {
	item := gap.item
	b := ui.ButtonBase(c).FillWidth().Height(48).Padding(7, 14).Gap(10).AlignItems(ui.Center).Children(func() {
		a.image(c, nativeCatalogArtPath(item), 34, 34, nativeInitial(item.Name))
		ui.Box(c).Width(44).Shrink(0).Children(func() {
			ui.Text(c, item.Number).FontSize(11.5).TextColor(a.pal.muted)
		})
		ui.Text(c, item.Name).FontSize(13.5).Grow(1).Ellipsis(item.Name)
		ui.Text(c, fmt.Sprintf("%d/5", gap.count)).FontSize(12.5).TextColor(a.pal.muted)
		ui.Box(c).Width(46).Shrink(0).AlignItems(ui.End).Children(func() {
			ui.Text(c, fmt.Sprintf("差 %d", gap.diff)).FontSize(12).Bold().TextColor(a.pal.accent)
		})
	})
	if b.Hovered() {
		b.Background(a.pal.surface)
	}
	if b.Clicked() {
		a.starState.detail = item.ID
	}
}

func (a *nativeApp) starEmpty(c *ui.Context) {
	text := "所有物种都已星结满 5 次。"
	if a.starState.onlyOne {
		text = "没有只差 1 只的物种。"
	}
	ui.Box(c).FillWidth().Padding(40, 16).Center().Children(func() {
		ui.Text(c, text).FontSize(13.5).TextColor(a.pal.muted)
	})
}

// starMissingNotice 是「有图鉴、但数据文件里没有 pet_catalog」时的落空提示。
func (a *nativeApp) starMissingNotice(c *ui.Context) {
	ui.Box(c).FillWidth().Background(a.pal.paper).Border(1, a.pal.line).Radius(14).
		Padding(28, 22).AlignItems(ui.Center).Children(func() {
		ui.Column(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, "还没有星结记录").FontSize(14).Bold()
			ui.Text(c, "导入含图鉴记录的数据文件后，这里会按物种列出还差几只。").FontSize(12.5).TextColor(a.pal.muted)
			a.petToolButton(c, "重新读取", 80, false, func() { a.loadLocalData() })
		})
	})
}

// starDetailModal 复用图鉴详情的内容，点行后以弹层展示该物种。
func (a *nativeApp) starDetailModal(c *ui.Context) {
	if a.starState.detail == "" {
		return
	}
	item := a.catalogItemByID(a.starState.detail)
	if item == nil {
		a.starState.detail = ""
		return
	}
	open := true
	ui.DialogBase(c, &open, func(backdrop, panel ui.Element) {
		backdrop.Background(ui.RGBA(0, 0, 0, 0.42))
		panel.Width(440).Height(600).Background(a.pal.paper).Radius(18).Clip().
			AlignItems(ui.Stretch).Children(func() {
			// 旧版详情弹窗是「编号 + 关闭」的工具条压在图鉴正文上方。
			ui.Row(c).FillWidth().Height(49).Padding(0, 18, 0, 12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "#"+item.Number).FontSize(12).TextColor(a.pal.muted)
				ui.Box(c).Grow(1)
				close := ui.ButtonBase(c).Size(28, 28).Radius(8).Center().Children(func() {
					ui.Text(c, "×").FontSize(18).TextColor(a.pal.muted)
				})
				if close.Hovered() {
					close.Background(a.pal.hover)
				}
				if close.Clicked() {
					open = false
				}
			})
			ui.Box(c).FillWidth().Height(1).Background(a.pal.line)
			ui.Column(c).Grow(1).Padding(20, 20, 20, 20).Gap(10).Children(func() {
				a.catalogDetailContent(c, item)
			})
		})
	})
	if !open {
		a.starState.detail = ""
	}
}
