package app

import (
	"context"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 小屋左右切换照 main 的 enterView(cards, { x: 18 * direction, opacity: .38 }):
// 190ms，cubic-bezier(.22, 1, .36, 1)，只让卡片区滑入，小屋导航和详情不动。

func (a *nativeApp) petsPage() {
	if a.pets != nil && !a.petsState.boxReady {
		if boxes := a.petBoxes(); len(boxes) > 0 {
			a.petsState.box = boxes[0]
		}
		a.petsState.boxReady = true
	}
	if a.pets != nil && a.petsState.box != "" {
		found := false
		boxes := a.petBoxes()
		for _, box := range boxes {
			if box == a.petsState.box {
				found = true
				break
			}
		}
		if !found && len(boxes) > 0 {
			a.petsState.box = boxes[0]
		}
	}
	pets := a.filteredPets()
	detailMaxHeight := a.detailPanelMaxHeight()
	ui.ScrollView().TrackScroll(a.scrollState("page:pets")).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(28, 36, 48, 36)).Children(func() {
			tabSig := ui.NewSignal(a.petsState.tab)
			ui.Row().Style(s.Width(s.Fill), s.Height(36), s.Align(s.Center), s.Gap(12)).Children(func() {
				ui.Dynamic(func() {
					activeTab := tabSig.Get()
					a.catalogSegmented(activeTab, []catalogSegment{{Label: "小屋"}, {Label: "星结补漏"}}, func(index int) {
						if index == activeTab {
							return
						}
						if index > activeTab {
							a.innerDirection = -1
						} else {
							a.innerDirection = 1
						}
						a.petsState.tab = index
						a.scrollState("page:pets").ScrollTo(0, 0)
						tabSig.Set(index)
					})
				})
				// 旧版切到星结补漏后会藏掉整条工具栏和计数，只留分段控件。
				ui.Dynamic(func() {
					if tabSig.Get() == 1 {
						return
					}
					ui.Box().Style(s.Grow(1))
					if a.pets != nil {
						ui.Text(a.petCountText(pets)).Style(s.FontSize(13), s.TextColor(a.pal.muted))
					}
				})
			})
			if a.pets == nil {
				ui.Column().Style(s.Width(s.Fill), s.Padding(24), s.Gap(12), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(14), s.Align(s.Start)).Children(func() {
					ui.Text("奇波数据没有载入。"+a.errorSuffix(a.petsErr)).Style(s.FontSize(13), s.TextColor(a.pal.muted))
					chooseBtn := motionButton().Style(s.Padding(7, 14), s.Radius(9), s.Background(a.pal.accentFill), s.Hover(s.Background(primaryButtonHover))).Children(func() {
						ui.Text("选择数据文件").Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(s.Hex("#ffffff")))
					})
					chooseBtn.OnClick(func() {
						go func() {
							chosen, err := (PetLibrary{}).Choose(context.Background())
							if a.win == nil {
								return
							}
							a.win.Update(func() {
								if err != nil {
									a.petsErr = err
									a.invalidate()
									return
								}
								if chosen != "" {
									a.reloadSettingsData()
									a.refreshSettingsStatus()
									a.invalidate()
								}
							})
						}()
					})
				})
				return
			}
			a.innerSwap(tabSig, false, 0, func(tab int) {
				a.petsState.tab = tab
				if tab == 1 {
					a.starPage()
					return
				}
				ui.Box().Style(s.Height(22))
				a.petsToolbar()
				ui.Box().Style(s.Height(8))
				a.petsContent(pets, detailMaxHeight)
			})
		})
	})
}

func maskPetDataPath(path string) string {
	if path == "" {
		return ""
	}
	marker := "\\state\\home.inventory\\"
	lower := strings.ToLower(path)
	index := strings.Index(lower, strings.ToLower(marker))
	if index < 0 {
		return path
	}
	tail := path[index+len(marker):]
	parts := strings.FieldsFunc(tail, func(r rune) bool { return r == '\\' || r == '/' })
	if len(parts) > 1 && strings.ToLower(parts[0]) != "data.json" {
		parts[0] = "账号目录"
		return path[:index+len(marker)] + strings.Join(parts, "\\")
	}
	return path
}

func (a *nativeApp) petSourceLine() {
	if a.petPluginSnapshot {
		label := "数据来源：数据采集插件"
		if a.petPluginCachedAt != "" {
			label += " · 上次采集 " + a.petPluginCachedAt
		}
		ui.Text(label).Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		return
	}
	if a.petSourcePath == "" {
		return
	}
	textColor := a.pal.muted
	ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Margin(0, 0, 4, 0)).Children(func() {
		ui.Text("数据文件：").Style(s.FontSize(12.5), s.TextColor(textColor))
		ui.Text(maskPetDataPath(a.petSourcePath)).Style(s.FontSize(12), s.TextColor(a.pal.ink), s.Padding(1, 5), s.Radius(4), s.Background(a.pal.surface))
		if a.petSourceUpdated != "" {
			ui.Text(" · 更新于 "+a.petSourceUpdated).Style(s.FontSize(12.5), s.TextColor(textColor))
		}
		if a.pets != nil {
			text := fmt.Sprintf(" · %d 间小屋", len(a.petBoxInfos()))
			if a.pets.BoxLimit > 0 {
				text += fmt.Sprintf("（每间上限 %d）", a.pets.BoxLimit)
			}
			ui.Text(text).Style(s.FontSize(12.5), s.TextColor(textColor))
		}
		if a.petsErr != nil {
			warn := s.Hex("#9a5b16")
			if a.dark {
				warn = s.Hex("#e0b062")
			}
			ui.Text(" · 读取失败，保留上次载入的数据").Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(warn))
		}
	})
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

type petBoxInfo struct {
	Index         int
	Name          string
	Count         int
	Limit         int
	ReportedCount int
}

func (a *nativeApp) petBoxInfos() []petBoxInfo {
	out := []petBoxInfo{}
	if a.pets != nil {
		for _, box := range a.pets.Boxes {
			name := strings.TrimSpace(box.Name)
			if name == "" {
				continue
			}
			limit := box.Limit
			if limit <= 0 {
				limit = a.pets.BoxLimit
			}
			if limit <= 0 {
				limit = 30
			}
			out = append(out, petBoxInfo{Index: box.Index, Name: name, Limit: limit, ReportedCount: box.Count})
		}
	}
	if len(out) == 0 {
		seen := map[string]bool{}
		if a.pets != nil {
			for _, pet := range a.pets.Pets {
				name := fallback(pet.BoxName, "未分小屋")
				if !seen[name] {
					seen[name] = true
					out = append(out, petBoxInfo{Name: name, Limit: 30})
				}
			}
		}
	}
	if a.pets != nil {
		counts := make(map[string]int, len(out))
		for _, pet := range a.pets.Pets {
			counts[fallback(pet.BoxName, "未分小屋")]++
		}
		for i := range out {
			out[i].Count = counts[out[i].Name]
		}
	}
	return out
}

func (a *nativeApp) petBoxes() []string {
	infos := a.petBoxInfos()
	boxes := make([]string, 0, len(infos))
	for _, box := range infos {
		boxes = append(boxes, box.Name)
	}
	return boxes
}

func (a *nativeApp) petBoxInfoByName(name string) (petBoxInfo, bool) {
	for _, box := range a.petBoxInfos() {
		if box.Name == name {
			return box, true
		}
	}
	return petBoxInfo{}, false
}

// setPetSelection also remembers the selection for the current house.
func (a *nativeApp) setPetSelection(guid string) {
	a.petsState.selected = guid
	if guid != "" {
		a.petsState.selectedByHouse[a.petsState.box] = guid
	}
}

func (a *nativeApp) pickPet(guid string) {
	if a.petsState.detailOpen && a.petsState.selected != guid {
		a.playPetDetailEnter(0, 6, 0.75)
	}
	a.setPetSelection(guid)
	a.invalidate()
}

func (a *nativeApp) setPetHouse(box string) bool {
	if a.petsState.box == box {
		return false
	}
	a.petsState.box = box
	a.petsState.collection.lastN = -1
	pets := a.filteredPets()
	if len(pets) == 0 {
		a.setPetSelection("")
		return true
	}

	selected := pets[0].GUID
	remembered := a.petsState.selectedByHouse[box]
	for _, pet := range pets {
		if pet.GUID == remembered {
			selected = remembered
			break
		}
	}
	a.setPetSelection(selected)
	return true
}

func (a *nativeApp) switchPetHouse(box string, direction int) {
	a.petsState.filterDraft.Open = ""
	previous := a.petsState.selected
	if a.setPetHouse(box) {
		a.playPetHouseSwap(direction)
		if a.petsState.detailOpen && a.petsState.selected != "" && a.petsState.selected != previous {
			a.playPetDetailEnter(0, 6, 0.75)
		}
		a.scrollState("page:pets").ScrollTo(0, 0)
	}
	a.invalidate()
}

func (a *nativeApp) petHouseNav(boxes []petBoxInfo, index int) {
	if len(boxes) == 0 {
		return
	}
	title := a.petsState.box
	position := ""
	if index >= 0 {
		position = fmt.Sprintf("%d / %d", index+1, len(boxes))
	} else {
		title = "全部小屋"
		position = fmt.Sprintf("%d 间小屋", len(boxes))
	}
	canSwitch := len(boxes) > 1 || (len(boxes) == 1 && a.petsState.box == "")
	ui.Row().Style(s.Width(s.Fill), s.Height(40), s.Align(s.Center), s.Gap(8)).Children(func() {
		a.petHouseButton("‹", !canSwitch, func() {
			if len(boxes) > 0 {
				prev := len(boxes) - 1
				if index >= 0 {
					prev = (index - 1 + len(boxes)) % len(boxes)
				}
				a.switchPetHouse(boxes[prev].Name, -1)
			}
		})
		ui.Box().Style(s.Grow(1), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			titleBtn := motionButton().Label("选择小屋").Style(
				s.Padding(3, 14), s.Radius(10), s.Background(s.Transparent),
				s.Align(s.Center), s.Justify(s.Center),
				s.Hover(s.Background(a.pal.hover)),
			).Children(func() {
				ui.Column().Style(s.Align(s.Center), s.Gap(1)).Children(func() {
					ui.Text(title).Style(s.FontSize(15.5), s.FontWeight(s.Bold))
					ui.Text(position).Style(s.FontSize(11.5), s.TextColor(a.pal.muted))
				})
			})
			titleBtn.OnClick(func() {
				a.openPetHousePicker()
			})
			a.petsState.housePickerAnchor = titleBtn
		})
		a.petHouseButton("›", !canSwitch, func() {
			if len(boxes) > 0 {
				next := 0
				if index >= 0 {
					next = (index + 1) % len(boxes)
				}
				a.switchPetHouse(boxes[next].Name, 1)
			}
		})
	})
}

func (a *nativeApp) petsContent(pets []nativePet, detailMaxHeight float32) {
	boxes := a.petBoxInfos()
	boxIndex := -1
	for i, box := range boxes {
		if box.Name == a.petsState.box {
			boxIndex = i
			break
		}
	}
	showEmptySlots := boxIndex >= 0 && a.petCardsShowEmptySlots()

	var slots []*nativePet
	var unresolved int
	var selected *nativePet
	if showEmptySlots {
		slots, unresolved = a.petSlotLayout(boxes[boxIndex])
		for _, pet := range slots {
			if pet != nil && pet.GUID != "" && pet.GUID == a.petsState.selected {
				selected = pet
				break
			}
		}
	} else {
		for i := range pets {
			if pets[i].GUID == a.petsState.selected {
				selected = &pets[i]
				break
			}
		}
	}
	width := ui.Current().Size().Get().Width
	detailW := petDetailWidth(width)
	const gap float32 = 16
	showDetail := a.petsState.detailOpen && selected != nil
	available := width - 72
	if showDetail {
		available -= detailW + gap
	}
	if available < 300 {
		available = 300
	}
	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(gap), s.Align(s.Start)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				a.petHouseNav(boxes, boxIndex)
				a.petHouseGrid(func() {
					if showEmptySlots {
						a.petSlotsGrid(slots, unresolved, pets, available)
						return
					}
					a.petsGrid(pets, available)
				})
			})
			if showDetail {
				a.petsSidePane(selected, detailW, detailMaxHeight)
			}
		})
	})
}

// petDetailWidth 是 main 的 clamp(260px, 25vw, 336px)。
func petDetailWidth(viewWidth float32) float32 {
	width := viewWidth * 0.25
	if width < 260 {
		return 260
	}
	if width > 336 {
		return 336
	}
	return width
}

// playPetHouseSwap 重置一次 0.38→1 的透明度和 18px 侧向位移，走 main 的
// motionEase。动画值直接绑到卡片容器的样式上，不依赖节点重新挂载。
func (a *nativeApp) playPetHouseSwap(dir int) {
	if a.petsHouseSlide == nil {
		return
	}
	a.petsHouseDirNow = dir
	a.petsHouseSlide.Jump(0)
	a.petsHouseSlide.Play([]ui.Keyframe{
		{At: 0, Value: 0},
		{At: 190 * time.Millisecond, Value: 1, Ease: ui.CubicBezier(.22, 1, .36, 1)},
	})
}

// playPetDetailEnter 照 main 的 enterView(pets-detail)：换奇波时 y=6、
// opacity .75；工具栏展开时 x=10、opacity .55。都是 190ms motionEase。
func (a *nativeApp) playPetDetailEnter(x, y, opacity float32) {
	if a.petDetailIn == nil {
		return
	}
	a.petDetailEnterX = x
	a.petDetailEnterY = y
	a.petDetailEnterAlpha = opacity
	a.petDetailIn.Jump(0)
	a.petDetailIn.Play([]ui.Keyframe{
		{At: 0, Value: 0},
		{At: 190 * time.Millisecond, Value: 1, Ease: ui.CubicBezier(.22, 1, .36, 1)},
	})
}

// playPetCardsFade 照 main 收起详情时的 enterView(pets-cards, {opacity: .8})。
func (a *nativeApp) playPetCardsFade() {
	if a.petCardsIn == nil {
		return
	}
	a.petCardsIn.Jump(0)
	a.petCardsIn.Play([]ui.Keyframe{
		{At: 0, Value: 0},
		{At: 190 * time.Millisecond, Value: 1, Ease: ui.CubicBezier(.22, 1, .36, 1)},
	})
}

func (a *nativeApp) petDetailEnterStyle() s.Attr {
	return s.Dynamic(func() s.Attr {
		if a.petDetailIn == nil {
			return s.Opacity(1)
		}
		out := 1 - a.petDetailIn.Get()
		return s.Of(
			s.Translate(a.petDetailEnterX*out, a.petDetailEnterY*out),
			s.Opacity(1-(1-a.petDetailEnterAlpha)*out),
		)
	})
}

func (a *nativeApp) petHouseGrid(render func()) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Dynamic(func() s.Attr {
			out := 1 - a.petsHouseSlide.Get()
			cardsOut := float32(0)
			if a.petCardsIn != nil {
				cardsOut = 1 - a.petCardsIn.Get()
			}
			return s.Of(
				s.Translate(float32(a.petsHouseDirNow)*18*out, 0),
				s.Opacity((1-0.62*out)*(1-0.2*cardsOut)),
			)
		}),
	).Children(render)
}

func petGridLayout(available float32) (int, float32) {
	cols := int((available + petCardGap) / (petCardMinWidth + petCardGap))
	if cols < 1 {
		cols = 1
	}
	cardWidth := (available - float32(cols-1)*petCardGap) / float32(cols)
	return cols, cardWidth
}

func (a *nativeApp) petsGrid(pets []nativePet, available float32) {
	if len(pets) == 0 {
		ui.Column().Style(s.Width(s.Fill), s.Padding(24, 0), s.Gap(6)).Children(func() {
			ui.Text("—").Style(s.FontSize(24), s.TextColor(a.pal.muted))
			ui.Text("没有匹配的奇波。").Style(s.FontSize(12.5), s.TextColor(a.pal.muted))
		})
		return
	}
	cols, cardWidth := petGridLayout(available)
	a.petsState.collection.topInset = 12
	reveal := slices.IndexFunc(pets, func(pet nativePet) bool {
		return a.petsState.revealGUID != "" && pet.GUID == a.petsState.revealGUID
	})
	list := a.petsState.collection.render(len(pets), petCardGap, petCardMinWidth, cardWidth, petCardHeight, available, cols, func(i int) {
		a.petCard(&pets[i], cardWidth, petCardHeight, 0, true)
	})
	if reveal >= 0 {
		list.Keep(func() []int { return []int{reveal / cols} })
	}
}

func (a *nativeApp) petsSidePane(selected *nativePet, width, maxHeight float32) {
	detailKey := "pets-detail:empty"
	if selected != nil {
		detailKey = "pets-detail:" + selected.GUID
	}
	ui.Column().Style(s.Width(width), s.MaxHeight(maxHeight), s.Position(s.Sticky), s.Top(12), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(20), s.Overflow(s.Clip), s.Padding(14, 6, 14, 14), a.petDetailEnterStyle()).Label("pets-detail-panel").Children(func() {
		if selected == nil {
			ui.Text("奇波详情").Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.accent))
			ui.Text("选择一只奇波").Style(s.FontSize(20), s.FontWeight(s.Bold))
			ui.Text("点左侧卡片查看个体资料。").Style(s.FontSize(12), s.TextColor(a.pal.muted))
			return
		}
		ui.ScrollView().TrackScroll(a.scrollState(detailKey)).Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(0, 10, 0, 0), s.Gap(0)).Children(func() {
				a.petDetailPane(selected)
			})
		})
	})
}

const (
	petCardMinWidth float32 = 146
	petCardGap      float32 = 10
	petCardHeight   float32 = 196
)

func petHouseShortLabel(pet *nativePet) string {
	name := strings.TrimSpace(pet.BoxName)
	if name == "" && pet.BoxIndex > 0 {
		name = fmt.Sprintf("奇波小屋%d号", pet.BoxIndex)
	}
	if strings.HasPrefix(name, "奇波小屋") {
		rest := strings.TrimSpace(strings.TrimPrefix(name, "奇波小屋"))
		rest = strings.TrimSuffix(rest, "号")
		if rest != "" {
			return rest + "号"
		}
	}
	return name
}

func (a *nativeApp) petCard(pet *nativePet, width, height float32, slot int, matches bool) {
	selected := a.petsState.selected == pet.GUID
	border := a.pal.line
	bg := a.pal.paper
	if selected {
		border = a.pal.accent
		bg = a.pal.accentSoft
	}
	item := a.catalogItemByID(fmt.Sprint(pet.PetID))
	firstElement := ""
	if item != nil && len(item.Facets["元素"]) > 0 {
		firstElement = item.Facets["元素"][0]
	}
	tones := elementPalette(firstElement, a.dark)
	portraitGlow := ui.RadialGradient{
		Stops: []ui.GradientStop{
			{Color: tones.tint, At: 0},
			{Color: s.RGBA(tones.tint.R, tones.tint.G, tones.tint.B, 0), At: 0.78},
		},
		Center: ui.Point{X: 0.5, Y: 0.5},
	}

	verdict := a.releaseVerdicts[pet.GUID]
	dimmed := !matches || (a.petsState.release != "" && (verdict.Tier == "hard_protect" || verdict.Tier == "value_protect"))
	cardStyle := []s.Attr{
		ui.Animate(cardHoverMotion),
		s.Width(width), s.Height(height), s.Radius(14), s.Background(bg),
		s.BorderWidth(1), s.BorderColor(border), s.Padding(10),
		s.Align(s.Stretch), s.Justify(s.Start),
		s.Hover(s.BorderColor(a.pal.muted), s.Translate(0, -2), s.Shadow(s.BoxShadow{Y: 8, Blur: 22, Color: s.RGBA(22, 22, 31, 0.082)})),
	}
	if dimmed {
		cardStyle = append(cardStyle, s.Opacity(0.55))
	}

	assignLabel := ""
	switch a.petAssignmentKind(*pet) {
	case "ranch":
		switch pet.RanchRole {
		case "harvest":
			assignLabel = "牧场采集"
		case "product":
			assignLabel = "牧场产出"
		default:
			assignLabel = "牧场"
		}
	case "home":
		assignLabel = "劳作"
	}
	houseLabel := ""
	if slot > 0 {
		houseLabel = fmt.Sprintf("%02d", slot)
	} else if a.petsState.box == "" {
		houseLabel = petHouseShortLabel(pet)
	}

	b := ui.ButtonBase().Style(cardStyle...).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(5)).Children(func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(82), s.Radius(9), s.Overflow(s.Clip), s.Position(s.Relative), ui.GradientFill(portraitGlow)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Height(82), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					a.petArtElement(pet, 74, selected)
				})
				if houseLabel != "" {
					ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Padding(1, 5), s.Radius(5), s.Background(a.pal.surface)).Children(func() {
						ui.Text(houseLabel).Style(s.FontSize(10.5), s.TextColor(a.pal.muted), s.NoWrap(true))
					})
				}
				if assignLabel != "" {
					ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Right(0), s.Padding(2, 5), s.Radius(5), s.Background(s.Hex("#a8323c"))).Children(func() {
						ui.Text(assignLabel).Style(s.FontSize(10.5), s.TextColor(s.Hex("#ffffff")), s.NoWrap(true))
					})
				}
				if verdict.Tier == "safe_release" || verdict.Tier == "fodder_optional" {
					badgeText := "可放生"
					badgeBg := s.Hex("#e8f6ec")
					badgeColor := s.Hex("#2c7a4b")
					if a.dark {
						badgeBg = s.Hex("#1e3327")
						badgeColor = s.Hex("#8fd6aa")
					}
					if verdict.Tier == "fodder_optional" {
						badgeText = "可选放"
						badgeBg = s.Hex("#fdf1da")
						badgeColor = s.Hex("#8a5a14")
						if a.dark {
							badgeBg = s.Hex("#3a2f1c")
							badgeColor = s.Hex("#e9c07a")
						}
					}
					posAttr := s.Top(0)
					if houseLabel != "" {
						posAttr = s.Bottom(0)
					}
					ui.Box().Style(s.Position(s.Absolute), posAttr, s.Left(0), s.Padding(1, 5), s.Radius(5), s.Background(badgeBg)).Children(func() {
						ui.Text(badgeText).Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(badgeColor), s.NoWrap(true))
					})
				}
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center)).Children(func() {
				nameWidth := width - 22
				if pet.IsLock {
					nameWidth -= 17
				}
				ui.Text(pet.Name).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.MaxLines(1), s.MaxWidth(nameWidth), s.Ellipsis("…"))
				if pet.IsLock {
					ui.Icon(iconLock).Style(s.Width(13), s.Height(13), s.NoShrink(true), s.TextColor(a.pal.muted))
				}
			})
			number := fmt.Sprint(pet.PetID)
			if item != nil && item.Number != "" {
				number = item.Number
			}
			meta := fmt.Sprintf("Lv. %d · No. %s", pet.Lv, number)
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
				ui.Text(meta).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Grow(1), s.MaxLines(1))
			})
			ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
				grade := petGradeLetter(pet.GradeRank)
				if grade != "" {
					letterBG := s.Hex("#e8efe4")
					letterFG := s.Hex("#3c6a4f")
					if a.dark {
						letterBG = s.Hex("#28362c")
						letterFG = s.Hex("#9cd0ad")
					}
					if grade == "S" || grade == "SS" || grade == "SSS" {
						letterBG = s.Hex("#f8ecd0")
						letterFG = s.Hex("#815414")
						if a.dark {
							letterBG = s.Hex("#3d311c")
							letterFG = s.Hex("#f0c476")
						}
					}
					ui.Box().Style(s.Padding(1, 4), s.Radius(4), s.Background(letterBG)).Children(func() {
						ui.Text(grade).Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(letterFG), s.NoWrap(true))
					})
				}
				ui.Text(a.fmtCount(pet.Grade)).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(a.pal.ink))
			})
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Align(s.Center), s.Padding(0), s.Overflow(s.Clip)).Children(func() {
				if pet.Rank > 0 {
					rankBG := s.Hex("#e6efe4")
					rankFG := s.Hex("#3c6a4f")
					if a.dark {
						rankBG = s.Hex("#243429")
						rankFG = s.Hex("#9cd0ad")
					}
					if pet.Rank >= 2 {
						rankBG = s.Hex("#f6ecd4")
						rankFG = s.Hex("#7a5a20")
						if a.dark {
							rankBG = s.Hex("#3a2f1c")
							rankFG = s.Hex("#e9c07a")
						}
					}
					ui.Box().Style(s.Padding(1, 5), s.Radius(4), s.Background(rankBG)).Children(func() {
						ui.Text(fmt.Sprintf("%d 阶", pet.Rank)).Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(rankFG), s.NoWrap(true))
					})
				}
				for _, flag := range petFlags(pet) {
					a.petFlagBadge(flag, flag == "星彩")
				}
			})
		})
	})
	if slot > 0 {
		label := fmt.Sprintf("%02d 号位 · %s", slot, pet.Name)
		if !matches {
			label += " · 未匹配"
		}
		b.Label(label)
	}
	if pet.GUID != "" {
		b.OnClick(func() { a.pickPet(pet.GUID) })
		a.revealPetCard(pet.GUID, b)
	}
}

func (a *nativeApp) revealPetCard(guid string, card ui.Element) {
	if guid == "" || a.petsState.revealGUID != guid {
		return
	}
	a.petsState.revealGUID = ""
	card.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center, Animation: &ui.Smooth})
	card.AutoFocus(ui.FocusOptions{PreventScroll: true})
}

func (a *nativeApp) petBadge(text string, accent bool) {
	bg := a.pal.surface
	color := a.pal.muted
	if accent {
		bg = a.pal.accentSoft
		color = a.pal.accent
	}
	ui.Box().Style(s.Padding(3, 10), s.Radius(12), s.Background(bg)).Children(func() {
		ui.Text(text).Style(s.FontSize(11.5), s.FontWeight(s.Bold), s.NoWrap(true), s.TextColor(color))
	})
}

func (a *nativeApp) petPlainBadge(text string) {
	ui.Text(text).Style(s.FontSize(9), s.TextColor(a.pal.accent))
}

func (a *nativeApp) petElementBadge(element string) {
	label := element
	if runes := []rune(element); len(runes) > 1 {
		label = string(runes[0])
	}
	tones := elementPalette(element, a.dark)
	ui.Box().Style(s.Width(23), s.Height(23), s.AlignSelf(s.Start), s.Radius(6), s.Background(s.RGBA(tones.tone.R, tones.tone.G, tones.tone.B, 0.10)), s.BorderWidth(1), s.BorderColor(s.RGBA(tones.tone.R, tones.tone.G, tones.tone.B, 0.24)), s.Align(s.Center), s.Justify(s.Center)).Label("pet-element-badge").Children(func() {
		ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Bold), s.NoWrap(true), s.TextColor(tones.tone))
	})
}

// petElementTint mirrors main's [data-element] --tint values for the detail
// hero. The card itself keeps its paper background; only this header is tinted.
func (a *nativeApp) petElementTint(element string) s.Color {
	if a.dark {
		switch element {
		case "木", "风":
			return s.Hex("#263b34")
		case "火":
			return s.Hex("#432d2c")
		case "水", "冰":
			return s.Hex("#253745")
		case "雷", "暗":
			return s.Hex("#382d48")
		case "地", "光":
			return s.Hex("#413728")
		case "无":
			return s.Hex("#2e3230")
		}
		return s.Hex("#2e2e36")
	}
	switch element {
	case "木":
		return s.Hex("#e1ebd5")
	case "火":
		return s.Hex("#f2e1d4")
	case "水":
		return s.Hex("#dfeaf1")
	case "风":
		return s.Hex("#dcebe5")
	case "冰":
		return s.Hex("#deedf0")
	case "雷":
		return s.Hex("#eae1f3")
	case "地":
		return s.Hex("#eee5d1")
	case "光":
		return s.Hex("#f2ead1")
	case "暗":
		return s.Hex("#e6e3ee")
	case "无":
		return s.Hex("#e9ece7")
	}
	return s.Hex("#e3ebe0")
}

func (a *nativeApp) petReasonBadge(text string) {
	ui.Box().Style(s.Padding(2, 8), s.Radius(12), s.BorderWidth(1), s.BorderColor(a.pal.line)).Children(func() {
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

func (a *nativeApp) petSkillRow(name, element string, level int) {
	ui.Row().Style(s.Width(s.Fill), s.Height(23), s.Padding(2, 0), s.Gap(7), s.Align(s.Center)).Children(func() {
		ui.Text(name).Style(s.FontSize(12), s.Grow(1), s.MaxLines(1))
		if element != "" {
			a.petElementBadge(element)
		}
		ui.Textf("Lv.%d", level).Style(s.FontSize(11), s.TextColor(a.pal.muted))
	})
}

// petActiveSkills 照 main 的 app.js:2765-2773：取所有有名字的技能，
// 按 skill_slot 排序，不再按槽位白名单过滤。
func (a *nativeApp) petActiveSkills(pet *nativePet) []nativePetSkill {
	out := make([]nativePetSkill, 0, len(pet.Skill))
	for _, skill := range pet.Skill {
		if strings.TrimSpace(a.petSkillInfo(skill.SkillID).Name) == "" {
			continue
		}
		out = append(out, skill)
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

func (a *nativeApp) petTalent(id int64) nativePetTalent {
	if a.pets != nil {
		if talent, ok := a.pets.HomeTalents[fmt.Sprint(id)]; ok {
			return talent
		}
	}
	if id == 50010220 {
		return nativePetTalent{Name: "促进孵化", Level: 2}
	}
	if id > 0 {
		return nativePetTalent{Name: fmt.Sprintf("天赋 #%d", id)}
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
func (a *nativeApp) petRelease(pet nativePet) (string, string, []releaseReason) {
	verdict, ok := a.releaseVerdicts[pet.GUID]
	if !ok {
		return "", "", nil
	}
	return verdict.Tier, verdict.Label, verdict.Reasons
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
