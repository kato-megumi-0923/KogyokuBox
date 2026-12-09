package app

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 插件浮窗：独立置顶窗口，展示插件/模组状态、启停与配置，并显示模组上报的
// 实时信息。窗口本身不抢游戏焦点，只有点控件时才接收输入。
type pluginOverlay struct {
	app       *nativeApp
	win       *mygo.Window
	rev       *ui.Signal[int]
	expanded  map[string]bool
	collapsed bool

	sig        string
	lastUpdate string
	fullscreen bool
	polling    bool
	internal   bool // 内部改尺寸（折叠/展开）时不写回设置
	saveTimer  *time.Timer

	hotkey    string
	hotkeySig *ui.Signal[ui.KeyShortcut]
}

const (
	overlayDefaultW = 320
	overlayDefaultH = 373
	overlayMinW     = 280
	overlayMaxW     = 480
	overlayBarH     = 40

	overlayHeaderH    = 44
	overlayPluginH    = 34
	overlayCardH      = 50
	overlayLiveH      = 136
	overlayFooterH    = 30
	overlayFieldH     = 52
	overlayContentGap = 6
)

func (a *nativeApp) initPluginOverlay() {
	if a.overlay != nil {
		return
	}
	a.overlay = &pluginOverlay{
		app:      a,
		rev:      ui.NewSignal(0),
		expanded: map[string]bool{},
		hotkey:   a.overlayHotkey(),
	}
	if key, err := ui.ParseKeyShortcut(a.overlay.hotkey); err == nil {
		a.overlay.hotkeySig = ui.NewSignal(key)
	} else {
		a.overlay.hotkeySig = ui.NewSignal(ui.KeyShortcut{Key: ui.KeyF8})
	}
	a.registerOverlayHotkey(a.overlay.hotkey)
	if a.settings.OverlayEnabled {
		a.showPluginOverlay()
	}
}

func (a *nativeApp) overlayHotkey() string {
	if strings.TrimSpace(a.settings.OverlayHotkey) != "" {
		return strings.TrimSpace(a.settings.OverlayHotkey)
	}
	return "F8"
}

func (a *nativeApp) overlayPinned() bool {
	if a.settings.OverlayPinned == nil {
		return true
	}
	return *a.settings.OverlayPinned
}

func (a *nativeApp) overlayWidth() int {
	w := a.settings.OverlayW
	if w < overlayMinW || w > overlayMaxW {
		w = overlayDefaultW
	}
	return w
}

func (a *nativeApp) overlayHeight() int {
	h := a.settings.OverlayH
	if h < 160 || h > 1200 {
		h = overlayDefaultH
	}
	return h
}

// overlayTargetHeight 是窗口该有的高度：用户没亲手拖过尺寸时，跟着内容
// 收放，避免只有两个模组却留一大片空白；拖过之后就以用户为准。
func (a *nativeApp) overlayTargetHeight() int {
	if !a.settings.OverlaySized {
		return a.overlayDesiredHeight()
	}
	return a.overlayHeight()
}

func (a *nativeApp) overlayDesiredHeight() int {
	// 标题栏 + 分隔线 + 插件标题 + 内容上下留白 + 页脚。
	h := overlayHeaderH + 1 + overlayPluginH + 8 + 8 + overlayFooterH
	if a.overlay != nil && a.overlay.fullscreen {
		h += 28
	}
	digest := a.settings.PetPluginPackage
	if digest == "" {
		return h
	}
	mods := a.loadPetPluginMods(digest)
	for i, mod := range mods {
		if i > 0 {
			h += overlayContentGap
		}
		h += overlayCardH
		if a.overlay != nil && a.overlay.expanded[digest+"|"+mod.ID] {
			if cfg, ok := readPetModConfig(digest, mod.ID); ok {
				h += len(cfg.Fields)*overlayFieldH + 8
			}
		}
	}
	if len(mods) > 0 {
		// 实时信息独立成区，默认窗口也要给它留出完整高度。
		h += overlayContentGap + overlayLiveH
	}
	if h < 180 {
		h = 180
	}
	if h > 900 {
		h = 900
	}
	return h
}

func (a *nativeApp) fitOverlayHeight() {
	ov := a.overlay
	if ov == nil || ov.win == nil || ov.collapsed || a.settings.OverlaySized {
		return
	}
	h := a.overlayDesiredHeight()
	w := a.overlayWidth()
	if _, cur := ov.win.Size(); cur == h {
		return
	}
	ov.internal = true
	ov.win.SetSize(w, h)
	time.AfterFunc(350*time.Millisecond, func() {
		if a.win != nil {
			a.win.Update(func() { ov.internal = false })
		}
	})
}

// ensureOverlayWindow 建一次窗口；之后只做显隐与尺寸变化。
func (a *nativeApp) ensureOverlayWindow() *mygo.Window {
	if a.overlay == nil {
		a.initPluginOverlay()
	}
	if a.overlay.win != nil {
		return a.overlay.win
	}
	ov := a.overlay
	x, y := a.settings.OverlayX, a.settings.OverlayY
	if a.settings.OverlayW == 0 {
		// 第一次打开时给个不挡视线又靠边的位置；之后连 0,0 也照用户拖的记。
		x, y = 40, 120
	}
	w, h := a.overlayWidth(), a.overlayHeight()
	if !a.settings.OverlaySized {
		h = a.overlayDesiredHeight()
	}
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           "插件浮窗",
		Panel:           true,
		Width:           w,
		Height:          h,
		MinWidth:        overlayMinW,
		MinHeight:       overlayBarH,
		MaxWidth:        overlayMaxW,
		X:               x,
		Y:               y,
		Frameless:       true,
		Transparent:     true,
		DisableShadow:   true,
		AlwaysOnTop:     a.overlayPinned(),
		Hidden:          true,
		BackgroundColor: "rgba(0,0,0,0)",
		Content:         ui.View(a.overlayView),
	})
	ov.win = win
	// Panel 在 Windows 上天生带 WS_EX_TOPMOST；没置顶时要显式摘掉。
	win.SetAlwaysOnTop(a.overlayPinned())
	win.OnMove(func() {
		if ov.internal {
			return
		}
		a.saveOverlayBounds()
	})
	win.OnResize(func() {
		if ov.internal || ov.collapsed || !win.IsVisible() {
			return
		}
		if !a.settings.OverlaySized {
			next := a.settings
			next.OverlaySized = true
			a.settings = next
		}
		a.saveOverlayBounds()
	})
	win.OnHide(func() {
		ov.polling = false
	})
	return win
}

func (a *nativeApp) saveOverlayBounds() {
	ov := a.overlay
	if ov == nil || ov.win == nil {
		return
	}
	// 拖动时 OnMove/OnResize 会连续触发，抖动合并成一次写盘。
	if ov.saveTimer != nil {
		ov.saveTimer.Stop()
	}
	ov.saveTimer = time.AfterFunc(450*time.Millisecond, func() {
		if a.win == nil {
			return
		}
		a.win.Update(func() { a.persistOverlayBounds() })
	})
}

func (a *nativeApp) persistOverlayBounds() {
	ov := a.overlay
	if ov == nil || ov.win == nil {
		return
	}
	x, y := ov.win.Position()
	next := a.settings
	next.OverlayX, next.OverlayY = x, y
	if !ov.collapsed {
		w, h := ov.win.Size()
		if w < overlayMinW || w > overlayMaxW {
			return
		}
		next.OverlayW, next.OverlayH = w, h
	}
	if next.OverlayX == a.settings.OverlayX && next.OverlayY == a.settings.OverlayY &&
		next.OverlayW == a.settings.OverlayW && next.OverlayH == a.settings.OverlayH {
		return
	}
	a.settings = next
	_ = (SettingsService{}).Save(next)
}

func (a *nativeApp) showPluginOverlay() {
	win := a.ensureOverlayWindow()
	if a.overlay.collapsed {
		a.resizeOverlay(true)
	}
	// 首次显示时系统也会发 resize；先当作内部调整，别把自动高度记成用户拖过。
	a.overlay.internal = true
	win.ShowInactive()
	time.AfterFunc(450*time.Millisecond, func() {
		if a.win != nil {
			a.win.Update(func() { a.overlay.internal = false })
		}
	})
	a.startOverlayPoll()
	a.overlayRefresh()
}

func (a *nativeApp) hidePluginOverlay(save bool) {
	if a.overlay == nil || a.overlay.win == nil {
		return
	}
	a.overlay.win.Hide()
	if save {
		next := a.settings
		next.OverlayEnabled = false
		a.settings = next
		_ = (SettingsService{}).Save(next)
	}
	if a.overlay != nil {
		a.overlay.polling = false
	}
	a.invalidate()
}

func (a *nativeApp) setPluginOverlayEnabled(on bool) {
	next := a.settings
	next.OverlayEnabled = on
	a.settings = next
	_ = (SettingsService{}).Save(next)
	if on {
		a.showPluginOverlay()
	} else {
		a.hidePluginOverlay(false)
	}
	a.invalidate()
}

func (a *nativeApp) togglePluginOverlay() {
	if a.overlay != nil && a.overlay.win != nil && a.overlay.win.IsVisible() {
		a.hidePluginOverlay(true)
		return
	}
	a.setPluginOverlayEnabled(true)
}

func (a *nativeApp) overlayRefresh() {
	if a.overlay == nil {
		return
	}
	if a.overlay.win != nil {
		a.overlay.win.Update(func() { a.overlay.rev.Update(func(v int) int { return v + 1 }) })
		return
	}
	a.overlay.rev.Update(func(v int) int { return v + 1 })
}

func (a *nativeApp) registerOverlayHotkey(acc string) {
	if a.overlay == nil || acc == "" {
		return
	}
	if err := mygo.GlobalShortcut.Register(acc, func() { a.togglePluginOverlay() }); err != nil {
		a.petPluginMessage = "浮窗热键 " + acc + " 注册失败（可能被占用）：" + err.Error()
		a.invalidate()
	}
}

func (a *nativeApp) pauseOverlayHotkey(paused bool) {
	if a.overlay == nil || a.overlay.hotkey == "" {
		return
	}
	if paused {
		mygo.GlobalShortcut.Unregister(a.overlay.hotkey)
		return
	}
	_ = mygo.GlobalShortcut.Register(a.overlay.hotkey, func() { a.togglePluginOverlay() })
}

func (a *nativeApp) setOverlayHotkey(acc string) bool {
	if a.overlay == nil || acc == "" || acc == a.overlay.hotkey {
		return acc != ""
	}
	old := a.overlay.hotkey
	mygo.GlobalShortcut.Unregister(old)
	if err := mygo.GlobalShortcut.Register(acc, func() { a.togglePluginOverlay() }); err != nil {
		a.petPluginMessage = "浮窗热键 " + acc + " 注册失败（可能被占用），已恢复 " + old
		_ = mygo.GlobalShortcut.Register(old, func() { a.togglePluginOverlay() })
		a.invalidate()
		return false
	}
	a.overlay.hotkey = acc
	next := a.settings
	next.OverlayHotkey = acc
	a.settings = next
	_ = (SettingsService{}).Save(next)
	a.petPluginMessage = "浮窗热键已改为 " + acc
	a.invalidate()
	return true
}

func (a *nativeApp) startOverlayPoll() {
	if a.overlay == nil || a.overlay.polling {
		return
	}
	a.overlay.polling = true
	ov := a.overlay
	var tick func()
	tick = func() {
		time.AfterFunc(time.Second, func() {
			if a.win == nil {
				return
			}
			a.win.Update(func() {
				if ov.win == nil || !ov.win.IsVisible() {
					ov.polling = false
					return
				}
				a.pluginRuntimeAt = time.Time{}
				info := a.pluginRuntimeInfo(a.settings.PetPluginPackage)
				sig := overlayRuntimeSig(info)
				full, own := overlayFullscreenState()
				if own {
					full = ov.fullscreen
				}
				if sig != ov.sig || full != ov.fullscreen {
					ov.sig = sig
					ov.fullscreen = full
					ov.lastUpdate = time.Now().Format("15:04:05")
					ov.rev.Update(func(v int) int { return v + 1 })
				}
			})
			tick()
		})
	}
	tick()
}

func overlayRuntimeSig(info petPluginRuntime) string {
	ids := make([]string, 0, len(info.Mods))
	for id := range info.Mods {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var b strings.Builder
	for _, id := range ids {
		mod := info.Mods[id]
		b.WriteString(id + "=" + mod.State + "|" + mod.Message + ";")
	}
	return b.String()
}

func (a *nativeApp) resizeOverlay(collapsed bool) {
	ov := a.overlay
	if ov == nil || ov.win == nil {
		return
	}
	ov.internal = true
	if collapsed {
		ov.win.SetResizable(false)
		ov.win.SetSize(a.overlayWidth(), overlayBarH)
	} else {
		ov.win.SetResizable(true)
		ov.win.SetSize(a.overlayWidth(), a.overlayTargetHeight())
	}
	// 尺寸变化的事件是异步到的，晚一点再允许写回设置，免得把折叠高度记成展开高度。
	time.AfterFunc(350*time.Millisecond, func() {
		if a.win != nil {
			a.win.Update(func() { ov.internal = false })
		}
	})
}

func (a *nativeApp) toggleOverlayCollapsed() {
	if a.overlay == nil {
		return
	}
	a.overlay.collapsed = !a.overlay.collapsed
	a.resizeOverlay(a.overlay.collapsed)
	a.overlayRefresh()
}

// overlayEscape 先收配置，再收小条；已经收起时什么也不做，避免像 MyGo
// Panel 的默认行为那样一按 Esc 就把整个浮窗关掉。
func (a *nativeApp) overlayEscape() {
	ov := a.overlay
	if ov == nil {
		return
	}
	if len(ov.expanded) > 0 {
		for key := range ov.expanded {
			delete(ov.expanded, key)
		}
		a.fitOverlayHeight()
		a.overlayRefresh()
		return
	}
	if !ov.collapsed {
		a.toggleOverlayCollapsed()
	}
}

// ---- 视图 ----

func (a *nativeApp) overlayPanelColor() s.Color {
	if a.dark {
		return mixColor(a.pal.paper, a.pal.accentSoft, 0.40)
	}
	return mixColor(a.pal.paper, a.pal.accentSoft, 0.30)
}

func (a *nativeApp) overlayCardColor() s.Color {
	if a.dark {
		return a.pal.surface
	}
	return a.pal.paper
}

var iconChevronDown = ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 9l6 6 6-6"/></svg>`))

func (a *nativeApp) overlayBar() {
	dot, color := a.overlayPrimaryState()
	ui.Row().Style(
		s.Width(s.Fill), s.Height(overlayBarH), s.Padding(0, 12), s.Gap(8),
		s.Align(s.Center), s.Background(a.overlayPanelColor()),
		s.Radius(14), s.BorderWidth(1), s.BorderColor(a.overlayEdge()),
	).DragWindow().Children(func() {
		ui.Row().Style(s.Width(18), s.Height(18), s.Radius(6), s.Background(a.pal.accentFill), s.NoShrink(true),
			s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text("玉").Style(s.FontSize(9), s.FontWeight(s.Bold), s.TextColor(s.Hex("#ffffff")))
		})
		ui.Text("通用插件").Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(a.pal.ink), s.NoShrink(true))
		ui.Text(dot).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.Grow(1), s.MinWidth(0), s.MaxLines(1), s.NoWrap(true)).TooltipTruncated()
		ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(color), s.NoShrink(true))
		a.overlayIconButton("展开插件浮窗", "展开", iconChevronDown, 13, a.pal.muted, a.toggleOverlayCollapsed)
	})
}

func (a *nativeApp) overlayIconButton(label, tip string, icon *ui.SVG, size float32, color s.Color, do func()) {
	b := ui.ButtonBase().Label(label).Style(
		s.Width(26), s.Height(26), s.Radius(8), s.Background(s.Transparent), s.NoShrink(true),
		s.Hover(s.Background(a.pal.hover)),
	).Tooltip(tip)
	b.Children(func() { ui.Icon(icon).Style(s.Width(size), s.Height(size), s.TextColor(color)) })
	b.OnClick(do)
}

func (a *nativeApp) overlayView() {
	c := ui.Current()
	dark := c.Theme() != nil && c.Theme().Dark
	a.dark = dark
	a.pal = nativePaletteFor(dark)
	c.SetTheme(nativeTheme(a.pal, dark))
	// 浮窗自己画整块表面，窗口本身保持透明，和 cloudy 的浮窗一致。
	c.Root().Style(s.Background(s.Transparent))
	// MyGo 的 Panel 默认把 Esc 当成关闭窗口；浮窗先自己吃掉 Esc，
	// 有展开的配置就收起配置，否则收成小条，不让它直接消失。
	ui.Shortcut(0, ui.KeyEscape, a.overlayEscape)
	ov := a.overlay
	if ov == nil {
		ui.Box()
		return
	}
	ui.Dynamic(func() {
		_ = ov.rev.Get()
		if ov.collapsed {
			a.overlayBar()
			return
		}
		a.overlayPanel()
	})
}

func (a *nativeApp) overlayPrimaryState() (string, s.Color) {
	digest := a.settings.PetPluginPackage
	info := a.pluginRuntimeInfo(digest)
	for id, rt := range info.Mods {
		if id == "kibo.hudrange" {
			return overlaySummary(id, rt), a.overlayStateColor(rt.State)
		}
	}
	return "插件", a.overlayStateColor(info.State)
}

func (a *nativeApp) overlayStateColor(state string) s.Color {
	switch state {
	case "active", "running":
		return s.Hex("#3f8f5f")
	case "starting", "retrying":
		return s.Hex("#b8860b")
	case "failed", "blocked", "stop_failed":
		return s.Hex("#c0492f")
	}
	return s.Hex("#8a8a90")
}

func (a *nativeApp) overlayEdge() s.Color {
	if a.dark {
		return s.RGBA(255, 255, 255, 0.10)
	}
	return s.RGBA(224, 224, 229, 0.9)
}

func (a *nativeApp) overlayPanel() {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Background(a.overlayPanelColor()),
		s.Radius(14), s.BorderWidth(1), s.BorderColor(a.overlayEdge()),
		s.Overflow(s.Clip),
	).Children(func() {
		a.overlayHeader()
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(a.overlayEdge()))
		if a.overlay.fullscreen {
			a.overlayFullscreenHint()
		}
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(8, 10, 8, 10), s.Gap(overlayContentGap)).Children(func() {
				a.overlayPluginBlock()
			})
		})
		a.overlayFooter()
	})
}

func (a *nativeApp) overlayHeader() {
	ov := a.overlay
	ui.Row().Style(
		s.Width(s.Fill), s.Height(overlayHeaderH), s.Padding(0, 10, 0, 8), s.Gap(6), s.Align(s.Center),
	).DragWindow().Children(func() {
		ui.Row().Style(s.Width(20), s.Height(20), s.Radius(7), s.Background(a.pal.accentFill), s.NoShrink(true),
			s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text("玉").Style(s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Hex("#ffffff")))
		})
		ui.Text("插件浮窗").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.ink), s.NoShrink(true))
		ui.Box().Style(s.Grow(1))
		// 折叠成小条
		a.overlayIconButton("折叠插件浮窗", "收起成小条", iconMinimize, 14, a.pal.muted, a.toggleOverlayCollapsed)
		// 置顶
		pinColor := a.pal.muted
		if a.overlayPinned() {
			pinColor = a.pal.accent
		}
		a.overlayIconButton("切换浮窗置顶", "置顶", iconPin, 14, pinColor, func() {
			pinned := !a.overlayPinned()
			next := a.settings
			next.OverlayPinned = &pinned
			a.settings = next
			_ = (SettingsService{}).Save(next)
			if ov.win != nil {
				ov.win.SetAlwaysOnTop(pinned)
			}
			a.overlayRefresh()
		})
		// 打开设置
		a.overlayIconButton("打开插件设置", "插件设置", iconGear, 14, a.pal.muted, func() {
			if a.win != nil {
				a.win.Show()
				a.win.Focus()
			}
			a.openSettings()
			a.selectSettingsPage(settingsPagePlugins, "", "")
		})
		// 关闭浮窗
		a.overlayIconButton("关闭插件浮窗", "关闭", iconClose, 14, a.pal.muted, func() { a.hidePluginOverlay(true) })
	})
}

func (a *nativeApp) overlayFullscreenHint() {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(28), s.Padding(0, 12), s.Align(s.Center),
		s.Background(s.RGBA(184, 134, 11, 0.13)),
	).Children(func() {
		ui.Text("检测到独占全屏，请切换无边框窗口化").Style(s.FontSize(10.5), s.TextColor(s.Hex("#8a6508")))
	})
}

func (a *nativeApp) overlayPluginBlock() {
	digest := a.settings.PetPluginPackage
	if digest == "" {
		ui.Text("插件未安装").Style(s.FontSize(12), s.TextColor(a.pal.muted), s.Padding(4, 2))
		return
	}
	manifest, _, err := installedPetPlugin(configRoot(), digest)
	version := ""
	if err == nil {
		version = manifest.Version
	}
	enabled := a.settings.PetPluginEnabled
	ui.Row().Style(s.Width(s.Fill), s.Height(overlayPluginH), s.Padding(0, 4), s.Align(s.Center), s.Gap(6)).Children(func() {
		ui.Text("通用插件").Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(a.pal.ink))
		if version != "" {
			ui.Text(version).Style(s.FontSize(10), s.TextColor(a.pal.muted), s.Background(a.pal.hover),
				s.Radius(5), s.Padding(1, 5))
		}
		ui.Box().Style(s.Grow(1))
		statusColor := a.pal.muted
		statusText := "已停用"
		if enabled {
			statusColor = s.Hex("#3f8f5f")
			statusText = "已启用"
		}
		ui.Row().Style(s.Radius(999), s.Padding(3, 7), s.Gap(5), s.Align(s.Center),
			s.Background(statusColor.Alpha(0.10))).Children(func() {
			ui.Box().Style(s.Width(5), s.Height(5), s.Radius(3), s.Background(statusColor))
			ui.Text(statusText).Style(s.FontSize(10), s.TextColor(statusColor))
		})
	})
	mods := a.loadPetPluginMods(digest)
	info := a.pluginRuntimeInfo(digest)
	for _, mod := range mods {
		item := mod
		rt := info.Mods[item.ID]
		a.overlayModRow(digest, item, rt)
	}
	if len(mods) > 0 {
		a.overlayLivePanel(digest, mods, info)
	}
}

// overlayModName 去掉括号里的版本说明，320 宽时名字才不至于被开关挤掉。
func overlayModName(name string) string {
	for _, mark := range []string{"（", "("} {
		if i := strings.Index(name, mark); i > 0 {
			return strings.TrimSpace(name[:i])
		}
	}
	return name
}

func (a *nativeApp) overlayModRow(digest string, item petModInfo, rt petModRuntime) {
	key := digest + "|" + item.ID
	expanded := a.overlay.expanded[key]
	running := modActuallyOn(rt.State, item.Enabled)
	card := ui.Column().Style(s.Width(s.Fill), s.Background(a.overlayCardColor()), s.Radius(10),
		s.BorderWidth(1), s.BorderColor(a.overlayEdge()), s.Overflow(s.Clip))
	card.Children(func() {
		toggle := func() {
			a.overlay.expanded[key] = !expanded
			a.fitOverlayHeight()
			a.overlayRefresh()
		}
		ui.Row().Style(s.Width(s.Fill), s.Height(overlayCardH), s.Padding(0, 9), s.Gap(7), s.Align(s.Center),
			s.Hover(s.Background(mixColor(a.overlayCardColor(), a.pal.accentSoft, 0.45)))).Children(func() {
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).OnClick(toggle).Children(func() {
				ui.Row().Style(s.Width(10), s.Height(10), s.Radius(5), s.Background(a.overlayStateColor(rt.State).Alpha(0.16)), s.NoShrink(true),
					s.Align(s.Center), s.Justify(s.Center)).OnClick(toggle).Children(func() {
					ui.Box().Style(s.Width(5), s.Height(5), s.Radius(3), s.Background(a.overlayStateColor(rt.State)))
				})
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Text(overlayModName(item.Name)).Style(s.FontSize(12.5), s.TextColor(a.pal.ink), s.MaxLines(1), s.NoWrap(true)).TooltipTruncated().OnClick(toggle)
					ui.Text(overlaySummary(item.ID, rt)).Style(s.FontSize(10.5), s.TextColor(a.pal.muted), s.MaxLines(1), s.NoWrap(true)).TooltipTruncated().OnClick(toggle)
				})
			})
			chevColor := a.pal.muted
			if expanded {
				chevColor = a.pal.accent
			}
			chev := ui.ButtonBase().Label("展开模组配置 "+key).Style(s.Width(20), s.Height(20), s.Radius(6),
				s.Background(s.Transparent), s.Hover(s.Background(a.pal.hover)))
			chev.Children(func() {
				icon := ui.Icon(iconChevronDown).Style(s.Width(12), s.Height(12), s.TextColor(chevColor))
				if expanded {
					icon.Style(s.Rotate(180))
				}
			})
			chev.OnClick(toggle)
			a.pluginSwitchSized(key, running, true, func(on bool) {
				a.setPetPluginModEnabled(digest, item.ID, on)
				a.overlayRefresh()
			}, 40, 23)
		})
		if expanded {
			a.overlayModConfig(digest, item)
		}
	})
}

func (a *nativeApp) overlayModConfig(digest string, item petModInfo) {
	cfg, ok := readPetModConfig(digest, item.ID)
	if !ok {
		return
	}
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, 10, 6, 10), s.Gap(2)).Children(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(a.overlayEdge()), s.Margin(0, 0, 2, 0))
		for _, field := range cfg.Fields {
			a.overlayConfigField(digest, item.ID, field, cfg.Values)
		}
	})
}

func (a *nativeApp) overlayConfigField(digest, modID string, field petModField, values map[string]string) {
	raw := values[field.Key]
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, 0, 6, 0), s.Gap(3)).Children(func() {
		ui.Text(field.Label).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.MaxLines(1), s.NoWrap(true)).TooltipTruncated()
		ui.Row().Style(s.Width(s.Fill), s.Height(28), s.Align(s.Center)).Children(func() {
			switch field.Type {
			case "integer":
				presets := petModFieldPresets(field.Key)
				if len(presets) == 0 {
					value := raw
					if value == "" {
						value = strconv.FormatFloat(field.DefaultNumber(), 'f', -1, 64)
					}
					ui.Text(value).Style(s.FontSize(11.5), s.TextColor(a.pal.ink))
					return
				}
				current := petModFieldValue(raw, field.DefaultNumber())
				labels := make([]string, len(presets))
				selected := 0
				for i, preset := range presets {
					labels[i] = petModFieldPresetLabel(field.Key, preset)
					if float64(preset) == current {
						selected = i
					}
				}
				a.optSegmentedAction(labels, selected, func(index int) {
					if index < 0 || index >= len(presets) {
						return
					}
					if err := writeModOption(digest, modID, field.Key, strconv.Itoa(presets[index])); err != nil {
						a.petPluginMessage = "写入模组配置失败：" + err.Error()
					}
					a.invalidate()
					a.overlayRefresh()
				}, true)
			case "checkbox":
				on := raw == "1" || raw == "true"
				if field.Key == "always_on" {
					if pinned, live := petModPinnedState(a.pluginRuntimeInfo(digest).Mods[modID]); live {
						on = pinned
					}
				}
				a.pluginSwitchSized("cfg|"+digest+"|"+modID+"|"+field.Key, on, true, func(next bool) {
					text, command := "0", "off:"
					if next {
						text, command = "1", "on:"
					}
					command += strconv.FormatInt(time.Now().UnixNano(), 10)
					if err := writeModOption(digest, modID, field.Key, text); err != nil {
						a.petPluginMessage = "写入模组配置失败：" + err.Error()
					}
					_ = writeModOption(digest, modID, "command", command)
					a.invalidate()
					a.overlayRefresh()
				}, 36, 21)
			}
		})
	})
}

// overlayLiveHeight 让实时信息区吃下用户手动拉高后多出来的空间，窗口越高
// 这块越大，而不是在底部留一片空白。
func (a *nativeApp) overlayLiveHeight() float32 {
	h := float32(overlayLiveH)
	if a.overlay == nil || a.overlay.collapsed || !a.settings.OverlaySized {
		return h
	}
	if extra := a.overlayHeight() - a.overlayDesiredHeight(); extra > 0 {
		if extra > 120 {
			extra = 120
		}
		h += float32(extra)
	}
	return h
}

// overlayLivePanel 是浮窗底部独立的一块实时信息区：雷达的显示模式、倒计时
// 和上报细节放在这里，采集桥只占一行同步结果，避免全挤在模组卡片的小字里。
func (a *nativeApp) overlayLivePanel(digest string, mods []petModInfo, info petPluginRuntime) {
	var radar petModInfo
	hasRadar := false
	for _, mod := range mods {
		if mod.ID == "kibo.hudrange" {
			radar, hasRadar = mod, true
			break
		}
	}
	stateColor := a.overlayStateColor(info.State)
	title, countdown, subtitle, detail := "等待上报", "", "", "插件还没有写入运行状态"
	if hasRadar {
		rt := info.Mods[radar.ID]
		msg := strings.TrimSpace(rt.Message)
		stateColor = a.overlayStateColor(rt.State)
		title = overlaySummary(radar.ID, rt)
		switch {
		case !modActuallyOn(rt.State, radar.Enabled):
			title = "已停用"
			detail = "模组已关闭，打开右上角开关后生效"
		case strings.HasPrefix(msg, "脉冲扫描中"):
			title = "脉冲扫描"
			countdown = overlayPulseLeft(msg)
			detail = overlayMessageDetail(msg, countdown)
		case strings.HasPrefix(msg, "常驻"):
			title = "常驻显示"
			detail = overlayMessageDetail(msg, "")
		case strings.HasPrefix(msg, "待机"):
			title = "待机"
			detail = overlayMessageDetail(msg, "")
		}
		subtitle = overlayModName(radar.Name)
		if cfg, ok := readPetModConfig(digest, radar.ID); ok {
			if meters := overlayRangeText(cfg); meters != "" {
				subtitle += " · " + meters
			}
		}
	}

	// 除雷达外的模组在这里只占一行，采集桥就显示同步成功/失败。
	bridgeLabel, bridgeValue, bridgeColor := "", "", a.pal.muted
	for _, mod := range mods {
		if hasRadar && mod.ID == radar.ID {
			continue
		}
		rt := info.Mods[mod.ID]
		bridgeLabel = "数据采集"
		bridgeValue = overlaySummary(mod.ID, rt)
		bridgeColor = a.overlayStateColor(rt.State)
		break
	}

	ui.Column().Style(s.Width(s.Fill), s.Height(a.overlayLiveHeight()), s.Background(a.overlayCardColor()),
		s.Radius(10), s.BorderWidth(1), s.BorderColor(a.overlayEdge()), s.Padding(10), s.Gap(4),
		s.Justify(s.SpaceBetween), s.Overflow(s.Clip)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(15), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(stateColor), s.NoShrink(true))
			ui.Text("实时信息").Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.ink))
			ui.Box().Style(s.Grow(1))
			ui.Text("来自插件实时上报").Style(s.FontSize(9.5), s.TextColor(a.pal.muted))
		})
		ui.Row().Style(s.Width(s.Fill), s.Height(26), s.Align(s.Center), s.Gap(7)).Children(func() {
			ui.Text(title).Style(s.FontSize(17), s.FontWeight(s.Bold), s.TextColor(a.pal.ink), s.MaxLines(1), s.NoWrap(true))
			if countdown != "" {
				ui.Text(countdown).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(a.pal.accent),
					s.Background(a.pal.accentSoft), s.Radius(6), s.Padding(2, 6))
			}
			ui.Box().Style(s.Grow(1))
		})
		ui.Text(subtitle).Style(s.FontSize(9.5), s.TextColor(a.pal.muted), s.MaxLines(1), s.NoWrap(true)).TooltipTruncated()
		ui.Text(detail).Style(s.FontSize(10.5), s.TextColor(a.pal.muted), s.MaxLines(1), s.NoWrap(true)).TooltipTruncated()
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(a.overlayEdge()))
		if bridgeLabel != "" {
			ui.Row().Style(s.Width(s.Fill), s.Height(14), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(bridgeLabel).Style(s.FontSize(10.5), s.TextColor(a.pal.muted))
				ui.Box().Style(s.Grow(1))
				ui.Box().Style(s.Width(5), s.Height(5), s.Radius(3), s.Background(bridgeColor), s.NoShrink(true))
				ui.Text(bridgeValue).Style(s.FontSize(10.5), s.TextColor(bridgeColor), s.MaxLines(1), s.NoWrap(true))
			})
		}
	})
}

func overlayMessageDetail(msg, countdown string) string {
	if i := strings.Index(msg, "："); i >= 0 {
		msg = msg[i+len("："):]
	}
	if i := strings.Index(msg, "（"); i > 0 {
		msg = msg[:i]
	}
	msg = strings.TrimSpace(msg)
	if countdown != "" {
		msg = strings.TrimSpace(strings.TrimPrefix(msg, countdown))
		msg = strings.TrimSpace(strings.TrimPrefix(msg, "后"))
	}
	return msg
}

func overlayRangeText(cfg petModConfig) string {
	raw := strings.TrimSpace(cfg.Values["range_m"])
	if raw == "" {
		return ""
	}
	if n, err := strconv.Atoi(raw); err == nil {
		raw = strconv.Itoa(n)
	}
	return "探测范围 " + raw + "m"
}

func (a *nativeApp) overlayFooter() {
	updated := a.overlay.lastUpdate
	if updated == "" {
		updated = "—"
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(overlayFooterH), s.Padding(0, 12), s.Align(s.Center), s.Gap(6),
		s.BorderWidth(1, 0, 0, 0), s.BorderColor(a.overlayEdge())).Children(func() {
		ui.Text("上次更新 "+updated).Style(s.FontSize(10), s.TextColor(a.pal.muted))
		ui.Box().Style(s.Grow(1))
		ui.Text(a.overlay.hotkey).Style(s.FontSize(9.5), s.FontWeight(s.Bold), s.TextColor(a.pal.muted),
			s.Background(a.pal.hover), s.BorderWidth(1), s.BorderColor(a.overlayEdge()), s.Radius(5), s.Padding(1, 5))
		ui.Text("显隐").Style(s.FontSize(10), s.TextColor(a.pal.muted))
	})
}

// overlaySummary 把模组上报的长句压成一行：雷达显示模式与距离/倒计时，
// 采集桥只显示同步成功或失败原因。
func overlaySummary(id string, rt petModRuntime) string {
	msg := strings.TrimSpace(rt.Message)
	switch id {
	case "kogyoku.petbridge":
		switch {
		case strings.Contains(msg, "失败"):
			return msg
		case rt.State == "active", rt.State == "running":
			return "同步成功"
		case rt.State == "disabled":
			return "已停用"
		}
		return modStateLabel(rt.State, false)
	case "kibo.hudrange":
		switch {
		case strings.HasPrefix(msg, "常驻"):
			if meters := overlayMeters(msg); meters != "" {
				return "常驻 · " + meters
			}
			return "常驻"
		case strings.HasPrefix(msg, "脉冲扫描中"):
			if sec := overlayPulseLeft(msg); sec != "" {
				if meters := overlayMeters(msg); meters != "" {
					return "脉冲 " + sec + " · " + meters
				}
				return "脉冲 " + sec
			}
			return "脉冲扫描"
		case strings.HasPrefix(msg, "待机"):
			return "待机"
		}
	}
	if msg == "" {
		return modStateLabel(rt.State, false)
	}
	return msg
}

func overlayMeters(msg string) string {
	// 「特殊奇波 5000m」
	i := strings.Index(msg, "特殊奇波 ")
	if i < 0 {
		return ""
	}
	rest := msg[i+len("特殊奇波 "):]
	j := strings.Index(rest, "m")
	if j <= 0 {
		return ""
	}
	return rest[:j+1]
}

func overlayPulseLeft(msg string) string {
	// 「脉冲扫描中：2.4s 后还原」
	const prefix = "脉冲扫描中："
	if !strings.HasPrefix(msg, prefix) {
		return ""
	}
	rest := msg[len(prefix):]
	j := strings.Index(rest, "s ")
	if j <= 0 {
		return ""
	}
	return rest[:j+1]
}
