package app

import (
	"time"
)

func (a *nativeApp) refreshData() {
	if a.refreshBusy || a.petPluginRefreshing {
		return
	}
	a.refreshStarted = time.Now()
	a.refreshBusy = true
	a.beginRefreshPhase("loading")
	if a.settings.PetPluginEnabled {
		a.refreshMyPets()
		return
	}
	a.loadLocalData()
	a.startLiveWatcher()
	a.finishRefresh(false, nil)
}

// beginRefreshPhase 切到某个刷新状态并（必要时）启动帧循环。
func (a *nativeApp) beginRefreshPhase(phase string) {
	a.refreshPhase = phase
	a.refreshT = 0
	if phase == "loading" {
		a.refreshFade = 0
	} else {
		a.refreshFade = 1
	}
	if a.refreshLoop || a.win == nil {
		return
	}
	a.refreshLoop = true
	go func() {
		last := time.Now()
		for {
			time.Sleep(16 * time.Millisecond)
			now := time.Now()
			dt := float32(now.Sub(last).Seconds())
			last = now
			t := a.refreshT + dt
			fade := a.refreshFade
			phase := a.refreshPhase
			switch phase {
			case "loading":
				fade = minF32(fade+dt/0.09, 1)
			case "success", "error":
				hold := float32(refreshHoldSuccess.Seconds())
				if phase == "error" {
					hold = float32(refreshHoldError.Seconds())
				}
				if t > hold {
					fade = maxF32(fade-dt/0.12, 0)
				}
			default:
				if fade <= 0 {
					return
				}
			}
			done := (phase == "success" || phase == "error") && fade <= 0
			a.win.Update(func() {
				a.refreshT = t
				a.refreshFade = fade
				if done {
					a.refreshPhase = ""
					a.refreshT = 0
					a.refreshLoop = false
				}
				a.invalidate()
			})
			if done {
				return
			}
		}
	}()
}

// finishRefresh 收尾：先保证加载状态至少一个涟漪周期，再定格兰或叉，之后淡回箭头。
func (a *nativeApp) finishRefresh(fail bool, after func()) {
	go func() {
		if remain := refreshSpinMinimum - time.Since(a.refreshStarted); remain > 0 {
			time.Sleep(remain)
		}
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			a.refreshBusy = false
			a.petPluginRefreshing = false
			phase := "success"
			if fail {
				phase = "error"
			}
			a.beginRefreshPhase(phase)
			if after != nil {
				after()
			}
			a.invalidate()
		})
	}()
}

func maxF32(v, limit float32) float32 {
	if v > limit {
		return v
	}
	return limit
}

// pinButton 照 main 的 .pin-trigger：未钉住时图钉斜放 -45°、中性色；
// 钉住后转正、换成强调色和强调底色。状态以窗口实际返回为准。
