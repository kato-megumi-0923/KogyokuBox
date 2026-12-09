package app

import (
	"regexp"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 游戏 HUD：贴着游戏所在屏幕右上角的一条小胶囊，只显示雷达状态。
// 窗口本身鼠标穿透、不抢焦点、不进任务栏；游戏进程在就常驻，游戏退出就隐藏。
type pluginHUD struct {
	app       *nativeApp
	win       *mygo.Window
	rev       *ui.Signal[int]
	hotkey    string
	hotkeySig *ui.Signal[ui.KeyShortcut]

	visible  bool // 用户想要的显隐（F8 只改这个，不改设置里的总开关）
	shown    bool // 窗口当前是否真的显示
	watching bool
	scale    float64
	model    hudModel
}

type hudModel struct {
	game       bool
	plugin     bool
	radar      bool
	found      bool
	count      int
	countKnown bool
	main       string
	sub        string
}

const (
	hudWidth       = 260
	hudHeight      = 72
	hudMargin      = 24
	hudIdleW       = 160
	hudIdleH       = 36
	hudFoundW      = 220
	hudFoundH      = 56
	hudPillRadius  = 12
	hudPollEvery   = 900 * time.Millisecond
	hudDefaultKey  = "F8"
	hudRadarModKey = "kibo.hudrange"
)

var hudCountRE = regexp.MustCompile(`发现\s*=\s*(\d+)`)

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
		a.hideHUDWindow()
	}
	a.invalidate()
}

func (a *nativeApp) togglePluginHUD() {
	hud := a.hud
	if hud == nil || !a.hudEnabled() {
		return
	}
	hud.visible = !hud.visible
	if hud.visible {
		a.startHUDWatch()
		a.refreshHUDNow()
	} else {
		a.hideHUDWindow()
	}
}

func (a *nativeApp) startHUDWatch() {
	hud := a.hud
	if hud == nil || hud.watching {
		return
	}
	hud.watching = true
	var tick func()
	tick = func() {
		time.AfterFunc(hudPollEvery, func() {
			if a.win == nil {
				if a.hud != nil {
					a.hud.watching = false
				}
				return
			}
			a.win.Update(func() { a.pollHUD() })
			tick()
		})
	}
	tick()
}

// refreshHUDNow 用于开关/热键后立即出结果，不必等下一次轮询。
func (a *nativeApp) refreshHUDNow() {
	if a.win == nil {
		return
	}
	a.win.Update(func() { a.pollHUD() })
}

func (a *nativeApp) pollHUD() {
	hud := a.hud
	if hud == nil {
		return
	}
	if !a.hudEnabled() {
		hud.visible = false
		a.hideHUDWindow()
		hud.watching = false
		return
	}
	pid := gameProcessID()
	next := a.buildHUDModel(pid != 0)
	if !hud.visible || pid == 0 {
		a.hideHUDWindow()
		hud.model = next
		return
	}
	if !hud.shown {
		a.showHUDWindow(pid)
	}
	if next != hud.model {
		hud.model = next
		if hud.shown {
			a.placeHUDWindow(pid, next)
		}
		hud.rev.Update(func(v int) int { return v + 1 })
	}
}

func (a *nativeApp) buildHUDModel(game bool) hudModel {
	m := hudModel{game: game, plugin: a.settings.PetPluginEnabled && a.settings.PetPluginPackage != ""}
	m.main = "雷达待机"
	if !m.plugin {
		m.main = "插件未启用"
		return m
	}
	info := a.pluginRuntimeInfo(a.settings.PetPluginPackage)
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
	switch {
	case strings.HasPrefix(msg, "常驻"), strings.HasPrefix(msg, "脉冲扫描中"):
		m.found = true
		m.main = "已发现特殊奇波"
		if match := hudCountRE.FindStringSubmatch(msg); len(match) == 2 {
			if n, err := parseHUDCount(match[1]); err == nil {
				m.count, m.countKnown = n, true
				m.main = "已发现特殊奇波 ×" + match[1]
			}
		}
		m.sub = "F9 开关常驻"
	case strings.HasPrefix(msg, "待机"):
		m.main = "雷达待机"
	default:
		if rt.State == "failed" || rt.State == "blocked" {
			m.main = "雷达异常"
		}
	}
	return m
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
		IgnoreMouseEvents: true,
		AlwaysOnTop:       true,
		Hidden:            true,
		CornerRadius:      hudPillRadius,
		BackgroundColor:   "rgba(19,18,23,0.84)",
		Content:           ui.View(a.hudView),
	})
	hud.win = win
	win.SetAlwaysOnTop(true)
	win.SetIgnoreMouseEvents(true)
	return win
}

func (a *nativeApp) showHUDWindow(pid uint32) {
	win := a.ensureHUDWindow()
	if win == nil {
		return
	}
	a.placeHUDWindow(pid, a.hud.model)
	if !a.hud.shown {
		win.ShowInactive()
		a.hud.shown = true
	}
	a.hud.rev.Update(func(v int) int { return v + 1 })
}

// placeHUDWindow keeps the window exactly as large as the capsule, so no
// transparent window area is ever visible around it.
func (a *nativeApp) placeHUDWindow(pid uint32, m hudModel) {
	win := a.hud.win
	if win == nil {
		return
	}
	w, h := hudPillSize(m)
	x, y := a.hudPosition(pid, w, h)
	scale := a.hud.scale
	if scale <= 0 {
		scale = 1
	}
	win.SetSize(int(float64(w)*scale), int(float64(h)*scale))
	win.SetPosition(x, y)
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
	if hud.shown {
		hud.win.Hide()
		hud.shown = false
	}
}

func (a *nativeApp) hudPosition(pid uint32, width, height int) (int, int) {
	x, y := 0, 0
	w, h := 0, 0
	scale := 1.0
	found := false
	if monitor := gameMonitorHandle(pid); monitor != 0 {
		for _, d := range mygo.Screen.Displays() {
			if d.ID == int64(monitor) {
				x, y, w, h = d.WorkArea.X, d.WorkArea.Y, d.WorkArea.Width, d.WorkArea.Height
				if d.ScaleFactor > 0 {
					scale = d.ScaleFactor
				}
				found = true
				break
			}
		}
	}
	if !found {
		x, y, w, h, _ = primaryHUDWorkArea()
	}
	if scale <= 0 {
		scale = 1
	}
	if a.hud != nil {
		a.hud.scale = scale
	}
	if w <= 0 || h <= 0 {
		return x, y
	}
	windowW := int(float64(width) * scale)
	margin := int(float64(hudMargin) * scale)
	left := x + w - windowW - margin
	top := y + margin
	if left < x+margin {
		left = x + margin
	}
	if top < y+margin {
		top = y + margin
	}
	return left, top
}

func primaryHUDWorkArea() (int, int, int, int, bool) {
	displays := mygo.Screen.Displays()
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
		a.hudPill()
	})
}

func (a *nativeApp) hudPill() {
	m := a.hud.model
	scale := float32(a.hud.scale)
	if scale <= 0 {
		scale = 1
	}
	px := func(v float32) float32 { return v * scale }
	padY, padX := px(0), px(12)
	if m.found {
		padY = px(8)
	}
	ui.Row().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Padding(0, 0), s.Justify(s.End), s.Align(s.Center),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(padY, padX), s.Gap(px(8)), s.Align(s.Center),
			s.Background(s.RGBA(19, 18, 23, 0.84)),
			s.Radius(px(hudPillRadius)), s.BorderWidth(px(1)), s.BorderColor(s.RGBA(255, 255, 255, 0.11)),
			s.NoWrap(true),
		).Children(func() {
			if m.found {
				ui.Icon(heroDiamondSolid).Style(s.Width(px(13)), s.Height(px(13)), s.TextColor(s.Hex("#ffc857")), s.NoShrink(true))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(px(1))).Children(func() {
					ui.Text(m.main).Style(s.FontSize(px(12.5)), s.FontWeight(s.Bold), s.TextColor(s.Hex("#f5f5f7")),
						s.MaxLines(1), s.NoWrap(true))
					ui.Text(m.sub).Style(s.FontSize(px(10.5)), s.TextColor(s.RGBA(245, 245, 247, 0.62)),
						s.MaxLines(1), s.NoWrap(true))
				})
				return
			}
			ui.Icon(heroDiamondOutline).Style(s.Width(px(12)), s.Height(px(12)), s.TextColor(s.RGBA(245, 245, 247, 0.78)), s.NoShrink(true))
			ui.Text(m.main).Style(s.FontSize(px(12.5)), s.TextColor(s.Hex("#f5f5f7")), s.MaxLines(1), s.NoWrap(true))
		})
	})
}
