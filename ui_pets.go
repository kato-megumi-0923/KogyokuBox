package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *nativeApp) filteredPets() []nativePet {
	if a.pets == nil {
		return nil
	}
	query := strings.ToLower(strings.TrimSpace(a.petsState.query))
	out := make([]nativePet, 0, len(a.pets.Pets))
	for _, pet := range a.pets.Pets {
		if a.petsState.box != "" && pet.BoxName != a.petsState.box {
			continue
		}
		if query != "" {
			item := a.catalogItemByID(fmt.Sprint(pet.PetID))
			hay := strings.ToLower(pet.Name + " " + fmt.Sprint(pet.PetID) + " " + pet.BoxName)
			if item != nil {
				hay += " " + strings.ToLower(item.Name+" "+item.Number)
			}
			if !strings.Contains(hay, query) {
				continue
			}
		}
		if !a.petMatchesFilter(pet) {
			continue
		}
		out = append(out, pet)
	}
	sort.SliceStable(out, func(i, j int) bool {
		left, right := out[i], out[j]
		switch a.petsState.sort {
		case "grade":
			if left.Grade != right.Grade {
				return left.Grade > right.Grade
			}
			if left.Lv != right.Lv {
				return left.Lv > right.Lv
			}
		case "level":
			if left.Lv != right.Lv {
				return left.Lv > right.Lv
			}
			if left.Grade != right.Grade {
				return left.Grade > right.Grade
			}
		case "favor":
			if left.FavorLV != right.FavorLV {
				return left.FavorLV > right.FavorLV
			}
			if left.FavorVal != right.FavorVal {
				return left.FavorVal > right.FavorVal
			}
		case "speed":
			if left.MountSpeed != right.MountSpeed {
				return left.MountSpeed > right.MountSpeed
			}
		case "number":
			leftNo, rightNo := "", ""
			if item := a.catalogItemByID(fmt.Sprint(left.PetID)); item != nil {
				leftNo = item.Number
			}
			if item := a.catalogItemByID(fmt.Sprint(right.PetID)); item != nil {
				rightNo = item.Number
			}
			if leftNo != rightNo {
				return leftNo < rightNo
			}
		default:
			if left.BoxIndex != right.BoxIndex {
				return left.BoxIndex < right.BoxIndex
			}
			if left.BoxSlot != right.BoxSlot {
				return left.BoxSlot < right.BoxSlot
			}
		}
		return left.Name < right.Name
	})
	return out
}

func (a *nativeApp) petMatchesFilter(pet nativePet) bool {
	filter := a.petsState.filter
	if len(filter.Values["元素"]) > 0 {
		item := a.catalogItemByID(fmt.Sprint(pet.PetID))
		if item == nil {
			return false
		}
		matched := false
		for _, element := range item.Facets["元素"] {
			if filter.has("元素", element) {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	if len(filter.Values["评级"]) > 0 && !filter.has("评级", fmt.Sprint(pet.GradeRank)) {
		return false
	}
	if len(filter.Values["状态"]) > 0 {
		status := "unlocked"
		if pet.IsLock {
			status = "locked"
		}
		if !filter.has("状态", status) {
			return false
		}
	}
	if !a.petMatchesAdvancedFilter(pet) {
		return false
	}
	if a.petsState.release != "" {
		tier, _, _ := a.petRelease(pet)
		if tier != a.petsState.release {
			return false
		}
	}
	switch a.petsState.assignment {
	case "home":
		if !pet.InHomeHub {
			return false
		}
	case "home-idle":
		if !pet.InHomeHub || pet.WorkBuildID != 0 {
			return false
		}
	case "ranch":
		if pet.RanchBlockID <= 0 {
			return false
		}
	case "unassigned":
		if pet.InHomeHub || pet.RanchBlockID > 0 || pet.WorkBuildID > 0 {
			return false
		}
	}
	return true
}

func (a *nativeApp) petFilterGroups() []filterGroup {
	if a.pets == nil {
		return nil
	}
	elementCounts := map[string]int{}
	gradeCounts := map[string]int{}
	locked, unlocked := 0, 0
	for _, pet := range a.pets.Pets {
		gradeCounts[fmt.Sprint(pet.GradeRank)]++
		if pet.IsLock {
			locked++
		} else {
			unlocked++
		}
		if item := a.catalogItemByID(fmt.Sprint(pet.PetID)); item != nil {
			seen := map[string]bool{}
			for _, element := range item.Facets["元素"] {
				if !seen[element] {
					seen[element] = true
					elementCounts[element]++
				}
			}
		}
	}
	elementOptions := make([]filterOption, 0, len(elementCounts))
	for value, count := range elementCounts {
		elementOptions = append(elementOptions, filterOption{Value: value, Label: value, Count: count})
	}
	gradeOptions := make([]filterOption, 0, len(gradeCounts))
	for value, count := range gradeCounts {
		gradeOptions = append(gradeOptions, filterOption{
			Value: value,
			Label: petGradeLetter(atoiSafe(value)),
			Count: count,
		})
	}
	return []filterGroup{
		{Key: "元素", Label: "元素", Options: elementOptions},
		{Key: "评级", Label: "评级", Options: gradeOptions, Single: true},
		{Key: "状态", Label: "状态", Options: []filterOption{
			{Value: "locked", Label: "已锁定", Count: locked},
			{Value: "unlocked", Label: "未锁定", Count: unlocked},
		}, Single: true},
	}
}

func (a *nativeApp) petsPage() {
	if a.pets != nil && !a.petsState.boxReady {
		if boxes := a.petBoxes(); len(boxes) > 0 {
			a.petsState.box = boxes[0]
		}
		a.petsState.boxReady = true
	}
	pets := a.filteredPets()
	detailMaxHeight := a.detailPanelMaxHeight()
	ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(28, 36, 48, 36)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Height(34), s.Align(s.Center), s.Gap(12)).Children(func() {
				// TODO(mygo 1.0): ui.Tabs takes a signal in 1.0, not a pointer: keep a.petsState.tab in a *ui.Signal and pass it
				ui.Tabs(&a.petsState.tab, "仓库", "星结补漏").Style(s.Width(190))
				// 旧版切到星结补漏后会藏掉整条工具栏和计数，只留分段控件。
				if a.petsState.tab == 1 {
					return
				}
				ui.Box().Style(s.Grow(1))
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if a.pets != nil {
					unique := map[int]bool{}
					for _, pet := range pets {
						unique[pet.PetID] = true
					}
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Textf("%d只 · %d种", len(pets), len(unique)).Style(s.FontSize(12), s.TextColor(a.pal.muted))
				}
			})
			if a.pets == nil {
				a.notice("奇波数据没有载入。" + a.errorSuffix(a.petsErr))
				return
			}
			if a.petsState.tab == 1 {
				a.starPage()
				return
			}
			ui.Box().Style(s.Height(22))
			a.petsToolbar()
			ui.Box().Style(s.Height(8))
			a.petsContent(pets, detailMaxHeight)
		})
	})
}

func (a *nativeApp) petsToolbar() {
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Wrap(true)).Children(func() {
			// TODO(mygo 1.0): ui.SearchField takes a signal in 1.0, not a pointer: keep a.petsState.query in a *ui.Signal and pass it
			ui.SearchField(&a.petsState.query).Placeholder("搜索名称、编号或词条").Style(s.Width(204), s.Height(35), s.FontSize(11.5))

			elements := a.petElementLabels()
			elementLabel := "全部元素"
			if values := a.petsState.filter.Values["元素"]; len(values) == 1 {
				for value := range values {
					elementLabel = value
				}
			}
			before := elementLabel
			// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep elementLabel in a *ui.Signal and pass it
			ui.Select(&elementLabel, elements).Style(s.Width(113), s.Height(35), s.FontSize(11.5), s.MinWidth(0))
			if elementLabel != before {
				a.petsState.filter.clearGroup("元素")
				if elementLabel != "全部元素" {
					a.petsState.filter.toggle("元素", elementLabel, true)
				}
			}

			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if boxes := a.petBoxes(); len(boxes) > 0 {
				houseLabels := make([]string, 0, len(boxes)+1)
				allLabel := "全部小屋"
				houseLabels = append(houseLabels, allLabel)
				mainLabel := ""
				if a.petsState.box == "" {
					mainLabel = allLabel
				}
				for _, box := range boxes {
					count := 0
					if a.pets != nil {
						for _, pet := range a.pets.Pets {
							if pet.BoxName == box {
								count++
							}
						}
					}
					label := fmt.Sprintf("%s · %d/30", box, count)
					houseLabels = append(houseLabels, label)
					if box == a.petsState.box {
						mainLabel = label
					}
				}
				if mainLabel == "" {
					mainLabel = houseLabels[1]
				}
				beforeMain := mainLabel
				// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep mainLabel in a *ui.Signal and pass it
				ui.Select(&mainLabel, houseLabels).Style(s.Width(118), s.Height(35), s.FontSize(11.5), s.MinWidth(0))
				if mainLabel != beforeMain {
					if mainLabel == allLabel {
						a.petsState.box = ""
					} else {
						a.petsState.box = strings.SplitN(mainLabel, " · ", 2)[0]
					}
					a.petsState.collection.lastN = -1
				}
			}

			releaseLabels := []string{"放生评估", "硬保护", "建议保留", "狗粮备选", "放心放生"}
			releaseCurrent := releaseLabels[0]
			for i, value := range []string{"", "hard_protect", "value_protect", "fodder_optional", "safe_release"} {
				if a.petsState.release == value {
					releaseCurrent = releaseLabels[i]
					break
				}
			}
			beforeRelease := releaseCurrent
			// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep releaseCurrent in a *ui.Signal and pass it
			ui.Select(&releaseCurrent, releaseLabels).Style(s.Width(113), s.Height(35), s.FontSize(11.5), s.MinWidth(0))
			if releaseCurrent != beforeRelease {
				for i, label := range releaseLabels {
					if label == releaseCurrent {
						a.petsState.release = []string{"", "hard_protect", "value_protect", "fodder_optional", "safe_release"}[i]
					}
				}
			}

			assignLabels := []string{"全部派驻状态", "劳作", "劳作·无业", "牧场", "未派驻"}
			assignCurrent := assignLabels[0]
			for i, value := range []string{"", "home", "home-idle", "ranch", "unassigned"} {
				if a.petsState.assignment == value {
					assignCurrent = assignLabels[i]
					break
				}
			}
			beforeAssign := assignCurrent
			// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep assignCurrent in a *ui.Signal and pass it
			ui.Select(&assignCurrent, assignLabels).Style(s.Width(126), s.Height(35), s.FontSize(11.5), s.MinWidth(0))
			if assignCurrent != beforeAssign {
				for i, label := range assignLabels {
					if label == assignCurrent {
						a.petsState.assignment = []string{"", "home", "home-idle", "ranch", "unassigned"}[i]
					}
				}
			}

			sortLabels := []string{"小屋顺序", "总评降序", "等级降序", "图鉴编号", "好感等级降序", "骑乘速度降序"}
			sortValues := []string{"box", "grade", "level", "number", "favor", "speed"}
			sortCurrent := sortLabels[0]
			for i, value := range sortValues {
				if a.petsState.sort == value {
					sortCurrent = sortLabels[i]
					break
				}
			}
			beforeSort := sortCurrent
			// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep sortCurrent in a *ui.Signal and pass it
			ui.Select(&sortCurrent, sortLabels).Style(s.Width(104), s.Height(35), s.FontSize(11.5), s.MinWidth(0))
			if sortCurrent != beforeSort {
				for i, label := range sortLabels {
					if label == sortCurrent {
						a.petsState.sort = sortValues[i]
					}
				}
			}

			filterCount := a.petsState.filter.activeCount()
			filterLabel := "筛选"
			filterWidth := float32(50)
			if filterCount > 0 {
				filterLabel = fmt.Sprintf("筛选 (%d)", filterCount)
				filterWidth = 66
			}
			a.petToolButton(filterLabel, filterWidth, filterCount > 0, func() {
				a.petsState.filterDraft = a.petsState.filter.clone()
				a.petsState.filterOpen = true
			})
			a.petQuietButton("重置", 42, func() {
				a.petsState.query = ""
				a.petsState.filter.clear()
				a.petsState.release = ""
				a.petsState.assignment = ""
				a.petsState.sort = "box"
				if boxes := a.petBoxes(); len(boxes) > 0 {
					a.petsState.box = boxes[0]
				}
			})
			detailLabel := "展开详情"
			if a.petsState.detailOpen {
				detailLabel = "收起详情"
			}
			a.petToolButton(detailLabel, 66, a.petsState.detailOpen, func() {
				a.petsState.detailOpen = !a.petsState.detailOpen
			})
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				a.petLiveButton()
				a.petToolButton("刷新", 44, false, func() { a.loadLocalData() })
				a.petQuietButton("仓库选项", 72, func() { a.openPetOptions() })
			})
		})
	})
}

func (a *nativeApp) petToolButton(label string, width float32, active bool, action func()) {
	bg := a.pal.paper
	border := a.pal.line
	textColor := a.pal.ink
	if active {
		bg = a.pal.accentSoft
		border = a.pal.accent
		textColor = a.pal.accent
	}
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Width(width), s.Height(35), s.Padding(4, 8), s.Radius(8), s.Background(bg), s.BorderWidth(1), s.BorderColor(border), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		// TODO(mygo 1.0): .TextColor(textColor) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(11.5), s.TextColor(textColor), s.Ellipsis(label))
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(a.pal.hover)
	}
	b.OnClick(func() {
		action()
	})
}

func (a *nativeApp) petQuietButton(label string, width float32, action func()) {
	b := ui.ButtonBase().Style(s.Width(width), s.Height(35), s.Radius(8), s.Background(s.RGBA(0, 0, 0, 0)), s.BorderWidth(1), s.BorderColor(s.RGBA(0, 0, 0, 0)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.Ellipsis(label))
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(a.pal.hover)
	}
	b.OnClick(func() {
		action()
	})
}

func (a *nativeApp) petHouseButton(label string, action func()) {
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Width(42), s.Height(40), s.Radius(9), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(24), s.TextColor(a.pal.ink))
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(a.pal.hover)
	}
	b.OnClick(func() {
		action()
	})
}

// petLiveButton 是工具条上的「实时」开关，对应旧版 .quiet.pets-live：
// 无边框、透明底、muted 文字；开启时 accent-soft 底 + accent 字，圆点转绿并带脉冲。
func (a *nativeApp) petLiveButton() {
	c := ui.Current()
	on := a.petsState.live
	text := a.pal.muted
	bg := s.RGBA(0, 0, 0, 0)
	if on {
		text = a.pal.accent
		bg = a.pal.accentSoft
	}
	b := ui.ButtonBase().Style(s.Width(54), s.Height(35), s.Radius(8), s.Padding(8, 6), s.Background(bg), s.BorderWidth(1), s.BorderColor(s.RGBA(0, 0, 0, 0)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			a.petLiveDot(on)
			// TODO(mygo 1.0): .TextColor(text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("实时").Style(s.FontSize(11.5), s.TextColor(text), s.NoWrap(true))
		})
	})
	// .quiet:hover 只在关闭态露出来；开启态的 accent-soft 底优先级更高。
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() && !on {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(a.pal.hover)
	}
	b.OnClick(func() {
		a.setPetsLive(!on)
	})
	// 脉冲和圆点换色都要连续重画：开启态一直跑，关闭后 0.2s 内还要把颜色过渡画完。
	if on || time.Since(a.liveDotAt) < 250*time.Millisecond {
		// TODO(mygo 1.0): c.After(d) asked for a frame later; c.After(d, fn) runs fn then (returning a cancel func): change state in fn
		c.After(16 * time.Millisecond)
	}
}

// petLiveDot 画 7px 状态点；开启时外加一圈从 0 扩到 6px 再淡出的脉冲光晕，
// 对应 .live-dot 上的 box-shadow 动画与 @keyframes live-pulse（2s ease-out）。
func (a *nativeApp) petLiveDot(on bool) {
	// 光晕最大到圆点外 6px，盒子要留到 19 才不会被裁。
	const box = 19
	ui.Box().Size(box, box).Style(s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		if on {
			phase := float32(time.Since(a.livePulseStart).Seconds() / 2)
			phase -= float32(math.Floor(float64(phase)))
			// 0→70% 扩散并淡出；70→100% 两端都是透明，不用画。
			if phase < 0.7 {
				q := cssEaseOut(phase / 0.7)
				radius := 3.5 + 6*q
				p.Fill(ui.Rect{X: cx - radius, Y: cy - radius, W: radius * 2, H: radius * 2},
					s.RGBA(63, 138, 99, 0.33*(1-q)), radius)
			}
		}
		p.Fill(ui.Rect{X: cx - 3.5, Y: cy - 3.5, W: 7, H: 7}, a.liveDotColor(on), 3.5)
	})
}

// liveDotColor 让圆点底色按 .live-dot 的 transition .2s ease-out 过渡，而不是硬切。
func (a *nativeApp) liveDotColor(on bool) s.Color {
	from, to := s.Hex("#b4c1b6"), s.Hex("#3f8a63")
	if !on {
		from, to = to, from
	}
	k := float32(time.Since(a.liveDotAt).Seconds() / 0.2)
	if k >= 1 {
		return to
	}
	k = cssEaseOut(k)
	mix := func(f, t uint8) uint8 {
		return uint8(float32(f) + (float32(t)-float32(f))*k)
	}
	return s.RGBA(mix(from.R, to.R), mix(from.G, to.G), mix(from.B, to.B), float32(mix(from.A, to.A))/255)
}

// cssEaseOut 求 CSS ease-out（cubic-bezier(0,0,.58,1)）在 t 处的进度。
func cssEaseOut(t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	u := t
	for i := 0; i < 5; i++ {
		slope := bezierSlope(u, 0, 0.58)
		if slope < 1e-4 {
			break
		}
		u -= (bezierPoint(u, 0, 0.58) - t) / slope
		if u < 0 {
			u = 0
		} else if u > 1 {
			u = 1
		}
	}
	return bezierPoint(u, 0, 1)
}

// bezierPoint 是三次贝塞尔在参数 u 处的取值，控制点固定为 (0,0)(a)(b)(1,1)。
func bezierPoint(u, a, b float32) float32 {
	inv := 1 - u
	return 3*inv*inv*u*a + 3*inv*u*u*b + u*u*u
}

func bezierSlope(u, a, b float32) float32 {
	inv := 1 - u
	return 3*inv*inv*a + 6*inv*u*(b-a) + 3*u*u*(1-b)
}

// setPetsLive 开关实时同步；状态写进 pets-options.json，下次启动恢复。
func (a *nativeApp) setPetsLive(on bool) {
	if a.petsState.live == on {
		return
	}
	a.petsState.live = on
	a.livePulseStart = time.Now()
	a.liveDotAt = time.Now()
	cfg := a.releaseConfig
	cfg.LiveSync = on
	// 顺带把详情卡当前状态写实，免得只翻个开关就把卡片状态写成默认值。
	cfg.DetailCollapsed = !a.petsState.detailOpen
	cfg.DetailSections = copyBoolMap(a.petsState.sections)
	a.releaseConfig = cfg
	_ = saveReleaseConfig(cfg)
	if !on {
		a.stopLiveWatcher()
		return
	}
	a.startLiveWatcher()
}

func (a *nativeApp) stopLiveWatcher() {
	if a.liveStop == nil {
		return
	}
	close(a.liveStop)
	a.liveStop = nil
}

// startLiveWatcher 起轮询；旧版只在「我的奇波 / 图鉴」页挂着定时器，
// 进这两页时会先静默对齐一次。
func (a *nativeApp) startLiveWatcher() {
	if a.liveStop != nil || a.win == nil || !a.petsState.live {
		return
	}
	if a.page.Get() != nativePagePets && a.page.Get() != nativePageCatalog {
		return
	}
	stop := make(chan struct{})
	a.liveStop = stop
	path := a.petSourcePath
	go a.watchPetsFile(stop, path, func(p string, size int64, mod time.Time) {
		a.win.Update(func() { a.applyLiveStat(p, size, mod) })
	})
	a.win.Update(a.applyLiveNow)
}

// applyLiveNow 是开启实时（或回到奇波页）时的立即对齐。
func (a *nativeApp) applyLiveNow() {
	if a.petSourcePath == "" {
		return
	}
	if info, err := os.Stat(a.petSourcePath); err == nil {
		a.applyLiveStat(a.petSourcePath, info.Size(), info.ModTime())
	}
}

// applyLiveStat 在 UI 线程决定要不要重读：页面不对就跳过且不记基线，
// 上次读取失败时即使 stat 没变也强制重读，避免卡在警告态。
func (a *nativeApp) applyLiveStat(path string, size int64, mod time.Time) {
	if !a.petsState.live {
		return
	}
	if a.page.Get() != nativePagePets && a.page.Get() != nativePageCatalog {
		return
	}
	if a.petsErr == nil && a.livePath == path && a.liveSize == size && a.liveMod.Equal(mod) {
		return
	}
	a.livePath, a.liveSize, a.liveMod = path, size, mod
	a.reloadPets(path)
}

// petsLiveInterval 是实时同步的轮询间隔；测试里会调小。
var petsLiveInterval = 2 * time.Second

// watchPetsFile 是实时同步的轮询循环：每轮只做一次 Stat，把结果交给 apply。
func (a *nativeApp) watchPetsFile(stop <-chan struct{}, path string, apply func(string, int64, time.Time)) {
	ticker := time.NewTicker(petsLiveInterval)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}

		if path != "" {
			if info, err := os.Stat(path); err == nil {
				apply(path, info.Size(), info.ModTime())
				continue
			}
		}
		// 没路径、或原文件不在了：看看配置是不是已经指到别的数据文件。
		found, err := readPetConfig()
		if err != nil || strings.TrimSpace(found) == "" {
			continue
		}
		path = strings.TrimSpace(found)
		if info, err := os.Stat(path); err == nil {
			apply(path, info.Size(), info.ModTime())
		}
	}
}

// reloadPets 只重读奇波快照，不动库存和加工；选中项没了就清空。
func (a *nativeApp) reloadPets(path string) {
	pets, err := loadNativePets(path)
	a.pets, a.petsErr = pets, err
	a.petSourcePath = path
	if info, statErr := os.Stat(path); statErr == nil {
		a.petSourceUpdated = info.ModTime().Format("2006-01-02 15:04")
	}
	a.recomputeRelease()
	a.petsState.collection.lastN = -1
	if a.petsState.selected != "" {
		found := false
		if a.pets != nil {
			for _, pet := range a.pets.Pets {
				if pet.GUID == a.petsState.selected {
					found = true
					break
				}
			}
		}
		if !found {
			a.petsState.selected = ""
		}
	}
}

func (a *nativeApp) petElementLabels() []string {
	labels := []string{"全部元素"}
	seen := map[string]bool{}
	if a.pets != nil {
		for _, pet := range a.pets.Pets {
			item := a.catalogItemByID(fmt.Sprint(pet.PetID))
			if item == nil {
				continue
			}
			for _, element := range item.Facets["元素"] {
				if element != "" && !seen[element] {
					seen[element] = true
					labels = append(labels, element)
				}
			}
		}
	}
	sort.Strings(labels[1:])
	return labels
}

func (a *nativeApp) petBoxes() []string {
	boxes := []string{}
	if a.pets != nil {
		for _, box := range a.pets.Boxes {
			name := strings.TrimSpace(box.Name)
			if name != "" {
				boxes = append(boxes, name)
			}
		}
		if len(boxes) > 0 {
			return boxes
		}
	}
	seen := map[string]bool{}
	if a.pets != nil {
		for _, pet := range a.pets.Pets {
			name := fallback(pet.BoxName, "未分小屋")
			if !seen[name] {
				seen[name] = true
				boxes = append(boxes, name)
			}
		}
	}
	return boxes
}

func (a *nativeApp) petHouseNav() {
	boxes := a.petBoxes()
	index := -1
	for i, name := range boxes {
		if name == a.petsState.box {
			index = i
			break
		}
	}
	slot := 1
	for _, pet := range a.filteredPets() {
		if pet.GUID == a.petsState.selected {
			slot = pet.BoxSlot
			break
		}
	}
	if slot <= 0 {
		slot = 1
	}
	title := fallback(a.petsState.box, "主力")
	position := fmt.Sprintf("%d / 20", slot)
	if a.petsState.box == "" {
		title = "全部小屋"
		count := len(boxes)
		if a.pets != nil && a.pets.BoxCount > 0 {
			count = a.pets.BoxCount
		}
		position = fmt.Sprintf("%d 间小屋", count)
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(40), s.Align(s.Center)).Children(func() {
		a.petHouseButton("‹", func() {
			if len(boxes) > 0 {
				prev := len(boxes) - 1
				if index >= 0 {
					prev = (index - 1 + len(boxes)) % len(boxes)
				}
				a.petsState.box = boxes[prev]
				a.petsState.selected = ""
			}
		})
		ui.Box().Style(s.Grow(1)).Children(func() {
			ui.Column().Style(s.Align(s.Center), s.Gap(1)).Children(func() {
				ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold))
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(position).Style(s.FontSize(10.5), s.TextColor(a.pal.muted))
			})
		})
		a.petHouseButton("›", func() {
			if len(boxes) > 0 {
				next := 0
				if index >= 0 {
					next = (index + 1) % len(boxes)
				}
				a.petsState.box = boxes[next]
				a.petsState.selected = ""
			}
		})
	})
}

func (a *nativeApp) petsContent(pets []nativePet, detailMaxHeight float32) {
	c := ui.Current()
	var selected *nativePet
	for i := range pets {
		if pets[i].GUID == a.petsState.selected {
			selected = &pets[i]
			break
		}
	}
	if selected == nil && len(pets) > 0 {
		a.petsState.selected = pets[0].GUID
		selected = &pets[0]
	}
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	width, _ := c.Size()
	const detailW float32 = 282
	const gap float32 = 16
	available := width - 72
	if a.petsState.detailOpen {
		available -= detailW + gap
	}
	if available < 300 {
		available = 300
	}
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(gap), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				a.petHouseNav()
				a.petsGrid(pets, available)
			})
			if a.petsState.detailOpen {
				a.petsSidePane(selected, detailMaxHeight)
			}
		})
	})
}

func (a *nativeApp) petsGrid(pets []nativePet, available float32) {
	if len(pets) == 0 {
		ui.Column().Style(s.Width(s.Fill), s.Padding(24, 0), s.Gap(6)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("—").Style(s.FontSize(24), s.TextColor(a.pal.muted))
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("没有匹配的奇波。").Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		})
		return
	}
	cols := int((available + petCardGap) / (petCardMinWidth + petCardGap))
	if cols < 1 {
		cols = 1
	}
	cardWidth := (available - float32(cols-1)*petCardGap) / float32(cols)
	a.petsState.collection.topInset = 12
	a.petsState.collection.render(len(pets), petCardGap, petCardMinWidth, cardWidth, petCardHeight, available, cols, func(i int) {
		a.petCard(&pets[i], cardWidth, petCardHeight)
	}, func(i int) {
		a.petListRow(&pets[i])
	})
}

func (a *nativeApp) petsSidePane(selected *nativePet, maxHeight float32) {
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.ScrollView().Style(s.Width(282), s.MaxHeight(maxHeight), s.Position(s.Sticky), s.Top(12), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(20), s.Overflow(s.Clip)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(14)).Children(func() {
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if selected == nil {
				// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("奇波详情").Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
				ui.Text("选择一只奇波").Style(s.FontSize(20), s.FontWeight(s.Bold))
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("点左侧卡片查看个体资料。").Style(s.FontSize(12), s.TextColor(a.pal.muted))
				return
			}
			a.petDetailPane(selected)
		})
	})
}

const (
	petCardMinWidth float32 = 146
	petCardGap      float32 = 10
	petCardHeight   float32 = 183
)

func (a *nativeApp) petCard(pet *nativePet, width, height float32) {
	c := ui.Current()
	selected := a.petsState.selected == pet.GUID
	border := a.pal.line
	bg := a.pal.paper
	if selected {
		border = a.pal.accent
		bg = a.pal.accentSoft
	}
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Width(width), s.Height(height), s.Radius(14), s.Background(bg), s.BorderWidth(1), s.BorderColor(border), s.Padding(10), s.Align(s.Stretch), s.Justify(s.Start)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(82)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(82), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					a.petArtElement(pet, 74, selected)
				})
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center)).Children(func() {
				ui.Text(pet.Name).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.MaxLines(1))
				// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
				if pet.IsLock {
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Icon(iconLock).Size(13, 13).Style(s.TextColor(a.pal.muted))
				}
			})
			item := a.catalogItemByID(fmt.Sprint(pet.PetID))
			number := fmt.Sprint(pet.PetID)
			if item != nil && item.Number != "" {
				number = item.Number
			}
			meta := fmt.Sprintf("Lv. %d · No. %s", pet.Lv, number)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(meta).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Grow(1), s.MaxLines(1))
			})
			ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
				grade := petGradeLetter(pet.GradeRank)
				// TODO(mygo 1.0): .TextColor(a.petGradeColor(pet.GradeRank)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(grade).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.petGradeColor(pet.GradeRank)))
				ui.Text(a.fmtCount(pet.Grade)).Style(s.FontSize(12), s.FontWeight(s.Bold))
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center), s.Padding(0), s.Overflow(s.Clip)).Children(func() {
				if pet.Rank > 0 {
					a.petFlagBadge(fmt.Sprintf("%d阶", pet.Rank), false)
				}
				for _, flag := range petFlags(pet) {
					a.petFlagBadge(flag, flag == "星彩")
				}
			})
		})
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() && !selected {
		// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
		b.BorderColor(a.pal.muted)
	}
	// TODO(mygo 1.0): this handler changes a.petsState.selected, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		a.petsState.selected = pet.GUID
		// TODO(mygo 1.0): c.Invalidate is gone: change a signal, and what reads it updates (from a goroutine, in c.Post)
		c.Invalidate()
	})
}

func (a *nativeApp) petBadge(text string, accent bool) {
	bg := a.pal.surface
	color := a.pal.muted
	if accent {
		bg = a.pal.accentSoft
		color = a.pal.accent
	}
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Padding(3, 10), s.Radius(12), s.Background(bg)).Children(func() {
		// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.NoWrap(true), s.TextColor(color))
	})
}

func (a *nativeApp) petPlainBadge(text string) {
	// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(text).Style(s.FontSize(9), s.TextColor(a.pal.accent))
}

func (a *nativeApp) petElementBadge(element string) {
	color := a.pal.muted
	bg := a.pal.surface
	switch element {
	case "火":
		color, bg = s.Hex("#b85c43"), s.Hex("#fbefe9")
	case "风":
		color, bg = s.Hex("#3f7d5a"), s.Hex("#eef7f1")
	case "地":
		color, bg = s.Hex("#8a6a3b"), s.Hex("#f7f1e8")
	case "木":
		color, bg = s.Hex("#4b7d3f"), s.Hex("#eef7ea")
	case "冰":
		color, bg = s.Hex("#4a7fa8"), s.Hex("#eef5fb")
	case "水":
		color, bg = s.Hex("#3f6fa8"), s.Hex("#edf3fb")
	case "雷":
		color, bg = s.Hex("#8a6aa8"), s.Hex("#f5eefb")
	case "光":
		color, bg = s.Hex("#9a7a2e"), s.Hex("#fbf5e6")
	case "暗":
		color, bg = s.Hex("#5a5570"), s.Hex("#f0eef5")
	}
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Height(22), s.MinWidth(22), s.Padding(0, 5), s.Radius(6), s.Background(bg), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(element).Style(s.FontSize(11), s.NoWrap(true), s.TextColor(color))
	})
}

func (a *nativeApp) petReasonBadge(text string) {
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Padding(2, 8), s.Radius(12), s.BorderWidth(1), s.BorderColor(a.pal.line)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(11), s.NoWrap(true), s.TextColor(a.pal.muted))
	})
}

func (a *nativeApp) petFlagBadge(text string, star bool) {
	color := s.Hex("#8a5a33")
	bg := s.Hex("#f2e7d8")
	if star {
		color = s.Hex("#3f8a63")
		bg = s.Hex("#eef7f1")
	}
	ui.Box().Style(s.Padding(1, 5), s.Radius(4), s.Background(bg)).Children(func() {
		ui.Text(text).Style(s.FontSize(10), s.NoWrap(true), s.TextColor(color))
	})
}

func (a *nativeApp) petGradeColor(rank int) s.Color {
	if rank >= 7 {
		return s.Hex("#8a7635")
	}
	if rank == 6 {
		return a.pal.ink
	}
	return a.pal.muted
}

func (a *nativeApp) petListRow(pet *nativePet) {
	selected := a.petsState.selected == pet.GUID
	bg := a.pal.paper
	if selected {
		bg = a.pal.accentSoft
	}
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(64), s.Radius(10), s.Background(bg), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Padding(8, 10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			a.image(a.petArt(pet, 0), 44, 44, nativeInitial(pet.Name))
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				// TODO(mygo 1.0): .Ellipsis(pet.Name) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(pet.Name).Style(s.FontSize(13), s.FontWeight(s.Bold), s.Ellipsis(pet.Name))
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Textf("Lv.%d · %s · 总评 %s", pet.Lv, fallback(pet.BoxName, "未分小屋"), a.fmtCount(pet.Grade)).Style(s.FontSize(10.5), s.TextColor(a.pal.muted))
			})
			// TODO(mygo 1.0): .TextColor(a.petGradeColor(pet.GradeRank)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(petGradeLetter(pet.GradeRank)).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.petGradeColor(pet.GradeRank)))
		})
	})
	// TODO(mygo 1.0): this handler changes a.petsState.selected, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		a.petsState.selected = pet.GUID
	})
}

func (a *nativeApp) petDetailPane(pet *nativePet) {
	item := a.catalogItemByID(fmt.Sprint(pet.PetID))
	number := fmt.Sprint(pet.PetID)
	element := ""
	if item != nil {
		if item.Number != "" {
			number = item.Number
		}
		if values := item.Facets["元素"]; len(values) > 0 {
			element = values[0]
		}
	}

	// TODO(mygo 1.0): .Background(a.pal.petHero) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Width(s.Fill), s.Height(138), s.Padding(13), s.Background(a.pal.petHero), s.Radius(11)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("No. "+number).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(a.pal.muted))
				// TODO(mygo 1.0): .Ellipsis(pet.Name) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(pet.Name).Style(s.FontSize(19), s.FontWeight(s.Bold), s.Ellipsis(pet.Name))
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(petRoleText(item)).Style(s.FontSize(12), s.TextColor(a.pal.muted))
				if element != "" {
					a.petElementBadge(element)
				}
			})
			ui.Box().Style(s.Width(92)).Children(func() {
				a.petArtElement(pet, 92, true)
			})
		})
	})

	tier, tierLabel, reasons := a.petRelease(*pet)
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center), s.Margin(2, 0, 0, 0)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("放生评估").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
		a.petBadge("● "+tierLabel, false)
	})
	ui.ScrollView().Style(s.Direction(s.Horizontal), s.Overflow(s.ScrollX), s.Height(26), s.Margin(2, 0, 0, 0)).Children(func() {
		ui.Row().Style(s.Gap(5)).Children(func() {
			for _, reason := range reasons {
				a.petReasonBadge(reason)
			}
			if len(reasons) == 0 {
				a.petReasonBadge("暂无判定")
			}
		})
	})
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if tier != "" {
		listed := false
		for _, id := range a.releaseConfig.WhitelistSpeciesIDs {
			if id == pet.PetID {
				listed = true
				break
			}
		}
		label := "本物种加入保护白名单"
		if listed {
			label = "本物种已在保护白名单"
		}
		// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		b := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(34), s.Margin(7, 0, 0, 0), s.Radius(8), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(s.FontSize(11.5), s.TextColor(a.pal.ink))
		})
		// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
		if b.Clicked() && !listed {
			a.addSpeciesToWhitelist(pet.PetID)
		}
	}

	a.petPlainSectionTitle("个体资料")
	rows := []detailRow{
		{Label: "等级", Value: fmt.Sprintf("%d / 70", pet.Lv)},
		{Label: "总评", Value: fmt.Sprintf("%s · %s", petGradeLetter(pet.GradeRank), a.fmtCount(pet.Grade))},
		{Label: "突破阶段", Value: map[bool]string{true: fmt.Sprintf("%d 阶", pet.Rank), false: "未突破"}[pet.Rank > 0]},
		{Label: "天资皇冠", Value: petCrownName(pet.PetTalentID)},
		{Label: "小屋", Value: fallback(pet.BoxName, "未放入小屋")},
		{Label: "槽位", Value: fmt.Sprintf("%d 号位", pet.BoxSlot)},
		{Label: "锁定", Value: map[bool]string{true: "已锁定", false: "否"}[pet.IsLock]},
		{Label: "好感度", Value: fmt.Sprintf("Lv.%d · 经验 %s", pet.FavorLV, a.fmtCount(pet.FavorVal))},
		{Label: "出战角色", Value: a.petHeroName(pet)},
		{Label: "捕获星结卡", Value: a.petCatchName(pet.CatchItem)},
		{Label: "骑乘速度", Value: map[bool]string{true: a.fmtCount(pet.MountSpeed), false: "不可骑乘"}[pet.MountSpeed > 0]},
	}
	a.petInfoGrid(rows)

	a.petSectionTitle(fmt.Sprintf("技能（%d）", len(a.petActiveSkills(pet))), "", "skills")
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.petsState.sections["skills"] {
		for _, skill := range a.petActiveSkills(pet) {
			info := a.petSkillInfo(skill.SkillID)
			a.petSkillRow(info.Name, petElementName(info.Element), skill.SkillLV)
		}
		if len(a.petActiveSkills(pet)) == 0 {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("暂无技能").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Padding(4, 0))
		}
	}

	a.petSectionTitle("六维面板", "", "six")
	if a.petsState.sections["six"] {
		for _, row := range a.petSixRows(pet) {
			a.petKeyValueRow(row.Label, row.Value)
		}
	}

	a.petSectionTitle("词条", "", "genes")
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.petsState.sections["genes"] {
		if len(pet.Genes) == 0 {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("暂无词条").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Padding(4, 0))
		}
		for _, gene := range pet.Genes {
			name := a.petGeneName(gene.GeneID)
			a.petKeyValueRow(name, fmt.Sprintf("Lv.%d", gene.GeneLV))
		}
	}

	a.petSectionTitle("天赋", "", "talents")
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.petsState.sections["talents"] {
		if len(pet.TalentIDs) == 0 {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("暂无天赋").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Padding(4, 0))
		}
		for _, id := range pet.TalentIDs {
			talent := a.petTalent(id)
			ui.Column().Style(s.Width(s.Fill), s.Padding(3, 0), s.Gap(2)).Children(func() {
				ui.Textf("%s Lv.%d", fallback(talent.Name, fmt.Sprintf("天赋 #%d", id)), talent.Level).Style(s.FontSize(11), s.FontWeight(s.Bold))
				if talent.Desc != "" {
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(talent.Desc).Style(s.FontSize(10), s.TextColor(a.pal.muted), s.LineHeight(1.45))
				}
			})
		}
	}

	a.petSectionTitle("家园工种", "", "labor")
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.petsState.sections["labor"] {
		if len(pet.Labor) == 0 {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("暂无家园工种").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Padding(4, 0))
		}
		for _, labor := range pet.Labor {
			a.petKeyValueRow(a.petLaborName(labor.LaborID), fmt.Sprintf("Lv.%d", labor.LaborGrade))
		}
	}

	a.petSectionTitle("进化路线", "", "evolution")
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.petsState.sections["evolution"] {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("本地图鉴暂无进化链数据").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Padding(4, 0))
	}

	a.petSectionTitle("图鉴资料", "", "species")
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.petsState.sections["species"] {
		item := a.catalogItemByID(fmt.Sprint(pet.PetID))
		if item == nil {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("暂无图鉴资料").Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Padding(4, 0))
			return
		}
		for _, key := range []string{"元素", "阶段", "种族", "体型", "奇波类型", "骑乘类型", "捕捉地图", "牧场产物"} {
			if values := item.Facets[key]; len(values) > 0 {
				a.petKeyValueRow(key, nativeJoin(values, " · "))
			}
		}
	}
}

func (a *nativeApp) petPlainSectionTitle(title string) {
	// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.accent), s.Margin(6, 0, 4, 0))
}

func (a *nativeApp) petSectionTitle(title, note, key string) {
	open := a.petsState.sections[key]
	// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(28), s.Margin(14, 0, 0, 0), s.Padding(9, 0, 0, 0), s.BorderColor(a.pal.line), s.BorderWidth(1, 0, 0, 0)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.accent), s.Grow(1))
			if note != "" {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(note).Style(s.FontSize(10), s.TextColor(a.pal.muted))
			}
			chevron := "⌄"
			if open {
				chevron = "⌃"
			}
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(chevron).Style(s.FontSize(13), s.TextColor(a.pal.muted))
		})
	})
	// TODO(mygo 1.0): this handler changes a.petsState.sections[key], which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		a.petsState.sections[key] = !open
	})
}

func (a *nativeApp) petInfoGrid(rows []detailRow) {
	for i := 0; i < len(rows); i += 2 {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			a.petInfoCell(rows[i])
			if i+1 < len(rows) {
				a.petInfoCell(rows[i+1])
			} else {
				ui.Box().Style(s.Grow(1))
			}
		})
	}
}

func (a *nativeApp) petInfoCell(row detailRow) {
	// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1), s.Padding(1, 0), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(row.Label).Style(s.FontSize(11), s.LineHeight(1.15), s.TextColor(a.pal.muted))
		ui.Text(fallback(row.Value, "—")).Style(s.FontSize(13), s.LineHeight(1.15), s.MaxLines(1))
	})
}

func (a *nativeApp) petKeyValueRow(label, value string) {
	ui.Row().Style(s.Width(s.Fill), s.Padding(3, 0)).Children(func() {
		ui.Text(label).Style(s.FontSize(10.5), s.Grow(1), s.Ellipsis(label))
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(value).Style(s.FontSize(10.5), s.TextColor(a.pal.muted))
	})
}

func (a *nativeApp) petSkillRow(name, element string, level int) {
	ui.Row().Style(s.Width(s.Fill), s.Height(24), s.Padding(1, 0), s.Gap(7), s.Align(s.Center)).Children(func() {
		ui.Text(name).Style(s.FontSize(12), s.Grow(1), s.MaxLines(1))
		if element != "" {
			a.petElementBadge(element)
		}
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("Lv.%d", level).Style(s.FontSize(11), s.TextColor(a.pal.muted))
	})
}

func (a *nativeApp) petActiveSkills(pet *nativePet) []nativePetSkill {
	out := make([]nativePetSkill, 0, len(pet.Skill))
	for _, skill := range pet.Skill {
		switch skill.Slot {
		case 1, 2, 101, 206, 601:
			out = append(out, skill)
		}
	}
	if len(out) == 0 {
		out = append(out, pet.Skill...)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Slot < out[j].Slot })
	return out
}

func (a *nativeApp) petSkillInfo(id int) nativePetSkillInfo {
	if a.pets != nil {
		if info, ok := a.pets.SkillInfo[fmt.Sprint(id)]; ok {
			return info
		}
	}
	return nativePetSkillInfo{}
}

func (a *nativeApp) petSixRows(pet *nativePet) []detailRow {
	rows := []detailRow{}
	seen := map[string]bool{}
	for _, item := range pet.Comprehension {
		name := fmt.Sprintf("属性 #%d", item.AttrID)
		if a.pets != nil {
			if label := a.pets.SixDimNames[fmt.Sprint(item.AttrID)]; label != "" {
				name = label
			}
		}
		seen[fmt.Sprint(item.AttrID)] = true
		rows = append(rows, detailRow{Label: name, Value: fmt.Sprintf("%s · Lv.%d", petSixGrade(item.Level), item.Level)})
	}
	for attr, value := range pet.Panel {
		if seen[attr] || value == 0 {
			continue
		}
		name := fmt.Sprintf("属性 #%s", attr)
		if a.pets != nil {
			if label := a.pets.SixDimNames[attr]; label != "" {
				name = label
			}
		}
		rows = append(rows, detailRow{Label: name, Value: fmt.Sprintf("面板 %s", a.fmtCount(value))})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Label < rows[j].Label })
	return rows
}

func (a *nativeApp) petTalent(id int64) nativePetTalent {
	if a.pets != nil {
		if talent, ok := a.pets.HomeTalents[fmt.Sprint(id)]; ok {
			return talent
		}
	}
	return nativePetTalent{}
}

func (a *nativeApp) petGeneName(id int) string {
	if a.pets != nil {
		if name := a.pets.GeneNames[fmt.Sprint(id)]; name != "" {
			return name
		}
	}
	return fmt.Sprintf("词条 #%d", id)
}

func (a *nativeApp) petLaborName(id int) string {
	if a.pets != nil {
		if name := a.pets.LaborNames[fmt.Sprint(id)]; name != "" {
			return name
		}
	}
	return fmt.Sprintf("工种 #%d", id)
}

func (a *nativeApp) petHeroName(pet *nativePet) string {
	id := strings.TrimSpace(fmt.Sprint(pet.HeroID))
	if id == "" || id == "0" || id == "<nil>" {
		return "未绑定"
	}
	if a.pets != nil {
		if hero, ok := a.pets.HeroNames[id]; ok && strings.TrimSpace(hero.Name) != "" {
			return hero.Name
		}
	}
	return "已绑定"
}

func (a *nativeApp) petCatchName(id int64) string {
	if id <= 0 {
		return "无瑕的星结卡"
	}
	if a.pets != nil {
		if name := a.pets.CatchItemNames[fmt.Sprint(id)]; strings.TrimSpace(name) != "" {
			return name
		}
	}
	return fmt.Sprintf("星结卡 #%d", id)
}

func (a *nativeApp) petAssignment(pet nativePet) string {
	if pet.RanchBlockID > 0 {
		return "牧场在岗"
	}
	if pet.InHomeHub || pet.WorkBuildID > 0 {
		if name := a.petBuildingName(pet.WorkBuildID); name != "" {
			return name
		}
		return "劳作在岗"
	}
	return "未派驻"
}

func (a *nativeApp) petBuildingName(id int64) string {
	if a.pets != nil {
		return a.pets.BuildNames[fmt.Sprint(id)]
	}
	return ""
}

// petRelease 读重算好的判定结果；规则在 release.go 里。
func (a *nativeApp) petRelease(pet nativePet) (string, string, []string) {
	verdict, ok := a.releaseVerdicts[pet.GUID]
	if !ok {
		return "", "", nil
	}
	texts := make([]string, 0, len(verdict.Reasons))
	for _, reason := range verdict.Reasons {
		texts = append(texts, reason.Text)
	}
	return verdict.Tier, verdict.Label, texts
}

func (a *nativeApp) petArt(pet *nativePet, frame int) string {
	if a.settings.PetArtStyle == "hd" {
		if item := a.catalogItemByID(fmt.Sprint(pet.PetID)); item != nil {
			if path := nativeCatalogArtPath(*item); path != "" {
				return path
			}
		}
	}
	frames := nativePetPixelFrames(pet.PetID, pet.Color)
	if len(frames) > 0 {
		return frames[frame%len(frames)]
	}
	if item := a.catalogItemByID(fmt.Sprint(pet.PetID)); item != nil {
		return nativeCatalogArtPath(*item)
	}
	return ""
}

// petArtElement draws the pixel sprite. The selected one animates its 8 frames
// at 100ms each through the painter, so a frame repaints only the sprite
// instead of rebuilding the whole 458-card page.
func (a *nativeApp) petArtElement(pet *nativePet, size float32, animate bool) {
	if a.settings.PetArtStyle == "hd" {
		a.image(a.petArt(pet, 0), size, size, nativeInitial(pet.Name))
		return
	}
	frames := nativePetPixelFrames(pet.PetID, pet.Color)
	if !animate || len(frames) < 2 {
		a.image(a.petArt(pet, 0), size, size, nativeInitial(pet.Name))
		return
	}
	key := fmt.Sprintf("%d:%d", pet.PetID, pet.Color)
	if a.petAnimKey != key || a.petAnimStart.IsZero() {
		a.petAnimKey = key
		a.petAnimStart = time.Now()
	}
	start := a.petAnimStart
	ui.Box().Style(s.Width(size), s.Height(size)).Draw(func(p *ui.Painter, r ui.Rect) {
		frame := int(time.Since(start)/(100*time.Millisecond)) % len(frames)
		if bmp := a.assets.pixelBitmap(frames[frame], int(size)); bmp != nil {
			p.Image(bmp, r, ui.Contain)
		}
		p.RepaintAfter(100 * time.Millisecond)
	})
}

func (a *nativeApp) catalogItemByID(id string) *nativeCatalogItem {
	if a.catalog == nil {
		return nil
	}
	for i := range a.catalog.Items {
		if a.catalog.Items[i].ID == id {
			return &a.catalog.Items[i]
		}
	}
	return nil
}

func petGradeLetter(rank int) string {
	letters := []string{"", "F", "E", "D", "C", "B", "A", "S", "SS", "SSS"}
	if rank > 0 && rank < len(letters) {
		return letters[rank]
	}
	return "—"
}

func petRollGrade(level int) string {
	return petGradeLetter(level)
}

func petSixGrade(level int) string {
	return petGradeLetter(level)
}

func petCrownName(talentID int) string {
	names := map[int]string{6: "幻彩皇冠", 5: "金色皇冠", 4: "银色皇冠", 3: "铜色皇冠"}
	if name, ok := names[talentID]; ok {
		return fmt.Sprintf("%s（%d 档）", name, talentID)
	}
	if talentID > 0 {
		return fmt.Sprintf("无皇冠（%d 档）", talentID)
	}
	return "—"
}

func petFlags(pet *nativePet) []string {
	star := pet.Special&4 != 0
	flags := []string{}
	if star {
		flags = append(flags, "星彩")
	}
	if pet.Color > 0 || (!star && pet.IsColor) {
		flags = append(flags, "异色")
	}
	if pet.IsFlash {
		flags = append(flags, "闪光")
	}
	if pet.IsSpecial && len(flags) == 0 {
		flags = append(flags, "特殊")
	}
	return flags
}

func petElementName(elements []int) string {
	if len(elements) == 0 {
		return "无"
	}
	names := []string{"无", "火", "风", "地", "木", "冰", "水", "雷", "光", "暗"}
	index := elements[0]
	if index >= 0 && index < len(names) {
		return names[index]
	}
	return "无"
}

func petRoleText(item *nativeCatalogItem) string {
	if item == nil {
		return "本地奇波"
	}
	for _, key := range []string{"战斗定位", "定位"} {
		if values := item.Facets[key]; len(values) > 0 {
			return values[0]
		}
	}
	return "本地奇波"
}

func gradeRankText(rank int) string {
	return petGradeLetter(rank)
}

func atoiSafe(value string) int {
	var n int
	fmt.Sscan(value, &n)
	return n
}
