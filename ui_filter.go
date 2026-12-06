package main

import (
	"fmt"
	"sort"

	"github.com/egoist/mygo/ui"
)

type filterOption struct {
	Value string
	Label string
	Count int
}

type filterGroup struct {
	Key     string
	Label   string
	Options []filterOption
	Single  bool
}

type filterState struct {
	Values map[string]map[string]bool
	Open   string

	// Pet-only conditions from the legacy 「个体筛选」 dialog.
	High       string
	Favor      string
	Six        map[string]map[string]bool
	LaborScore string
	TalentLv   string
	Speed      string
	SpecialAll bool
}

func newFilterState() filterState {
	return filterState{Values: map[string]map[string]bool{}, Six: map[string]map[string]bool{}}
}

func (s filterState) clone() filterState {
	out := filterState{
		Values:     map[string]map[string]bool{},
		Open:       "",
		High:       s.High,
		Favor:      s.Favor,
		Six:        map[string]map[string]bool{},
		LaborScore: s.LaborScore,
		TalentLv:   s.TalentLv,
		Speed:      s.Speed,
		SpecialAll: s.SpecialAll,
	}
	for group, values := range s.Values {
		copied := map[string]bool{}
		for value, on := range values {
			if on {
				copied[value] = true
			}
		}
		out.Values[group] = copied
	}
	for name, grades := range s.Six {
		copied := map[string]bool{}
		for grade, on := range grades {
			if on {
				copied[grade] = true
			}
		}
		out.Six[name] = copied
	}
	return out
}

func (s *filterState) has(group, value string) bool {
	return s.Values[group][value]
}

func (s *filterState) toggle(group, value string, single bool) {
	if s.Values[group] == nil {
		s.Values[group] = map[string]bool{}
	}
	if single {
		selected := s.Values[group][value]
		s.Values[group] = map[string]bool{}
		if !selected {
			s.Values[group][value] = true
		}
		return
	}
	if s.Values[group][value] {
		delete(s.Values[group], value)
	} else {
		s.Values[group][value] = true
	}
}

func (s *filterState) clearGroup(group string) {
	delete(s.Values, group)
}

func (s *filterState) clear() {
	s.Values = map[string]map[string]bool{}
	s.Open = ""
	s.High = ""
	s.Favor = ""
	s.Six = map[string]map[string]bool{}
	s.LaborScore = ""
	s.TalentLv = ""
	s.Speed = ""
	s.SpecialAll = false
}

func (s *filterState) activeCount() int {
	n := 0
	for _, values := range s.Values {
		if len(values) > 0 {
			n++
		}
	}
	for _, grades := range s.Six {
		if len(grades) > 0 {
			n++
		}
	}
	if atoiSafe(s.High) > 0 {
		n++
	}
	if atoiSafe(s.Favor) > 0 {
		n++
	}
	if atoiSafe(s.LaborScore) > 0 {
		n++
	}
	if atoiSafe(s.TalentLv) > 0 {
		n++
	}
	if atoiSafe(s.Speed) > 0 {
		n++
	}
	return n
}

func (s *filterState) selectedSummary(group string) string {
	values := s.Values[group]
	if len(values) == 0 {
		return ""
	}
	if len(values) == 1 {
		for value := range values {
			return value
		}
	}
	return fmt.Sprintf("已选 %d 项", len(values))
}

func (a *nativeApp) filterBar(c *ui.Context, groups []filterGroup, state *filterState) {
	ui.Row(c).FillWidth().Height(32).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.ScrollHorizontal(c).Grow(1).Height(32).Children(func() {
			ui.Row(c).Gap(6).Children(func() {
				for _, group := range groups {
					a.filterChip(c, group, state)
				}
			})
		})
		if state.activeCount() > 0 {
			if ui.Button(c, "清除筛选").Clicked() {
				state.clear()
			}
		}
	})
}

func (a *nativeApp) filterTray(c *ui.Context, groups []filterGroup, state *filterState) {
	if state.Open != "" {
		for _, group := range groups {
			if group.Key == state.Open {
				a.filterPanel(c, group, state)
				return
			}
		}
	}
	ui.Row(c).FillWidth().Height(42).Padding(7, 8).AlignItems(ui.Center).
		Background(a.pal.surface).Radius(9).Children(func() {
		ui.Text(c, "点击上方条件展开筛选，支持多选组合。").FontSize(11).TextColor(a.pal.muted)
	})
}

func (a *nativeApp) filterChip(c *ui.Context, group filterGroup, state *filterState) {
	summary := state.selectedSummary(group.Key)
	label := group.Label
	if summary != "" {
		label += " · " + summary
	}
	active := summary != ""
	open := state.Open == group.Key
	bg := a.pal.surface
	color := a.pal.muted
	if active || open {
		bg = a.pal.accentSoft
		color = a.pal.accent
	}
	b := ui.ButtonBase(c).Padding(6, 10).Radius(8).Background(bg).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(color)
	})
	if b.Hovered() {
		b.Background(a.pal.hover)
	}
	if b.Clicked() {
		if open {
			state.Open = ""
		} else {
			state.Open = group.Key
		}
	}
}

func (a *nativeApp) filterPanel(c *ui.Context, group filterGroup, state *filterState) {
	options := append([]filterOption(nil), group.Options...)
	sort.SliceStable(options, func(i, j int) bool { return options[i].Count > options[j].Count })
	labels := []string{"全部"}
	for _, option := range options {
		labels = append(labels, fmt.Sprintf("%s (%d)", fallback(option.Label, option.Value), option.Count))
	}
	current := "全部"
	for i, option := range options {
		if state.has(group.Key, option.Value) {
			current = labels[i+1]
			break
		}
	}
	ui.Row(c).FillWidth().Padding(7, 8).Gap(8).AlignItems(ui.Center).
		Background(a.pal.surface).Radius(9).Children(func() {
		ui.Text(c, group.Label).FontSize(11).TextColor(a.pal.muted).Width(46)
		ui.Select(c, &current, labels).Width(240)
	})
	for i, option := range options {
		if current == labels[i+1] && !state.has(group.Key, option.Value) {
			state.clearGroup(group.Key)
			state.toggle(group.Key, option.Value, true)
		}
	}
	if current == "全部" && len(state.Values[group.Key]) > 0 {
		state.clearGroup(group.Key)
	}
}
