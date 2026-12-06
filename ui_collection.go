package main

import "github.com/egoist/mygo/ui"

// collectionView is the shared card/list surface used by the native pages.
// Cards are laid out as rows in a virtual List: MyGo builds only the visible
// rows, but the page keeps its own column count so the first row cannot be
// clipped by GridView's scroll handoff.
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
	c *ui.Context,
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
		v.gridList = ui.ListState{}
		v.list = ui.ListState{}
		v.lastN = n
		v.lastMode = v.mode
	}
	if v.mode == 1 {
		_, ch := c.Size()
		listH := ch
		if listH < 300 {
			listH = 300
		}
		ui.List(c, &v.list, n, row).Height(listH).MinHeight(0)
		return
	}
	_, ch := c.Size()
	listH := ch
	if listH < 300 {
		listH = 300
	}
	cols := colsHint
	if cols <= 0 {
		cols = int((availableWidth + gap) / (minWidth + gap))
	}
	if cols < 1 {
		cols = 1
	}
	rows := (n + cols - 1) / cols
	ui.List(c, &v.gridList, rows, func(r int) {
		ui.Row(c).FillWidth().Height(cardHeight + gap*0.7).Gap(0).Padding(0).Children(func() {
			for col := 0; col < cols; col++ {
				index := r*cols + col
				ui.Box(c).Width(cardWidth+gap).Height(cardHeight+gap).Padding(0, gap, 0, 0).Children(func() {
					ui.Box(c).Width(cardWidth).Height(cardHeight).MinWidth(0).Children(func() {
						if index < n {
							card(index)
						}
					})
				})
			}
		})
	}).Height(listH).MinHeight(0).Padding(v.topInset, 0, 0, 0)
}
