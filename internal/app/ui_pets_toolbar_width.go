package app

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
)

// 筛选胶囊的宽度不是内容一变就硬切，而是用 HUD 同款欠阻尼弹簧跑过去，
// 换筛选时能看到一点 Q 弹的过冲再落定。
type petToolbarWidthAnim struct {
	spring    hudSpring
	sig       *ui.Signal[float32]
	animating bool
}

func (a *nativeApp) petToolbarWidthSignal(key string, target float32) *ui.Signal[float32] {
	if a.petsState.toolbarWidths == nil {
		a.petsState.toolbarWidths = map[string]*petToolbarWidthAnim{}
	}
	anim := a.petsState.toolbarWidths[key]
	if anim == nil {
		anim = &petToolbarWidthAnim{
			spring: hudSpring{stiffness: 280, damping: 16},
			sig:    ui.NewSignal(target),
		}
		anim.spring.snap(float64(target))
		a.petsState.toolbarWidths[key] = anim
		return anim.sig
	}
	if math.Abs(anim.spring.target-float64(target)) <= 0.5 {
		return anim.sig
	}
	anim.spring.target = float64(target)
	if a.win == nil {
		anim.spring.snap(float64(target))
		anim.sig.Set(target)
		return anim.sig
	}
	if !anim.animating {
		anim.animating = true
		go a.runPetToolbarWidthAnim(anim)
	}
	return anim.sig
}

func (a *nativeApp) runPetToolbarWidthAnim(anim *petToolbarWidthAnim) {
	ticker := time.NewTicker(16 * time.Millisecond)
	defer ticker.Stop()
	last := time.Now()
	for now := range ticker.C {
		dt := now.Sub(last).Seconds()
		last = now
		moving := false
		done := make(chan bool, 1)
		a.win.Update(func() {
			moving = anim.spring.step(dt)
			anim.sig.Set(float32(anim.spring.pos))
			if !moving {
				anim.animating = false
			}
			done <- moving
		})
		if !<-done {
			return
		}
	}
}
