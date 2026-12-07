package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	// collectionView is the shared card/list surface used by the native pages.
	// Cards are laid out as rows in a virtual List: MyGo builds only the visible
	// rows, but the page keeps its own column count so the first row cannot be
	// clipped by GridView's scroll handoff.
)

// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
type collectionView struct {
	mode     int
	gridList ui.ListState
	list     ui.ListState
	lastN    int
	lastMode int
	// topInset is blank space inside the scroll content above the first row,
	// so the row's outer border is not cut by the viewport's top edge.
	topInset float32
}

func (v *collectionView) render(

	n int,
	gap, minWidth, cardWidth, cardHeight, availableWidth float32,
	colsHint int,
	card func(i int),
	row func(i int),
) {
	if n == 0 {
		return
	}
	if n != v.lastN || v.mode != v.lastMode {
		// TODO(mygo 1.0): ui.ListState is gone: List takes items, a key and a row function; selection is a *ui.Signal[K] or a *ui.Set[K]
		v.gridList = ui.ListState{}
		v.list = ui.ListState{}
		v.lastN = n
		v.lastMode = v.mode
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if v.mode == 1 {
		// TODO(mygo 1.0): ui.List takes the items and a key in 1.0, not a *ListState: ui.List(items, func(it T) K { … }, func(it T, r ui.ListRow) { … }); what ListState held are the list's methods (.Select, .SelectMany, .FollowEnd, .RowHeight…)
		ui.List(&v.list, n, row).Style(s.Height(float32(n)*64), s.MinHeight(0))
		return
	}
	cols := colsHint
	if cols <= 0 {
		cols = int((availableWidth + gap) / (minWidth + gap))
	}
	if cols < 1 {
		cols = 1
	}
	rows := (n + cols - 1) / cols
	// TODO(mygo 1.0): ui.List takes the items and a key in 1.0, not a *ListState: ui.List(items, func(it T) K { … }, func(it T, r ui.ListRow) { … }); what ListState held are the list's methods (.Select, .SelectMany, .FollowEnd, .RowHeight…)
	// TODO(mygo 1.0): .Height(float32(rows) * (cardHeight + gap*0.7)) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Height(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Padding(v.topInset) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Padding(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.List(&v.gridList, rows, func(r int) {
		ui.Row().Style(s.Width(s.Fill), s.Height(cardHeight+gap*0.7), s.Gap(0), s.Padding(0)).Children(func() {
			for col := 0; col < cols; col++ {
				index := r*cols + col
				ui.Box().Style(s.Width(cardWidth+gap), s.Height(cardHeight+gap), s.Padding(0, gap, 0, 0)).Children(func() {
					ui.Box().Style(s.Width(cardWidth), s.Height(cardHeight), s.MinWidth(0)).Children(func() {
						if index < n {
							card(index)
						}
					})
				})
			}
		})
	}).Style(s.Height(float32(rows)*(cardHeight+gap*0.7)), s.MinHeight(0), s.Padding(v.topInset, 0, 0, 0))
}
