package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var petSixFilterNames = []string{"生命", "攻击", "防御", "暴击率", "破韧值", "超限强度"}

var petGradeChoices = []string{"不限", "F", "E", "D", "C", "B", "A", "S", "SS", "SSS"}

// 选择评级时从高到低展示，读起来更顺手；索引仍按 petGradeChoices 的低到高算。
var petGradeChoicesDesc = []string{"SSS", "SS", "S", "A", "B", "C", "D", "E", "F"}

func petGradeIndex(grade string) int {
	for i, value := range petGradeChoices[1:] {
		if value == grade {
			return i
		}
	}
	return -1
}

func (a *nativeApp) petSixLevels(pet nativePet) map[string]int {
	out := map[string]int{}
	if a.pets == nil {
		return out
	}
	for _, item := range pet.Comprehension {
		name := a.pets.SixDimNames[strconv.Itoa(item.AttrID)]
		if name != "" {
			out[name] = item.Level
		}
	}
	return out
}

func (a *nativeApp) petSpecialKinds(pet nativePet) map[string]bool {
	star := pet.Special&4 != 0
	return map[string]bool{
		"星彩": star,
		"异色": pet.Color > 0 || (!star && pet.IsColor),
		"闪光": pet.IsFlash,
	}
}

func (a *nativeApp) petMatchesAdvancedFilter(pet nativePet) bool {
	f := &a.petsState.filter
	if high := atoiSafe(f.High); high > 0 {
		count := 0
		for _, item := range pet.Comprehension {
			if petGradeIndex(petSixGrade(item.Level)) >= petGradeIndex("S") {
				count++
			}
		}
		if count < high {
			return false
		}
	}
	if favor := atoiSafe(f.Favor); favor > 0 && pet.FavorLV < favor {
		return false
	}
	if len(f.Six) > 0 {
		levels := a.petSixLevels(pet)
		for name, grades := range f.Six {
			if len(grades) == 0 {
				continue
			}
			level, ok := levels[name]
			if !ok || !grades[petSixGrade(level)] {
				return false
			}
		}
	}
	if len(f.Values["工种"]) > 0 {
		minimum := atoiSafe(f.LaborScore)
		matched := false
		for _, labor := range pet.Labor {
			if f.Values["工种"][a.petLaborName(labor.LaborID)] && labor.LaborGrade >= minimum {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	if len(f.Values["天赋"]) > 0 {
		minimum := atoiSafe(f.TalentLv)
		matched := false
		for _, id := range pet.TalentIDs {
			talent := a.petTalent(id)
			if talent.Name != "" && f.Values["天赋"][talent.Name] && talent.Level >= minimum {
				matched = true
				break
			}
		}
		if !matched {
			return false
		}
	}
	if len(f.Values["骑乘"]) > 0 {
		item := a.catalogItemByID(fmt.Sprint(pet.PetID))
		matched := false
		if item != nil {
			for _, mount := range item.Facets["骑乘类型"] {
				if f.Values["骑乘"][mount] {
					matched = true
					break
				}
			}
		}
		if !matched {
			return false
		}
	}
	if speed := atoiSafe(f.Speed); speed > 0 && pet.MountSpeed < float64(speed) {
		return false
	}
	if len(f.Values["特殊"]) == 0 {
		return true
	}
	kinds := a.petSpecialKinds(pet)
	if !f.SpecialAll {
		for kind := range f.Values["特殊"] {
			if kinds[kind] {
				return true
			}
		}
		return false
	}
	variantOK := false
	hasVariant := false
	for _, kind := range []string{"星彩", "异色"} {
		if f.Values["特殊"][kind] {
			hasVariant = true
			if kinds[kind] {
				variantOK = true
			}
		}
	}
	if hasVariant && !variantOK {
		return false
	}
	for kind := range f.Values["特殊"] {
		if kind != "星彩" && kind != "异色" && !kinds[kind] {
			return false
		}
	}
	return true
}

func (a *nativeApp) petFilterLaborOptions() []string {
	seen := map[string]bool{}
	values := []string{}
	if a.pets != nil {
		for _, pet := range a.pets.Pets {
			for _, labor := range pet.Labor {
				name := a.petLaborName(labor.LaborID)
				if name != "" && !seen[name] {
					seen[name] = true
					values = append(values, name)
				}
			}
		}
	}
	sort.Strings(values)
	return values
}

func (a *nativeApp) petFilterTalentOptions() []string {
	seen := map[string]bool{}
	values := []string{}
	if a.pets != nil {
		for _, pet := range a.pets.Pets {
			for _, id := range pet.TalentIDs {
				talent := a.petTalent(id)
				if talent.Name != "" && !seen[talent.Name] {
					seen[talent.Name] = true
					values = append(values, talent.Name)
				}
			}
		}
	}
	sort.Strings(values)
	return values
}

func (a *nativeApp) petFilterMountOptions() []string {
	seen := map[string]bool{}
	values := []string{}
	if a.pets != nil {
		for _, pet := range a.pets.Pets {
			item := a.catalogItemByID(fmt.Sprint(pet.PetID))
			if item == nil {
				continue
			}
			for _, mount := range item.Facets["骑乘类型"] {
				if mount != "" && !seen[mount] {
					seen[mount] = true
					values = append(values, mount)
				}
			}
		}
	}
	sort.Strings(values)
	return values
}

// petFilterCardPad 是分组卡片左右的内边距；栅格按它算列宽，改这里两处同时生效。
const petFilterCardPad = 26

// petFilterCard 是一张分组卡片：标题 + 内容，内边距左右对称。
func (a *nativeApp) petFilterCard(title string, body func()) {
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(s.Width(s.Fill), s.Padding(10, petFilterCardPad, 14, petFilterCardPad), s.Gap(10), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(12)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(title).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.muted))
		body()
	})
}

// petFilterField 是「标签 + 控件」的一格，标签与控件之间留 6。
func (a *nativeApp) petFilterField(label string, width float32, body func()) {
	ui.Column().Style(s.Width(width), s.Gap(6)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(12), s.TextColor(a.pal.muted))
		body()
	})
}

// petFilterSingleSelect 是单选菜单：trigger 显示当前值，弹层里是 radio 行。
func (a *nativeApp) petFilterSingleSelect(key string, current *string, options []string, width float32) bool {
	before := *current
	height := float32(len(options)*33 + 2)
	a.petFilterMenu(key, width, height, *current, false, func() {
		for _, option := range options {
			value := option
			a.petFilterOptionRow(width-10, value, value == before, true, func() {
				*current = value
				a.petsState.filterDraft.Open = ""
			})
		}
	})
	return *current != before
}

func (a *nativeApp) petFilterNumeric(value *string, width float32) {
	ui.TextInput(value).Placeholder("不限").Style(s.Width(width), s.Height(38), s.Radius(8), s.Padding(0, 14))
}

func (a *nativeApp) petFilterPage(panel ui.Element) {
	f := &a.petsState.filterDraft
	// 内容栅格：面板 560，左右各 19；滚动区右侧多留 10 给滚动条；
	// 卡片左右各 16 的内边距之后按列均分，不再写死每列宽度。
	const (
		scrollW = 522
		colGap2 = 14
		colGap3 = 12
	)
	contentW := float32(scrollW - 5 - 15)
	cardInner := contentW - petFilterCardPad*2
	col2 := (cardInner - colGap2) / 2
	col3 := (cardInner - colGap3*2) / 3
	panel.Width(560).Height(800).Padding(19).Background(a.pal.paper).Radius(18).Clip().
		Shadow(0, 12, 36, 0, s.RGBA(0, 0, 0, 0.32)).Children(func() {
		ui.Row().Style(s.Width(522), s.Height(32), s.Margin(0, 0, 13, 0), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text("个体筛选").Style(s.FontSize(20), s.FontWeight(s.Bold))
			closeBtn := ui.ButtonBase().Style(s.Width(32), s.Height(32), s.Radius(16), s.Background(s.RGBA(128, 128, 128, 0.11)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("×").Style(s.FontSize(16), s.TextColor(a.pal.muted))
			})
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if closeBtn.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				closeBtn.Background(s.RGBA(128, 128, 128, 0.18))
			}
			// TODO(mygo 1.0): this handler changes a.petsState.filterOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			closeBtn.OnClick(func() {
				a.petsState.filterOpen = false
			})
		})

		ui.ScrollView().Style(s.Width(scrollW), s.Height(657), s.Padding(1, 15, 4, 5)).Children(func() {
			ui.Column().Style(s.Width(contentW), s.Gap(12)).Children(func() {
				a.petFilterCard("评级与好感", func() {
					ui.Row().Style(s.Gap(colGap2)).Children(func() {
						a.petFilterField("S 级及以上数量", col2, func() {
							labels := []string{"不限", "至少 1 项", "至少 2 项", "至少 3 项", "至少 4 项", "至少 5 项"}
							current := "不限"
							if n := atoiSafe(f.High); n > 0 && n < len(labels) {
								current = labels[n]
							}
							if a.petFilterSingleSelect("high", &current, labels, col2) {
								if current == "不限" {
									f.High = ""
								} else {
									for i, label := range labels {
										if label == current {
											f.High = strconv.Itoa(i)
										}
									}
								}
							}
						})
						a.petFilterField("最低好感等级", col2, func() {
							a.petFilterNumeric(&f.Favor, col2)
						})
					})

					ui.Column().Style(s.Gap(8)).Children(func() {
						for row := 0; row < 2; row++ {
							ui.Row().Style(s.Gap(colGap3)).Children(func() {
								for col := 0; col < 3; col++ {
									index := row*3 + col
									name := petSixFilterNames[index]
									a.petFilterField(name+"评级", col3, func() {
										grades := f.Six[name]
										if grades == nil {
											grades = map[string]bool{}
										}
										f.Six[name] = a.petFilterMulti("six:"+name, "不限", petGradeChoicesDesc, col3, grades)
									})
								}
							})
						}
					})
				})

				a.petFilterCard("家园工种和天赋", func() {
					ui.Row().Style(s.Gap(colGap2)).Children(func() {
						a.petFilterField("家园工种", col2, func() {
							f.Values["工种"] = a.petFilterMulti("labor", "全部工种", a.petFilterLaborOptions(), col2, f.Values["工种"])
						})
						a.petFilterField("最低工种评分", col2, func() {
							a.petFilterNumeric(&f.LaborScore, col2)
						})
					})
					ui.Row().Style(s.Gap(colGap2)).Children(func() {
						a.petFilterField("家园天赋", col2, func() {
							f.Values["天赋"] = a.petFilterMulti("talent", "全部天赋", a.petFilterTalentOptions(), col2, f.Values["天赋"])
						})
						a.petFilterField("最低天赋等级", col2, func() {
							a.petFilterNumeric(&f.TalentLv, col2)
						})
					})
				})

				a.petFilterCard("骑乘", func() {
					ui.Row().Style(s.Gap(colGap2)).Children(func() {
						a.petFilterField("骑乘方式", col2, func() {
							f.Values["骑乘"] = a.petFilterMulti("mount", "全部骑乘", a.petFilterMountOptions(), col2, f.Values["骑乘"])
						})
						a.petFilterField("最低骑乘速度", col2, func() {
							a.petFilterNumeric(&f.Speed, col2)
						})
					})
				})

				a.petFilterCard("特殊类型", func() {
					ui.Row().Style(s.Gap(16), s.Align(s.Center)).Children(func() {
						for _, kind := range []string{"星彩", "异色", "闪光"} {
							checked := f.Values["特殊"][kind]
							before := checked
							// TODO(mygo 1.0): ui.Checkbox takes a signal in 1.0, not a pointer: keep checked in a *ui.Signal and pass it
							ui.Checkbox(&checked, kind)
							if checked != before {
								if checked {
									f.toggle("特殊", kind, false)
								} else {
									delete(f.Values["特殊"], kind)
								}
							}
						}
						mode := "满足任一"
						if f.SpecialAll {
							mode = "同时满足"
						}
						ui.Box().Style(s.Grow(1))
						if a.petFilterSingleSelect("specialMode", &mode, []string{"满足任一", "同时满足"}, 120) {
							f.SpecialAll = mode == "同时满足"
						}
					})
					// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
					if f.Values["特殊"]["星彩"] && f.Values["特殊"]["异色"] && f.SpecialAll {
						// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text("星彩与异色互斥，同时勾选时按「二选一」处理。").Style(s.FontSize(10.5), s.TextColor(a.pal.muted))
					}
				})
			})
		})

		// TODO(mygo 1.0): .Background(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Box().Style(s.Width(scrollW), s.Height(1), s.Margin(8, 0, 0, 0), s.Background(a.pal.line))
		ui.Row().Style(s.Width(scrollW), s.Height(51), s.Padding(10, 0, 0, 0), s.Align(s.Start), s.Justify(s.SpaceBetween)).Children(func() {
			clear := ui.ButtonBase().Style(s.Height(38), s.Padding(11, 0), s.Radius(8), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("清空条件").Style(s.FontSize(13), s.TextColor(a.pal.muted))
			})
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if clear.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				clear.Background(a.pal.hover)
			}
			clear.OnClick(func() {
				f.clear()
			})

			// TODO(mygo 1.0): .Background(a.pal.accentFill) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			apply := ui.ButtonBase().Style(s.Width(108), s.Height(38), s.Padding(15, 0), s.Radius(8), s.Background(a.pal.accentFill), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("应用筛选").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.paper))
			})
			// TODO(mygo 1.0): this handler changes a.petsState.filter, a.petsState.collection.lastN, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			apply.OnClick(func() {
				a.petsState.filter = a.petsState.filterDraft.clone()
				a.petsState.collection.lastN = -1
				a.petsState.filterOpen = false
			})
		})
	})
}

// petChevron 画下拉箭头：一条 10×6 的折线，收起朝下、展开朝上，圆头收笔。
func (a *nativeApp) petChevron(open bool) {
	ui.Box().Size(10, 6).Style(s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		var path ui.Path
		if open {
			path.MoveTo(r.X, r.Y+r.H*0.85)
			path.LineTo(r.X+r.W*0.5, r.Y+r.H*0.15)
			path.LineTo(r.X+r.W, r.Y+r.H*0.85)
		} else {
			path.MoveTo(r.X, r.Y+r.H*0.15)
			path.LineTo(r.X+r.W*0.5, r.Y+r.H*0.85)
			path.LineTo(r.X+r.W, r.Y+r.H*0.15)
		}
		p.StrokePath(&path, 1.6, a.pal.muted)
	})
}

// petFilterMenu 画 trigger 和它的弹层外壳；rows 在打开时才构建。
func (a *nativeApp) petFilterMenu(key string, width, height float32, summary string, mutedSummary bool, rows func()) {
	open := a.petsState.filterDraft.Open == key
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	trigger := ui.ButtonBase().Style(s.Width(width), s.Height(38), s.Padding(0, 14), s.Radius(8), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(a.pal.paper), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
		color := a.pal.ink
		if mutedSummary {
			color = a.pal.muted
		}
		// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(summary).Style(s.FontSize(13), s.TextColor(color), s.Ellipsis(summary))
		a.petChevron(open)
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if trigger.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		trigger.Background(a.pal.hover)
	}
	// TODO(mygo 1.0): this handler changes a.petsState.filterDraft.Open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	trigger.OnClick(func() {
		if open {
			a.petsState.filterDraft.Open = ""
		} else {
			a.petsState.filterDraft.Open = key
		}
	})
	popped := a.petsState.filterDraft.Open == key
	// TODO(mygo 1.0): ui.PopoverBase takes a signal in 1.0, not a pointer: keep popped in a *ui.Signal and pass it
	ui.PopoverBase(trigger, &popped, func(panel ui.Element) {
		viewHeight := height
		if viewHeight > 240 {
			viewHeight = 240
		}
		panel.Width(width)
		// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(s.Width(width), s.Padding(5), s.Gap(1), s.Margin(4, 0, 0, 0), s.Radius(14), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Overflow(s.Clip), s.Shadow(s.BoxShadow{X: 0, Y: 10, Blur: 26, Spread: 0, Color: s.RGBA(0, 0, 0, 0.20)})).Children(func() {
			ui.List(a.petFilterListState(key), 1, func(int) {
				ui.Column().Style(s.Width(width-10), s.Height(height), s.Gap(1)).Children(rows)
			}).Style(s.Height(viewHeight))
		})
	})
	if !popped && a.petsState.filterDraft.Open == key {
		a.petsState.filterDraft.Open = ""
	}
}

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
// petFilterListState 让每个选择弹层有自己的滚动位置，重建弹层时不丢。
func (a *nativeApp) petFilterListState(key string) *ui.ListState {
	if a.petsState.menus == nil {
		a.petsState.menus = map[string]*ui.ListState{}
	}
	state := a.petsState.menus[key]
	if state == nil {
		state = &ui.ListState{}
		a.petsState.menus[key] = state
	}
	return state
}

// petFilterOptionRow 是一整行可点的选择项：左侧方框或圆环，选中整行浅粉底 + 红字。
func (a *nativeApp) petFilterOptionRow(width float32, label string, checked, radio bool, pick func()) {
	row := ui.ButtonBase().Style(s.Width(width), s.MinHeight(32), s.Padding(7, 12), s.Radius(9), s.Gap(8), s.Align(s.Center), s.Cursor(s.CursorPointer)).Unselectable()
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if checked {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Background(a.pal.accentSoft)
	} else if row.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		row.Background(a.pal.hover)
	}
	row.Children(func() {
		border := s.RGBA(200, 200, 206, 1)
		fill := s.RGBA(255, 255, 255, 1)
		if checked {
			border, fill = a.pal.accent, a.pal.accent
		}
		radius := float32(4)
		if radio {
			radius = 8
		}
		control := ui.Box().Size(16, 16).Style(s.Radius(radius), s.BorderWidth(1), s.BorderColor(border), s.Background(fill), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true))
		control.Children(func() {
			switch {
			case !checked:
				return
			case radio:
				// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Box().Size(6, 6).Style(s.Radius(3), s.Background(a.pal.paper))
			default:
				// TODO(mygo 1.0): .TextColor(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("✓").Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(a.pal.paper))
			}
		})
		text := ui.Text(label).Style(s.FontSize(13), s.Grow(1), s.SingleLine(true))
		if checked {
			// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			text.TextColor(a.pal.accent).Bold()
		} else {
			// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
			text.TextColor(a.pal.ink)
		}
	})
	row.OnClick(func() {
		pick()
	})
}

func (a *nativeApp) petFilterMulti(key, emptyLabel string, options []string, width float32, selected map[string]bool) map[string]bool {
	if selected == nil {
		selected = map[string]bool{}
	}
	names := []string{}
	for _, option := range options {
		if selected[option] {
			names = append(names, option)
		}
	}
	summary, muted := emptyLabel, true
	if len(names) > 0 {
		summary, muted = strings.Join(names, "、"), false
	}
	height := float32(len(options)*33 + 2)
	if len(selected) > 0 {
		height += 33
	}
	a.petFilterMenu(key, width, height, summary, muted, func() {
		if len(options) == 0 {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("暂无可选项").Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.Padding(8, 9))
			return
		}
		for _, option := range options {
			value := option
			a.petFilterOptionRow(width-10, value, selected[value], false, func() {
				if selected[value] {
					delete(selected, value)
				} else {
					selected[value] = true
				}
			})
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if len(selected) > 0 {
			clear := ui.ButtonBase().Style(s.Width(width-10), s.Height(30), s.Padding(8, 0), s.Margin(2, 0, 0, 0), s.Radius(6), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("清空选择").Style(s.FontSize(12), s.TextColor(a.pal.muted))
			})
			// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
			if clear.Hovered() {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				clear.Background(a.pal.hover)
			}
			clear.OnClick(func() {
				for value := range selected {
					delete(selected, value)
				}
			})
		}
	})
	return selected
}
