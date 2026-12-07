package main

import (
	"fmt"
	"sort"

	"github.com/egoist/mygo/style"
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

func (a *nativeApp) filterBar(groups []filterGroup, state *filterState) {
	ui.Row().Style(style.Width(style.Fill), style.Height(32), style.Gap(6), style.Align(style.Center)).Children(func() {
		ui.ScrollView().Style(style.Direction(style.Horizontal), style.Overflow(style.ScrollX), style.Grow(1), style.Height(32)).Children(func() {
			ui.Row().Style(style.Gap(6)).Children(func() {
				for _, group := range groups {
					a.filterChip(group, state)
				}
			})
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if state.activeCount() > 0 {
			ui.Button("清除筛选").OnClick(func() {
				state.clear()
			})
		}
	})
}

func (a *nativeApp) filterTray(groups []filterGroup, state *filterState) {
	if state.Open != "" {
		for _, group := range groups {
			if group.Key == state.Open {
				a.filterPanel(group, state)
				return
			}
		}
	}
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Width(style.Fill), style.Height(42), style.Padding(7, 8), style.Align(style.Center), style.Background(a.pal.surface), style.Radius(9)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("点击上方条件展开筛选，支持多选组合。").Style(style.FontSize(11), style.TextColor(a.pal.muted))
	})
}

func (a *nativeApp) filterChip(group filterGroup, state *filterState) {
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
	// TODO(mygo 1.0): .Background(bg) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	b := ui.ButtonBase().Style(style.Padding(6, 10), style.Radius(8), style.Background(bg)).Children(func() {
		// TODO(mygo 1.0): .TextColor(color) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(label).Style(style.FontSize(12), style.TextColor(color))
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(a.pal.hover)
	}
	// TODO(mygo 1.0): this handler changes state.Open, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		if open {
			state.Open = ""
		} else {
			state.Open = group.Key
		}
	})
}

func (a *nativeApp) filterPanel(group filterGroup, state *filterState) {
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
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Row().Style(style.Width(style.Fill), style.Padding(7, 8), style.Gap(8), style.Align(style.Center), style.Background(a.pal.surface), style.Radius(9)).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(group.Label).Style(style.FontSize(11), style.TextColor(a.pal.muted), style.Width(46))
		// TODO(mygo 1.0): ui.Select takes a signal in 1.0, not a pointer: keep current in a *ui.Signal and pass it
		ui.Select(&current, labels).Style(style.Width(240))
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
