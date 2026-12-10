package app

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func petHousePickerMetrics(viewW, viewH float32, count int) (panelW, innerW, cardW, gridViewH, panelH float32, cols int) {
	const (
		pad        float32 = 20
		cardGap    float32 = 8
		cardHeight float32 = 68
		chromeH    float32 = 136 // 顶栏 + 搜索框 + 上下边距与间距
	)
	panelW = min32(820, max32(600, viewW-80))
	innerW = panelW - pad*2
	cols = int((innerW + cardGap) / (144 + cardGap))
	if cols < 3 {
		cols = 3
	}
	if cols > 5 {
		cols = 5
	}
	cardW = (innerW - float32(cols-1)*cardGap) / float32(cols)

	maxGridH := min32(520, max32(260, viewH*0.78-140))
	totalRows := (count + cols - 1) / cols
	if totalRows < 1 {
		totalRows = 1
	}
	contentGridH := float32(totalRows)*cardHeight + float32(max(0, totalRows-1))*cardGap + 4
	gridViewH = min32(contentGridH, maxGridH)
	if gridViewH < 120 {
		gridViewH = 120
	}
	panelH = chromeH + gridViewH
	return
}

func (a *nativeApp) openPetHousePicker() {
	a.petsState.filterDraft.Open = ""
	a.petsState.housePickerShiftX, a.petsState.housePickerShiftY, a.petsState.housePickerScale = 0, 0, 0.94

	var viewW, viewH float32
	if a.win != nil {
		w, h := a.win.ContentSize()
		viewW, viewH = float32(w), float32(h)
	}
	if viewW <= 0 || viewH <= 0 {
		if cur := ui.Current(); cur != nil {
			sz := cur.Size().Get()
			viewW, viewH = sz.Width, sz.Height
		}
	}
	if viewW > 0 && viewH > 0 {
		bounds := a.petsState.housePickerAnchor.Bounds()
		if bounds.W > 0 && bounds.H > 0 {
			panelW, _, _, _, panelH, _ := petHousePickerMetrics(viewW, viewH, len(a.petBoxInfos()))
			a.petsState.housePickerShiftX = bounds.X + bounds.W/2 - viewW/2
			a.petsState.housePickerShiftY = bounds.Y + bounds.H/2 - viewH/2
			scale := min32(bounds.W/panelW, bounds.H/panelH)
			a.petsState.housePickerScale = min32(max32(scale, 0.08), 1)
		}
	}
	a.scrollState("dialog:pet-houses").ScrollTo(0, 0)
	a.petsState.housePickerOpen.Set(true)
}

func (a *nativeApp) petHousePickerModal() {
	ui.DialogBase(a.petsState.housePickerOpen, func(backdrop, panel ui.Element) {
		a.styleGlassDialogBackdrop(backdrop)
		panel.Style(
			s.Background(s.Transparent), s.Padding(0), s.BorderWidth(0),
			ui.Animate(settingsGrowMotion),
			s.Enter(
				s.Translate(a.petsState.housePickerShiftX, a.petsState.housePickerShiftY),
				s.Scale(a.petsState.housePickerScale),
			),
			s.Exit(
				s.Translate(a.petsState.housePickerShiftX, a.petsState.housePickerShiftY),
				s.Scale(a.petsState.housePickerScale),
			),
		).Children(func() {
			ui.Dynamic(func() {
				_ = a.rev.Get()
				inner := ui.Column()
				a.petHousePickerDialog(inner)
			})
		})
	})
}

func (a *nativeApp) petHousePickerDialog(panel ui.Element) {
	infos := a.petBoxInfos()
	releaseTotal, releaseByBox := a.petHouseReleaseCounts()
	releaseActive := a.petReleaseActive()
	releaseScope := a.petReleaseScope()

	totalPets, totalLimit := 0, 0
	currentIndex := -1
	for i, info := range infos {
		totalPets += info.Count
		totalLimit += info.Limit
		if info.Name == a.petsState.box {
			currentIndex = i
		}
	}

	viewSize := ui.Current().Size().Get()
	const (
		pad        float32 = 20
		cardGap    float32 = 8
		cardHeight float32 = 68
	)
	panelW, innerW, cardW, gridViewH, _, cols := petHousePickerMetrics(viewSize.Width, viewSize.Height, len(infos))

	summary := fmt.Sprintf("共 %d 间 · 已放 %d / %d", len(infos), totalPets, totalLimit)
	if releaseActive {
		summary += fmt.Sprintf(" · %s %d 只", releaseScope, releaseTotal)
	}

	querySig := ui.NewSignal("")
	allSelected := a.petsState.box == ""

	a.applyGlassDialogSurface(panel.Style(s.Width(panelW), s.Padding(pad)), 20).Label("pet-house-picker-dialog").Children(func() {
		ui.Column().Style(
			s.Width(innerW), s.Gap(12),
			ui.Animate(settingsBodyFadeMotion),
			s.Enter(s.Opacity(0)),
			s.Exit(s.Opacity(0)),
		).Cache().Children(func() {
			ui.Row().Style(s.Width(innerW), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(12)).Children(func() {
				ui.Column().Style(s.Gap(2), s.MinWidth(0)).Children(func() {
					ui.Text("选择小屋").Style(s.FontSize(18), s.FontWeight(s.Bold), s.TextColor(a.pal.ink))
					ui.Text(summary).Style(s.FontSize(12), s.TextColor(a.pal.muted))
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
					allBG, allBorder, allFG := a.pal.surface, a.pal.line, a.pal.ink
					if allSelected {
						allBG, allBorder, allFG = a.pal.accentSoft, a.pal.accent, a.pal.accent
					}
					allBtn := motionButton().Style(
						s.Height(32), s.Padding(0, 12), s.Radius(8),
						s.Background(allBG), s.BorderWidth(1), s.BorderColor(allBorder),
						s.Align(s.Center), s.Justify(s.Center),
						s.Hover(s.Background(a.pal.hover)),
					).Children(func() {
						weight := s.FontWeight(500)
						if allSelected {
							weight = s.FontWeight(s.Bold)
						}
						ui.Text("全部小屋").Style(s.FontSize(12.5), s.TextColor(allFG), weight, s.NoWrap(true))
					})
					allBtn.OnClick(func() {
						a.petsState.housePickerOpen.Set(false)
						a.switchPetHouse("", 0)
					})
					a.catalogCloseButton(func() { a.petsState.housePickerOpen.Set(false) })
				})
			})

			a.searchField("搜索小屋名称或编号", querySig, s.Width(innerW), s.Height(36))

			ui.Dynamic(func() {
				q := strings.TrimSpace(querySig.Get())
				type pickerItem struct {
					Index int
					Info  petBoxInfo
				}
				filtered := make([]pickerItem, 0, len(infos))
				for i, info := range infos {
					if q == "" || petHouseMatchesQuery(i+1, info.Name, q) {
						filtered = append(filtered, pickerItem{Index: i, Info: info})
					}
				}
				if len(filtered) == 0 {
					ui.Box().Style(s.Width(innerW), s.Height(gridViewH), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text("没有匹配的小屋").Style(s.FontSize(13), s.TextColor(a.pal.muted))
					})
					return
				}
				rows := (len(filtered) + cols - 1) / cols
				ui.ScrollView().TrackScroll(a.scrollState("dialog:pet-houses")).Style(s.Width(innerW), s.Height(gridViewH), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(innerW), s.Gap(cardGap), s.Padding(2, 0, 2, 0)).Children(func() {
						for r := 0; r < rows; r++ {
							ui.Row().Style(s.Width(innerW), s.Gap(cardGap)).Children(func() {
								for c := 0; c < cols; c++ {
									idx := r*cols + c
									if idx >= len(filtered) {
										ui.Box().Style(s.Width(cardW), s.Height(cardHeight), s.NoShrink(true))
										continue
									}
									item := filtered[idx]
									a.petHousePickerCard(item.Index, item.Info, currentIndex, cardW, cardHeight, releaseActive, releaseScope, releaseByBox[item.Info.Name])
								}
							})
						}
					})
				})
			})
		})
	})
}

func (a *nativeApp) petHousePickerCard(index int, info petBoxInfo, currentIndex int, width, height float32, releaseActive bool, releaseScope string, releaseCount int) {
	selected := a.petsState.box == info.Name
	bg := s.RGBA(255, 255, 255, 0.64)
	border := s.RGBA(20, 24, 32, 0.09)
	hoverBG := s.RGBA(255, 255, 255, 0.84)
	nameColor := a.pal.ink
	badgeBG := s.RGBA(20, 24, 32, 0.06)
	badgeFG := a.pal.muted
	if a.dark {
		bg = s.RGBA(255, 255, 255, 0.08)
		border = s.RGBA(255, 255, 255, 0.12)
		hoverBG = s.RGBA(255, 255, 255, 0.15)
		badgeBG = s.RGBA(255, 255, 255, 0.10)
	}
	if selected {
		bg = s.RGBA(189, 53, 75, 0.14)
		if a.dark {
			bg = s.RGBA(230, 88, 110, 0.20)
		}
		border = a.pal.accent
		nameColor = a.pal.accent
		badgeBG = s.RGBA(255, 255, 255, 0.72)
		if a.dark {
			badgeBG = s.RGBA(255, 255, 255, 0.14)
		}
		badgeFG = a.pal.accent
	}
	full := info.Limit > 0 && info.Count >= info.Limit
	empty := info.Count == 0

	fullTextColor := s.RGBA(189, 53, 75, 0.78)
	fullBarColor := s.RGBA(189, 53, 75, 0.54)
	if a.dark {
		fullTextColor = s.RGBA(242, 123, 142, 0.82)
		fullBarColor = s.RGBA(242, 123, 142, 0.56)
	}

	countText := fmt.Sprintf("%d/%d", info.Count, info.Limit)
	countColor := a.pal.muted
	countWeight := s.FontWeight(500)
	if releaseActive {
		countText = fmt.Sprintf("%s %d", releaseScope, releaseCount)
		if releaseCount > 0 {
			countColor = a.petReleaseColor(a.petReleasePrimary())
			countWeight = s.FontWeight(s.Bold)
		}
	} else if selected {
		countColor = a.pal.accent
		if full {
			countWeight = s.FontWeight(s.Bold)
		}
	} else if full {
		countColor = fullTextColor
		countWeight = s.FontWeight(s.Bold)
	}

	ratio := float32(0)
	if info.Limit > 0 {
		ratio = float32(info.Count) / float32(info.Limit)
		if ratio > 1 {
			ratio = 1
		}
	}
	barColor := a.pal.muted
	if selected {
		barColor = a.pal.accent
	} else if full {
		barColor = fullBarColor
	} else if !empty {
		barColor = s.RGBA(a.pal.ink.R, a.pal.ink.G, a.pal.ink.B, 0.32)
	}
	trackColor := s.RGBA(0, 0, 0, 0.06)
	if a.dark {
		trackColor = s.RGBA(255, 255, 255, 0.08)
	}
	barWidth := (width - 20) * ratio

	cardAttrs := []s.Attr{
		s.Width(width), s.Height(height), s.NoShrink(true),
		s.Padding(8, 10), s.Radius(11),
		s.Background(bg), s.BorderWidth(1), s.BorderColor(border),
		s.Align(s.Stretch), s.Justify(s.SpaceBetween),
	}
	if !selected {
		cardAttrs = append(cardAttrs, s.Hover(s.Background(hoverBG), s.BorderColor(a.pal.muted)))
	}
	btn := motionButton().Label(fmt.Sprintf("小屋 %02d · %s", index+1, info.Name)).Style(cardAttrs...).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(4)).Children(func() {
				ui.Box().Style(s.Padding(1, 5), s.Radius(5), s.Background(badgeBG)).Children(func() {
					ui.Textf("%02d", index+1).Style(s.FontSize(10.5), s.FontWeight(s.Bold), s.TextColor(badgeFG), s.NoWrap(true))
				})
				ui.Text(countText).Style(s.FontSize(11), s.TextColor(countColor), countWeight, s.NoWrap(true))
			})
			ui.Text(info.Name).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(nameColor), s.MaxLines(1), s.Ellipsis("…"))
			ui.Box().Style(s.Width(s.Fill), s.Height(3), s.Radius(2), s.Background(trackColor), s.Overflow(s.Clip)).Children(func() {
				if barWidth > 0 {
					ui.Box().Style(s.Width(barWidth), s.Height(3), s.Radius(2), s.Background(barColor))
				}
			})
		})
	})
	btn.OnClick(func() {
		dir := 0
		if currentIndex >= 0 && currentIndex != index {
			if index > currentIndex {
				dir = 1
			} else {
				dir = -1
			}
		}
		a.petsState.housePickerOpen.Set(false)
		a.switchPetHouse(info.Name, dir)
	})
}
