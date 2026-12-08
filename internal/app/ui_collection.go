package app

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// collectionView is the shared card/list surface used by the native pages.
// Cards are laid out as rows in a virtual List: MyGo builds only the visible
// rows, but the page keeps its own column count so the first row cannot be
// clipped by GridView's scroll handoff.
type collectionView struct {
	mode     int
	listRows []int
	gridRows []int
	lastN    int
	lastRows int
	lastMode int
	// topInset is blank space inside the scroll content above the first row,
	// so the row's outer border is not cut by the viewport's top edge.
	topInset float32
}

func (v *collectionView) sync(n, rows int) {
	if n == v.lastN && rows == v.lastRows && v.mode == v.lastMode {
		return
	}
	v.listRows = v.listRows[:0]
	for i := 0; i < n; i++ {
		v.listRows = append(v.listRows, i)
	}
	v.gridRows = v.gridRows[:0]
	for i := 0; i < rows; i++ {
		v.gridRows = append(v.gridRows, i)
	}
	v.lastN, v.lastRows, v.lastMode = n, rows, v.mode
}

func (v *collectionView) render(
	n int,
	gap, minWidth, cardWidth, cardHeight, availableWidth float32,
	colsHint int,
	card func(i int),
	row func(i int),
) *ui.ListElement[int, int] {
	if n == 0 {
		return nil
	}
	cols := colsHint
	if cols <= 0 {
		cols = int((availableWidth + gap) / (minWidth + gap))
	}
	if cols < 1 {
		cols = 1
	}
	rows := (n + cols - 1) / cols
	v.sync(n, rows)

	if v.mode == 1 {
		return ui.List(v.listRows, func(i int) int { return i }, func(i int, _ ui.ListRow) {
			row(i)
		}).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0))
	}

	return ui.List(v.gridRows, func(r int) int { return r }, func(r int, _ ui.ListRow) {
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
	}).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0), s.Padding(v.topInset, 0, 0, 0))
}
