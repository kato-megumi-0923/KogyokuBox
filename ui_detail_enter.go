package main

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// playPanelEnter 给烹饪、加工、仓库的详情卡一个 220ms 的入场动画，
// 对应 main 的 craft-detail-swap：从下方 7px、透明度 .55、scale .985 收住。
func (a *nativeApp) playPanelEnter() {
	if a.panelIn == nil {
		return
	}
	a.panelIn.Jump(0)
	a.panelIn.Play([]ui.Keyframe{
		{At: 0, Value: 0},
		{At: 220 * time.Millisecond, Value: 1, Ease: ui.CubicBezier(.2, .8, .2, 1)},
	})
}

func (a *nativeApp) panelEnterStyle() s.Attr {
	return s.Dynamic(func() s.Attr {
		if a.panelIn == nil {
			return s.Opacity(1)
		}
		out := 1 - a.panelIn.Get()
		return s.Of(
			s.Translate(0, 7*out),
			s.Opacity(1-0.45*out),
			s.Scale(1-0.015*out),
		)
	})
}
