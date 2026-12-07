package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var nativeCatalogFacetOrder = []string{
	"元素", "对决标签", "阶段", "奇波类型", "家园工种", "战斗定位", "获得印记",
	"消耗印记", "捕捉地图", "骑乘类型", "种族", "体型", "异色", "特殊", "牧场产物", "击杀掉落",
}

var nativeCatalogScopes = []string{"全部", "已开", "未开"}

var nativeCatalogStrengthModes = []string{"强度优先", "协战优先", "奇波对决优先", "仅按所选排序"}

var nativeCatalogSortKeys = []string{
	"图鉴编号", "工种评分下限", "工种评分上限", "牧场每日期望", "骑乘速度下限", "骑乘速度上限",
}

// nativeCatalogSort 描述一种排序字段：取哪一组数值、按哪个 facet 限定范围。
type nativeCatalogSort struct {
	Kind  string
	Key   string
	Facet string
}

func nativeCatalogSortSpec(name string) *nativeCatalogSort {
	switch name {
	case "工种评分下限":
		return &nativeCatalogSort{Kind: "labor", Key: "min", Facet: "家园工种"}
	case "工种评分上限":
		return &nativeCatalogSort{Kind: "labor", Key: "max", Facet: "家园工种"}
	case "牧场每日期望":
		return &nativeCatalogSort{Kind: "ranch", Key: "expected", Facet: "牧场产物"}
	case "骑乘速度下限":
		return &nativeCatalogSort{Kind: "mount", Key: "min", Facet: "骑乘类型"}
	case "骑乘速度上限":
		return &nativeCatalogSort{Kind: "mount", Key: "max", Facet: "骑乘类型"}
	}
	return nil
}

// nativeCatalogMeasureText 给没有 wrap 布局的筛选按钮估个宽度：中文按字号、西文按 0.55 字号。
func nativeCatalogMeasureText(text string, size float32) float32 {
	var w float32
	for _, r := range text {
		if r > 0x2E80 {
			w += size
		} else {
			w += size * 0.55
		}
	}
	return w
}

// ---- 状态初始化与持久化 ----

func defaultCatalogLayout() []nativeCatalogFacet {
	out := make([]nativeCatalogFacet, 0, len(nativeCatalogFacetOrder))
	for _, name := range nativeCatalogFacetOrder {
		out = append(out, nativeCatalogFacet{Name: name, Visible: true})
	}
	return out
}

func catalogLayoutPath() string {
	root := configRoot()
	if root == "" {
		return ""
	}
	return filepath.Join(root, "catalog-layout.json")
}

func loadCatalogLayout() []nativeCatalogFacet {
	fallback := defaultCatalogLayout()
	path := catalogLayoutPath()
	if path == "" {
		return fallback
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return fallback
	}
	var saved []nativeCatalogFacet
	if err := json.Unmarshal(raw, &saved); err != nil || len(saved) == 0 {
		return fallback
	}
	// 只认已知 facet，补上文件里缺的项，顺序按文件走。
	known := map[string]nativeCatalogFacet{}
	for _, facet := range fallback {
		known[facet.Name] = facet
	}
	out := make([]nativeCatalogFacet, 0, len(fallback))
	seen := map[string]bool{}
	for _, facet := range saved {
		def, ok := known[facet.Name]
		if !ok || seen[facet.Name] {
			continue
		}
		seen[facet.Name] = true
		def.Visible = facet.Visible
		out = append(out, def)
	}
	for _, facet := range fallback {
		if !seen[facet.Name] {
			out = append(out, facet)
		}
	}
	return out
}

func saveCatalogLayout(layout []nativeCatalogFacet) {
	path := catalogLayoutPath()
	if path == "" {
		return
	}
	raw, err := json.MarshalIndent(layout, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(path, raw, 0o644)
}

func (a *nativeApp) catalogInit() {
	state := &a.catalogState
	if state.selection == nil {
		state.selection = map[string]map[string]bool{}
	}
	if state.allOf == nil {
		state.allOf = map[string]bool{}
	}
	if state.layout == nil {
		state.layout = loadCatalogLayout()
	}
	if state.scope == "" {
		state.scope = "全部"
	}
	if state.strength == "" {
		state.strength = "强度优先"
	}
	if state.sortKey == "" {
		state.sortKey = "图鉴编号"
	}
	if state.sortScope == "" {
		state.sortScope = "自动"
	}
}

// ---- 数据与筛选 ----

func (a *nativeApp) catalogAllItems() []nativeCatalogItem {
	if a.catalog == nil {
		return nil
	}
	return a.catalog.Items
}

// catalogSearchText 对齐旧版：名称、编号、No.编号、种族、家园工种。
func catalogSearchText(item *nativeCatalogItem) string {
	parts := []string{item.Name, item.ID, item.Number, "No." + item.Number}
	parts = append(parts, item.Facets["种族"]...)
	parts = append(parts, item.Facets["家园工种"]...)
	return strings.ToLower(strings.Join(parts, " "))
}

func catalogTerms(query string) []string {
	return strings.Fields(strings.ToLower(query))
}

// catalogMatches 判断一只奇波是否命中搜索词和全部 facet 条件；exclude 用于算选项计数。
func catalogMatches(item *nativeCatalogItem, terms []string, selection map[string]map[string]bool, allOf map[string]bool, exclude string) bool {
	if len(terms) > 0 {
		text := catalogSearchText(item)
		for _, term := range terms {
			if !strings.Contains(text, term) {
				return false
			}
		}
	}
	for name, values := range selection {
		if name == exclude || len(values) == 0 {
			continue
		}
		facets := item.Facets[name]
		hit := 0
		for value := range values {
			for _, facet := range facets {
				if facet == value {
					hit++
					break
				}
			}
		}
		if allOf[name] {
			if hit < len(values) {
				return false
			}
		} else if hit == 0 {
			return false
		}
	}
	return true
}

// catalogStatus 读奇波存档里的图鉴状态：3 已开、0 未开、4 未知，没有记录按未开算。
func (a *nativeApp) catalogStatus() (map[string]string, bool) {
	status := map[string]string{}
	if a.pets == nil || len(a.pets.PetCatalog) == 0 {
		return status, false
	}
	for _, record := range a.pets.PetCatalog {
		id := strconv.Itoa(record.PetID)
		if id == "0" {
			continue
		}
		switch record.Status {
		case 3:
			status[id] = "unlocked"
		case 4:
			status[id] = "unknown"
		default:
			status[id] = "locked"
		}
	}
	return status, true
}

func (a *nativeApp) catalogScopeCounts() (all, unlocked, locked int, available bool) {
	items := a.catalogAllItems()
	status, available := a.catalogStatus()
	all = len(items)
	if !available {
		return all, 0, 0, false
	}
	unknown := 0
	for i := range items {
		switch status[items[i].ID] {
		case "unlocked":
			unlocked++
		case "unknown":
			unknown++
		}
	}
	if all-unlocked-unknown > 0 {
		locked = all - unlocked - unknown
	}
	return all, unlocked, locked, true
}

func (a *nativeApp) catalogScopeRows() []nativeCatalogItem {
	items := a.catalogAllItems()
	status, available := a.catalogStatus()
	if !available || a.catalogState.scope == "全部" {
		return items
	}
	out := make([]nativeCatalogItem, 0, len(items))
	for i := range items {
		state := status[items[i].ID]
		if a.catalogState.scope == "已开" && state == "unlocked" {
			out = append(out, items[i])
			continue
		}
		if a.catalogState.scope == "未开" && (state == "locked" || state == "") {
			out = append(out, items[i])
		}
	}
	return out
}

func catalogNumberKey(item *nativeCatalogItem) (int, string) {
	var n int
	fmt.Sscanf(item.Number, "%d", &n)
	return n, item.Number
}

// catalogNumber 保留旧签名给星结补漏等页面用。
func catalogNumber(item nativeCatalogItem) int {
	n, _ := catalogNumberKey(&item)
	return n
}

func (a *nativeApp) catalogStrengthRank(item *nativeCatalogItem) int {
	if a.catalogState.strength == "仅按所选排序" {
		return 2
	}
	rating := a.ratings[item.ID]
	if len(rating) == 0 {
		return 2
	}
	tier := func(mode string) int {
		switch rating[mode].Tier {
		case "T0":
			return 0
		case "T1":
			return 1
		}
		return 2
	}
	switch a.catalogState.strength {
	case "协战优先":
		return tier("coop")
	case "奇波对决优先":
		return tier("duel")
	}
	best := tier("coop")
	if duel := tier("duel"); duel < best {
		best = duel
	}
	return best
}

// catalogScore 取一只奇波在某个排序口径下的数值；第二个返回值表示有没有值。
func (a *nativeApp) catalogScore(item *nativeCatalogItem) (float64, bool) {
	spec := nativeCatalogSortSpec(a.catalogState.sortKey)
	if spec == nil {
		return 0, false
	}
	scope := strings.TrimSpace(a.catalogState.sortScope)
	inScope := func(name string) bool {
		return scope == "" || scope == "自动" || scope == name
	}
	switch spec.Kind {
	case "mount":
		if item.Mount == nil || !inScope(nativeJoin(item.Facets["骑乘类型"], "")) {
			return 0, false
		}
		for _, value := range item.Facets["骑乘类型"] {
			if inScope(value) {
				if spec.Key == "max" {
					return item.Mount.Max, true
				}
				return item.Mount.Min, true
			}
		}
		return 0, false
	case "labor":
		best, has := 0.0, false
		for _, labor := range item.Labor {
			if !inScope(labor.Name) {
				continue
			}
			value := labor.Min
			if spec.Key == "max" {
				value = labor.Max
			}
			if !has || value > best {
				best, has = value, true
			}
		}
		return best, has
	case "ranch":
		best, has := 0.0, false
		for _, ranch := range item.Ranch {
			if !inScope(ranch.Name) {
				continue
			}
			if !has || ranch.ExpectedPerDay > best {
				best, has = ranch.ExpectedPerDay, true
			}
		}
		return best, has
	}
	return 0, false
}

// catalogVisibleItems 是结果列表的唯一数据源：范围 → 搜索与筛选项 → 排序。
func (a *nativeApp) catalogVisibleItems() []nativeCatalogItem {
	rows := append([]nativeCatalogItem(nil), a.catalogScopeRows()...)
	terms := catalogTerms(a.catalogState.query)
	out := make([]nativeCatalogItem, 0, len(rows))
	for i := range rows {
		if catalogMatches(&rows[i], terms, a.catalogState.selection, a.catalogState.allOf, "") {
			out = append(out, rows[i])
		}
	}
	direction := 1.0
	if a.catalogState.descending {
		direction = -1
	}
	spec := nativeCatalogSortSpec(a.catalogState.sortKey)
	sort.SliceStable(out, func(i, j int) bool {
		left, right := &out[i], &out[j]
		if a, b := a.catalogStrengthRank(left), a.catalogStrengthRank(right); a != b {
			return a < b
		}
		ln, ls := catalogNumberKey(left)
		rn, rs := catalogNumberKey(right)
		numberLess := func() bool {
			if ln != rn {
				return ln < rn
			}
			if ls != rs {
				return ls < rs
			}
			return left.ID < right.ID
		}
		// 旧版口径：没有选排序字段时按编号；选了就先比数值，数值相同才用编号兜底。
		if spec == nil {
			return numberLess()
		}
		lv, lhas := a.catalogScore(left)
		rv, rhas := a.catalogScore(right)
		if lhas != rhas {
			return lhas
		}
		if lhas && lv != rv {
			if direction > 0 {
				return lv < rv
			}
			return lv > rv
		}
		return numberLess()
	})
	return out
}

// ---- 页面 ----

func (a *nativeApp) catalogPage() {
	a.catalogInit()
	items := a.catalogVisibleItems()
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14, 36, 0, 36), s.Gap(14)).Children(func() {
		a.catalogHero()
		switch a.catalogState.subview {
		case 1:
			a.catalogCounterPanel()
		case 2:
			a.catalogGuidePanel()
		default:
			a.catalogFilterCard()
			a.catalogResultBar(len(items))
			if len(items) == 0 {
				a.emptyState("没有匹配的奇波，试试放宽筛选条件。")
				return
			}
			if a.catalogState.view == 1 {
				a.catalogTable(items)
			} else {
				a.catalogGrid(items)
			}
		}
	})
}

// catalogHero 是图鉴首行：三个分区 tab，右侧是资料版本号。旧版没有大标题。
func (a *nativeApp) catalogHero() {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(12)).Children(func() {
		a.catalogSegmented(&a.catalogState.subview, []catalogSegment{
			{Label: "奇波一览"}, {Label: "属性克制"}, {Label: "家园配置"},
		})
		ui.Box().Style(s.Grow(1))
		version := "图鉴数据 · web/data/catalog.json"
		if a.catalog != nil && a.catalog.Version != "" {
			version = a.catalog.Version
		}
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(version).Style(s.FontSize(12), s.TextColor(a.pal.muted))
	})
}

type catalogSegment struct {
	Label string
	Count string
}

// catalogSegmented 是旧版 .views：surface 轨道、圆角 14、内 3px，
// 选中项是纸白底 + accent 字 + 加粗，hover 出灰底并把字压成墨色。
func (a *nativeApp) catalogSegmented(selected *int, items []catalogSegment) {
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(s.Background(a.pal.surface), s.Radius(14), s.Padding(3), s.Gap(3), s.Align(s.Center)).Children(func() {
		for i := range items {
			index := i
			item := items[index]
			active := *selected == index
			hovered := false
			b := ui.ButtonBase().Style(s.Height(30), s.Padding(0, 11), s.Radius(9))
			if active {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				b.Background(a.pal.paper)
			}
			// TODO(mygo 1.0): .Gap is an attribute now: put s.Gap(…) in the element's Style, given a signal or a function of the state
			// TODO(mygo 1.0): .AlignItems is an attribute now: put s.AlignItems(…) in the element's Style, given a signal or a function of the state
			b.AlignItems(s.Center).Gap(4).Children(func() {
				labelColor := a.pal.muted
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if active {
					labelColor = a.pal.accent
				} else if b.Hovered() {
					hovered = true
					labelColor = a.pal.ink
				}
				// TODO(mygo 1.0): .TextColor(labelColor) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				label := ui.Text(item.Label).Style(s.FontSize(13), s.TextColor(labelColor), s.NoWrap(true))
				if active {
					// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
					label.Bold()
				}
				if item.Count != "" {
					countColor := a.pal.muted
					if active {
						countColor = a.pal.accent
					} else if hovered {
						countColor = a.pal.ink
					}
					// TODO(mygo 1.0): .TextColor(countColor) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(item.Count).Style(s.FontSize(11), s.TextColor(countColor), s.NoWrap(true))
				}
			})
			if hovered && !active {
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				b.Background(a.pal.hover)
			}
			// TODO(mygo 1.0): this handler changes *selected, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			b.OnClick(func() {
				*selected = index
			})
		}
	})
}

func (a *nativeApp) catalogPanelPlaceholder(title string) {
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Width(s.Fill), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(17), s.Padding(20)).Children(func() {
		ui.Column().Style(s.Gap(6)).Children(func() {
			ui.Text(title).Style(s.FontSize(16), s.FontWeight(s.Bold))
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text("这一块随后迁移，先不动。").Style(s.FontSize(12), s.TextColor(a.pal.muted))
		})
	})
}

func (a *nativeApp) catalogCounterPanel() {
	a.catalogCounterTable()
}

func (a *nativeApp) catalogGuidePanel() {
	if a.guides == nil {
		a.catalogPanelPlaceholder("家园配置")
		return
	}
	a.catalogGuideContent()
}

// catalogFilterCard 是筛选卡：左半按行铺 facet 按钮，右半是搜索、重置、配置筛选。
func (a *nativeApp) catalogFilterCard() {
	c := ui.Current()
	const (
		toolsWidth float32 = 452
		gap        float32 = 8
	)
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	width, _ := c.Size()
	cardInner := width - 72 - 30
	available := cardInner - toolsWidth - 12
	type facetButton struct {
		name   string
		width  float32
		values string
		active bool
	}
	buttons := make([]facetButton, 0, len(a.catalogState.layout))
	extras := 0
	for index, facet := range a.catalogState.layout {
		if !facet.Visible {
			continue
		}
		values := ""
		selected := a.catalogState.selection[facet.Name]
		if len(selected) > 0 {
			list := make([]string, 0, len(selected))
			for value := range selected {
				list = append(list, value)
			}
			sort.Strings(list)
			values = strings.Join(list, "、")
		}
		active := values != ""
		if index >= 7 && !a.catalogState.showMore && !active {
			extras++
			continue
		}
		buttonWidth := nativeCatalogMeasureText(facet.Name, 13) + 22
		if values != "" {
			buttonWidth += gap + nativeCatalogMeasureText(values, 13)
		}
		buttons = append(buttons, facetButton{name: facet.Name, width: buttonWidth, values: values, active: active})
	}

	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Box().Style(s.Width(s.Fill), s.Background(a.pal.paper), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Radius(17), s.Padding(15)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(12)).Children(func() {
			// TODO(mygo 1.0): .Width(available) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Column().Style(s.Width(available), s.MinWidth(0), s.Gap(gap)).Children(func() {
				// 旧版按行折行；原生没有 wrap，按估算宽度自己分行。
				var rows [][]facetButton
				var row []facetButton
				var used float32
				push := func(button facetButton) {
					if used > 0 && used+button.width > available {
						rows = append(rows, row)
						row = nil
						used = 0
					}
					row = append(row, button)
					used += button.width + gap
				}
				for _, button := range buttons {
					push(button)
				}
				if extras > 0 || a.catalogState.showMore {
					push(facetButton{name: "更多筛选", width: 88})
				}
				if len(row) > 0 {
					rows = append(rows, row)
				}
				if len(rows) == 0 {
					rows = append(rows, nil)
				}
				for _, line := range rows {
					ui.Row().Style(s.Width(s.Fill), s.Gap(gap)).Children(func() {
						for _, button := range line {
							a.catalogFacetButton(button.name, button.values, button.active && button.name != "更多筛选")
						}
					})
				}
			})
			ui.Row().Style(s.Gap(gap), s.Align(s.Center)).Children(func() {
				// TODO(mygo 1.0): ui.SearchField takes a signal in 1.0, not a pointer: keep a.catalogState.query in a *ui.Signal and pass it
				ui.SearchField(&a.catalogState.query).Placeholder("搜索名称、编号、工种").Style(s.Width(258))
				a.catalogQuietButton("重置", func() {
					a.catalogState.selection = map[string]map[string]bool{}
					a.catalogState.allOf = map[string]bool{}
					a.catalogState.query = ""
					a.catalogState.sortKey = "图鉴编号"
					a.catalogState.strength = "强度优先"
					a.catalogState.sortScope = "自动"
					a.catalogState.descending = false
					a.catalogState.scope = "全部"
				})
				a.catalogOutlineButton("配置筛选", a.catalogTrigramIcon, func() { a.catalogState.configOpen = true })
			})
		})
	})
}

func (a *nativeApp) catalogFacetButton(name, values string, active bool) {
	if name == "更多筛选" {
		a.catalogMoreButton()
		return
	}
	bg := a.pal.paper
	border := a.pal.line
	text := a.pal.ink
	if active {
		bg = a.pal.accentSoft
		border = a.pal.accent
		text = a.pal.accent
	}
	// TODO(mygo 1.0): .Border(border) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Height(34), s.Padding(7, 11), s.Radius(8), s.BorderWidth(1), s.BorderColor(border), s.Background(bg), s.Align(s.Center), s.Gap(8)).Children(func() {
		// TODO(mygo 1.0): .TextColor(text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(name).Style(s.FontSize(13), s.TextColor(text), s.NoWrap(true))
		if values != "" {
			// TODO(mygo 1.0): .TextColor(text) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(values).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(text), s.NoWrap(true))
		}
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() && !active {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(a.pal.hover)
	}
	b.OnClick(func() {
		a.catalogOpenFilter(name)
	})
}

// catalogMoreButton 是旧版 .filter-more：quiet 样式、无边框，文案在
// 「更多筛选 / 收起筛选」之间切换，右侧是 6px 描边折角箭头，展开时翻 225°。
func (a *nativeApp) catalogMoreButton() {
	open := a.catalogState.showMore
	label := "更多筛选"
	if open {
		label = "收起筛选"
	}
	b := ui.ButtonBase().Style(s.Height(34), s.Padding(7, 11), s.Radius(8), s.Background(s.RGBA(0, 0, 0, 0)), s.Align(s.Center), s.Gap(7)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(13), s.TextColor(a.pal.muted), s.NoWrap(true))
		a.catalogChevron(open)
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(a.pal.hover)
	}
	// TODO(mygo 1.0): this handler changes a.catalogState.showMore, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		a.catalogState.showMore = !open
	})
}

// catalogChevron 画 6px 的折角箭头：关闭时朝下，展开时朝上。
func (a *nativeApp) catalogChevron(open bool) {
	ui.Box().Size(6, 6).Draw(func(p *ui.Painter, r ui.Rect) {
		thickness := float32(1.5)
		length := float32(4.4)
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		deg := []float32{45, -45}
		if open {
			deg = []float32{135, -135}
		}
		for i, angle := range deg {
			x := cx - 1.2
			if i == 1 {
				x = cx + 1.2
			}
			px, py := x, cy
			p.Transform(ui.Rotation(angle).Around(px, py), func() {
				p.Fill(ui.Rect{X: px - length/2, Y: py - thickness/2, W: length, H: thickness},
					a.pal.muted, thickness/2)
			})
		}
	})
}

// catalogQuietButton 是旧版 .quiet：透明底透明边、muted 字、padding 8/11、hover 出灰底。
func (a *nativeApp) catalogQuietButton(label string, action func()) {
	b := ui.ButtonBase().Style(s.Height(34), s.Padding(0, 11), s.Radius(8), s.Background(s.RGBA(0, 0, 0, 0)), s.Align(s.Center)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(13), s.TextColor(a.pal.muted))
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

// catalogOutlineButton 是旧版 .outline：白底细边、墨色字；带 icon 的按钮把图标画出来，
// 不依赖字体里有没有 ☷ 这类符号。
func (a *nativeApp) catalogOutlineButton(label string, icon func(*ui.Context), action func()) {
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Height(34), s.Padding(0, 11), s.Radius(8), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(a.pal.paper), s.Align(s.Center), s.Gap(7)).Children(func() {
		if icon != nil {
			icon()
		}
		// TODO(mygo 1.0): .TextColor(a.pal.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(13), s.TextColor(a.pal.ink), s.NoWrap(true))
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

// catalogDirectionButton 是旧版 .outline.direction：36 宽、34 高的方形描边按钮。
func (a *nativeApp) catalogDirectionButton(label string, action func()) {
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Width(36), s.Height(34), s.Padding(0), s.Radius(8), s.BorderWidth(1), s.BorderColor(a.pal.line), s.Background(a.pal.paper), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(s.FontSize(13), s.TextColor(a.pal.ink), s.NoWrap(true))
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

// catalogTrigramIcon 是旧版配置按钮前的 ☷：三条断开的横线。
func (a *nativeApp) catalogTrigramIcon() {
	ui.Box().Size(14, 14).Draw(func(p *ui.Painter, r ui.Rect) {
		thickness := float32(1.2)
		segment := r.W * 0.34
		gap := r.W * 0.30
		for i := 0; i < 3; i++ {
			y := r.Y + r.H*0.20 + float32(i)*r.H*0.30
			p.Fill(ui.Rect{X: r.X, Y: y, W: segment, H: thickness}, a.pal.ink, 1)
			p.Fill(ui.Rect{X: r.X + segment + gap, Y: y, W: segment, H: thickness}, a.pal.ink, 1)
		}
	})
}

// catalogResultBar 是结果栏：标题 + 计数 + 全部/已开/未开，右侧排序与视图切换。
func (a *nativeApp) catalogResultBar(found int) {
	all, unlocked, locked, available := a.catalogScopeCounts()
	if !available {
		a.catalogState.scope = "全部"
	}
	scopeTotal := all
	switch a.catalogState.scope {
	case "已开":
		scopeTotal = unlocked
	case "未开":
		scopeTotal = locked
	}
	scopeItems := []catalogSegment{
		{Label: "全部", Count: strconv.Itoa(all)},
		{Label: "已开", Count: strconv.Itoa(unlocked)},
		{Label: "未开", Count: strconv.Itoa(locked)},
	}
	if !available {
		scopeItems = []catalogSegment{
			{Label: "全部", Count: strconv.Itoa(all)},
			{Label: "已开", Count: "—"},
			{Label: "未开", Count: "—"},
		}
	}
	scopeIndex := 0
	for i, name := range nativeCatalogScopes {
		if name == a.catalogState.scope {
			scopeIndex = i
		}
	}

	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(14)).Children(func() {
		ui.Text("奇波一览").Style(s.FontSize(22), s.FontWeight(s.Bold), s.NoWrap(true))
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Textf("%d / %d 只", found, scopeTotal).Style(s.FontSize(13), s.TextColor(a.pal.muted), s.NoWrap(true))
		a.catalogSegmented(&scopeIndex, scopeItems)
		if !available {
			scopeIndex = 0
		}
		a.catalogState.scope = nativeCatalogScopes[scopeIndex]

		ui.Box().Style(s.Grow(1))

		// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep a.catalogState.strength in a *ui.Signal and pass it
		ui.Select(&a.catalogState.strength, nativeCatalogStrengthModes).Style(s.Width(168))
		// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep a.catalogState.sortKey in a *ui.Signal and pass it
		ui.Select(&a.catalogState.sortKey, nativeCatalogSortKeys).Style(s.Width(150))
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if spec := nativeCatalogSortSpec(a.catalogState.sortKey); spec != nil {
			options := []string{"自动"}
			options = append(options, a.catalogFacetValues(spec.Facet, "不可骑乘")...)
			if !nativeContains(options, a.catalogState.sortScope) {
				a.catalogState.sortScope = "自动"
			}
			// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep a.catalogState.sortScope in a *ui.Signal and pass it
			ui.Select(&a.catalogState.sortScope, options).Style(s.Width(150))
		}
		if !nativeContains(nativeCatalogSortKeys, a.catalogState.sortKey) {
			a.catalogState.sortKey = "图鉴编号"
		}
		if !nativeContains(nativeCatalogStrengthModes, a.catalogState.strength) {
			a.catalogState.strength = "强度优先"
		}
		arrow := "↑"
		if a.catalogState.descending {
			arrow = "↓"
		}
		a.catalogDirectionButton(arrow, func() { a.catalogState.descending = !a.catalogState.descending })
		a.catalogSegmented(&a.catalogState.view, []catalogSegment{{Label: "卡片"}, {Label: "列表"}})
	})
}

func nativeContains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

// catalogFacetValues 汇总某个 facet 的所有取值，按出现次数排，可排除个别值。
func (a *nativeApp) catalogFacetValues(facet, exclude string) []string {
	counts := map[string]int{}
	order := []string{}
	for _, item := range a.catalogAllItems() {
		for _, value := range item.Facets[facet] {
			if value == exclude {
				continue
			}
			if counts[value] == 0 {
				order = append(order, value)
			}
			counts[value]++
		}
	}
	sort.SliceStable(order, func(i, j int) bool {
		if counts[order[i]] != counts[order[j]] {
			return counts[order[i]] > counts[order[j]]
		}
		return order[i] < order[j]
	})
	return order
}

// catalogGrid 按行铺卡片。用 Scroll 而不是虚拟 List：List 量到的高度是整窗，
// 在自己的容器里会被上下居中，首行美术区就被顶出去了。
func (a *nativeApp) catalogGrid(items []nativeCatalogItem) {
	c := ui.Current()
	// TODO(mygo 1.0): c.Size() returns a ui.Reader[ui.Size] (.Get().Width, .Get().Height) in 1.0: read it with Get in a binding to follow it
	width, _ := c.Size()
	avail := width - 72
	const gap float32 = 12
	columns := int((avail + gap) / (cardMinWidth + gap))
	if columns < 2 {
		columns = 2
	}
	if columns > 6 {
		columns = 6
	}
	cardWidth := (avail - float32(columns-1)*gap) / float32(columns)
	ui.ScrollView().Style(s.Grow(1)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(gap), s.Padding(2, 0, 10, 0)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for start := 0; start < len(items); start += columns {
				begin := start
				ui.Row().Style(s.Width(s.Fill), s.Gap(gap)).Children(func() {
					for i := begin; i < begin+columns && i < len(items); i++ {
						a.catalogCard(&items[i], cardWidth)
					}
				})
			}
		})
	})
}

func (a *nativeApp) catalogCard(item *nativeCatalogItem, width float32) {
	model := a.catalogCardModel(item)
	model.Badges = a.catalogTierBadges(item)
	a.cardView(model, width, a.catalogState.selected == item.ID, func() {
		a.catalogState.selected = item.ID
		a.catalogState.detailOpen.Set(true)
	})
}

// catalogTierBadges 把强度口径折成卡片上的徽章文本，T0 与 T1 分开配色。
func (a *nativeApp) catalogTierBadges(item *nativeCatalogItem) []cardBadgeModel {
	rating := a.ratings[item.ID]
	if len(rating) == 0 {
		return nil
	}
	out := []cardBadgeModel{}
	for _, mode := range []struct{ key, label string }{{"duel", "奇波对决"}, {"coop", "协战"}} {
		value, ok := rating[mode.key]
		if !ok || value.Tier == "" {
			continue
		}
		text := mode.label + " " + value.Tier
		if value.Variant != "" {
			text += " · " + value.Variant
		}
		out = append(out, cardBadgeModel{Text: text, Tier: value.Tier})
	}
	return out
}

// catalogTable 是「列表」视图：旧版那张七列表格，选了排序字段时右侧多一列数值。
func (a *nativeApp) catalogTable(items []nativeCatalogItem) {
	spec := nativeCatalogSortSpec(a.catalogState.sortKey)
	const (
		colNumber = 60
		colName   = 200
		colTier   = 150
		colElem   = 60
		colDuel   = 130
		colLabor  = 120
	)
	ui.ScrollView().Style(s.Grow(1)).Children(func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Row().Style(s.Width(s.Fill), s.Height(34), s.Padding(0, 8), s.Gap(10), s.Align(s.Center), s.BorderColor(a.pal.line), s.BorderWidth(0, 0, 1, 0)).Children(func() {
				a.catalogCellText("编号", colNumber, true)
				a.catalogCellText("名称", colName, true)
				a.catalogCellText("强度", colTier, true)
				a.catalogCellText("元素", colElem, true)
				a.catalogCellText("对决标签", colDuel, true)
				a.catalogCellText("家园工种", colLabor, true)
				a.catalogCellText("捕捉地图", 0, true)
				if spec != nil {
					a.catalogCellText(a.catalogState.sortKey, 96, true)
				}
			})
			for i := range items {
				a.catalogTableRow(&items[i], spec, colNumber, colName, colTier, colElem, colDuel, colLabor)
			}
			ui.Box().Style(s.Width(s.Fill), s.Height(10))
		})
	})
}

func (a *nativeApp) catalogCellText(text string, width float32, header bool) {
	if width > 0 {
		ui.Box().Style(s.Width(width)).Children(func() {
			if header {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(text).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Ellipsis(text))
				return
			}
			ui.Text(text).Style(s.FontSize(12), s.Ellipsis(text))
		})
		return
	}
	if header {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(text).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Grow(1))
		return
	}
	ui.Text(text).Style(s.FontSize(12), s.Grow(1), s.Ellipsis(text))
}

func (a *nativeApp) catalogTableRow(item *nativeCatalogItem, spec *nativeCatalogSort, colNumber, colName, colTier, colElem, colDuel, colLabor float32) {
	selected := a.catalogState.selected == item.ID
	// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(s.Width(s.Fill), s.Height(42), s.Padding(0, 8), s.Background(a.pal.paper), s.BorderColor(a.pal.line), s.Align(s.Center), s.Gap(10), s.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Box().Style(s.Width(colNumber)).Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(item.Number).Style(s.FontSize(12), s.TextColor(a.pal.muted), s.NoWrap(true))
		})
		ui.Box().Style(s.Width(colName), s.Overflow(s.Clip)).Children(func() {
			ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
				a.image(nativeCatalogArtPath(*item), 26, 26, nativeInitial(item.Name))
				// TODO(mygo 1.0): .Ellipsis(item.Name) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Ellipsis(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(item.Name).Style(s.FontSize(13), s.FontWeight(s.Bold), s.Ellipsis(item.Name))
			})
		})
		ui.Box().Style(s.Width(colTier)).Children(func() {
			badges := a.catalogTierBadges(item)
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if len(badges) == 0 {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text("—").Style(s.FontSize(12), s.TextColor(a.pal.muted))
				return
			}
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				for _, badge := range badges {
					a.cardBadgeModel(badge)
				}
			})
		})
		a.catalogCellText(nativeJoin(item.Facets["元素"], " · "), colElem, false)
		a.catalogCellText(nativeJoin(item.Facets["对决标签"], " · "), colDuel, false)
		a.catalogCellText(nativeJoin(item.Facets["家园工种"], " · "), colLabor, false)
		a.catalogCellText(fallback(nativeJoin(item.Facets["捕捉地图"], " · "), "—"), 0, false)
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if spec != nil {
			text := "—"
			if value, ok := a.catalogScore(item); ok {
				text = nativeFloat(value)
			}
			ui.Box().Style(s.Width(96)).Children(func() {
				ui.Text(text).Style(s.FontSize(12), s.NoWrap(true))
			})
		}
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(a.pal.hover)
	}
	// TODO(mygo 1.0): this handler changes a.catalogState.selected, a.catalogState.detailOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		a.catalogState.selected = item.ID
		a.catalogState.detailOpen.Set(true)
	})
	_ = selected
}

// catalogDetailContent 是图鉴详情的正文，图鉴详情弹层和星结补漏的弹层共用。
func (a *nativeApp) catalogDetailContent(item *nativeCatalogItem) {
	a.detailHeader(nativeCatalogArtPath(*item), item.Name, "#"+item.Number, nativeInitial(item.Name))
	ui.ScrollView().Style(s.Grow(1)).Children(func() {
		ui.Column().Style(s.Gap(10)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, key := range nativeCatalogFacetOrder {
				values := item.Facets[key]
				if len(values) == 0 {
					continue
				}
				ui.Column().Style(s.Gap(3)).Children(func() {
					// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
					ui.Text(key).Style(s.FontSize(10), s.TextColor(a.pal.muted))
					ui.Text(nativeJoin(values, " · ")).Style(s.FontSize(12), s.LineHeight(1.45))
				})
			}
		})
	})
}
