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
	overlayDefaultH = 430
	overlayMinW     = 280
	overlayMaxW     = 480
	overlayBarH     = 36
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
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:           "插件浮窗",
		Width:           w,
		Height:          h,
		MinWidth:        overlayMinW,
		MinHeight:       overlayBarH,
		MaxWidth:        overlayMaxW,
		X:               x,
		Y:               y,
		Frameless:       true,
		Transparent:     true,
		Vibrancy:        mygo.VibrancyAcrylic,
		CornerRadius:    16,
		AlwaysOnTop:     a.overlayPinned(),
		SkipTaskbar:     true,
		Hidden:          true,
		BackgroundColor: "rgba(0,0,0,0)",
		Content:         ui.View(a.overlayView),
	})
	ov.win = win
	win.OnMove(func() {
		if ov.internal {
			return
		}
		a.saveOverlayBounds()
	})
	win.OnResize(func() {
		if ov.internal || ov.collapsed {
			return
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
	win.ShowInactive()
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
		ov.win.SetSize(a.overlayWidth(), a.overlayHeight())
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

// ---- 视图 ----

func (a *nativeApp) overlayPanelColor() s.Color {
	if a.dark {
		return s.RGBA(28, 28, 31, 0.66)
	}
	return s.RGBA(255, 255, 255, 0.66)
}

func (a *nativeApp) overlayCardColor() s.Color {
	if a.dark {
		return s.RGBA(37, 37, 41, 0.72)
	}
	return s.RGBA(240, 240, 243, 0.72)
}

func (a *nativeApp) overlayView() {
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

func (a *nativeApp) overlayBar() {
	dot, color := a.overlayPrimaryState()
	ui.Row().Style(
		s.Width(s.Fill), s.Height(overlayBarH), s.Padding(0, 12), s.Gap(8),
		s.Align(s.Center), s.Background(a.overlayPanelColor()),
		s.Radius(16), s.BorderWidth(1), s.BorderColor(a.overlayEdge()),
	).DragWindow().Children(func() {
		ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(color), s.NoShrink(true))
		ui.Text("通用插件").Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(a.pal.ink), s.NoShrink(true))
		ui.Text(dot).Style(s.FontSize(11.5), s.TextColor(a.pal.muted), s.Grow(1), s.NoWrap(true))
		ui.ButtonBase().Label("展开插件浮窗").Style(s.Width(22), s.Height(22), s.Radius(6), s.Background(s.Transparent)).
			Children(func() { ui.Text("▾").Style(s.FontSize(11), s.TextColor(a.pal.muted)) }).
			OnClick(a.toggleOverlayCollapsed)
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
		s.Radius(16), s.BorderWidth(1), s.BorderColor(a.overlayEdge()),
	).Children(func() {
		a.overlayHeader()
		if a.overlay.fullscreen {
			a.overlayFullscreenHint()
		}
		ui.ScrollView().Style(s.Grow(1), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(0, 10, 8, 10), s.Gap(4)).Children(func() {
				a.overlayPluginBlock()
			})
		})
		a.overlayFooter()
	})
}

func (a *nativeApp) overlayHeader() {
	ov := a.overlay
	ui.Row().Style(
		s.Width(s.Fill), s.Height(40), s.Padding(0, 12), s.Gap(8), s.Align(s.Center),
	).DragWindow().Children(func() {
		ui.Text("插件浮窗").Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(a.pal.ink), s.NoShrink(true))
		ui.Box().Style(s.Grow(1))
		// 折叠成小条
		ui.ButtonBase().Label("折叠插件浮窗").Style(s.Width(24), s.Height(24), s.Radius(7), s.Background(s.Transparent), s.Hover(s.Background(a.pal.hover))).
			Children(func() { ui.Text("▴").Style(s.FontSize(12), s.TextColor(a.pal.muted)) }).
			OnClick(a.toggleOverlayCollapsed)
		// 置顶
		pinText := "○"
		if a.overlayPinned() {
			pinText = "●"
		}
		ui.ButtonBase().Label("切换浮窗置顶").Style(s.Width(24), s.Height(24), s.Radius(7), s.Background(s.Transparent), s.Hover(s.Background(a.pal.hover))).
			Children(func() { ui.Text(pinText).Style(s.FontSize(11), s.TextColor(a.pal.muted)) }).
			OnClick(func() {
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
		ui.ButtonBase().Label("打开插件设置").Style(s.Width(24), s.Height(24), s.Radius(7), s.Background(s.Transparent), s.Hover(s.Background(a.pal.hover))).
			Children(func() { ui.Text("⚙").Style(s.FontSize(12), s.TextColor(a.pal.muted)) }).
			OnClick(func() {
				if a.win != nil {
					a.win.Show()
					a.win.Focus()
				}
				a.openSettings()
				a.selectSettingsPage(settingsPagePlugins, "", "")
			})
		// 关闭浮窗
		ui.ButtonBase().Label("关闭插件浮窗").Style(s.Width(24), s.Height(24), s.Radius(7), s.Background(s.Transparent), s.Hover(s.Background(a.pal.hover))).
			Children(func() { ui.Text("×").Style(s.FontSize(13), s.TextColor(a.pal.muted)) }).
			OnClick(func() { a.hidePluginOverlay(true) })
	})
}

func (a *nativeApp) overlayFullscreenHint() {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(28), s.Padding(0, 10), s.Align(s.Center),
		s.Background(s.RGBA(184, 134, 11, 0.13)),
	).Children(func() {
		ui.Text("检测到独占全屏，请切换无边框窗口化").Style(s.FontSize(11), s.TextColor(s.Hex("#8a6508")))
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
	ui.Row().Style(s.Width(s.Fill), s.Height(30), s.Padding(0, 2), s.Align(s.Center), s.Gap(6)).Children(func() {
		ui.Text("通用插件").Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(a.pal.ink))
		if version != "" {
			ui.Text(version).Style(s.FontSize(11), s.TextColor(a.pal.muted))
		}
		ui.Box().Style(s.Grow(1))
		enabled := a.settings.PetPluginEnabled
		ui.Text(map[bool]string{true: "已启用", false: "已停用"}[enabled]).Style(s.FontSize(11), s.TextColor(a.pal.muted))
	})
	mods := a.loadPetPluginMods(digest)
	info := a.pluginRuntimeInfo(digest)
	for _, mod := range mods {
		item := mod
		rt := info.Mods[item.ID]
		a.overlayModRow(digest, item, rt)
	}
}

func (a *nativeApp) overlayModRow(digest string, item petModInfo, rt petModRuntime) {
	key := digest + "|" + item.ID
	expanded := a.overlay.expanded[key]
	running := modActuallyOn(rt.State, item.Enabled)
	ui.Column().Style(s.Width(s.Fill), s.Background(a.overlayCardColor()), s.Radius(10)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(44), s.Padding(0, 10), s.Gap(8), s.Align(s.Center),
			s.Hover(s.Background(s.RGBA(234, 234, 238, 0.55)))).Children(func() {
			toggle := func() {
				a.overlay.expanded[key] = !expanded
				a.overlayRefresh()
			}
			ui.Row().Style(s.Grow(1), s.MinWidth(0), s.Gap(8), s.Align(s.Center)).OnClick(toggle).Children(func() {
				ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(a.overlayStateColor(rt.State)), s.NoShrink(true))
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
					ui.Text(item.Name).Style(s.FontSize(12.5), s.TextColor(a.pal.ink), s.MaxLines(1), s.NoWrap(true)).TooltipTruncated()
					ui.Text(overlaySummary(item.ID, rt)).Style(s.FontSize(11), s.TextColor(a.pal.muted), s.MaxLines(1), s.NoWrap(true)).TooltipTruncated()
				})
			})
			ui.ButtonBase().Label("展开模组配置 "+key).Style(s.Width(18), s.Height(18), s.Background(s.Transparent)).
				Children(func() {
					if expanded {
						ui.Text("▴").Style(s.FontSize(11), s.TextColor(a.pal.muted))
					} else {
						ui.Text("▾").Style(s.FontSize(11), s.TextColor(a.pal.muted))
					}
				}).OnClick(toggle)
			a.pluginSwitch(key, running, true, func(on bool) {
				a.setPetPluginModEnabled(digest, item.ID, on)
				a.overlayRefresh()
			})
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
	ui.Column().Style(s.Width(s.Fill), s.Padding(0, 10, 8, 12), s.Gap(6)).Children(func() {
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
				a.pluginSwitch("cfg|"+digest+"|"+modID+"|"+field.Key, on, true, func(next bool) {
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
				})
			}
		})
	})
}

func (a *nativeApp) overlayFooter() {
	updated := a.overlay.lastUpdate
	if updated == "" {
		updated = "—"
	}
	ui.Row().Style(s.Width(s.Fill), s.Height(26), s.Padding(0, 12), s.Align(s.Center), s.Gap(6)).Children(func() {
		ui.Text("上次更新 "+updated).Style(s.FontSize(10.5), s.TextColor(s.Hex("#8a8a90")))
		ui.Box().Style(s.Grow(1))
		ui.Text(a.overlay.hotkey+" 显隐").Style(s.FontSize(10.5), s.TextColor(s.Hex("#8a8a90")))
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
