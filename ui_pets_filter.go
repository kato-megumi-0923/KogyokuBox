package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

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
func (a *nativeApp) petFilterCard(c *ui.Context, title string, body func()) {
	ui.Column(c).FillWidth().Padding(10, petFilterCardPad, 14, petFilterCardPad).Gap(10).Border(1, a.pal.line).Radius(12).Children(func() {
		ui.Text(c, title).FontSize(12).Bold().TextColor(a.pal.muted)
		body()
	})
}

// petFilterField 是「标签 + 控件」的一格，标签与控件之间留 6。
func (a *nativeApp) petFilterField(c *ui.Context, label string, width float32, body func()) {
	ui.Column(c).Width(width).Gap(6).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(a.pal.muted)
		body()
	})
}

// petFilterSingleSelect 是单选菜单：trigger 显示当前值，弹层里是 radio 行。
func (a *nativeApp) petFilterSingleSelect(c *ui.Context, key string, current *string, options []string, width float32) bool {
	before := *current
	height := float32(len(options)*33 + 2)
	a.petFilterMenu(c, key, width, height, *current, false, func() {
		for _, option := range options {
			value := option
			a.petFilterOptionRow(c, width-10, value, value == before, true, func() {
				*current = value
				a.petsState.filterDraft.Open = ""
			})
		}
	})
	return *current != before
}

func (a *nativeApp) petFilterNumeric(c *ui.Context, value *string, width float32) {
	ui.TextInput(c, value).Width(width).Height(38).Radius(8).Padding(0, 14).Placeholder("不限")
}

func (a *nativeApp) petFilterPage(c *ui.Context, panel ui.Element) {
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
		Shadow(0, 12, 36, 0, ui.RGBA(0, 0, 0, 0.32)).Children(func() {
		ui.Row(c).Width(522).Height(32).Margin(0, 0, 13, 0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
			ui.Text(c, "个体筛选").FontSize(20).Bold()
			closeBtn := ui.ButtonBase(c).Width(32).Height(32).Radius(16).Background(ui.RGBA(128, 128, 128, 0.11)).
				AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, "×").FontSize(16).TextColor(a.pal.muted)
			})
			if closeBtn.Hovered() {
				closeBtn.Background(ui.RGBA(128, 128, 128, 0.18))
			}
			if closeBtn.Clicked() {
				a.petsState.filterOpen = false
			}
		})

		ui.Scroll(c).Width(scrollW).Height(657).Padding(1, 15, 4, 5).Children(func() {
			ui.Column(c).Width(contentW).Gap(12).Children(func() {
				a.petFilterCard(c, "评级与好感", func() {
					ui.Row(c).Gap(colGap2).Children(func() {
						a.petFilterField(c, "S 级及以上数量", col2, func() {
							labels := []string{"不限", "至少 1 项", "至少 2 项", "至少 3 项", "至少 4 项", "至少 5 项"}
							current := "不限"
							if n := atoiSafe(f.High); n > 0 && n < len(labels) {
								current = labels[n]
							}
							if a.petFilterSingleSelect(c, "high", &current, labels, col2) {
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
						a.petFilterField(c, "最低好感等级", col2, func() {
							a.petFilterNumeric(c, &f.Favor, col2)
						})
					})

					ui.Column(c).Gap(8).Children(func() {
						for row := 0; row < 2; row++ {
							ui.Row(c).Gap(colGap3).Children(func() {
								for col := 0; col < 3; col++ {
									index := row*3 + col
									name := petSixFilterNames[index]
									a.petFilterField(c, name+"评级", col3, func() {
										grades := f.Six[name]
										if grades == nil {
											grades = map[string]bool{}
										}
										f.Six[name] = a.petFilterMulti(c, "six:"+name, "不限", petGradeChoicesDesc, col3, grades)
									})
								}
							})
						}
					})
				})

				a.petFilterCard(c, "家园工种和天赋", func() {
					ui.Row(c).Gap(colGap2).Children(func() {
						a.petFilterField(c, "家园工种", col2, func() {
							f.Values["工种"] = a.petFilterMulti(c, "labor", "全部工种", a.petFilterLaborOptions(), col2, f.Values["工种"])
						})
						a.petFilterField(c, "最低工种评分", col2, func() {
							a.petFilterNumeric(c, &f.LaborScore, col2)
						})
					})
					ui.Row(c).Gap(colGap2).Children(func() {
						a.petFilterField(c, "家园天赋", col2, func() {
							f.Values["天赋"] = a.petFilterMulti(c, "talent", "全部天赋", a.petFilterTalentOptions(), col2, f.Values["天赋"])
						})
						a.petFilterField(c, "最低天赋等级", col2, func() {
							a.petFilterNumeric(c, &f.TalentLv, col2)
						})
					})
				})

				a.petFilterCard(c, "骑乘", func() {
					ui.Row(c).Gap(colGap2).Children(func() {
						a.petFilterField(c, "骑乘方式", col2, func() {
							f.Values["骑乘"] = a.petFilterMulti(c, "mount", "全部骑乘", a.petFilterMountOptions(), col2, f.Values["骑乘"])
						})
						a.petFilterField(c, "最低骑乘速度", col2, func() {
							a.petFilterNumeric(c, &f.Speed, col2)
						})
					})
				})

				a.petFilterCard(c, "特殊类型", func() {
					ui.Row(c).Gap(16).AlignItems(ui.Center).Children(func() {
						for _, kind := range []string{"星彩", "异色", "闪光"} {
							checked := f.Values["特殊"][kind]
							before := checked
							ui.Checkbox(c, &checked, kind)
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
						ui.Box(c).Grow(1)
						if a.petFilterSingleSelect(c, "specialMode", &mode, []string{"满足任一", "同时满足"}, 120) {
							f.SpecialAll = mode == "同时满足"
						}
					})
					if f.Values["特殊"]["星彩"] && f.Values["特殊"]["异色"] && f.SpecialAll {
						ui.Text(c, "星彩与异色互斥，同时勾选时按「二选一」处理。").FontSize(10.5).TextColor(a.pal.muted)
					}
				})
			})
		})

		ui.Box(c).Width(scrollW).Height(1).Margin(8, 0, 0, 0).Background(a.pal.line)
		ui.Row(c).Width(scrollW).Height(51).Padding(10, 0, 0, 0).AlignItems(ui.Start).Justify(ui.SpaceBetween).Children(func() {
			clear := ui.ButtonBase(c).Height(38).Padding(11, 0).Radius(8).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, "清空条件").FontSize(13).TextColor(a.pal.muted)
			})
			if clear.Hovered() {
				clear.Background(a.pal.hover)
			}
			if clear.Clicked() {
				f.clear()
			}

			apply := ui.ButtonBase(c).Width(108).Height(38).Padding(15, 0).Radius(8).
				Background(a.pal.accentFill).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, "应用筛选").FontSize(13).Bold().TextColor(a.pal.paper)
			})
			if apply.Clicked() {
				a.petsState.filter = a.petsState.filterDraft.clone()
				a.petsState.collection.lastN = -1
				a.petsState.filterOpen = false
			}
		})
	})
}

// petChevron 画下拉箭头：一条 10×6 的折线，收起朝下、展开朝上，圆头收笔。
func (a *nativeApp) petChevron(c *ui.Context, open bool) {
	ui.Box(c).Size(10, 6).Shrink(0).Draw(func(p *ui.Painter, r ui.Rect) {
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
func (a *nativeApp) petFilterMenu(c *ui.Context, key string, width, height float32, summary string, mutedSummary bool, rows func()) {
	open := a.petsState.filterDraft.Open == key
	trigger := ui.ButtonBase(c).Width(width).Height(38).Padding(0, 14).Radius(8).
		Border(1, a.pal.line).Background(a.pal.paper).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
		color := a.pal.ink
		if mutedSummary {
			color = a.pal.muted
		}
		ui.Text(c, summary).FontSize(13).TextColor(color).Ellipsis(summary)
		a.petChevron(c, open)
	})
	if trigger.Hovered() {
		trigger.Background(a.pal.hover)
	}
	if trigger.Clicked() {
		if open {
			a.petsState.filterDraft.Open = ""
		} else {
			a.petsState.filterDraft.Open = key
		}
	}
	popped := a.petsState.filterDraft.Open == key
	ui.PopoverBase(c, trigger, &popped, func(panel ui.Element) {
		viewHeight := height
		if viewHeight > 240 {
			viewHeight = 240
		}
		panel.Width(width)
		ui.Column(c).Width(width).Padding(5).Gap(1).Margin(4, 0, 0, 0).Radius(14).
			Background(a.pal.paper).Border(1, a.pal.line).Clip().
			Shadow(0, 10, 26, 0, ui.RGBA(0, 0, 0, 0.20)).Children(func() {
			ui.List(c, a.petFilterListState(key), 1, func(int) {
				ui.Column(c).Width(width - 10).Height(height).Gap(1).Children(rows)
			}).Height(viewHeight)
		})
	})
	if !popped && a.petsState.filterDraft.Open == key {
		a.petsState.filterDraft.Open = ""
	}
}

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
func (a *nativeApp) petFilterOptionRow(c *ui.Context, width float32, label string, checked, radio bool, pick func()) {
	row := ui.ButtonBase(c).Width(width).MinHeight(32).Padding(7, 12).Radius(9).
		Gap(8).AlignItems(ui.Center).Cursor(ui.CursorPointer).Unselectable()
	if checked {
		row.Background(a.pal.accentSoft)
	} else if row.Hovered() {
		row.Background(a.pal.hover)
	}
	row.Children(func() {
		border := ui.RGBA(200, 200, 206, 1)
		fill := ui.RGBA(255, 255, 255, 1)
		if checked {
			border, fill = a.pal.accent, a.pal.accent
		}
		radius := float32(4)
		if radio {
			radius = 8
		}
		control := ui.Box(c).Size(16, 16).Radius(radius).Border(1, border).Background(fill).Center().Shrink(0)
		control.Children(func() {
			switch {
			case !checked:
				return
			case radio:
				ui.Box(c).Size(6, 6).Radius(3).Background(a.pal.paper)
			default:
				ui.Text(c, "✓").FontSize(10).Bold().TextColor(a.pal.paper)
			}
		})
		text := ui.Text(c, label).FontSize(13).Grow(1).SingleLine()
		if checked {
			text.TextColor(a.pal.accent).Bold()
		} else {
			text.TextColor(a.pal.ink)
		}
	})
	if row.Clicked() {
		pick()
	}
}

func (a *nativeApp) petFilterMulti(c *ui.Context, key, emptyLabel string, options []string, width float32, selected map[string]bool) map[string]bool {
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
	a.petFilterMenu(c, key, width, height, summary, muted, func() {
		if len(options) == 0 {
			ui.Text(c, "暂无可选项").FontSize(12.5).TextColor(a.pal.muted).Padding(8, 9)
			return
		}
		for _, option := range options {
			value := option
			a.petFilterOptionRow(c, width-10, value, selected[value], false, func() {
				if selected[value] {
					delete(selected, value)
				} else {
					selected[value] = true
				}
			})
		}
		if len(selected) > 0 {
			clear := ui.ButtonBase(c).Width(width-10).Height(30).Padding(8, 0).Margin(2, 0, 0, 0).
				Radius(6).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, "清空选择").FontSize(12).TextColor(a.pal.muted)
			})
			if clear.Hovered() {
				clear.Background(a.pal.hover)
			}
			if clear.Clicked() {
				for value := range selected {
					delete(selected, value)
				}
			}
		}
	})
	return selected
}
