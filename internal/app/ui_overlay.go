package app

import (
	"regexp"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 游戏 HUD：贴着游戏所在屏幕右上角的 Liquid Glass 胶囊，只显示雷达状态。
// 通过实时截取 HUD 正背后的游戏画面喂给 MyGo 的 Liquid Glass 着色器（同 Cloudy 方案），
// 在 Windows 上实现真正的边缘透镜折射、模糊与高光细边。
type pluginHUD struct {
	app       *nativeApp
	win       *mygo.Window
	rev       *ui.Signal[int]
	hotkey    string
	hotkeySig *ui.Signal[ui.KeyShortcut]

	visible       bool // 用户想要的显隐（F8 只改这个，不改设置里的总开关）
	shown         bool // 窗口当前是否真的显示
	placing       bool // 程序主动定位中，忽略本次 OnMove 避免误保存
	watching      bool
	watchGen      uint64
	backdropGen   uint64
	backdropTimer *time.Timer
	backdrop      *ui.Bitmap
	savePos       *time.Timer
	model         hudModel
}

type hudModel struct {
	game       bool
	plugin     bool
	radar      bool
	pulsing    bool
	found      bool
	count      int
	countKnown bool
	countdown  string
	main       string
	badge      string
	sub        string
}

const (
	hudMargin         = 24
	hudIdleW          = 456
	hudIdleH          = 38
	hudFoundW         = 456
	hudFoundH         = 54
	hudDragHitW       = 34 // 仅最左侧拖拽把手区域接收鼠标，右侧主体全部穿透给游戏
	hudPillRadius     = 10
	hudPollEvery      = 800 * time.Millisecond
	hudPulsePollEvery = 250 * time.Millisecond
	hudBackdropEvery  = 80 * time.Millisecond
	hudDefaultKey     = "F8"
	hudRadarModKey    = "kibo.hudrange"
)

var (
	hudCountRE = regexp.MustCompile(`发现\s*=\s*(\d+)`)
	hudPulseRE = regexp.MustCompile(`(\d+(?:\.\d+)?)s\s*后还原`)
)

func (a *nativeApp) initPluginHUD() {
	if a.hud != nil {
		return
	}
	hud := &pluginHUD{
		app:     a,
		rev:     ui.NewSignal(0),
		hotkey:  a.hudHotkey(),
		visible: a.hudEnabled(),
	}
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
		return true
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
	var tick func(time.Duration)
	tick = func(delay time.Duration) {
		time.AfterFunc(delay, func() {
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
					nextDelay := hudPollEvery
					if a.hud.model.pulsing {
						nextDelay = hudPulsePollEvery
					}
					tick(nextDelay)
				}
			})
		})
	}
	tick(hudPollEvery)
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
	a.hud.backdrop = nil
}

func (a *nativeApp) refreshHUDBackdrop() {
	hud := a.hud
	if hud == nil || hud.win == nil || !hud.shown {
		return
	}
	img := captureHUDBackdrop(hud.win.NativeHandle())
	if img == nil {
		return
	}
	hud.backdrop = ui.NewBitmap(img)
	hud.rev.Update(func(v int) int { return v + 1 })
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
	pid := gameProcessID()
	next := a.buildHUDModel(pid != 0)
	if pid == 0 {
		a.hideHUDWindow()
		hud.model = next
		return true
	}
	if !hud.shown {
		hud.model = next
		a.showHUDWindow(pid)
		return true
	}
	if next != hud.model {
		prevFound := hud.model.found
		hud.model = next
		if prevFound != next.found {
			a.placeHUDWindow(pid, next)
			a.refreshHUDBackdrop()
		}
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
	// 脉冲扫描倒计时需要实时刷新，直接读取最新 status.json 避开 1 秒缓存。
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
			m.sub = "已发现特殊奇波 ×" + formatHUDInt(m.count) + " · F9 可切常驻"
		}
	case strings.HasPrefix(msg, "常驻"):
		if m.found {
			m.main = "已发现特殊奇波 ×" + formatHUDInt(m.count)
			m.badge = "常驻雷达"
			m.sub = "F9 开关常驻"
		} else {
			m.main = "雷达常驻中"
			m.badge = detectBadge
		}
	case strings.HasPrefix(msg, "待机"):
		if m.found {
			m.main = "已发现特殊奇波 ×" + formatHUDInt(m.count)
			m.badge = "待机"
			m.sub = "F9 开关常驻"
		} else {
			m.main = "雷达待机"
			m.badge = "按 V 扫描 · F9 常驻"
		}
	default:
		if rt.State == "failed" || rt.State == "blocked" {
			m.main = "雷达异常"
		} else if m.found {
			m.main = "已发现特殊奇波 ×" + formatHUDInt(m.count)
			m.sub = "F9 开关常驻"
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
		Width:             hudIdleW,
		Height:            hudIdleH,
		Frameless:         true,
		Transparent:       true,
		DisableShadow:     true,
		DisableFocus:      true,
		IgnoreMouseEvents: false,
		AlwaysOnTop:       true,
		Hidden:            true,
		CornerRadius:      hudPillRadius,
		BackgroundColor:   "transparent",
		Content:           ui.View(a.hudView),
	})
	hud.win = win
	win.SetAlwaysOnTop(true)
	win.SetInputRegion([]mygo.Rectangle{hudDragInputRect(hudIdleH)})
	win.OnMove(func() {
		a.onHUDMoved()
	})
	return win
}

func hudDragInputRect(height int) mygo.Rectangle {
	return mygo.Rectangle{X: 0, Y: 0, Width: hudDragHitW, Height: height}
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

func (a *nativeApp) showHUDWindow(pid uint32) {
	win := a.ensureHUDWindow()
	if win == nil {
		return
	}
	a.placeHUDWindow(pid, a.hud.model)
	if !a.hud.shown {
		win.ShowInactive()
		styleHUDWindow(win.NativeHandle())
		a.hud.shown = true
		a.startHUDBackdropLoop()
	}
	a.hud.rev.Update(func(v int) int { return v + 1 })
}

// placeHUDWindow keeps the window exactly as large as the capsule in DIPs,
// preserving the user's dragged position when set.
func (a *nativeApp) placeHUDWindow(pid uint32, m hudModel) {
	win := a.hud.win
	if win == nil {
		return
	}
	w, h := hudPillSize(m)
	x, y := a.hudPosition(pid, w, h)
	a.hud.placing = true
	win.SetSize(w, h)
	win.SetPosition(x, y)
	win.SetInputRegion([]mygo.Rectangle{hudDragInputRect(h)})
	a.hud.placing = false
}

func hudPillSize(m hudModel) (int, int) {
	if m.found {
		return hudFoundW, hudFoundH
	}
	return hudIdleW, hudIdleH
}

func (a *nativeApp) hideHUDWindow() {
	hud := a.hud
	if hud == nil || hud.win == nil {
		return
	}
	a.stopHUDBackdropLoop()
	if hud.shown {
		hud.win.Hide()
		hud.shown = false
	}
}

func (a *nativeApp) hudPosition(pid uint32, width, height int) (int, int) {
	displays := mygo.Screen.Displays()
	areas := make([]mygo.Rectangle, 0, len(displays))
	var targetArea mygo.Rectangle
	foundTarget := false
	monitor := gameMonitorHandle(pid)
	for _, d := range displays {
		if d.WorkArea.Width > 0 && d.WorkArea.Height > 0 {
			areas = append(areas, d.WorkArea)
		}
		if monitor != 0 && d.ID == int64(monitor) {
			targetArea = d.WorkArea
			foundTarget = true
		}
	}
	if !foundTarget {
		x, y, w, h, ok := primaryHUDWorkAreaFrom(displays)
		if ok {
			targetArea = mygo.Rectangle{X: x, Y: y, Width: w, Height: h}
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
	left := targetArea.X + targetArea.Width - width - hudMargin
	top := targetArea.Y + hudMargin
	if left < targetArea.X+hudMargin {
		left = targetArea.X + hudMargin
	}
	if top < targetArea.Y+hudMargin {
		top = targetArea.Y + hudMargin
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
		// 只要拖拽把手中心落在某个显示器工作区内，就以该显示器为准做夹紧。
		cx := x + min(width, hudDragHitW)/2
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
			return hudGlassPalette{
				tint:      s.RGBA(48, 34, 16, 0.56),
				border:    s.RGBA(255, 212, 120, 0.52),
				divider:   s.RGBA(255, 255, 255, 0.18),
				grip:      s.RGBA(255, 244, 214, 0.62),
				gripHover: s.RGBA(255, 255, 255, 0.14),
				iconColor: s.Hex("#ffc857"),
				mainText:  s.Hex("#fffaf0"),
				subText:   s.RGBA(255, 244, 214, 0.82),
				badgeBG:   s.RGBA(255, 200, 87, 0.24),
				badgeText: s.Hex("#ffe29a"),
			}
		}
		return hudGlassPalette{
			tint:      s.RGBA(14, 16, 22, 0.50),
			border:    s.RGBA(255, 255, 255, 0.18),
			divider:   s.RGBA(255, 255, 255, 0.16),
			grip:      s.RGBA(245, 246, 248, 0.60),
			gripHover: s.RGBA(255, 255, 255, 0.14),
			iconColor: s.RGBA(245, 246, 248, 0.92),
			mainText:  s.Hex("#f5f6f8"),
			subText:   s.RGBA(245, 246, 248, 0.74),
			badgeBG:   s.RGBA(255, 255, 255, 0.14),
			badgeText: s.RGBA(245, 246, 248, 0.88),
		}
	}
	if found {
		return hudGlassPalette{
			tint:      s.RGBA(255, 244, 214, 0.58),
			border:    s.RGBA(217, 138, 22, 0.48),
			divider:   s.RGBA(92, 66, 24, 0.18),
			grip:      s.RGBA(92, 66, 24, 0.58),
			gripHover: s.RGBA(92, 66, 24, 0.10),
			iconColor: s.Hex("#d98218"),
			mainText:  s.Hex("#2a1f0d"),
			subText:   s.RGBA(92, 66, 24, 0.84),
			badgeBG:   s.RGBA(217, 138, 22, 0.18),
			badgeText: s.Hex("#8c4f00"),
		}
	}
	return hudGlassPalette{
		tint:      s.RGBA(250, 252, 255, 0.48),
		border:    s.RGBA(255, 255, 255, 0.48),
		divider:   s.RGBA(20, 24, 32, 0.14),
		grip:      s.RGBA(20, 24, 32, 0.54),
		gripHover: s.RGBA(20, 24, 32, 0.08),
		iconColor: s.RGBA(20, 24, 32, 0.86),
		mainText:  s.Hex("#14161a"),
		subText:   s.RGBA(20, 24, 32, 0.68),
		badgeBG:   s.RGBA(20, 24, 32, 0.09),
		badgeText: s.RGBA(20, 24, 32, 0.78),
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
	ui.Dynamic(func() {
		_ = hud.rev.Get()
		dark := a.hudIsDark()
		if th := c.Theme(); th != nil && a.settings.Theme == "" {
			dark = th.Dark
		}
		a.hudPill(dark)
	})
}

func (a *nativeApp) hudPill(dark bool) {
	m := a.hud.model
	pal := hudPaletteFor(dark, m.found)
	padY, padX := float32(0), float32(12)
	if m.found {
		padY = 7
	}
	ui.Box().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Position(s.Relative),
		s.Radius(hudPillRadius), s.Overflow(s.Clip),
	).Children(func() {
		// 底层铺上 HUD 正背后的实时游戏画面，让上层的 Liquid Glass 着色器真正折射背后的世界。
		if a.hud.backdrop != nil {
			ui.Image(a.hud.backdrop).Fit(ui.Cover).Style(
				s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
			)
		}
		ui.Row().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
			s.Padding(padY, padX, padY, 6), s.Gap(8), s.Align(s.Center),
			s.BorderWidth(0.5), s.BorderColor(pal.border),
			s.Radius(hudPillRadius), s.NoWrap(true),
		).Material(glass.Glass{
			Style:   glass.Regular,
			Tint:    pal.tint,
			Clarity: 0.45,
		}).Children(func() {
			// 最左侧拖拽把手：按住即可拖动 HUD，不抢游戏键盘焦点。
			ui.Row().Label("拖动 HUD").Style(
				s.Width(24), s.Height(24), s.Radius(6),
				s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
				s.Hover(s.Background(pal.gripHover)),
			).DragWindow().Children(func() {
				ui.Icon(hudGripIcon).Style(s.Width(13), s.Height(13), s.TextColor(pal.grip))
			})
			ui.Box().Style(s.Width(1), s.Height(14), s.Background(pal.divider), s.NoShrink(true))

			if m.found {
				ui.Icon(heroDiamondSolid).Style(s.Width(14), s.Height(14), s.TextColor(pal.iconColor), s.NoShrink(true))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Text(m.main).Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(pal.mainText),
						s.MaxLines(1), s.NoWrap(true))
					if m.sub != "" {
						ui.Text(m.sub).Style(s.FontSize(10.5), s.TextColor(pal.subText),
							s.MaxLines(1), s.NoWrap(true))
					}
				})
			} else {
				ui.Icon(heroDiamondOutline).Style(s.Width(13), s.Height(13), s.TextColor(pal.iconColor), s.NoShrink(true))
				ui.Text(m.main).Style(s.Grow(1), s.MinWidth(0), s.FontSize(13), s.FontWeight(s.Medium),
					s.TextColor(pal.mainText), s.MaxLines(1), s.NoWrap(true))
			}

			if m.badge != "" {
				ui.Row().Style(
					s.Padding(3, 9), s.Radius(999), s.Background(pal.badgeBG),
					s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
				).Children(func() {
					ui.Text(m.badge).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(pal.badgeText),
						s.MaxLines(1), s.NoWrap(true))
				})
			}
		})
	})
}
