package app

import (
	"fmt"
	"math"
	"sort"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"kogyokubox/internal/data"
)

// nativeHeroesState 保存「我的角色」页的筛选与选中项。
type nativeHeroesState struct {
	selected    string
	selectedSig *ui.Signal[string]
	filter      int    // 0 全部 / 1 我的角色 / 2 未拥有
	tip         string // 当前展开品质说明的锚点键，同一时刻只开一个
}

var heroBackdropMotion = &ui.Transition{
	Animation:    ui.Animation{Duration: 380 * time.Millisecond, Ease: ui.CubicBezier(.22, 1, .36, 1)},
	Pose:         true,
	Opacity:      true,
	ExitDuration: 260 * time.Millisecond,
	ExitEase:     ui.CubicBezier(.22, .61, .36, 1),
}

func (a *nativeApp) heroSelectedSignal() *ui.Signal[string] {
	if a.heroesState.selectedSig == nil {
		a.heroesState.selectedSig = ui.NewSignal(a.heroesState.selected)
	}
	return a.heroesState.selectedSig
}

func (a *nativeApp) selectHero(id string) {
	if a.heroesState.selected == id {
		return
	}
	a.heroesState.selected = id
	a.heroesState.tip = ""
	a.heroSelectedSignal().Set(id)
}

type heroRow struct {
	hero        data.HeroEquip
	owned       bool
	lv          int
	ownedPieces int
	pieceTotal  int
}

var heroElementColor = map[string]string{
	"火": "#ff6364", "风": "#ff9537", "地": "#ce8556", "木": "#9ed948",
	"冰": "#59d7d4", "水": "#60bbff", "雷": "#708bff", "光": "#e2ca2a",
	"暗": "#8e65da", "无": "#a3c3d0",
}

// tint 把 #rrggbb 拆成带透明度的颜色，用于头像底色与描边。
func tint(hex string, alpha float32) s.Color {
	if len(hex) == 7 && hex[0] == '#' {
		var r, g, b uint8
		fmt.Sscanf(hex[1:3], "%02x", &r)
		fmt.Sscanf(hex[3:5], "%02x", &g)
		fmt.Sscanf(hex[5:7], "%02x", &b)
		return s.RGBA(r, g, b, alpha)
	}
	return s.RGBA(163, 195, 208, alpha)
}

func (a *nativeApp) heroRows(d *data.EquipmentData) []heroRow {
	var owned []data.OwnedHero
	if a.inventory != nil && len(a.inventory.Heroes) > 0 {
		owned = a.inventory.Heroes
	} else {
		owned, _ = data.LoadOwnedHeroes()
	}
	byID := make(map[string]data.OwnedHero, len(owned))
	for _, o := range owned {
		byID[o.ID] = o
	}
	index := data.OwnedAccessoryIndex(a.inventory)
	rows := make([]heroRow, 0, len(d.Heroes))
	for id, h := range d.Heroes {
		o, ok := byID[id]
		row := heroRow{hero: h, owned: ok, lv: o.Level}
		if build, has := h.FinalBuild(); has {
			row.pieceTotal = len(build.Pieces)
			row.ownedPieces = build.OwnedPieceCount(index)
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].owned != rows[j].owned {
			return rows[i].owned
		}
		if rows[i].owned && rows[i].lv != rows[j].lv {
			return rows[i].lv > rows[j].lv
		}
		if rows[i].hero.Profession != rows[j].hero.Profession {
			return rows[i].hero.Profession < rows[j].hero.Profession
		}
		return rows[i].hero.Name < rows[j].hero.Name
	})
	return rows
}

func (a *nativeApp) heroesPage() {
	d, err := data.LoadEquipment()
	if err != nil || d == nil {
		ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(10)).Children(func() {
			ui.Text("配装数据没有载入。").Style(s.FontSize(13), s.TextColor(a.pal.muted))
			if err != nil {
				ui.Text(err.Error()).Style(s.FontSize(12), s.TextColor(a.pal.muted))
			}
		})
		return
	}

	rows := a.heroRows(d)
	if a.heroesState.selected == "" {
		for _, r := range rows {
			if r.owned {
				a.heroesState.selected = fmt.Sprint(r.hero.ID)
				break
			}
		}
	}
	selectedSig := a.heroSelectedSignal()
	if selectedSig.Get() != a.heroesState.selected {
		selectedSig.Set(a.heroesState.selected)
	}

	ownedCount := 0
	for _, r := range rows {
		if r.owned {
			ownedCount++
		}
	}

	c := ui.Current()
	ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		a.heroBackdrop(c, rows)
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(24, 30, 0, 30)).Children(func() {
			// 页头
			ui.Row().Style(s.Width(s.Fill), s.Height(34), s.Align(s.Center), s.Gap(12)).Children(func() {
				ui.Text("我的角色").Style(s.FontSize(18), s.FontWeight(s.Bold))
				ui.Text(fmt.Sprintf("%d 个角色 · 按 45 级终局配装", len(rows))).Style(s.FontSize(12), s.TextColor(a.pal.muted))
				ui.Box().Style(s.Grow(1))
				labels := []string{
					fmt.Sprintf("全部 %d", len(rows)),
					fmt.Sprintf("我的角色 %d", ownedCount),
					fmt.Sprintf("未拥有 %d", len(rows)-ownedCount),
				}
				for i, label := range labels {
					idx, text := i, label
					active := a.heroesState.filter == idx
					bg, fg := a.pal.surface, a.pal.muted
					if active {
						bg, fg = a.pal.paper, a.pal.ink
					}
					b := ui.ButtonBase().Style(
						s.Height(26), s.Padding(0, 11), s.Radius(8),
						s.Background(bg), s.Align(s.Center), s.Justify(s.Center),
						s.BorderWidth(1), s.BorderColor(a.pal.line),
						s.Hover(s.Background(a.pal.hover)),
					).Children(func() {
						ui.Text(text).Style(s.FontSize(12), s.TextColor(fg))
					})
					b.OnClick(func() {
						if a.heroesState.filter != idx {
							a.heroesState.filter = idx
							a.invalidate()
						}
					})
				}
			})
			ui.Box().Style(s.Height(14))

			// 左网格 + 右详情
			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(18)).Children(func() {
				ui.ScrollView().TrackScroll(a.scrollState("page:heroes")).Style(s.Grow(1), s.Height(s.Fill)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(0, 0, 20, 0)).Children(func() {
						a.heroGrid(rows)
					})
				})
				ui.Dynamic(func() {
					_ = selectedSig.Get()
					a.heroDetailPanel(d, rows)
				})
			})
		})
	})
}

// heroBackdropRect 计算背景立绘的摆放矩形：以原图尺寸为下限，窗口小时超出部分由容器裁掉不绘制，
// 窗口拉大时先展开被裁区域，超过原图后再等比铺满；垂直方向随溢出量温和上抬（最多 36px），兼顾视觉重心与头部完整。
func heroBackdropRect(cw, ch float32, imgW, imgH int) (left, top, dw, dh float32) {
	if cw <= 0 || ch <= 0 || imgW <= 0 || imgH <= 0 {
		return 0, 0, cw, ch
	}
	targetW := max(cw, float32(imgW))
	targetH := max(ch, float32(imgH))
	scale := max(targetW/float32(imgW), targetH/float32(imgH))
	dw = float32(imgW) * scale
	dh = float32(imgH) * scale
	if dh > ch {
		top = -min((dh-ch)*0.35, 36)
	}
	return (cw - dw) / 2, top, dw, dh
}

// heroBackdrop 把选中角色的立绘铺成整个页面的背景，点谁换谁，切换时做柔和交叉叠化与微缩沉降。
func (a *nativeApp) heroBackdrop(host *ui.Context, rows []heroRow) {
	rowIDs := make(map[string]int, len(rows))
	for _, r := range rows {
		rowIDs[fmt.Sprint(r.hero.ID)] = r.hero.ID
	}
	selectedSig := a.heroSelectedSignal()
	ui.Box().Style(
		s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
		s.Width(s.Fill), s.Overflow(s.Clip),
	).Children(func() {
		ui.DynamicOn(selectedSig.Get, func(sel string) {
			id := rowIDs[sel]
			if id == 0 {
				return
			}
			bmp := a.assets.fullBitmap(fmt.Sprintf("portraits/%d.webp", id))
			if bmp == nil {
				return
			}
			imgW, imgH := bmp.Size()
			ui.Box().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
				s.Overflow(s.Clip),
				ui.Animate(heroBackdropMotion),
				s.Enter(s.Opacity(0), s.TranslatePercent(3.5, 0), s.Scale(1.04)),
				s.Exit(s.Opacity(0), s.TranslatePercent(-2.5, 0)),
			).Children(func() {
				ui.Image(bmp).Style(
					s.Position(s.Absolute),
					s.Dynamic(func() s.Attr {
						sz := host.Size().Get()
						if sz.Width <= 0 || sz.Height <= 0 {
							return s.Of(s.Top(0), s.Left(0), s.Right(0), s.Bottom(0))
						}
						left, top, dw, dh := heroBackdropRect(sz.Width, sz.Height, imgW, imgH)
						return s.Of(s.Left(left), s.Top(top), s.Width(dw), s.Height(dh))
					}),
				)
			})
		})
		// 一层薄纱把画面压柔，上面的半透明卡片才压得住字。
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
			s.Background(a.heroBackdropVeil()),
		)
	})
}

// heroBackdropVeil 是整页背景的柔化层。
func (a *nativeApp) heroBackdropVeil() s.Color {
	if a.dark {
		return s.RGBA(20, 20, 22, 0.55)
	}
	return s.RGBA(247, 247, 249, 0.68)
}

// heroGlass 是浮在背景上的卡片底色。
func (a *nativeApp) heroGlass(alpha float32) s.Color {
	if a.dark {
		return s.RGBA(28, 28, 31, alpha+0.16)
	}
	return s.RGBA(255, 255, 255, alpha)
}

func (a *nativeApp) heroGrid(rows []heroRow) {
	visible := make([]heroRow, 0, len(rows))
	for _, r := range rows {
		switch a.heroesState.filter {
		case 1:
			if !r.owned {
				continue
			}
		case 2:
			if r.owned {
				continue
			}
		}
		visible = append(visible, r)
	}
	if len(visible) == 0 {
		ui.Text("这个筛选下没有角色。").Style(s.FontSize(13), s.TextColor(a.pal.muted), s.Padding(8, 2))
		return
	}
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(12)).Children(func() {
		for _, r := range visible {
			a.heroCard(r)
		}
	})
}

// heroAvatar 优先用 wiki 抓下来的角色头像，缺图时退回元素字圆底。
func (a *nativeApp) heroAvatar(heroID int, element string, name string, size float32, font float32) {
	if bmp := a.assets.bitmap(fmt.Sprintf("heroes/%d.webp", heroID), int(size*3)); bmp != nil {
		ui.Image(bmp).Fit(ui.Cover).Style(
			s.Width(size), s.Height(size), s.Radius(size/2),
			s.Overflow(s.Clip), s.NoShrink(true),
		)
		return
	}
	color := heroElementColor[element]
	if color == "" {
		color = "#a3c3d0"
	}
	initial := []rune(element)
	label := "?"
	if len(initial) > 0 {
		label = string(initial[0])
	}
	ui.Row().Style(
		s.Width(size), s.Height(size), s.Radius(size/2),
		s.Background(tint(color, 0.14)),
		s.BorderWidth(1), s.BorderColor(tint(color, 0.28)),
		s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
	).Children(func() {
		ui.Text(label).Style(s.FontSize(font), s.FontWeight(s.Bold), s.TextColor(s.Hex(color)))
	})
}

func (a *nativeApp) heroCard(r heroRow) {
	heroID := fmt.Sprint(r.hero.ID)
	selectedSig := a.heroSelectedSignal()
	build, hasBuild := r.hero.FinalBuild()
	motion := motionButton().Style(
		s.Width(214), s.Padding(11, 12), s.Radius(12),
		s.Background(a.heroGlass(0.58)), s.BorderWidth(1),
		s.Dynamic(func() s.Attr {
			if selectedSig.Get() == heroID {
				return s.BorderColor(a.pal.accent)
			}
			return s.BorderColor(a.pal.line)
		}),
		s.Hover(s.Background(a.heroGlass(0.74))),
	).Children(func() {
		// 按钮内容是横向布局，卡片必须自己包一层列。
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(9)).Children(func() {
				a.heroAvatar(r.hero.ID, r.hero.Element, r.hero.Name, 38, 13)
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Text(r.hero.Name).Style(s.FontSize(13.5), s.FontWeight(s.Bold))
					level := "未拥有"
					if r.owned {
						level = fmt.Sprintf("Lv %d", r.lv)
					}
					ui.Text(level).Style(s.FontSize(11), s.TextColor(a.pal.muted))
				})
				a.rarityTag(r.hero.Rarity)
			})
			ui.Text(fmt.Sprintf("%s系 · %s", r.hero.Element, r.hero.Profession)).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Margin(7, 0, 0, 0))
			if hasBuild {
				line := fmt.Sprintf("%s · %d 个本", build.SetName, len(build.Dungeons))
				if r.pieceTotal > 0 {
					line = fmt.Sprintf("%s · 已有 %d/%d", build.SetName, r.ownedPieces, r.pieceTotal)
				}
				ui.Text(line).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Margin(5, 0, 0, 0))
			}
		})
	})
	motion.OnClick(func() {
		a.selectHero(heroID)
	})
}

// rarityTag 显示角色星级。配表里的 rarity 是 0 基档位（3 → 4★、4 → 5★），所以要 +1。
func (a *nativeApp) rarityTag(rarity int) {
	stars := rarity + 1
	bg, fg := s.Hex("#eef0f5"), s.Hex("#6b6f80")
	if stars >= 5 {
		bg, fg = s.Hex("#fdf3e3"), s.Hex("#a5661b")
	}
	ui.Row().Style(s.Padding(1, 5), s.Radius(5), s.Background(bg), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true)).Children(func() {
		ui.Text(fmt.Sprintf("%d★", stars)).Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(fg))
	})
}

func (a *nativeApp) heroDetailPanel(d *data.EquipmentData, rows []heroRow) {
	var current *heroRow
	for i := range rows {
		if fmt.Sprint(rows[i].hero.ID) == a.heroesState.selected {
			current = &rows[i]
			break
		}
	}
	ui.Column().Style(
		s.Width(392), s.NoShrink(true), s.Height(s.Fill), s.MinHeight(0),
		s.Background(a.heroGlass(0.68)), s.Radius(12), s.BorderWidth(1), s.BorderColor(a.pal.line),
		s.Overflow(s.Clip),
	).Children(func() {
		if current == nil {
			ui.Text("选一个角色。").Style(s.FontSize(13), s.TextColor(a.pal.muted), s.Padding(16))
			return
		}
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
			a.heroDetailHead(*current)
			ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(a.pal.line))
			ui.ScrollView().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(14, 16, 16, 16)).Children(func() {
					a.heroDetailBody(d, *current)
				})
			})
		})
	})
}

func (a *nativeApp) heroDetailHead(r heroRow) {
	ui.Row().Style(s.Width(s.Fill), s.Padding(14, 16, 13, 16), s.Gap(11), s.Align(s.Center)).Children(func() {
		a.heroAvatar(r.hero.ID, r.hero.Element, r.hero.Name, 50, 16)
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
				ui.Text(r.hero.Name).Style(s.FontSize(16), s.FontWeight(s.Bold))
				ui.Text(r.hero.English).Style(s.FontSize(11), s.TextColor(a.pal.muted))
				a.rarityTag(r.hero.Rarity)
			})
			line := fmt.Sprintf("%s系 · %s", r.hero.Element, r.hero.Profession)
			if r.owned {
				line = fmt.Sprintf("Lv %d · %s", r.lv, line)
			} else {
				line = "未拥有 · " + line
			}
			if r.pieceTotal > 0 {
				line = fmt.Sprintf("%s · 配装 %d/%d", line, r.ownedPieces, r.pieceTotal)
			}
			ui.Text(line).Style(s.FontSize(11.5), s.TextColor(a.pal.muted))
		})
	})
}

func (a *nativeApp) heroDetailBody(d *data.EquipmentData, r heroRow) {
	build, ok := r.hero.FinalBuild()
	if !ok {
		ui.Text("这个角色还没有配装数据。").Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		return
	}

	// 套装块
	set, hasSet := d.Sets[fmt.Sprint(build.SetID)]
	ui.Column().Style(s.Width(s.Fill), s.Padding(10, 11), s.Radius(10), s.Background(a.heroGlass(0.80)), s.Gap(6)).Children(func() {
		ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
			ui.Text(build.SetName).Style(s.FontSize(13), s.FontWeight(s.Bold))
			ui.Text("4 件套").Style(s.FontSize(11), s.TextColor(a.pal.muted))
		})
		if hasSet {
			for _, key := range []string{"2", "4"} {
				if text := set.Effects[key]; text != "" {
					ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						ui.Text(key+"件").Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.accent), s.NoShrink(true))
						ui.Text(text).Style(s.FontSize(11.5), s.TextColor(a.pal.muted))
					})
				}
			}
		}
	})
	ui.Box().Style(s.Height(12))

	ui.Text(fmt.Sprintf("推荐配装 · %d 级档", build.Level)).Style(s.FontSize(11), s.TextColor(a.pal.muted))
	ui.Box().Style(s.Height(8))

	for _, piece := range build.Pieces {
		a.heroPieceRow(d, piece)
	}

	// 汇总
	ui.Box().Style(s.Height(12))
	ui.Column().Style(s.Width(s.Fill), s.Padding(11, 12), s.Radius(10), s.Background(s.RGBA(251, 234, 240, 0.74)), s.Gap(6)).Children(func() {
		ui.Text(fmt.Sprintf("这套要刷 %d 个本", len(build.Dungeons))).Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(s.Hex("#ae2e43")))
		ui.Row().Style(s.Wrap(true), s.Gap(5)).Children(func() {
			for _, dun := range build.Dungeons {
				ui.Row().Style(s.Padding(3, 8), s.Radius(6), s.Background(s.RGBA(255, 255, 255, 0.50)), s.Align(s.Center)).Children(func() {
					ui.Text(dun).Style(s.FontSize(10.5), s.FontWeight(s.Bold), s.TextColor(s.Hex("#ae2e43")))
				})
			}
		})
		ui.Row().Style(s.Width(s.Fill), s.Gap(2), s.Align(s.Center)).Children(func() {
			ui.Text("同一件装备还要掷品质，金色按一局 3 次判定折算。").Style(s.FontSize(11), s.TextColor(s.Hex("#8b4a58")))
		})
	})
}

func (a *nativeApp) heroPieceRow(d *data.EquipmentData, piece data.EquipPiece) {
	ownedIdx, hasOwned := data.OwnedAccessoryIndex(a.inventory)[piece.ID]
	ui.Row().Style(
		s.Width(s.Fill), s.Padding(9, 10), s.Radius(9), s.Gap(9), s.Align(s.Center),
		s.Background(a.heroGlass(0.70)), s.BorderWidth(1), s.BorderColor(a.pal.line),
		s.Margin(0, 0, 7, 0),
	).Children(func() {
		ui.Text(piece.Slot).Style(s.FontSize(10.5), s.TextColor(a.pal.muted), s.Width(26), s.NoShrink(true))
		ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Gap(3)).Children(func() {
			ui.Text(piece.Name).Style(s.FontSize(12.5), s.FontWeight(s.Bold))
			ui.Row().Style(s.Wrap(true), s.Gap(4)).Children(func() {
				for _, dun := range piece.Dungeons {
					ui.Row().Style(s.Padding(2, 6), s.Radius(5), s.Background(s.RGBA(255, 255, 255, 0.55)), s.Align(s.Center)).Children(func() {
						ui.Text(dun).Style(s.FontSize(10), s.TextColor(s.Hex("#5a6072")))
					})
				}
			})
		})
		if hasOwned {
			quality := d.QualityName(ownedIdx.BestQuality)
			label := "已有"
			if quality != "" {
				label = "已有 · " + quality
			}
			ui.Text(label).Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Hex("#2f7d4f")), s.NoShrink(true))
		} else {
			a.heroLegendTag(fmt.Sprintf("piece:%d", piece.ID), piece)
		}
	})
}

// heroLegendTag 显示这件装备的金色（传奇）概率；没有掉落数据时退回「暂未获取」。
// 概率是一局 1 倍（3 次判定）至少出一件金色的值，点感叹号能看到口径。
func (a *nativeApp) heroLegendTag(key string, piece data.EquipPiece) {
	open := ui.NewSignal(a.heroesState.tip == key)
	hasRate := piece.LegendPerRun > 0
	ui.Row().Style(s.Gap(5), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		if hasRate {
			ui.Text(fmt.Sprintf("金 %.1f%%", piece.LegendPerRun*100)).Style(
				s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Hex("#b57f24")), s.NoShrink(true))
		} else {
			ui.Text("暂未获取").Style(s.FontSize(10), s.TextColor(a.pal.muted), s.NoShrink(true))
		}
		btn := ui.ButtonBase().Style(
			s.Width(13), s.Height(13), s.Radius(7), s.NoShrink(true),
			s.Background(s.Transparent), s.BorderWidth(1), s.BorderColor(a.pal.muted),
			s.Align(s.Center), s.Justify(s.Center),
			s.Hover(s.Background(a.pal.hover)),
		)
		btn.Children(func() {
			ui.Text("!").Style(s.FontSize(9), s.FontWeight(s.Bold), s.TextColor(a.pal.muted))
		})
		btn.OnClick(func() {
			if a.heroesState.tip == key {
				a.heroesState.tip = ""
			} else {
				a.heroesState.tip = key
			}
			open.Set(a.heroesState.tip == key)
			a.invalidate()
		})
		ui.PopoverBase(btn, open, func(panel ui.Element) {
			panel.Style(append([]s.Attr{s.Width(272)}, popoverEnter(false)...)...)
			a.glassPopoverCard(272, 1, func() {
				ui.Column().Style(s.Width(262), s.Padding(7, 8), s.Gap(7)).Children(func() {
					ui.Text("金色概率").Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.ink))
					if !hasRate {
						ui.Text("这件装备还没匹配到掉落池，概率暂时算不出来。").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.LineHeight(1.5))
						return
					}
					ui.Text(fmt.Sprintf("副本 %s，这件占该局掉落池的 %.1f%%，其中传奇权重 %.1f%%，单次约 %.2f%%。",
						piece.Dungeon, piece.DropRate*100, piece.LegendOnce/piece.DropRate*100, piece.LegendOnce*100)).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.LineHeight(1.5))
					ui.Text(fmt.Sprintf("一局 1 倍给 3 次判定，约 %.1f%% 至少出一件金色；三倍 9 次约 %.1f%%。",
						piece.LegendPerRun*100, (1-math.Pow(1-piece.LegendOnce, 9))*100)).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.LineHeight(1.5))
					ui.Text("客户端表里没有“每局最多几件金色”的配置，上限还没实测出来。").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.LineHeight(1.5))
				})
			})
		}, ui.Placement{Side: ui.SideBottom, Align: s.Center, Offset: 6, EdgeMargin: 8})
		ui.Effect(func() {
			if !open.Get() && a.heroesState.tip == key {
				a.heroesState.tip = ""
			}
		})
	})
}
