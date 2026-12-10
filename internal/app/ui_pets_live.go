package app

import (
	"os"
	"strings"
	"time"
)

func cssEaseOut(t float32) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	u := t
	for i := 0; i < 5; i++ {
		slope := bezierSlope(u, 0, 0.58)
		if slope < 1e-4 {
			break
		}
		u -= (bezierPoint(u, 0, 0.58) - t) / slope
		if u < 0 {
			u = 0
		} else if u > 1 {
			u = 1
		}
	}
	return bezierPoint(u, 0, 1)
}

// bezierPoint 是三次贝塞尔在参数 u 处的取值，控制点固定为 (0,0)(a)(b)(1,1)。
func bezierPoint(u, a, b float32) float32 {
	inv := 1 - u
	return 3*inv*inv*u*a + 3*inv*u*u*b + u*u*u
}

func bezierSlope(u, a, b float32) float32 {
	inv := 1 - u
	return 3*inv*inv*a + 6*inv*u*(b-a) + 3*u*u*(1-b)
}

// setPetsLive 开关实时同步；状态写进 pets-options.json，下次启动恢复。
func (a *nativeApp) setPetsLive(on bool) {
	if a.petsState.live == on {
		return
	}
	a.petsState.live = on
	a.livePulseStart = time.Now()
	a.liveDotAt = time.Now()
	cfg := a.releaseConfig
	cfg.LiveSync = on
	// 详情卡的默认展开状态由设置写入；这里不能顺带把
	// 当前临时展开/收起固化成默认值，main 的 setPetsLive 也没有这个副作用。
	a.releaseConfig = cfg
	_ = saveReleaseConfig(cfg)
	if !on {
		a.stopLiveWatcher()
		a.invalidate()
		return
	}
	a.startLiveWatcher()
	a.invalidate()
}

func (a *nativeApp) stopLiveWatcher() {
	if a.liveStop == nil {
		return
	}
	close(a.liveStop)
	a.liveStop = nil
}

// startLiveWatcher 起轮询；旧版只在「我的奇波 / 图鉴」页挂着定时器，
// 进这两页时会先静默对齐一次。
func (a *nativeApp) startLiveWatcher() {
	if a.petPluginSnapshot || a.liveStop != nil || a.win == nil || !a.petsState.live {
		return
	}
	if a.page.Get() != nativePagePets && a.page.Get() != nativePageCatalog {
		return
	}
	stop := make(chan struct{})
	a.liveStop = stop
	path := a.petSourcePath
	go a.watchPetsFile(stop, path, func(p string, size int64, mod time.Time) {
		a.win.Update(func() { a.applyLiveStat(p, size, mod) })
	})
	a.win.Update(a.applyLiveNow)
}

// applyLiveNow 是开启实时（或回到奇波页）时的立即对齐。
func (a *nativeApp) applyLiveNow() {
	if a.petSourcePath == "" {
		return
	}
	if info, err := os.Stat(a.petSourcePath); err == nil {
		a.applyLiveStat(a.petSourcePath, info.Size(), info.ModTime())
	}
}

// applyLiveStat 在 UI 线程决定要不要重读：页面不对就跳过且不记基线，
// 上次读取失败时即使 stat 没变也强制重读，避免卡在警告态。
func (a *nativeApp) applyLiveStat(path string, size int64, mod time.Time) {
	if a.petPluginSnapshot || !a.petsState.live {
		return
	}
	if a.page.Get() != nativePagePets && a.page.Get() != nativePageCatalog {
		return
	}
	if a.petsErr == nil && a.livePath == path && a.liveSize == size && a.liveMod.Equal(mod) {
		return
	}
	a.livePath, a.liveSize, a.liveMod = path, size, mod
	a.reloadPets(path)
}

// petsLiveInterval 是实时同步的轮询间隔；测试里会调小。
var petsLiveInterval = 2 * time.Second

// watchPetsFile 是实时同步的轮询循环：每轮只做一次 Stat，把结果交给 apply。
func (a *nativeApp) watchPetsFile(stop <-chan struct{}, path string, apply func(string, int64, time.Time)) {
	ticker := time.NewTicker(petsLiveInterval)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}

		if path != "" {
			if info, err := os.Stat(path); err == nil {
				apply(path, info.Size(), info.ModTime())
				continue
			}
		}
		// 没路径、或原文件不在了：看看配置是不是已经指到别的数据文件。
		found, err := readPetConfig()
		if err != nil || strings.TrimSpace(found) == "" {
			continue
		}
		path = strings.TrimSpace(found)
		if info, err := os.Stat(path); err == nil {
			apply(path, info.Size(), info.ModTime())
		}
	}
}

// reloadPets 只重读奇波快照，不动库存和加工；选中项没了就清空。
func (a *nativeApp) reloadPets(path string) {
	a.petPluginSnapshot = false
	pets, err := loadNativePets(path)
	a.pets, a.petsErr = pets, err
	a.petSourcePath = path
	if info, statErr := os.Stat(path); statErr == nil {
		a.petSourceUpdated = info.ModTime().Format("2006-01-02 15:04")
	}
	a.refreshPetSnapshot()
}

func (a *nativeApp) refreshPetSnapshot() {
	a.recomputeRelease()
	a.petsState.collection.lastN = -1
	if a.petsState.selected != "" {
		found := false
		if a.pets != nil {
			for _, pet := range a.pets.Pets {
				if pet.GUID == a.petsState.selected {
					found = true
					break
				}
			}
		}
		if !found {
			a.petsState.selected = ""
		}
	}
}
