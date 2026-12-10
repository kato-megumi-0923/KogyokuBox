package app

import (
	"math"
	"regexp"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	hudwin "kogyokubox/internal/hud"
)

// hudSpring 是一个轻量的二阶欠阻尼弹簧积分器，用于驱动灵动岛胶囊的
// 宽、高与圆角产生真实的 Q 弹回弹与果冻微错拍变形。
type hudSpring struct {
	pos       float64
	vel       float64
	target    float64
	stiffness float64
	damping   float64
}

func (sp *hudSpring) snap(v float64) {
	sp.pos, sp.target, sp.vel = v, v, 0
}

func (sp *hudSpring) step(dt float64) bool {
	if dt <= 0 {
		return false
	}
	if dt > 0.05 {
		dt = 0.05
	}
	const sub = 2
	h := dt / sub
	for i := 0; i < sub; i++ {
		acc := -sp.stiffness*(sp.pos-sp.target) - sp.damping*sp.vel
		sp.vel += acc * h
		sp.pos += sp.vel * h
	}
	if math.Abs(sp.pos-sp.target) < 0.25 && math.Abs(sp.vel) < 1.2 {
		sp.pos = sp.target
		sp.vel = 0
		return false
	}
	return true
}

// 游戏 HUD：灵动岛风格 Liquid Glass 雷达胶囊。
// 静止时窗口严丝合缝紧贴胶囊尺寸（零多余透明长方块轮廓）；
// 状态切换播放 Q 弹弹簧变形时临时使用无边框画布跑 60fps 欠阻尼弹簧，落定后立刻收紧。
type pluginHUD struct {
	app       *nativeApp
	win       *mygo.Window
	rev       *ui.Signal[int]
	morphSig  *ui.Signal[int]
	hotkey    string
	hotkeySig *ui.Signal[ui.KeyShortcut]

	visible         bool // 用户想要的显隐（F8 只改这个，不改设置里的总开关）
	shown           bool // 窗口当前是否真的显示
	placing         bool // 程序主动定位中，忽略本次 OnMove 避免误保存
	watching        bool
	watchGen        uint64
	cachedPID       uint32
	pidCheckedAt    time.Time
	followCheckedAt time.Time
	backdropGen     uint64
	backdropTimer   *time.Timer
	backdrop        *ui.Bitmap
	capturing       bool
	winW, winH      int // 当前窗口实际尺寸
	lastX, lastY    int // 上次由程序放置的窗口坐标，用于检测游戏窗口是否移动
	savePos         *time.Timer
	model           hudModel

	// 灵动岛三轴欠阻尼弹簧：宽略快于高，产生果冻拉伸/挤压肉感。
	springInit bool
	animating  bool
	animGen    uint64
	wSpring    hudSpring
	hSpring    hudSpring
	rSpring    hudSpring
}

type hudModel struct {
	game       bool
	plugin     bool
	radar      bool
	pulsing    bool
	pinned     bool
	found      bool
	count      int
	countKnown bool
	countdown  string
	main       string
	badge      string
	sub        string
}

const (
	hudCanvasW       = 464 // 画布宽，为 424px 展开态预留左右 Q 弹过冲余量
	hudCanvasH       = 72  // 画布高，为 58px 发现态预留底部 Q 弹过冲余量
	hudIdleW         = 172 // 待机紧凑小药丸
	hudIdleH         = 36
	hudScanW         = 424 // 脉冲扫描 / 常驻展开横条
	hudScanH         = 38
	hudFoundW        = 424 // 发现特殊奇波大卡（与扫描同宽，避免常驻→发现二次横向弹跳）
	hudFoundH        = 58
	hudDragHitW      = 34 // 仅最左侧拖拽把手区域接收鼠标，右侧主体全部穿透给游戏
	hudPollEvery     = 120 * time.Millisecond
	hudPIDEvery      = 1500 * time.Millisecond
	hudFollowEvery   = 500 * time.Millisecond
	hudBackdropEvery = 140 * time.Millisecond
	hudDefaultKey    = "F8"
	hudRadarModKey   = "kibo.hudrange"
)

var (
	hudCountRE  = regexp.MustCompile(`发现\s*=\s*(\d+)`)
	hudTargetRE = regexp.MustCompile(`目标\s*=\s*([^）]+)`)
	hudPulseRE  = regexp.MustCompile(`(\d+(?:\.\d+)?)s\s*后还原`)
)

func hudTargetGeometry(m hudModel) (w, h, r float64) {
	switch {
	case m.found:
		return hudFoundW, hudFoundH, 20
	case m.pulsing || m.pinned:
		return hudScanW, hudScanH, hudScanH / 2
	default:
		return hudIdleW, hudIdleH, hudIdleH / 2
	}
}

func (h *pluginHUD) initSprings(m hudModel) {
	w, hh, r := hudTargetGeometry(m)
	h.wSpring = hudSpring{stiffness: 280, damping: 16}
	h.hSpring = hudSpring{stiffness: 210, damping: 14.5}
	h.rSpring = hudSpring{stiffness: 250, damping: 19}
	h.wSpring.snap(w)
	h.hSpring.snap(hh)
	h.rSpring.snap(r)
	h.springInit = true
}

func (a *nativeApp) animateHUDTo(m hudModel) {
	hud := a.hud
	if hud == nil {
		return
	}
	if !hud.springInit {
		hud.initSprings(m)
		return
	}
	w, hh, r := hudTargetGeometry(m)
	changed := math.Abs(hud.wSpring.target-w) > 0.5 ||
		math.Abs(hud.hSpring.target-hh) > 0.5 ||
		math.Abs(hud.rSpring.target-r) > 0.5
	hud.wSpring.target = w
	hud.hSpring.target = hh
	hud.rSpring.target = r
	if !changed {
		return
	}
	// 没有活跃渲染窗（如单元测试）时直接一步落定。
	if hud.win == nil {
		hud.wSpring.snap(w)
		hud.hSpring.snap(hh)
		hud.rSpring.snap(r)
		return
	}
	// 动画已在跑时直接无缝改目标值，不重复开第二个动画循环。
	if hud.animating {
		return
	}

	hud.animating = true
	hud.animGen++
	gen := hud.animGen
	win := hud.win
	go func() {
		ticker := time.NewTicker(16 * time.Millisecond)
		defer ticker.Stop()
		last := time.Now()
		for now := range ticker.C {
			dt := now.Sub(last).Seconds()
			last = now
			done := make(chan bool, 1)
			win.Update(func() {
				if a.hud == nil || !a.hud.shown || a.hud.animGen != gen {
					if a.hud != nil && a.hud.animGen == gen {
						a.hud.animating = false
					}
					done <- true
					return
				}
				mw := a.hud.wSpring.step(dt)
				mh := a.hud.hSpring.step(dt)
				mr := a.hud.rSpring.step(dt)
				if a.hud.morphSig != nil {
					a.hud.morphSig.Update(func(v int) int { return v + 1 })
				}
				if mw || mh || mr {
					done <- false
					return
				}
				a.hud.animating = false
				a.syncHUDInputRegion()
				done <- true
			})
			if <-done {
				return
			}
		}
	}()
}

func (a *nativeApp) initPluginHUD() {
	if a.hud != nil {
		return
	}
	hud := &pluginHUD{
		app:      a,
		rev:      ui.NewSignal(0),
		morphSig: ui.NewSignal(0),
		hotkey:   a.hudHotkey(),
		visible:  a.hudEnabled(),
	}
	hud.initSprings(hud.model)
	if key, err := ui.ParseKeyShortcut(hud.hotkey); err == nil {
		hud.hotkeySig = ui.NewSignal(key)
	} else {
		hud.hotkeySig = ui.NewSignal(ui.KeyShortcut{Key: ui.KeyF8})
	}
	a.hud = hud
	a.registerHUDHotkey(hud.hotkey)
	if hud.visible {
		a.startHUDWatch()
	}
}

func (a *nativeApp) hudEnabled() bool {
	if a.settings.HUDEnabled == nil {
		return false
	}
	return *a.settings.HUDEnabled
}

func (a *nativeApp) hudHotkey() string {
	if strings.TrimSpace(a.settings.HUDHotkey) != "" {
		return strings.TrimSpace(a.settings.HUDHotkey)
	}
	return hudDefaultKey
}

func (a *nativeApp) setHUDEnabled(on bool) {
	next := a.settings
	value := on
	next.HUDEnabled = &value
	a.settings = next
	_ = (SettingsService{}).Save(next)
	if a.hud == nil {
		return
	}
	a.hud.visible = on
	if on {
		a.startHUDWatch()
		a.refreshHUDNow()
	} else {
		a.stopHUDWatch()
		a.hideHUDWindow()
	}
	a.invalidate()
}

func (a *nativeApp) togglePluginHUD() {
	run := func() {
		hud := a.hud
		if hud == nil || !a.hudEnabled() {
			return
		}
		hud.visible = !hud.visible
		if hud.visible {
			a.startHUDWatch()
			a.pollHUD()
		} else {
			a.stopHUDWatch()
			a.hideHUDWindow()
		}
	}
	if a.win != nil {
		a.win.Update(run)
		return
	}
	run()
}

func (a *nativeApp) startHUDWatch() {
	hud := a.hud
	if hud == nil || hud.watching {
		return
	}
	hud.watching = true
	hud.watchGen++
	gen := hud.watchGen
	var tick func()
	tick = func() {
		time.AfterFunc(hudPollEvery, func() {
			if a.win == nil {
				if a.hud != nil && a.hud.watchGen == gen {
					a.hud.watching = false
				}
				return
			}
			a.win.Update(func() {
				if a.hud == nil || !a.hud.watching || a.hud.watchGen != gen {
					return
				}
				if a.pollHUD() {
					tick()
				}
			})
		})
	}
	tick()
}

func (a *nativeApp) stopHUDWatch() {
	if a.hud == nil {
		return
	}
	a.hud.watching = false
	a.hud.watchGen++
}

func (a *nativeApp) startHUDBackdropLoop() {
	hud := a.hud
	if hud == nil || hud.win == nil {
		return
	}
	hud.backdropGen++
	gen := hud.backdropGen
	if hud.backdropTimer != nil {
		hud.backdropTimer.Stop()
	}
	var step func()
	step = func() {
		hud.backdropTimer = time.AfterFunc(hudBackdropEvery, func() {
			if a.win == nil {
				return
			}
			a.win.Update(func() {
				if a.hud == nil || !a.hud.shown || a.hud.win == nil || a.hud.backdropGen != gen {
					return
				}
				a.refreshHUDBackdrop()
				step()
			})
		})
	}
	a.refreshHUDBackdrop()
	step()
}

func (a *nativeApp) stopHUDBackdropLoop() {
	if a.hud == nil {
		return
	}
	a.hud.backdropGen++
	if a.hud.backdropTimer != nil {
		a.hud.backdropTimer.Stop()
		a.hud.backdropTimer = nil
	}
	if a.hud.win != nil {
		hudwin.SetCaptureExcluded(a.hud.win.NativeHandle(), false)
	}
	a.hud.capturing = false
	a.hud.backdrop = nil
}

func (a *nativeApp) refreshHUDBackdrop() {
	hud := a.hud
	if hud == nil || hud.win == nil || !hud.shown || hud.capturing {
		return
	}
	hwnd := hud.win.NativeHandle()
	if hwnd == 0 {
		return
	}
	gen := hud.backdropGen
	hud.capturing = true
	// 仅在抓背景这一帧短暂排除 HUD 自身，抓完立即恢复 WDA_NONE，兼顾真液态玻璃折射与截图可见。
	hudwin.SetCaptureExcluded(hwnd, true)
	go func() {
		hudwin.WaitDWMFrame()
		img := hudwin.CaptureBackdrop(hwnd)
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			hudwin.SetCaptureExcluded(hwnd, false)
			if a.hud == nil {
				return
			}
			a.hud.capturing = false
			if !a.hud.shown || a.hud.win == nil || a.hud.backdropGen != gen || img == nil {
				return
			}
			a.hud.backdrop = ui.NewBitmap(img)
			a.hud.rev.Update(func(v int) int { return v + 1 })
		})
	}()
}

// refreshHUDNow 用于开关/热键后立即出结果，不必等下一次轮询。
func (a *nativeApp) refreshHUDNow() {
	if a.win == nil {
		return
	}
	a.win.Update(func() { a.pollHUD() })
}

// refreshHUDTheme 在应用切换浅色/深色主题后同步重绘 Liquid Glass HUD。
func (a *nativeApp) refreshHUDTheme() {
	if a.hud == nil {
		return
	}
	a.hud.rev.Update(func(v int) int { return v + 1 })
	if a.hud.win != nil {
		a.hud.win.Invalidate()
	}
}

func (a *nativeApp) hudIsDark() bool {
	switch a.settings.Theme {
	case "dark":
		return true
	case "light":
		return false
	default:
		return a.dark
	}
}

func (a *nativeApp) hudGamePID() uint32 {
	hud := a.hud
	if hud == nil {
		return hudwin.GameProcessID()
	}
	if time.Since(hud.pidCheckedAt) < hudPIDEvery && !hud.pidCheckedAt.IsZero() {
		return hud.cachedPID
	}
	hud.cachedPID = hudwin.GameProcessID()
	hud.pidCheckedAt = time.Now()
	return hud.cachedPID
}

// pollHUD 刷新一次雷达状态并返回是否应继续保持轮询。
func (a *nativeApp) pollHUD() bool {
	hud := a.hud
	if hud == nil {
		return false
	}
	if !a.hudEnabled() {
		hud.visible = false
		a.stopHUDWatch()
		a.hideHUDWindow()
		return false
	}
	if !hud.visible {
		a.stopHUDWatch()
		a.hideHUDWindow()
		return false
	}
	pid := a.hudGamePID()
	next := a.buildHUDModel(pid != 0)
	if pid == 0 {
		a.hideHUDWindow()
		hud.model = next
		return true
	}
	if !hud.shown {
		// 等游戏主窗口真正创建并具备画面区域后再显示 HUD，避免抢在游戏窗口前面显示随后被盖住。
		if _, _, _, cw, ch, hasClient := hudwin.GameWindowMetrics(pid); !hasClient || cw <= 0 || ch <= 0 {
			hud.model = next
			return true
		}
		hud.model = next
		hud.initSprings(next)
		a.showHUDWindow(pid)
		return true
	}
	// 每 500ms 检查一次窗口化游戏是否移动/改大小，同时轻刷一次 HWND_TOPMOST 防止被游戏切屏压下去。
	if time.Since(hud.followCheckedAt) >= hudFollowEvery {
		hud.followCheckedAt = time.Now()
		if hud.win != nil {
			hudwin.RaiseWindow(hud.win.NativeHandle())
		}
		if a.settings.HUDX == nil && a.settings.HUDY == nil {
			x, y := a.hudPosition(pid, hudCanvasW, hudCanvasH)
			if x != hud.lastX || y != hud.lastY {
				a.placeHUDWindow(pid)
				a.refreshHUDBackdrop()
			}
		}
	}
	if next != hud.model {
		hud.model = next
		a.animateHUDTo(next)
		hud.rev.Update(func(v int) int { return v + 1 })
	}
	return true
}

func (a *nativeApp) buildHUDModel(game bool) hudModel {
	m := hudModel{game: game, plugin: a.settings.PetPluginEnabled && a.settings.PetPluginPackage != ""}
	m.main = "雷达待机"
	if !m.plugin {
		m.main = "插件未启用"
		return m
	}
	info := readPetPluginRuntime(a.settings.PetPluginPackage)
	rt, ok := info.Mods[hudRadarModKey]
	if !ok {
		m.main = "雷达未安装"
		return m
	}
	enabled := false
	for _, mod := range a.loadPetPluginMods(a.settings.PetPluginPackage) {
		if mod.ID == hudRadarModKey {
			enabled = mod.Enabled
			break
		}
	}
	if !modActuallyOn(rt.State, enabled) {
		m.main = "雷达已关闭"
		return m
	}
	m.radar = true
	msg := strings.TrimSpace(rt.Message)
	if match := hudCountRE.FindStringSubmatch(msg); len(match) == 2 {
		if n, err := parseHUDCount(match[1]); err == nil {
			m.count, m.countKnown = n, true
		}
	}
	targetHint := ""
	if match := hudTargetRE.FindStringSubmatch(msg); len(match) == 2 {
		targetHint = strings.TrimSpace(match[1])
	}
	if match := hudPulseRE.FindStringSubmatch(msg); len(match) == 2 {
		m.countdown = match[1] + "s"
	}

	detectBadge := "探查中"
	if m.countKnown {
		if m.count > 0 {
			m.found = true
			detectBadge = "已发现特殊奇波 ×" + formatHUDInt(m.count)
		} else {
			detectBadge = "未发现特殊奇波"
		}
	}

	foundSub := func(tip string) string {
		if targetHint != "" {
			return targetHint + " · " + tip
		}
		return tip
	}

	switch {
	case strings.HasPrefix(msg, "脉冲扫描中"):
		m.pulsing = true
		if m.countdown != "" {
			m.main = "脉冲扫描中 · 剩余 " + m.countdown
		} else {
			m.main = "脉冲扫描中"
		}
		m.badge = detectBadge
		if m.found {
			if targetHint != "" {
				m.sub = targetHint + " · F9 可切常驻"
			} else {
				m.sub = "已发现特殊奇波 ×" + formatHUDInt(m.count) + " · F9 可切常驻"
			}
		}
	case strings.HasPrefix(msg, "常驻"):
		m.pinned = true
		if m.found {
			m.main = "已发现特殊奇波 ×" + formatHUDInt(m.count)
			m.badge = "常驻雷达"
			m.sub = foundSub("F9 开关常驻")
		} else {
			m.main = "雷达常驻中"
			m.badge = detectBadge
		}
	case strings.HasPrefix(msg, "待机"):
		if m.found {
			m.main = "已发现特殊奇波 ×" + formatHUDInt(m.count)
			m.badge = "待机"
			m.sub = foundSub("F9 开关常驻")
		} else {
			m.main = "雷达待机"
		}
	default:
		if rt.State == "failed" || rt.State == "blocked" {
			m.main = "雷达异常"
		} else if m.found {
			m.main = "已发现特殊奇波 ×" + formatHUDInt(m.count)
			m.sub = foundSub("F9 开关常驻")
		}
	}
	return m
}

func formatHUDInt(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func parseHUDCount(text string) (int, error) {
	n := 0
	for _, r := range text {
		if r < '0' || r > '9' {
			return 0, errInvalidHUDCount
		}
		n = n*10 + int(r-'0')
		if n > 9999 {
			return 0, errInvalidHUDCount
		}
	}
	return n, nil
}

var errInvalidHUDCount = &hudCountError{}

type hudCountError struct{}

func (*hudCountError) Error() string { return "invalid hud count" }

func (a *nativeApp) ensureHUDWindow() *mygo.Window {
	hud := a.hud
	if hud == nil {
		a.initPluginHUD()
		hud = a.hud
	}
	if hud.win != nil {
		return hud.win
	}
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:             "小玉 HUD",
		Panel:             true,
		Width:             hudCanvasW,
		Height:            hudCanvasH,
		Frameless:         true,
		Transparent:       true,
		DisableShadow:     true,
		DisableResize:     true,
		DisableFocus:      true,
		IgnoreMouseEvents: false,
		AlwaysOnTop:       true,
		Hidden:            true,
		BackgroundColor:   "transparent",
		Content:           ui.View(a.hudView),
	})
	hud.win = win
	hud.winW, hud.winH = hudCanvasW, hudCanvasH
	win.SetAlwaysOnTop(true)
	a.syncHUDInputRegion()
	win.OnMove(func() {
		a.onHUDMoved()
	})
	return win
}

func hudPillLeft(width float64) float64 {
	left := (float64(hudCanvasW) - width) / 2
	if left < 0 {
		return 0
	}
	return left
}

func hudDragInputRect(pillLeft, height int) mygo.Rectangle {
	return mygo.Rectangle{X: pillLeft, Y: 0, Width: hudDragHitW, Height: height}
}

func (a *nativeApp) syncHUDInputRegion() {
	hud := a.hud
	if hud == nil || hud.win == nil {
		return
	}
	w, h := hud.wSpring.pos, hud.hSpring.pos
	if w <= 0 || h <= 0 {
		w, h, _ = hudTargetGeometry(hud.model)
	}
	left := int(math.Round(hudPillLeft(w)))
	hud.win.SetInputRegion([]mygo.Rectangle{hudDragInputRect(left, int(math.Round(h)))})
}

func (a *nativeApp) onHUDMoved() {
	hud := a.hud
	if hud == nil || hud.win == nil || !hud.shown || hud.placing {
		return
	}
	x, y := hud.win.Position()
	a.settings.HUDX = &x
	a.settings.HUDY = &y
	a.refreshHUDBackdrop()
	if hud.savePos != nil {
		hud.savePos.Stop()
	}
	hud.savePos = time.AfterFunc(300*time.Millisecond, func() {
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			_ = (SettingsService{}).Save(a.settings)
		})
	})
}

func (a *nativeApp) resetHUDPosition() {
	hud := a.hud
	if hud != nil && hud.savePos != nil {
		hud.savePos.Stop()
		hud.savePos = nil
	}
	a.settings.HUDX = nil
	a.settings.HUDY = nil
	_ = (SettingsService{}).Save(a.settings)
	if hud == nil || hud.win == nil {
		return
	}
	a.placeHUDWindow(a.hudGamePID())
	a.refreshHUDBackdrop()
}

func (a *nativeApp) showHUDWindow(pid uint32) {
	win := a.ensureHUDWindow()
	if win == nil {
		return
	}
	a.placeHUDWindow(pid)
	if !a.hud.shown {
		win.ShowInactive()
		hudwin.StyleWindow(win.NativeHandle())
		a.hud.shown = true
		a.startHUDBackdropLoop()
	}
	a.hud.rev.Update(func(v int) int { return v + 1 })
}

// placeHUDWindow 保持固定透明画布尺寸（窗口已启用 DisableResize 走纯 WS_POPUP
// 无边框全透明 DirectComposition 通道），仅同步位置与拖拽把手的输入区域。
func (a *nativeApp) placeHUDWindow(pid uint32) {
	win := a.hud.win
	if win == nil {
		return
	}
	x, y := a.hudPosition(pid, hudCanvasW, hudCanvasH)
	a.hud.placing = true
	win.SetSize(hudCanvasW, hudCanvasH)
	a.hud.winW, a.hud.winH = hudCanvasW, hudCanvasH
	win.SetPosition(x, y)
	a.hud.lastX, a.hud.lastY = x, y
	a.syncHUDInputRegion()
	a.hud.placing = false
}

func (a *nativeApp) hideHUDWindow() {
	hud := a.hud
	if hud == nil || hud.win == nil {
		return
	}
	a.stopHUDBackdropLoop()
	hud.animating = false
	hud.animGen++
	if hud.shown {
		hud.win.Hide()
		hud.shown = false
	}
}

// closeHUDWindow 在退出小玉主窗口时彻底销毁 HUD 浮窗、停掉轮询与热键。
func (a *nativeApp) closeHUDWindow() {
	hud := a.hud
	if hud == nil {
		return
	}
	a.stopHUDWatch()
	a.stopHUDBackdropLoop()
	hud.visible = false
	hud.animating = false
	hud.animGen++
	if hud.savePos != nil {
		hud.savePos.Stop()
		hud.savePos = nil
	}
	if hud.hotkey != "" {
		mygo.GlobalShortcut.Unregister(hud.hotkey)
	}
	if hud.win != nil {
		win := hud.win
		hud.win = nil
		hud.shown = false
		win.Hide()
		win.Close()
	}
}

func (a *nativeApp) hudPosition(pid uint32, width, height int) (int, int) {
	displays := mygo.Screen.Displays()
	areas := make([]mygo.Rectangle, 0, len(displays))
	var targetArea mygo.Rectangle
	var targetBounds mygo.Rectangle
	foundTarget := false
	monitor, relX, relY, clientW, clientH, hasClient := hudwin.GameWindowMetrics(pid)
	for _, d := range displays {
		if d.WorkArea.Width > 0 && d.WorkArea.Height > 0 {
			areas = append(areas, d.WorkArea)
		}
		if monitor != 0 && d.ID == int64(monitor) {
			targetArea = d.WorkArea
			targetBounds = d.Bounds
			foundTarget = true
		}
	}
	if !foundTarget {
		x, y, w, h, ok := primaryHUDWorkAreaFrom(displays)
		if ok {
			targetArea = mygo.Rectangle{X: x, Y: y, Width: w, Height: h}
			targetBounds = targetArea
			foundTarget = true
		}
	}
	if a.settings.HUDX != nil && a.settings.HUDY != nil {
		if len(areas) == 0 {
			return *a.settings.HUDX, *a.settings.HUDY
		}
		return clampHUDPosition(*a.settings.HUDX, *a.settings.HUDY, width, height, areas, targetArea)
	}
	if !foundTarget || targetArea.Width <= 0 || targetArea.Height <= 0 {
		return targetArea.X, targetArea.Y
	}
	// 默认优先贴在游戏主窗口纯画面客户区的顶部正中间（多屏异构 DPI 下按显示器原点换算），
	// 拿不到游戏窗口矩形时回退到游戏所在显示器工作区的顶部正中间。
	const hudTopMargin = 14
	anchor := targetArea
	if hasClient && clientW > 0 && clientH > 0 {
		anchor = mygo.Rectangle{
			X:      targetBounds.X + relX,
			Y:      targetBounds.Y + relY,
			Width:  clientW,
			Height: clientH,
		}
	}
	if anchor.Width <= 0 || anchor.Height <= 0 {
		return anchor.X, anchor.Y
	}
	left := anchor.X + (anchor.Width-width)/2
	top := anchor.Y + hudTopMargin
	if foundTarget && targetArea.Width > 0 && targetArea.Height > 0 {
		return clampHUDPosition(left, top, width, height, areas, targetArea)
	}
	return left, top
}

// clampHUDPosition 将持久化坐标限制在当前可见显示器工作区内，避免换屏或降分辨率后 HUD 掉出屏幕外。
func clampHUDPosition(x, y, width, height int, areas []mygo.Rectangle, fallback mygo.Rectangle) (int, int) {
	target := fallback
	for _, area := range areas {
		if area.Width <= 0 || area.Height <= 0 {
			continue
		}
		cx := x + width/2
		cy := y + height/2
		if cx >= area.X && cx < area.X+area.Width && cy >= area.Y && cy < area.Y+area.Height {
			target = area
			break
		}
	}
	if target.Width <= 0 || target.Height <= 0 {
		if len(areas) == 0 {
			return x, y
		}
		target = areas[0]
	}
	maxX := target.X + target.Width - width
	if maxX < target.X {
		maxX = target.X
	}
	maxY := target.Y + target.Height - height
	if maxY < target.Y {
		maxY = target.Y
	}
	if x < target.X {
		x = target.X
	} else if x > maxX {
		x = maxX
	}
	if y < target.Y {
		y = target.Y
	} else if y > maxY {
		y = maxY
	}
	return x, y
}

func primaryHUDWorkArea() (int, int, int, int, bool) {
	return primaryHUDWorkAreaFrom(mygo.Screen.Displays())
}

func primaryHUDWorkAreaFrom(displays []mygo.Display) (int, int, int, int, bool) {
	for _, d := range displays {
		if d.Primary {
			return int(d.WorkArea.X), int(d.WorkArea.Y), int(d.WorkArea.Width), int(d.WorkArea.Height), true
		}
	}
	if len(displays) > 0 {
		d := displays[0]
		return int(d.WorkArea.X), int(d.WorkArea.Y), int(d.WorkArea.Width), int(d.WorkArea.Height), true
	}
	return 0, 0, 0, 0, false
}

func (a *nativeApp) registerHUDHotkey(acc string) {
	if a.hud == nil || acc == "" {
		return
	}
	if err := mygo.GlobalShortcut.Register(acc, func() { a.togglePluginHUD() }); err != nil {
		a.petPluginMessage = "HUD 热键 " + acc + " 注册失败（可能被占用）：" + err.Error()
		a.invalidate()
	}
}

func (a *nativeApp) pauseHUDHotkey(paused bool) {
	if a.hud == nil || a.hud.hotkey == "" {
		return
	}
	if paused {
		mygo.GlobalShortcut.Unregister(a.hud.hotkey)
		return
	}
	_ = mygo.GlobalShortcut.Register(a.hud.hotkey, func() { a.togglePluginHUD() })
}

func (a *nativeApp) setHUDHotkey(acc string) bool {
	if a.hud == nil || acc == "" || acc == a.hud.hotkey {
		return acc != ""
	}
	old := a.hud.hotkey
	mygo.GlobalShortcut.Unregister(old)
	if err := mygo.GlobalShortcut.Register(acc, func() { a.togglePluginHUD() }); err != nil {
		a.petPluginMessage = "HUD 热键 " + acc + " 注册失败（可能被占用），已恢复 " + old
		_ = mygo.GlobalShortcut.Register(old, func() { a.togglePluginHUD() })
		a.invalidate()
		return false
	}
	a.hud.hotkey = acc
	next := a.settings
	next.HUDHotkey = acc
	a.settings = next
	_ = (SettingsService{}).Save(next)
	a.petPluginMessage = "HUD 热键已改为 " + acc
	a.invalidate()
	return true
}

// ---- 视图 ----

var heroDiamondOutline = ui.MustParseSVG([]byte(`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linejoin="round"><path d="M8 2.2 13.8 8 8 13.8 2.2 8z"/></svg>`))
var heroDiamondSolid = ui.MustParseSVG([]byte(`<svg viewBox="0 0 16 16" fill="currentColor"><path d="M8 2.2 13.8 8 8 13.8 2.2 8z"/></svg>`))
var hudGripIcon = ui.MustParseSVG([]byte(`<svg viewBox="0 0 16 16" fill="currentColor"><circle cx="5.5" cy="4" r="1.25"/><circle cx="10.5" cy="4" r="1.25"/><circle cx="5.5" cy="8" r="1.25"/><circle cx="10.5" cy="8" r="1.25"/><circle cx="5.5" cy="12" r="1.25"/><circle cx="10.5" cy="12" r="1.25"/></svg>`))

type hudGlassPalette struct {
	tint      s.Color
	border    s.Color
	divider   s.Color
	grip      s.Color
	gripHover s.Color
	iconColor s.Color
	mainText  s.Color
	subText   s.Color
	badgeBG   s.Color
	badgeText s.Color
}

func hudPaletteFor(dark, found bool) hudGlassPalette {
	if dark {
		if found {
			// 与深色主题绯红品牌色（accent #f27b8e / accentSoft #3b242d）保持一致的液态玻璃
			return hudGlassPalette{
				tint:      s.RGBA(59, 30, 40, 0.56),
				border:    s.RGBA(242, 123, 142, 0.56),
				divider:   s.RGBA(255, 224, 232, 0.18),
				grip:      s.RGBA(255, 224, 232, 0.64),
				gripHover: s.RGBA(255, 255, 255, 0.14),
				iconColor: s.Hex("#f27b8e"),
				mainText:  s.Hex("#fff5f7"),
				subText:   s.RGBA(255, 224, 232, 0.84),
				badgeBG:   s.RGBA(242, 123, 142, 0.24),
				badgeText: s.Hex("#ffd4dc"),
			}
		}
		return hudGlassPalette{
			tint:      s.RGBA(14, 16, 22, 0.50),
			border:    s.RGBA(255, 255, 255, 0.18),
			divider:   s.RGBA(255, 255, 255, 0.16),
			grip:      s.RGBA(245, 245, 247, 0.60),
			gripHover: s.RGBA(255, 255, 255, 0.14),
			iconColor: s.Hex("#f27b8e"),
			mainText:  s.Hex("#f5f5f7"),
			subText:   s.RGBA(245, 245, 247, 0.74),
			badgeBG:   s.RGBA(255, 255, 255, 0.14),
			badgeText: s.RGBA(245, 245, 247, 0.88),
		}
	}
	if found {
		// 与浅色主题绯红品牌色（accent #bd354b / accentSoft #fbeaf0）保持一致的液态玻璃
		return hudGlassPalette{
			tint:      s.RGBA(251, 234, 240, 0.58),
			border:    s.RGBA(189, 53, 75, 0.46),
			divider:   s.RGBA(112, 32, 48, 0.18),
			grip:      s.RGBA(112, 32, 48, 0.58),
			gripHover: s.RGBA(189, 53, 75, 0.10),
			iconColor: s.Hex("#bd354b"),
			mainText:  s.Hex("#2b1218"),
			subText:   s.RGBA(112, 32, 48, 0.84),
			badgeBG:   s.RGBA(189, 53, 75, 0.15),
			badgeText: s.Hex("#9c2237"),
		}
	}
	return hudGlassPalette{
		tint:      s.RGBA(250, 252, 255, 0.48),
		border:    s.RGBA(255, 255, 255, 0.48),
		divider:   s.RGBA(29, 29, 31, 0.14),
		grip:      s.RGBA(29, 29, 31, 0.54),
		gripHover: s.RGBA(29, 29, 31, 0.08),
		iconColor: s.Hex("#bd354b"),
		mainText:  s.Hex("#1d1d1f"),
		subText:   s.RGBA(29, 29, 31, 0.68),
		badgeBG:   s.RGBA(189, 53, 75, 0.10),
		badgeText: s.Hex("#bd354b"),
	}
}

func (a *nativeApp) hudView() {
	c := ui.Current()
	c.Root().Style(s.Background(s.Transparent))
	hud := a.hud
	if hud == nil {
		ui.Box()
		return
	}
	if !hud.springInit {
		hud.initSprings(hud.model)
	}
	ui.Dynamic(func() {
		_ = hud.rev.Get()
		if hud.morphSig != nil {
			_ = hud.morphSig.Get()
		}
		dark := a.hudIsDark()
		if th := c.Theme(); th != nil && a.settings.Theme == "" {
			dark = th.Dark
		}
		a.hudPill(dark)
	})
}

func (a *nativeApp) hudPill(dark bool) {
	hud := a.hud
	m := hud.model
	pal := hudPaletteFor(dark, m.found)

	curW := float32(hud.wSpring.pos)
	curH := float32(hud.hSpring.pos)
	curR := float32(hud.rSpring.pos)
	if curW < 100 {
		curW = hudIdleW
	}
	if curH < 28 {
		curH = hudIdleH
	}
	if curR < 8 {
		curR = curH / 2
	}
	if curR > curH/2 {
		curR = curH / 2
	}

	bgW, bgH := float32(hud.winW), float32(hud.winH)
	if bgW <= 0 || bgH <= 0 {
		bgW, bgH = curW, curH
	}

	expandAlpha := float32((float64(curW) - (hudIdleW + 40)) / 140)
	if expandAlpha < 0 {
		expandAlpha = 0
	} else if expandAlpha > 1 {
		expandAlpha = 1
	}

	padY, padX := float32(0), float32(12)
	if m.found {
		padY = 7
	}

	pillLeft := float32(hudPillLeft(float64(curW)))

	ui.Box().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Position(s.Relative), s.Background(s.Transparent),
	).Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute), s.Left(pillLeft), s.Top(0),
			s.Width(curW), s.Height(curH),
			s.Radius(curR), s.Overflow(s.Clip),
		).Children(func() {
			// 底层铺上按像素对齐的实时游戏画面，胶囊向左右对称 Q 弹伸缩时背后画面纹丝不动。
			if hud.backdrop != nil {
				ui.Image(hud.backdrop).Fit(ui.Cover).Style(
					s.Position(s.Absolute),
					s.Left(-pillLeft), s.Top(0),
					s.Width(bgW), s.Height(bgH),
				)
			}
			ui.Row().Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
				s.Padding(padY, padX, padY, 6), s.Gap(8), s.Align(s.Center),
				s.BorderWidth(0.5), s.BorderColor(pal.border),
				s.Radius(curR), s.NoWrap(true),
			).Material(glass.Glass{
				Style:   glass.Regular,
				Tint:    pal.tint,
				Clarity: 0.45,
			}).Children(func() {
				// 最左侧拖拽把手：按住即可拖动 HUD，双击一键回到游戏画面顶部正中。
				ui.Row().Label("拖动 HUD").Style(
					s.Width(24), s.Height(24), s.Radius(6),
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
					s.Hover(s.Background(pal.gripHover)),
				).DragWindow().OnWindowDoubleClick(func() {
					a.resetHUDPosition()
				}).Children(func() {
					ui.Icon(hudGripIcon).Style(s.Width(13), s.Height(13), s.TextColor(pal.grip))
				})
				ui.Box().Style(s.Width(1), s.Height(14), s.Background(pal.divider), s.NoShrink(true))

				if m.found {
					ui.Icon(heroDiamondSolid).Style(s.Width(14), s.Height(14), s.TextColor(pal.iconColor), s.NoShrink(true))
					ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
						ui.Text(m.main).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(pal.mainText),
							s.MaxLines(1), s.NoWrap(true))
						if m.sub != "" {
							ui.Text(m.sub).Style(s.FontSize(10.5), s.TextColor(pal.subText), s.Opacity(expandAlpha),
								s.MaxLines(1), s.NoWrap(true))
						}
					})
				} else {
					ui.Icon(heroDiamondOutline).Style(s.Width(13), s.Height(13), s.TextColor(pal.iconColor), s.NoShrink(true))
					ui.Text(m.main).Style(s.Grow(1), s.MinWidth(0), s.FontSize(13), s.FontWeight(s.Medium),
						s.TextColor(pal.mainText), s.MaxLines(1), s.NoWrap(true))
				}

				if m.badge != "" && expandAlpha > 0.05 {
					ui.Row().Style(
						s.Padding(3, 9), s.Radius(999), s.Background(pal.badgeBG), s.Opacity(expandAlpha),
						s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
					).Children(func() {
						ui.Text(m.badge).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(pal.badgeText),
							s.MaxLines(1), s.NoWrap(true))
					})
				}
			})
		})
	})
}
