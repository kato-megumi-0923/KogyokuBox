package app

import (
	"fmt"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var nativeStorageGroupOrder = []string{"食材", "半成品", "矿产", "星结", "种子", "其他"}

const (
	storageCardMin    = 180
	storageCardGap    = 10
	storageDetailGap  = 14
	storageDetailMin  = 320
	storageDetailMax  = 380
	storagePagePad    = 36
	storageCardHeight = 96
)

func (a *nativeApp) filteredStorageRows() []nativeStorageRow {
	query := strings.TrimSpace(a.storage.query)
	out := make([]nativeStorageRow, 0, len(a.storageRows))
	for _, row := range a.storageRows {
		if a.storage.group != "" && a.storage.group != "all" && row.Group != a.storage.group {
			continue
		}
		if query != "" && !strings.Contains(row.Item.Name, query) {
			continue
		}
		out = append(out, row)
	}
	return out
}

func (a *nativeApp) storagePage() {
	c := ui.Current()
	rows := a.filteredStorageRows()
	if a.storage.selected != "" {
		visible := false
		for i := range rows {
			if rows[i].Item.Name == a.storage.selected {
				visible = true
				break
			}
		}
		if !visible {
			a.storage.selected = ""
			a.storage.detailOpen.Set(false)
		}
	}

	width := c.Size().Get().Width
	detailMaxHeight := a.detailPanelMaxHeight()
	avail := width - storagePagePad*2
	detailWidth := width * 0.30
	if detailWidth < storageDetailMin {
		detailWidth = storageDetailMin
	}
	if detailWidth > storageDetailMax {
		detailWidth = storageDetailMax
	}
	stacked := width <= 900
	leftWidth := avail
	if a.storage.detailOpen.Get() && !stacked {
		leftWidth = avail - detailWidth - storageDetailGap
	}
	columns := int((leftWidth + storageCardGap) / (storageCardMin + storageCardGap))
	if columns < 1 {
		columns = 1
	}
	cardWidth := (leftWidth - float32(columns-1)*storageCardGap) / float32(columns)

	ui.ScrollView().TrackScroll(a.scrollState("page:storage")).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(14, storagePagePad, 48, storagePagePad), s.Gap(16)).Children(func() {
			a.storageSummary()
			a.storageToolbar()
			listBody := func() {
				switch {
				case a.inventory == nil:
					a.storageEmptyNotice(a.storageEmptyMessage())
				case len(rows) == 0:
					a.storageEmptyNotice("没有匹配的物品。")
				case a.storage.mode == 1:
					a.storageTable(rows, leftWidth)
				default:
					a.storageGrid(rows, columns, cardWidth)
				}
			}
			if stacked {
				ui.Column().Style(s.Width(s.Fill), s.Gap(storageDetailGap)).Children(func() {
					listBody()
					if a.storage.detailOpen.Get() {
						a.storageDetail(rows, leftWidth, detailMaxHeight, true)
					}
				})
			} else {
				ui.Row().Style(s.Width(s.Fill), s.Gap(storageDetailGap), s.Align(s.Start)).Children(func() {
					ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(listBody)
					if a.storage.detailOpen.Get() {
						a.storageDetail(rows, detailWidth, detailMaxHeight, false)
					}
				})
			}
		})
	})
}

// storageSummary 是旧版那条概览横条：数值 + 标签，中间竖线分隔。
func (a *nativeApp) storageSummary() {
	total := 0.0
	star := 0.0
	for _, row := range a.storageRows {
		total += row.Count
		if row.Group == "星结" && strings.Contains(row.Item.Name, "星结卡") {
			star += row.Count
		}
	}
	top := ""
	counts := map[string]float64{}
	for _, row := range a.storageRows {
		counts[row.Group] += row.Count
	}
	groups := []string{}
	for _, group := range nativeStorageGroupOrder {
		if _, ok := counts[group]; ok {
			groups = append(groups, group)
		}
	}
	sort.SliceStable(groups, func(i, j int) bool { return counts[groups[i]] > counts[groups[j]] })
	if len(groups) > 0 {
		top = groups[0]
	}

	kinds := "—"
	totalText := "—"
	topText := "—"
	starText := "—"
	if a.inventory != nil {
		kinds = a.fmtCount(float64(len(a.storageRows)))
		totalText = a.fmtCount(total)
		topText = fallback(top, "—")
		starText = a.fmtCount(star)
	}

	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(16), s.Padding(8, 14), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(12), s.Background(a.pal.paper), s.Overflow(s.Clip)).Children(func() {
		a.storageStat(kinds, "种物品")
		a.storageStat(totalText, "总件数")
		a.storageStat(topText, "最多用途")
		a.storageStat(starText, "星结卡")
		ui.Text("按件数 · 含种子仓").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true), s.Ellipsis("按件数 · 含种子仓"), s.Grow(1))
	})
}

func (a *nativeApp) storageStat(value, label string) {
	ui.Row().Style(s.Align(s.Baseline), s.Gap(6)).Children(func() {
		ui.Text(value).Style(s.FontSize(15), s.FontWeight(s.Bold))
		ui.Text(label).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
	})
	ui.Box().Style(s.Width(1), s.Height(16), s.Background(a.pal.line))
}

func (a *nativeApp) storageToolbar() {
	drag := ui.NewSignal(ui.Point{})
	scroll := ui.NewScrollState()
	var scroller ui.Element
	opts := ui.DraggableOptions{
		Axis:      s.Horizontal,
		Animation: ui.Snappy,
		OnDragEnd: func(velocity ui.Point) {
			offset := drag.Peek().X
			max := scroll.MaxX()
			base := scroll.X() - offset
			if base < 0 {
				base = 0
			}
			if base > max {
				base = max
			}
			target := base
			if velocity.X < -20 || velocity.X > 20 {
				target = ui.Project(base, -velocity.X)
			}
			if target < 0 {
				target = 0
			}
			if target > max {
				target = max
			}
			drag.Set(ui.Point{})
			scroller.ScrollTo(target, 0, ui.Snappy)
		},
	}
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(6)).Children(func() {
			a.storageChip("全部 "+a.fmtCount(a.totalStorageCount()), a.storage.group == "" || a.storage.group == "all", func() {
				a.storage.group = "all"
				a.invalidate()
			})
			ui.ScrollView().Ref(&scroller).TrackScroll(scroll).Scrollbars(false).
				Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Grow(1), s.MinWidth(0), s.Height(32)).
				Mask(ui.Mask{Image: craftFacilityFade}).Children(func() {
				ui.Row().Style(s.Gap(6)).Children(func() {
					for _, group := range nativeStorageGroupOrder {
						count, ok := a.storageGroups[group]
						if !ok {
							continue
						}
						g := group
						chip := a.storageChip(group+" "+a.fmtCount(count), a.storage.group == g, func() {
							a.storage.group = g
							a.invalidate()
						})
						chip.Draggable(drag, opts)
					}
				})
			})
		})
		a.searchBox("搜索库存物品", &a.storage.query)
		a.storageSegmented()
	})
}

// storageChip 复刻家园页的胶囊 chip：纸白底、细边、选中 accent-soft。
func (a *nativeApp) storageChip(label string, selected bool, action func()) ui.Element {
	background := a.pal.paper
	border := a.pal.line
	color := a.pal.muted
	bold := false
	if selected {
		background = s.RGBA(0, 0, 0, 0)
		border = s.RGBA(0, 0, 0, 0)
		color = a.pal.accent
		bold = true
	}
	b := motionButton().Style(s.Padding(5, 11), s.Radius(999), s.Background(background), s.BorderWidth(1), s.BorderColor(border), s.Position(s.Relative))
	if !selected {
		// 和加工设施一致：悬浮用中性色，accent 只表示选中。
		b = b.Style(s.Hover(s.Background(a.pal.surface), s.BorderColor(a.pal.muted)))
	}
	b = b.Group().Children(func() {
		if selected {
			a.selectionPill("storage-group", 999, a.pal.accentSoft, selectionPillMotion,
				s.BorderWidth(1), s.BorderColor(a.pal.accent),
				s.GroupHover(s.Background(mixColor(a.pal.accent, a.pal.accentSoft, 0.10))))
		}
		attrs := []s.Attr{s.FontSize(12.5), s.TextColor(color), s.NoWrap(true)}
		if bold {
			attrs = append(attrs, s.FontWeight(s.Bold))
		}
		ui.Text(label).Style(attrs...)
	})
	b.OnClick(func() {
		action()
	})
	return b
}

func (a *nativeApp) storageSegmented() {
	a.homeSegmentedPick(&a.storage.mode, []string{"卡片", "列表"}, func(index, _ int) {
		a.storage.mode = index
		modeName := "cards"
		if index == 1 {
			modeName = "list"
		}
		if a.settings.StorageView != modeName {
			a.settings.StorageView = modeName
			_ = (SettingsService{}).Save(a.settings)
		}
		a.invalidate()
	})
}

// homeSegmented 是加工 / 仓库共用的「卡片 / 列表」分段控件。
func (a *nativeApp) homeSegmented(mode *int, labels []string) {
	a.homeSegmentedPick(mode, labels, nil)
}

// homeSegmentedPick 是分段控件的共用实现；给了 onPick 时由调用方接管
// 选中后的重建或面板转场，没给时保持原来的整页 invalidate。
func (a *nativeApp) homeSegmentedPick(mode *int, labels []string, onPick func(index, old int)) {
	group := fmt.Sprintf("home-seg:%d:%s", a.page.Peek(), strings.Join(labels, "|"))
	ui.Row().Style(s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(12), s.Padding(3), s.Gap(2), s.Align(s.Center), s.AlignSelf(s.Start)).Children(func() {
		for i, label := range labels {
			index := i
			selected := *mode == index
			textColor := a.pal.muted
			background := s.Transparent
			if selected {
				textColor = a.pal.accent
				background = s.RGBA(0, 0, 0, 0)
			}
			bAttrs := []s.Attr{s.Padding(7, 14), s.Radius(9), s.Background(background), s.Position(s.Relative)}
			if !selected {
				bAttrs = append(bAttrs, s.Hover(s.Background(a.pal.surface), s.TextColor(a.pal.ink)))
			}
			b := motionButton().Style(bAttrs...).Children(func() {
				if selected {
					a.selectionPill(group, 9, a.pal.accentSoft, selectionPillMotion, s.Shadow(pillIndicatorShadow))
				}
				attrs := []s.Attr{s.Position(s.Relative), s.ZIndex(1), s.FontSize(13), s.TextColor(textColor), s.NoWrap(true)}
				if selected {
					attrs = append(attrs, s.FontWeight(s.Bold))
				}
				ui.Text(label).Style(attrs...)
			})
			b.OnClick(func() {
				old := *mode
				*mode = index
				if onPick != nil {
					onPick(index, old)
					return
				}
				a.invalidate()
			})
		}
	})
}

func (a *nativeApp) totalStorageCount() float64 {
	total := 0.0
	for _, row := range a.storageRows {
		total += row.Count
	}
	return total
}

func (a *nativeApp) storageEmptyMessage() string {
	if a.inventoryErr != nil && strings.TrimSpace(a.inventoryErr.Error()) != "" {
		return a.inventoryErr.Error()
	}
	return "还没有读到库存存档。"
}

func (a *nativeApp) storageEmptyNotice(message string) {
	ui.Column().Style(s.Width(s.Fill), s.Padding(24, 0), s.Gap(6)).Children(func() {
		ui.Text("—").Style(s.FontSize(24), s.TextColor(a.pal.muted))
		ui.Text(message).Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
	})
}

func (a *nativeApp) storageGrid(rows []nativeStorageRow, columns int, cardWidth float32) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(storageCardGap)).Children(func() {
		for start := 0; start < len(rows); start += columns {
			begin := start
			ui.Row().Style(s.Width(s.Fill), s.Gap(storageCardGap)).Children(func() {
				for i := begin; i < begin+columns && i < len(rows); i++ {
					a.storageCard(&rows[i], cardWidth)
				}
			})
		}
	})
}

func (a *nativeApp) storageCard(row *nativeStorageRow, width float32) {
	selected := a.storage.selected == row.Item.Name
	border := a.pal.line
	background := a.pal.paper
	if selected {
		border = a.pal.accent
		background = a.pal.accentSoft
	}
	cardAttrs := []s.Attr{
		ui.Animate(cardHoverMotion),
		s.Width(width), s.Height(storageCardHeight), s.Radius(12), s.Background(background),
		s.BorderWidth(1), s.BorderColor(border), s.Padding(12),
		s.Align(s.Stretch), s.Justify(s.Start),
		s.Pressed(s.Scale(0.985)),
	}
	if selected {
		cardAttrs = append(cardAttrs, s.Translate(0, -1), s.Shadow(s.BoxShadow{Y: 4, Blur: 14, Color: s.RGBA(189, 53, 75, 0.14)}))
	} else {
		cardAttrs = append(cardAttrs, s.Hover(s.BorderColor(mixColor(a.pal.muted, a.pal.line, 0.35)), s.Shadow(s.BoxShadow{Y: 4, Blur: 14, Color: s.RGBA(22, 22, 31, 0.08)})))
	}
	b := ui.ButtonBase().Style(cardAttrs...).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				a.image(a.storageIcon(row), 38, 38, nativeInitial(row.Item.Name))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
					ui.Text(row.Item.Name).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.Ellipsis(row.Item.Name))
					ui.Text(row.Group+seedSuffix(row.FromSeed)).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.Ellipsis(row.Group+seedSuffix(row.FromSeed)))
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(a.fmtCount(row.Count)+" 件").Style(s.FontSize(12), s.FontWeight(s.Bold), s.NoWrap(true))
				ui.Box().Style(s.Grow(1))
				shortUsage := a.storageCardUsage(row)
				usageEl := ui.Text(storageEllipsis(shortUsage, width-106, 11)).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.NoWrap(true))
				if row.Usage != "" && row.Usage != "—" {
					usageEl.Tooltip(row.Usage)
				}
			})
		})
	})
	b.OnClick(func() {
		changed := a.storage.selected != row.Item.Name || !a.storage.detailOpen.Get()
		a.storage.selected = row.Item.Name
		a.storage.detailOpen.Set(true)
		if changed {
			a.playPanelEnter()
		}
		a.invalidate()
	})
	if a.storage.revealName == row.Item.Name {
		a.storage.revealName = ""
		b.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, Animation: &ui.Smooth})
	}
}

// storageTable 是「列表」视图：物品 / 用途分组 / 数量 / 能用来做什么。
func (a *nativeApp) storageTable(rows []nativeStorageRow, width float32) {
	nameWidth := width * 0.36
	groupWidth := width * 0.14
	countWidth := width * 0.12
	usageWidth := width - nameWidth - groupWidth - countWidth

	ui.Column().Style(s.Width(s.Fill), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Overflow(s.Clip)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(41), s.Position(s.Sticky), s.Top(0), s.ZIndex(1), s.Background(a.pal.paper), s.Padding(0), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			a.storageHeaderCell("物品", nameWidth, false)
			a.storageHeaderCell("用途分组", groupWidth, false)
			a.storageHeaderCell("数量", countWidth, true)
			a.storageHeaderCell("能用来做什么", usageWidth, false)
		})
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			for i := range rows {
				a.storageTableRow(&rows[i], nameWidth, groupWidth, countWidth, usageWidth, i == len(rows)-1)
			}
		})
	})
}

func (a *nativeApp) storageHeaderCell(label string, width float32, right bool) {
	ui.Box().Style(s.Width(width), s.Padding(0, 14)).Children(func() {
		attrs := []s.Attr{s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.muted), s.NoWrap(true)}
		if right {
			attrs = append(attrs, s.TextAlign(s.End))
		}
		ui.Text(label).Style(attrs...)
	})
}

func (a *nativeApp) storageTableRow(row *nativeStorageRow, nameWidth, groupWidth, countWidth, usageWidth float32, last bool) {
	selected := a.storage.selected == row.Item.Name
	background := a.pal.paper
	if selected {
		background = mixColor(a.pal.accentSoft, a.pal.paper, 0.7)
	}
	rowAttrs := []s.Attr{s.Width(s.Fill), s.Padding(0), s.Background(background), s.BorderColor(a.pal.line), s.Align(s.Stretch), s.Justify(s.Start), s.BorderWidth(0, 0, borderBottom(last), 0)}
	if !selected {
		rowAttrs = append(rowAttrs, s.Hover(s.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.55))))
	}
	b := ui.ButtonBase().Style(rowAttrs...).Children(func() {
		ui.Box().Style(s.Width(nameWidth), s.Padding(11, 14), s.Overflow(s.Clip)).Children(func() {
			ui.Row().Style(s.Gap(9), s.Align(s.Center)).Children(func() {
				a.image(a.storageIcon(row), 26, 26, nativeInitial(row.Item.Name))
				ui.Column().Style(s.MinWidth(0), s.Gap(2)).Children(func() {
					titleColor := a.pal.ink
					if selected {
						titleColor = a.pal.accent
					}
					ui.Text(row.Item.Name).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(titleColor), s.Ellipsis(row.Item.Name))
					ui.Text(map[bool]string{true: "种子仓", false: "背包"}[row.FromSeed]).Style(s.FontSize(11), s.TextColor(a.pal.muted))
				})
			})
		})
		ui.Box().Style(s.Width(groupWidth), s.Padding(11, 14)).Children(func() {
			ui.Text(row.Group+seedSuffix(row.FromSeed)).Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.NoWrap(true))
		})
		ui.Box().Style(s.Width(countWidth), s.Padding(11, 14)).Children(func() {
			ui.Text(a.fmtCount(row.Count)).Style(s.FontSize(13), s.TextAlign(s.End))
		})
		ui.Box().Style(s.Width(usageWidth), s.Padding(11, 14), s.Overflow(s.Clip)).Children(func() {
			text := storageEllipsis(fallback(row.Usage, "—"), usageWidth-28, 12.5)
			ui.Text(text).Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.NoWrap(true))
		})
	})
	b.OnClick(func() {
		changed := a.storage.selected != row.Item.Name || !a.storage.detailOpen.Get()
		a.storage.selected = row.Item.Name
		a.storage.detailOpen.Set(true)
		if changed {
			a.playPanelEnter()
		}
		a.invalidate()
	})
	if a.storage.revealName == row.Item.Name {
		a.storage.revealName = ""
		b.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, Animation: &ui.Smooth})
	}
}

func (a *nativeApp) storageDetail(rows []nativeStorageRow, width, maxHeight float32, stacked bool) {
	ui.Shortcut(0, ui.KeyEscape, func() {
		if a.page.Peek() == nativePageStorage && a.storage.detailOpen.Peek() && !a.settingsOpen.Peek() {
			a.storage.selected = ""
			a.storage.detailOpen.Set(false)
			a.invalidate()
		}
	})
	var row *nativeStorageRow
	for i := range rows {
		if rows[i].Item.Name == a.storage.selected {
			row = &rows[i]
			break
		}
	}
	detailKey := "storage-detail:empty"
	if row != nil {
		detailKey = "storage-detail:" + row.Item.Name
	}
	panelAttrs := []s.Attr{
		s.Width(width),
		s.Background(a.pal.paper),
		s.BorderWidth(1),
		s.BorderColor(a.pal.line),
		s.Radius(16),
		s.Overflow(s.Clip),
		a.panelEnterStyle(),
	}
	if !stacked {
		panelAttrs = append(panelAttrs, s.MaxHeight(maxHeight), s.Position(s.Sticky), s.Top(12))
	}
	ui.Column().Style(panelAttrs...).Label("storage-detail-panel").Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Padding(12, 16), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text("物品详情").Style(s.FontSize(12), s.TextColor(a.pal.muted))
			ui.Box().Style(s.Grow(1))
			a.detailCloseButton(func() {
				a.storage.selected = ""
				a.storage.detailOpen.Set(false)
				a.invalidate()
			})
		})
		if row == nil {
			ui.Column().Style(s.Justify(s.Center), s.Gap(8), s.Padding(24, 16)).Children(func() {
				ui.Text("选择一个物品").Style(s.FontSize(18), s.FontWeight(s.Bold))
				ui.Text("点左侧卡片或列表行，查看库存、说明和直接上下游。").Style(s.FontSize(12), s.TextColor(a.pal.muted))
			})
			return
		}
		body := func() {
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(14, 16, 16, 16), s.Gap(14)).Children(func() {
				a.storageDetailHead(row)
				a.storageDetailStats(row)
				a.storageDetailDesc(row)
				a.storageDetailUsage(row)
				a.storageDetailUpstream(row, rows)
				a.storageDetailDownstream(row, rows)
			})
		}
		if stacked {
			body()
		} else {
			ui.ScrollView().TrackScroll(a.scrollState(detailKey)).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(body)
		}
	})
}

func (a *nativeApp) storageDetailHead(row *nativeStorageRow) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(12)).Children(func() {
		a.image(a.storageIcon(row), 56, 56, nativeInitial(row.Item.Name))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(row.Item.Name).Style(s.FontSize(20), s.FontWeight(s.Bold), s.LineHeight(1.25))
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(4), s.Margin(5, 0, 0, 0)).Children(func() {
				a.storageDetailTag(fallback(row.Group, "其他"), false)
				if row.Item.Rarity > 0 {
					a.storageDetailTag(fmt.Sprintf("%d 星", row.Item.Rarity), false)
				}
				if row.FromSeed {
					a.storageDetailTag("种子仓", true)
				}
			})
		})
	})
}

func (a *nativeApp) storageDetailTag(text string, quiet bool) {
	background := a.pal.surface
	border := s.Transparent
	if quiet {
		background = s.Transparent
		border = a.pal.line
	}
	ui.Text(text).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.NoWrap(true), s.Padding(1, 7), s.Radius(999), s.Background(background), s.BorderWidth(1), s.BorderColor(border))
}

func (a *nativeApp) storageDetailStats(row *nativeStorageRow) {
	have := a.stock[row.Item.Name]
	if have <= 0 {
		have = row.Count
	}
	ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		a.storageDetailStat("拥有", a.fmtCount(have))
		a.storageDetailStat("用途分组", fallback(row.Group, "—"))
		a.storageDetailStat("稀有度", rarityText(row.Item.Rarity))
	})
}

func (a *nativeApp) storageDetailStat(label, value string) {
	ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8, 9), s.Gap(3), s.Background(a.pal.surface), s.Radius(10)).Children(func() {
			ui.Text(label).Style(s.FontSize(10.5), s.TextColor(a.pal.muted), s.NoWrap(true))
			ui.Text(value).Style(s.FontSize(14), s.FontWeight(s.Bold), s.LineHeight(1.35))
		})
	})
}

func (a *nativeApp) storageSection(title, count string) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
		ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold))
		if count != "" {
			ui.Text(count).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.NoWrap(true))
		}
	})
}

func (a *nativeApp) storageSectionBlock(body func()) {
	ui.Column().Style(s.Width(s.Fill), s.BorderColor(a.pal.line), s.Padding(14, 0, 0, 0), s.Gap(8), s.BorderWidth(1, 0, 0, 0)).Children(body)
}

func (a *nativeApp) storageDetailDesc(row *nativeStorageRow) {
	var detail nativeItemDetail
	craft := a.craftByName[row.Item.Name]
	if a.inventory != nil {
		detail = a.inventory.ItemDetails[fmt.Sprint(row.Item.ID)]
		if detail.Desc == "" && detail.SpecialDesc == "" && craft != nil {
			if fallbackDetail, ok := a.inventory.ItemDetails[craft.OutputID]; ok {
				detail = fallbackDetail
			}
		}
	}
	food := a.foodByName(row.Item.Name)
	descText := detail.Desc
	if descText == "" && food != nil && food.Effect != "" {
		descText = food.Effect
	}
	a.storageSectionBlock(func() {
		a.storageSection("说明", "")
		if descText != "" {
			ui.Text(descText).Style(s.FontSize(12.5), s.LineHeight(1.65))
		}
		if detail.SpecialDesc != "" {
			ui.Text(detail.SpecialDesc).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.LineHeight(1.65), s.Padding(0, 0, 0, 9), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 0, 2))
		}
		if food != nil && len(food.Sources) > 0 {
			ui.Text("来源："+strings.Join(food.Sources, " · ")).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.LineHeight(1.65), s.Padding(0, 0, 0, 9), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 0, 2))
		}
		if descText == "" && detail.SpecialDesc == "" && (food == nil || len(food.Sources) == 0) {
			ui.Text("暂无说明。").Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.Padding(7, 0))
		}
	})
}

func (a *nativeApp) storageDetailUsage(row *nativeStorageRow) {
	a.storageSectionBlock(func() {
		a.storageSection("用途", "")
		ui.Text(fallback(row.Usage, "—")).Style(s.FontSize(12.5), s.LineHeight(1.6))
		if row.FromSeed {
			ui.Text("这是种子仓里的种子，可在家园田里播种。").Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		}
	})
}

func (a *nativeApp) storageDetailUpstream(row *nativeStorageRow, rows []nativeStorageRow) {
	materials := []nativeMaterial{}
	craft := a.craftByName[row.Item.Name]
	food := a.foodByName(row.Item.Name)
	if craft != nil {
		materials = craft.Materials
	} else if food != nil && len(food.Recipes) > 0 {
		for _, requirement := range food.Recipes[0].Required {
			materials = append(materials, nativeMaterial{Name: requirement.Name, Quantity: requirement.Quantity})
		}
	}
	count := ""
	if len(materials) > 0 {
		count = fmt.Sprintf("%d 种材料", len(materials))
	}
	a.storageSectionBlock(func() {
		a.storageSection("配方 · 上游", count)
		if len(materials) == 0 {
			message := "基础材料，没有可追溯的加工配方。"
			switch {
			case row.FromSeed:
				message = "种子 · 播种获取。"
			case len(a.cookingUses(row.Item.Name)) > 0:
				message = "基础食材，没有加工配方，可直接用于烹饪。"
			}
			ui.Text(message).Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.Padding(7, 0))
			return
		}
		for i, material := range materials {
			a.storageMaterialRow(material, i == len(materials)-1, rows)
		}
	})
}

func (a *nativeApp) storageMaterialRow(material nativeMaterial, last bool, rows []nativeStorageRow) {
	have := a.stock[material.Name]
	short := have < material.Quantity
	countColor := a.pal.muted
	haveColor := a.pal.ink
	if short {
		countColor = a.pal.accent
		haveColor = a.pal.accent
	}
	inStorage := a.storageRowByName(material.Name) != nil
	craftTarget := a.craftByName[material.Name]
	foodTarget := a.foodByName(material.Name)
	clickable := inStorage || craftTarget != nil || foodTarget != nil
	attrs := []s.Attr{s.Width(s.Fill), s.Padding(7, 4), s.Radius(9), s.Background(s.Transparent), s.BorderColor(a.pal.line), s.Align(s.Center), s.Gap(9), s.BorderWidth(0, 0, borderBottom(last), 0)}
	if clickable {
		attrs = append(attrs, s.Cursor(s.CursorPointer), s.Hover(s.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.58))), ui.Animate(buttonPressMotion), s.Pressed(s.Scale(0.992)))
	} else {
		attrs = append(attrs, s.Cursor(s.CursorDefault))
	}
	container := ui.ButtonBase().Style(attrs...).Children(func() {
		a.image(a.storageImageByName(material.Name), 28, 28, nativeInitial(material.Name))
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
			ui.Text(material.Name).Style(s.FontSize(12.5), s.FontWeight(s.Bold))
			sub := "库存足够"
			if short {
				sub = "缺 " + a.fmtCount(material.Quantity-have)
			}
			ui.Text(sub).Style(s.FontSize(10.5), s.TextColor(map[bool]s.Color{true: a.pal.accent, false: a.pal.muted}[short]))
		})
		ui.Row().Style(s.Align(s.Baseline), s.Gap(2)).Children(func() {
			ui.Text(a.fmtCount(have)).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(haveColor))
			ui.Text(" / "+a.fmtCount(material.Quantity)).Style(s.FontSize(11.5), s.TextColor(countColor))
		})
	})
	if !clickable {
		return
	}
	container.Tooltip("查看 " + material.Name)
	container.OnClick(func() {
		a.goToStorageOrTarget(material.Name, rows)
	})
}

// goToStorageOrTarget 对标 main 的 goToStorageItem：目标在仓库里就留在仓库页选中并滚动，
// 否则依次回退到加工页或烹饪页。
func (a *nativeApp) goToStorageOrTarget(name string, rows []nativeStorageRow) {
	if a.storageRowByName(name) != nil {
		visible := false
		for _, candidate := range rows {
			if candidate.Item.Name == name {
				visible = true
				break
			}
		}
		if !visible {
			a.storage.group = "all"
			a.storage.query = ""
		}
		changed := a.storage.selected != name || !a.storage.detailOpen.Get()
		a.storage.selected = name
		a.storage.revealName = name
		a.storage.detailOpen.Set(true)
		if changed {
			a.playPanelEnter()
		}
		a.invalidate()
		return
	}
	if craftTarget := a.craftByName[name]; craftTarget != nil {
		a.jumpToCraftItem(craftTarget.ID)
		return
	}
	if foodTarget := a.foodByName(name); foodTarget != nil {
		a.openDishByID(foodTarget.ID)
	}
}

type storageCookUse struct {
	Food     nativeFood
	Quantity float64
}

func (a *nativeApp) cookingUses(name string) []storageCookUse {
	if a.homestead == nil {
		return nil
	}
	out := []storageCookUse{}
	seen := map[string]bool{}
	for _, food := range a.homestead.Foods {
		if food.ID == "" || seen[food.ID] {
			continue
		}
		for _, recipe := range food.Recipes {
			for _, requirement := range recipe.Required {
				if requirement.Name != name {
					continue
				}
				seen[food.ID] = true
				out = append(out, storageCookUse{Food: food, Quantity: requirement.Quantity})
				break
			}
			if seen[food.ID] {
				break
			}
		}
	}
	return out
}

func (a *nativeApp) storageDetailDownstream(row *nativeStorageRow, rows []nativeStorageRow) {
	uses := a.craftUses(row.Item.Name)
	cookUses := a.cookingUses(row.Item.Name)
	count := ""
	if len(uses)+len(cookUses) > 0 {
		count = fmt.Sprintf("%d 条配方", len(uses)+len(cookUses))
	}
	a.storageSectionBlock(func() {
		a.storageSection("用于 · 下游", count)
		if len(uses)+len(cookUses) == 0 {
			ui.Text("没有直接下游，可能是成品或收藏品。").Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.Padding(7, 0))
			return
		}
		for i, use := range uses {
			quantity := 0.0
			for _, material := range use.Materials {
				if material.Name == row.Item.Name {
					quantity = material.Quantity
					break
				}
			}
			craftUse := use
			last := i == len(uses)-1 && len(cookUses) == 0
			b := ui.ButtonBase().Style(s.Width(s.Fill), s.Padding(7, 4), s.Radius(9), s.Background(s.Transparent), s.BorderColor(a.pal.line), s.Align(s.Center), s.Gap(9), s.BorderWidth(0, 0, borderBottom(last), 0), s.Cursor(s.CursorPointer), s.Hover(s.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.58))), ui.Animate(buttonPressMotion), s.Pressed(s.Scale(0.992))).Tooltip("查看 " + craftUse.Name).Children(func() {
				a.image(nativeDataImagePath(craftUse.Image), 28, 28, nativeInitial(craftUse.Name))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(craftUse.Name).Style(s.FontSize(12.5), s.FontWeight(s.Bold))
					ui.Text(fallback(nativeJoin(craftUse.Facilities, " · "), "加工")).Style(s.FontSize(10.5), s.TextColor(a.pal.muted))
				})
				ui.Text("×"+a.fmtCount(quantity)).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.NoWrap(true))
				ui.Text("加工").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Width(34), s.TextAlign(s.End))
			})
			b.OnClick(func() {
				a.goToStorageOrTarget(craftUse.Name, rows)
			})
		}
		for i, use := range cookUses {
			cook := use
			last := i == len(cookUses)-1
			cookSub := nativeJoin([]string{"烹饪", cook.Food.Category}, " · ")
			c := ui.ButtonBase().Style(s.Width(s.Fill), s.Padding(7, 4), s.Radius(9), s.Background(s.Transparent), s.BorderColor(a.pal.line), s.Align(s.Center), s.Gap(9), s.BorderWidth(0, 0, borderBottom(last), 0), s.Cursor(s.CursorPointer), s.Hover(s.Background(mixColor(a.pal.accentSoft, a.pal.paper, 0.58))), ui.Animate(buttonPressMotion), s.Pressed(s.Scale(0.992))).Tooltip("在烹饪页查看 " + cook.Food.Name).Children(func() {
				a.image(nativeDataImagePath(cook.Food.Image), 28, 28, nativeInitial(cook.Food.Name))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
					ui.Text(cook.Food.Name).Style(s.FontSize(12.5), s.FontWeight(s.Bold))
					ui.Text(cookSub).Style(s.FontSize(10.5), s.TextColor(a.pal.muted))
				})
				ui.Text("×"+a.fmtCount(cook.Quantity)).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.NoWrap(true))
				ui.Text("料理").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.NoWrap(true), s.Padding(2, 7), s.Radius(999), s.Background(a.pal.surface))
			})
			c.OnClick(func() {
				a.openDishByID(cook.Food.ID)
			})
		}
	})
}

func (a *nativeApp) storageRowByName(name string) *nativeStorageRow {
	for i := range a.storageRows {
		if a.storageRows[i].Item.Name == name {
			return &a.storageRows[i]
		}
	}
	return nil
}

func (a *nativeApp) foodByName(name string) *nativeFood {
	if a.homestead == nil {
		return nil
	}
	for i := range a.homestead.Foods {
		if a.homestead.Foods[i].Name == name {
			return &a.homestead.Foods[i]
		}
	}
	return nil
}

// storageImageByName 给上下游行找图标：库存详情 → 加工产物图 → 料理图。
func (a *nativeApp) storageImageByName(name string) string {
	if row := a.storageRowByName(name); row != nil {
		if image := a.storageIcon(row); image != "" {
			return image
		}
	}
	if recipe := a.craftByName[name]; recipe != nil {
		if path := nativeDataImagePath(recipe.Image); path != "" {
			return path
		}
	}
	if food := a.foodByName(name); food != nil {
		if path := nativeDataImagePath(food.Image); path != "" {
			return path
		}
	}
	return ""
}

func (a *nativeApp) storageIcon(row *nativeStorageRow) string {
	if a.inventory != nil {
		if detail, ok := a.inventory.ItemDetails[fmt.Sprint(row.Item.ID)]; ok {
			if path := nativeItemIconPath(detail.Icon); path != "" {
				return path
			}
		}
	}
	if recipe := a.craftByName[row.Item.Name]; recipe != nil {
		if path := nativeDataImagePath(recipe.Image); path != "" {
			return path
		}
	}
	if food := a.foodByName(row.Item.Name); food != nil {
		if path := nativeDataImagePath(food.Image); path != "" {
			return path
		}
	}
	return ""
}

// jumpToCraftItem 从仓库详情跳到加工页的同名产物，先把会把它藏起来的筛选清掉。
func (a *nativeApp) jumpToCraftItem(id string) {
	item := a.craftByID(id)
	if item == nil {
		return
	}
	visible := false
	for _, candidate := range a.filteredCraftItems() {
		if candidate.ID == id {
			visible = true
			break
		}
	}
	if !visible {
		a.craft.query = ""
		a.craft.facility = "all"
		a.craft.tier = "全部"
	}
	a.craft.selected = id
	a.craft.revealID = id
	a.craft.detailOpen.Set(true)
	a.setPage(nativePageCraft)
}

func (a *nativeApp) craftByID(id string) *nativeCraftItem {
	if a.crafting == nil {
		return nil
	}
	for i := range a.crafting.Items {
		if a.crafting.Items[i].ID == id {
			return &a.crafting.Items[i]
		}
	}
	return nil
}

// storageEllipsis 按可用宽度裁到最后一个完整字符，补省略号。
func storageEllipsis(text string, maxWidth, fontSize float32) string {
	if maxWidth <= 0 {
		return text
	}
	runes := []rune(text)
	used := float32(0)
	cut := len(runes)
	for i, r := range runes {
		width := fontSize
		if r < 128 {
			width = fontSize * 0.58
		}
		if used+width > maxWidth {
			cut = i
			break
		}
		used += width
	}
	if cut >= len(runes) {
		return text
	}
	if cut > 0 {
		cut--
	}
	return string(runes[:cut]) + "…"
}

func seedSuffix(fromSeed bool) string {
	if fromSeed {
		return " · 种子仓"
	}
	return ""
}

func rarityText(rarity int) string {
	if rarity <= 0 {
		return "—"
	}
	return fmt.Sprintf("%d 星", rarity)
}

func fallback(value, other string) string {
	if value == "" {
		return other
	}
	return value
}

// storageCardUsage 生成仓库卡片右下角的精简用途短文案，避免长句在窄卡片里被截断成「...」。
// 完整说明仍保留在列表视图、详情面板与卡片悬停 Tooltip 中。
func (a *nativeApp) storageCardUsage(row *nativeStorageRow) string {
	if row == nil {
		return "—"
	}
	if recipe := a.craftByName[row.Item.Name]; recipe != nil {
		facility := "加工"
		if len(recipe.Facilities) > 0 && recipe.Facilities[0] != "" {
			facility = recipe.Facilities[0]
		}
		if count := a.craftMaterialUses[row.Item.Name]; count > 0 {
			return fmt.Sprintf("%s · %d 配方", facility, count)
		}
		return facility + "产出"
	}
	if count := a.craftMaterialUses[row.Item.Name]; count > 0 {
		return fmt.Sprintf("用于 %d 配方", count)
	}
	if row.FromSeed {
		return "家园播种"
	}
	switch row.Group {
	case "食材":
		return "烹饪食材"
	case "矿产":
		return "矿产原料"
	case "星结":
		return "星结相关"
	}
	return fallback(row.Usage, "—")
}
