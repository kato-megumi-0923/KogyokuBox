package app

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"kogyokubox/assets"

	"github.com/egoist/mygo"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// 设置弹窗照 main 的 settings-dialog[data-grow]：从齿轮按钮的位置和大小
// 长到居中的设置面板；关闭时按 260ms 缩回按钮。主面板本身固定尺寸，
// 所以这里按 DIP 计算按钮中心相对面板中心的偏移。
// 参照 Cloudy growOpen / growClose：外层玻璃框走纯 Pose 物理弹簧（不挂外层 Opacity，
// 避免整个动画期间为 920×640 玻璃面板开离屏合成层掉帧），内层缓存内容错峰淡入/先淡出。
var settingsGrowMotion = &ui.Transition{
	Animation:    ui.Animation{Spring: ui.SpringOptions{Duration: 360 * time.Millisecond, Bounce: 0.10}},
	Pose:         true,
	ExitDuration: 240 * time.Millisecond,
	ExitEase:     ui.CubicBezier(.32, 0, .2, 1),
}

var settingsBodyFadeMotion = &ui.Transition{
	Animation:    ui.Animation{Duration: 180 * time.Millisecond, Delay: 45 * time.Millisecond, Ease: ui.EaseOut},
	Opacity:      true,
	ExitDuration: 110 * time.Millisecond,
	ExitEase:     ui.CubicBezier(.4, 0, 1, 1),
}

const (
	settingsPageData       = "data"
	settingsPagePets       = "pets"
	settingsPageRelease    = "release"
	settingsPageAppearance = "appearance"
	settingsPageAbout      = "about"
	settingsPagePlugins    = "plugins"
	settingsPanelWidth     = 920
	settingsPanelHeight    = 640
)

var settingsTabs = []struct {
	key   string
	label string
}{
	{settingsPageData, "数据与同步"},
	{settingsPagePets, "我的奇波"},
	{settingsPageRelease, "放生助手"},
	{settingsPageAppearance, "外观"},
	{settingsPagePlugins, "插件（实验性）"},
	{settingsPageAbout, "关于与更新"},
}

var iconVariants = []struct {
	value string
	label string
}{
	{"500609", "青华幼狐"},
	{"500610", "绮华灵狐"},
	{"500611", "梦华九尾"},
}

func (a *nativeApp) openSettings() {
	if a.settingsTab == "" {
		a.settingsTab = settingsPageData
	}
	a.settingsQuery = ""
	a.settingsSpotlight = ""
	a.loadReleaseDraft(a.releaseConfig)
	a.settingsError = ""
	a.settingsShiftX, a.settingsShiftY, a.settingsScale = 0, 0, 1
	// 从齿轮按钮长出：按钮中心到弹窗中心的距离就是起始位移，按钮尺寸
	// 和面板尺寸的比值是起始缩放，最低按 main 夹到 0.06。
	if a.win != nil {
		width, height := a.win.ContentSize()
		bounds := a.settingsAnchor.Bounds()
		if width > 0 && height > 0 && bounds.W > 0 && bounds.H > 0 {
			a.settingsShiftX = bounds.X + bounds.W/2 - float32(width)/2
			a.settingsShiftY = bounds.Y + bounds.H/2 - float32(height)/2
			scale := min32(bounds.W/settingsPanelWidth, bounds.H/settingsPanelHeight)
			a.settingsScale = min32(max32(scale, 0.06), 1)
		}
	}
	if a.settingsTab == settingsPageData {
		if a.win != nil {
			go func() {
				status, err := (DataSourceService{}).Probe()
				if err != nil {
					status = DataSourceStatus{State: "unreadable", Message: "检测数据源失败：" + err.Error()}
				}
				loaded, loadErr := (SettingsService{}).Load()
				a.win.Update(func() {
					a.settingsStatus = status
					a.settingsStatusReady = true
					if loadErr == nil {
						a.settings = loaded
					}
					if status.Path == "" {
						if a.petSourcePath != "" {
							a.petSourcePath = ""
							a.reloadSettingsData()
						}
					} else if status.Path != a.petSourcePath {
						a.reloadSettingsData()
					}
					a.invalidate()
				})
			}()
		} else {
			a.refreshSettingsStatus()
		}
	}
	a.scrollState("settings-content").ScrollTo(0, 0)
	a.settingsOpen.Set(true)
}

// refreshSettingsStatus 与 main 的「重新检测」走同一个 Go 入口，检测完顺手
// 把新路径下的库存与奇波数据读进来，避免设置页显示已连接但页面还是旧数据。
func (a *nativeApp) refreshSettingsStatus() {
	status, err := (DataSourceService{}).Probe()
	if err != nil {
		status = DataSourceStatus{State: "unreadable", Message: "检测数据源失败：" + err.Error()}
	}
	a.settingsStatus = status
	a.settingsStatusReady = true
	if loaded, loadErr := (SettingsService{}).Load(); loadErr == nil {
		a.settings = loaded
	}
	if status.Path == "" {
		if a.petSourcePath != "" {
			a.petSourcePath = ""
			a.reloadSettingsData()
		}
	} else if status.Path != a.petSourcePath {
		a.reloadSettingsData()
	}
}

// reloadSettingsData 在设置页换数据文件后只重读受影响的库存与奇波，
// 不碰主题、图鉴索引这些和路径无关的数据。
func (a *nativeApp) reloadSettingsData() {
	a.petPluginSnapshot = false
	if loaded, err := (SettingsService{}).Load(); err == nil {
		a.settings = loaded
	}
	a.inventory, a.inventoryErr = loadNativeInventory(a.settings.InventoryJSON)
	if a.inventoryErr != nil {
		if path, err := readPetConfig(); err == nil && strings.TrimSpace(path) != "" {
			a.inventory, a.inventoryErr = loadNativeInventory(path)
		}
	}
	a.syncCookPlotsFromInventory()
	a.buildCookIndexes()
	a.invalidateCook()
	a.homeState.selected = ""
	if path, err := readPetConfig(); err == nil {
		a.petSourcePath = path
		a.pets, a.petsErr = loadNativePetsWithCache(path)
		if info, statErr := os.Stat(path); statErr == nil {
			a.petSourceUpdated = info.ModTime().Format("2006-01-02 15:04")
		}
		a.recomputeRelease()
	}
	a.buildStorageRows()
	a.buildStorageGroups()
}

func (a *nativeApp) settingsStatusSummary() string {
	s := a.settingsStatus
	labels := map[string]string{
		"ready":        "已连接",
		"no-loader":    "未检测到 AzurLua",
		"no-mod":       "未安装 home.inventory",
		"mod-disabled": "mod 未启用",
		"no-export":    "等待首次导出",
		"unreadable":   "数据不可读",
	}
	state := s.State
	if state == "" {
		state = "unreadable"
	}
	label := labels[state]
	if label == "" {
		label = "未连接"
	}
	pieces := []string{label}
	if (state == "ready" || state == "mod-disabled") && s.PlayerName != "" {
		pieces = append(pieces, s.PlayerName)
	}
	if (state == "ready" || state == "mod-disabled") && s.ExportedText != "" {
		pieces = append(pieces, "导出于 "+s.ExportedText)
	}
	if (state == "ready" || state == "mod-disabled") && s.ItemCount > 0 {
		pieces = append(pieces, fmt.Sprintf("%d 种物品", s.ItemCount))
	}
	return strings.Join(pieces, " · ")
}

func (a *nativeApp) settingsModTarget() string {
	if a.settingsStatus.ModRoot != "" {
		return a.settingsStatus.ModRoot
	}
	return a.settingsStatus.LoaderRoot
}

func (a *nativeApp) settingsDataPath() string {
	if path, err := readPetConfig(); err == nil && strings.TrimSpace(path) != "" {
		return path
	}
	return a.settings.InventoryJSON
}

func (a *nativeApp) settingsPathLabel(path string) string {
	if strings.TrimSpace(path) == "" {
		return "未选择数据文件"
	}
	return nativeMaskPath(path)
}

func (a *nativeApp) settingsModal() {
	ui.DialogBase(a.settingsOpen, func(backdrop, panel ui.Element) {
		a.styleGlassDialogBackdrop(backdrop)
		panel.Style(mygostyle.Width(settingsPanelWidth), mygostyle.Height(settingsPanelHeight), mygostyle.MaxWidth(settingsPanelWidth),
			mygostyle.Padding(0), mygostyle.Background(mygostyle.RGBA(0, 0, 0, 0)), mygostyle.BorderWidth(0),
			ui.Animate(settingsGrowMotion),
			mygostyle.Enter(
				mygostyle.Translate(a.settingsShiftX, a.settingsShiftY),
				mygostyle.Scale(a.settingsScale),
			),
			mygostyle.Exit(
				mygostyle.Translate(a.settingsShiftX, a.settingsShiftY),
				mygostyle.Scale(a.settingsScale),
			))
		panel.Children(func() {
			ui.Dynamic(func() {
				_ = a.rev.Get()
				shell := ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill))
				a.applyGlassDialogSurface(shell, 20).Children(func() {
					// 参照 Cloudy scalingBody：GPU 缓存子树 + 错峰淡入（展开时玻璃先滑出，
					// 随后内容柔顺浮现；关闭时内容先淡出，纯净玻璃片干脆缩回齿轮）。
					ui.Column().Style(
						mygostyle.Width(mygostyle.Fill), mygostyle.Height(mygostyle.Fill),
						ui.Animate(settingsBodyFadeMotion),
						mygostyle.Enter(mygostyle.Opacity(0)),
						mygostyle.Exit(mygostyle.Opacity(0)),
					).Cache().Children(func() {
						ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(66), mygostyle.NoShrink(true),
							mygostyle.Padding(0, 20), mygostyle.Gap(14), mygostyle.Align(mygostyle.Center),
							mygostyle.BorderWidth(0, 0, 1, 0), mygostyle.BorderColor(a.pal.line)).Children(func() {
							ui.Text("设置").Style(mygostyle.FontSize(22), mygostyle.FontWeight(mygostyle.Bold))
							ui.Box().Style(mygostyle.Grow(1))
							a.settingsSearchField()
							a.settingsCloseButton()
						})
						ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1), mygostyle.MinHeight(0),
							mygostyle.Align(mygostyle.Stretch)).Children(func() {
							a.settingsSidebar()
							ui.Column().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.MinHeight(0)).Children(func() {
								ui.ScrollView().TrackScroll(a.scrollState("settings-content")).
									Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.MinHeight(0), mygostyle.Padding(22, 24, 20, 24)).Children(func() {
									ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(10)).Children(a.settingsPages)
								})
								if a.releaseDraftDirty() {
									a.settingsReleaseFooter()
								}
							})
						})
					})
				})
			})
		})
	})
}

func (a *nativeApp) modalCloseButton(close func()) {
	b := closeButton().Label("关闭弹窗").Style(mygostyle.Width(32), mygostyle.Height(32), mygostyle.Radius(16), mygostyle.Background(mygostyle.RGBA(128, 128, 128, 0.11)), mygostyle.Hover(mygostyle.Background(a.pal.hover))).Children(func() {
		ui.Icon(iconClose).Style(mygostyle.Width(16), mygostyle.Height(16), mygostyle.TextColor(a.pal.muted))
	})
	b.OnClick(close)
}

func (a *nativeApp) settingsCloseButton() {
	a.modalCloseButton(func() {
		a.settingsOpen.Set(false)
	})
}

func (a *nativeApp) settingsSearchField() {
	querySig := ui.NewSignal(a.settingsQuery)
	a.searchField("搜索设置", querySig, mygostyle.Width(300), mygostyle.Height(36))
	ui.Effect(func() {
		if v := querySig.Get(); v != a.settingsQuery {
			a.settingsQuery = v
			a.settingsSpotlight = ""
			a.scrollState("settings-content").ScrollTo(0, 0)
			a.invalidateSearch("搜索设置")
		}
	})
}

func (a *nativeApp) settingsSidebar() {
	sideBG := mygostyle.RGBA(20, 24, 32, 0.04)
	if a.dark {
		sideBG = mygostyle.RGBA(255, 255, 255, 0.04)
	}
	ui.Column().Style(mygostyle.Width(196), mygostyle.Height(mygostyle.Fill), mygostyle.NoShrink(true),
		mygostyle.Padding(17, 12), mygostyle.Background(sideBG),
		mygostyle.BorderColor(a.pal.line), mygostyle.BorderWidth(0, 1, 0, 0)).Children(func() {
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(3), mygostyle.Padding(3)).Children(func() {
			for _, tab := range settingsTabs {
				key := tab.key
				selected := a.settingsQuery == "" && a.settingsTab == key
				background := mygostyle.Transparent
				btnAttrs := []mygostyle.Attr{mygostyle.Width(mygostyle.Fill), mygostyle.Height(36), mygostyle.Padding(4, 10), mygostyle.Radius(8), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Start)}
				if selected {
					background = a.pal.accentSoft
				} else {
					btnAttrs = append(btnAttrs, mygostyle.Hover(mygostyle.Background(a.pal.surface), mygostyle.TextColor(a.pal.ink)))
				}
				btnAttrs = append(btnAttrs, mygostyle.Background(background))
				b := motionButton().Style(btnAttrs...).Label("设置分类 " + tab.label)
				b.Children(func() {
					attrs := []mygostyle.Attr{mygostyle.FontSize(13)}
					if selected {
						attrs = append(attrs, mygostyle.TextColor(a.pal.accent), mygostyle.FontWeight(mygostyle.Bold))
					} else {
						attrs = append(attrs, mygostyle.TextColor(a.pal.muted))
					}
					ui.Text(tab.label).Style(attrs...)
				})
				b.OnClick(func() {
					a.selectSettingsPage(key, "", "")
				})
			}
		})
	})
}

func (a *nativeApp) selectSettingsPage(page, group, spotlight string) {
	a.settingsTab = page
	a.settingsQuery = ""
	a.settingsSpotlight = spotlight
	a.settingsError = ""
	if group != "" {
		a.settingsReleaseTab = group
	}
	if page == settingsPageData && !a.settingsStatusReady && a.settingsOpen.Peek() {
		a.refreshSettingsStatus()
	}
	a.scrollState("settings-content").ScrollTo(0, 0)
	a.invalidate()
}

func (a *nativeApp) settingsPages() {
	query := strings.ToLower(strings.TrimSpace(a.settingsQuery))
	if query != "" {
		a.settingsSearchResults(query)
		return
	}
	spotlight := strings.ToLower(a.settingsSpotlight)
	if spotlight != "" {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
			ui.Text(a.settingsSpotlight).Style(mygostyle.FontSize(12), mygostyle.TextColor(a.pal.accent))
			ui.Box().Style(mygostyle.Grow(1))
			a.settingsAction("查看全部设置项", func() { a.selectSettingsPage(a.settingsTab, "", "") })
		})
	}
	switch a.settingsTab {
	case settingsPageData:
		a.settingsDataPage("数据与同步", spotlight)
	case settingsPagePets:
		a.settingsPageTitle("我的奇波")
		a.petOptionsCardsPage(spotlight, true)
		a.petOptionsDetailPage(spotlight, false)
		if a.settingsError != "" {
			ui.Text(a.settingsError).Style(mygostyle.FontSize(12), mygostyle.TextColor(a.pal.accent))
		}
	case settingsPageRelease:
		a.settingsRulesPage(spotlight)
	case settingsPageAppearance:
		if !a.settingsAppearancePage("外观", spotlight) {
			a.settingsPageTitle("外观")
		}
		a.settingsIconPage("程序图标", spotlight)
	case settingsPageAbout:
		a.settingsAboutPage("关于与更新", spotlight)
	case settingsPagePlugins:
		a.settingsPluginsPage()
	}
}

func settingsQueryHit(query string, texts ...string) bool {
	if query == "" {
		return false
	}
	for _, text := range texts {
		if strings.Contains(strings.ToLower(text), query) {
			return true
		}
	}
	return false
}

func (a *nativeApp) settingsPageTitle(title string) {
	ui.Text(title).Style(mygostyle.FontSize(21), mygostyle.FontWeight(mygostyle.Bold), mygostyle.Margin(0, 0, 14, 0))
}

func (a *nativeApp) settingsCard(content func()) {
	ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(0, 12, 0, 12), mygostyle.Background(a.pal.surface), mygostyle.BorderWidth(1), mygostyle.BorderColor(a.pal.line), mygostyle.Radius(14), mygostyle.Overflow(mygostyle.Clip)).Children(content)
}

func (a *nativeApp) settingsRow(first bool, content func()) {
	attrs := []mygostyle.Attr{mygostyle.Width(mygostyle.Fill), mygostyle.MinHeight(48), mygostyle.Padding(4, 2, 4, 2), mygostyle.Gap(10), mygostyle.Align(mygostyle.Center)}
	if !first {
		attrs = append(attrs, mygostyle.BorderWidth(1, 0, 0, 0), mygostyle.BorderColor(a.pal.line))
	}
	ui.Row().Style(attrs...).Children(content)
}

func (a *nativeApp) settingsLabel(label string) {
	ui.Text(label).Style(mygostyle.FontSize(13), mygostyle.MinWidth(0))
}

func (a *nativeApp) settingsValue(value string, accent bool) {
	attrs := []mygostyle.Attr{mygostyle.FontSize(13), mygostyle.SingleLine(true), mygostyle.Shrink(1)}
	if accent {
		attrs = append(attrs, mygostyle.TextColor(a.pal.accent))
	} else {
		attrs = append(attrs, mygostyle.TextColor(a.pal.muted))
	}
	ui.Text(value).Style(attrs...)
}

func (a *nativeApp) settingsAction(label string, action func()) {
	b := motionButton().Style(mygostyle.Height(30), mygostyle.Padding(4, 7), mygostyle.Radius(8), mygostyle.NoShrink(true), mygostyle.Background(mygostyle.Transparent), mygostyle.Hover(mygostyle.Background(a.pal.hover))).
		Children(func() {
			ui.Text(label).Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.accent))
		})
	if action != nil {
		b.OnClick(action)
	}
}

// settingsIconAction 是设置行里的纯图标按钮，尺寸和文字动作对齐。
func (a *nativeApp) settingsIconAction(icon *ui.SVG, label string, action func()) {
	b := motionButton().Style(mygostyle.Width(30), mygostyle.Height(30), mygostyle.Radius(8), mygostyle.NoShrink(true),
		mygostyle.Background(mygostyle.Transparent), mygostyle.Hover(mygostyle.Background(a.pal.hover)),
		mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center)).
		Children(func() {
			ui.Icon(icon).Style(mygostyle.Width(16), mygostyle.Height(16), mygostyle.TextColor(a.pal.accent))
		})
	b.Label(label)
	if action != nil {
		b.OnClick(action)
	}
}

func (a *nativeApp) settingsInlineRow(first bool, label, value string, accent bool, actionLabel string, action func()) {
	a.settingsRow(first, func() {
		a.settingsLabel(label)
		ui.Row().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(10), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.End)).Children(func() {
			a.settingsValue(value, accent)
			if actionLabel != "" {
				a.settingsAction(actionLabel, action)
			}
		})
	})
}

func (a *nativeApp) settingsDataPage(title, query string) bool {
	category := settingsQueryHit(query, title)
	show := func(texts ...string) bool {
		return query == "" || category || settingsQueryHit(query, texts...)
	}
	statusShown := show("连接状态", a.settingsStatusSummary(), a.settingsStatus.Message, "重新检测")
	target := a.settingsModTarget()
	azurShown := target != "" && show("AzurLua", target, "打开 mod 目录")
	path := a.settingsDataPath()
	fileShown := show("数据文件", path, "选择文件…")
	liveShown := show("实时同步")
	if !statusShown && !azurShown && !fileShown && !liveShown {
		return false
	}

	a.settingsPageTitle(title)
	a.settingsCard(func() {
		first := true
		if statusShown {
			stateAccent := a.settingsStatus.State == "ready"
			a.settingsRow(first, func() {
				a.settingsLabel("连接状态")
				ui.Row().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(10), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.End)).Children(func() {
					a.settingsValue(a.settingsStatusSummary(), stateAccent)
					a.settingsAction("重新检测", func() {
						a.refreshSettingsStatus()
						a.invalidate()
					})
				})
			})
			first = false
			if category || query == "" || settingsQueryHit(query, a.settingsStatus.Message) {
				message := a.settingsStatus.Message
				if message == "" {
					message = " "
				}
				ui.Text(message).Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.muted), mygostyle.Width(mygostyle.Fill), mygostyle.Margin(-4, 2, 4, 2))
			}
		}
		if azurShown {
			a.settingsInlineRow(first, "AzurLua", nativeMaskPath(target), false, "打开 mod 目录", func() {
				if err := (DataSourceService{}).OpenModFolder(); err != nil {
					a.settingsStatus.Message = err.Error()
					a.invalidate()
				}
			})
			first = false
		}
		if fileShown {
			a.settingsInlineRow(first, "数据文件", a.settingsPathLabel(path), false, "选择文件…", func() {
				go func() {
					chosen, err := (PetLibrary{}).Choose(context.Background())
					if a.win == nil {
						return
					}
					a.win.Update(func() {
						if err != nil {
							a.settingsError = err.Error()
							a.invalidate()
							return
						}
						if chosen != "" {
							a.reloadSettingsData()
							a.refreshSettingsStatus()
							a.invalidate()
						}
					})
				}()
			})
			first = false
		}
		if liveShown {
			a.settingsRow(first, func() {
				a.settingsLabel("实时同步")
				ui.Box().Style(mygostyle.Grow(1))
				a.optSwitchAction(a.petsState.live, func(value bool) {
					a.setPetsLive(value)
				})
			})
		}
	})
	if a.settingsError != "" {
		ui.Text(a.settingsError).Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.accent), mygostyle.Margin(8, 0, 0, 0))
	}
	if query == "" || category {
		ui.Text("启动时会自动检测 AzurLua 与 home.inventory 的导出文件。检测不到也可以离线使用图鉴、加工和收益估算；装好 mod 或导出后点「重新检测」。").
			Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.muted), mygostyle.Width(mygostyle.Fill), mygostyle.Margin(12, 0, 0, 0), mygostyle.LineHeight(1.7))
	}
	return true
}

func (a *nativeApp) settingsAppearancePage(title, query string) bool {
	category := settingsQueryHit(query, title)
	themeShown := query == "" || category || settingsQueryHit(query, "主题", "跟随系统", "浅色", "深色")
	artShown := query == "" || category || settingsQueryHit(query, "奇波图标风格", "高清风", "像素风")
	if !themeShown && !artShown {
		return false
	}
	a.settingsPageTitle(title)
	a.settingsCard(func() {
		first := true
		if themeShown {
			theme := a.settings.Theme
			if theme == "" {
				theme = "auto"
			}
			a.settingsRow(first, func() {
				a.settingsLabel("主题")
				ui.Box().Style(mygostyle.Grow(1))
				a.settingsSegmented([]string{"跟随系统", "浅色", "深色"}, []string{"auto", "light", "dark"}, &theme, a.setThemePreference)
			})
			first = false
		}
		if artShown {
			style := a.settings.PetArtStyle
			if style != "hd" {
				style = "pixel"
			}
			a.settingsRow(first, func() {
				a.settingsLabel("奇波图标风格")
				ui.Box().Style(mygostyle.Grow(1))
				a.settingsSegmented([]string{"高清风", "像素风"}, []string{"hd", "pixel"}, &style, func(v string) {
					a.settings.PetArtStyle = v
					_ = (SettingsService{}).Save(a.settings)
					a.invalidate()
				})
			})
		}
	})
	return true
}

// settingsSegmented 是按 main 的分段控件尺寸复刻的版本：整组由文字撑开，
// 内层 3px 轨道、30px 高，白色滑块只在选中项下面。
func (a *nativeApp) settingsSegmented(labels, values []string, selected *string, onChange func(string)) {
	group := "settings-seg:" + strings.Join(values, "|")
	trackBG, thumbBG := settingsSegColors(a.dark, a.pal)
	ui.Row().Style(mygostyle.Height(30), mygostyle.Padding(3), mygostyle.Radius(15), mygostyle.Gap(0), mygostyle.NoShrink(true), mygostyle.Background(trackBG)).Children(func() {
		for i, label := range labels {
			value := values[i]
			active := *selected == value
			segAttrs := []mygostyle.Attr{mygostyle.Height(24), mygostyle.Padding(4, 9), mygostyle.Radius(12), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center), mygostyle.Background(mygostyle.Transparent), mygostyle.Position(mygostyle.Relative)}
			if !active {
				segAttrs = append(segAttrs, mygostyle.Hover(mygostyle.Background(a.pal.surface)))
			}
			seg := motionButton().Style(segAttrs...)
			seg.Children(func() {
				if active {
					a.selectionPill(group, 12, thumbBG, settingsSegmentMotion, mygostyle.Shadow(mygostyle.BoxShadow{Y: 1, Blur: 4, Color: mygostyle.RGBA(0, 0, 0, 0.16)}))
				}
				attrs := []mygostyle.Attr{mygostyle.Position(mygostyle.Relative), mygostyle.ZIndex(1), mygostyle.FontSize(12)}
				if active {
					attrs = append(attrs, mygostyle.TextColor(a.pal.ink), mygostyle.FontWeight(mygostyle.Bold))
				} else {
					attrs = append(attrs, mygostyle.TextColor(a.pal.muted))
				}
				ui.Text(label).Style(attrs...)
			})
			seg.OnClick(func() {
				*selected = value
				if onChange != nil {
					onChange(value)
				}
				a.invalidate()
			})
		}
	})
}

func (a *nativeApp) setThemePreference(mode string) {
	a.settings.Theme = mode
	_ = (SettingsService{}).Save(a.settings)
	// SetSource 会等主循环处理外观切换；从渲染回调里同步调用会把这帧
	// 自己卡住，因此放进 goroutine，外观由框架随后触发重绘。
	go func() {
		switch mode {
		case "light":
			mygo.Theme.SetSource(mygo.ThemeLight)
		case "dark":
			mygo.Theme.SetSource(mygo.ThemeDark)
		default:
			mygo.Theme.SetSource(mygo.ThemeSystem)
		}
		if a.win != nil {
			a.win.Update(func() {
				a.refreshHUDTheme()
			})
		}
	}()
}

func (a *nativeApp) currentIconVariant() string {
	for _, variant := range iconVariants {
		if variant.value == a.settings.IconVariant {
			return variant.value
		}
	}
	return "500609"
}

var iconPixelGrid = ui.MustParseSVG([]byte(`<svg viewBox="0 0 16 16" fill="currentColor"><rect x="1.5" y="1.5" width="3.5" height="3.5" rx="0.5"/><rect x="6.25" y="1.5" width="3.5" height="3.5" rx="0.5"/><rect x="11" y="1.5" width="3.5" height="3.5" rx="0.5" opacity="0.45"/><rect x="1.5" y="6.25" width="3.5" height="3.5" rx="0.5"/><rect x="6.25" y="6.25" width="3.5" height="3.5" rx="0.5" opacity="0.45"/><rect x="11" y="6.25" width="3.5" height="3.5" rx="0.5"/><rect x="1.5" y="11" width="3.5" height="3.5" rx="0.5" opacity="0.45"/><rect x="6.25" y="11" width="3.5" height="3.5" rx="0.5"/><rect x="11" y="11" width="3.5" height="3.5" rx="0.5"/></svg>`))

func (a *nativeApp) iconPath(variant string) string {
	dir := "data/art/"
	if a.settings.IconPixel {
		dir = "data/art-pixel/"
	}
	for _, item := range iconVariants {
		if item.value == variant {
			return dir + variant + ".png"
		}
	}
	return dir + "500609.png"
}

func (a *nativeApp) iconBitmap(variant string, size int) *ui.Bitmap {
	path := a.iconPath(variant)
	if a.settings.IconPixel {
		return a.assets.pixelBitmap(path, size)
	}
	return a.assets.bitmap(path, size)
}

func (a *nativeApp) currentIconPath() string {
	return a.iconPath(a.currentIconVariant())
}

func (a *nativeApp) applySavedIcon() error {
	png, err := assets.ReadFile(a.currentIconPath())
	if err != nil {
		return err
	}
	if a.win != nil {
		return a.win.SetIcon(png)
	}
	return nil
}

func (a *nativeApp) showToast(message string) {
	a.showToastWithHint(message, "")
}

// showToastWithHint 的提示行只给彩蛋用；普通提示不该带"连点 5 次"这类说明。
func (a *nativeApp) showToastWithHint(message, hint string) {
	a.toastText = message
	a.toastHint = hint
	a.toastSeq++
	seq := a.toastSeq
	if a.toastIn != nil {
		a.toastIn.Jump(0)
		a.toastIn.Play([]ui.Keyframe{
			{At: 0, Value: 0},
			{At: 260 * time.Millisecond, Value: 1, Ease: ui.CubicBezier(.22, 1.18, .36, 1)},
		})
	}
	a.invalidate()
	if a.win == nil {
		return
	}
	time.AfterFunc(1850*time.Millisecond, func() {
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			if a.toastSeq != seq {
				return
			}
			if a.toastIn != nil {
				a.toastIn.Play([]ui.Keyframe{
					{At: 0, Value: a.toastIn.Get()},
					{At: 220 * time.Millisecond, Value: 0, Ease: ui.CubicBezier(.4, 0, 1, 1)},
				})
			} else {
				a.toastText = ""
				a.toastHint = ""
				a.invalidate()
			}
		})
	})
}

// toastOverlay 是 Apple macOS / iPadOS 风格的画面正中 HUD 浮卡：
// 展示刚切换好的小狐狸图标与提示文案，中心弹性弹出、停留后轻缩淡出，不阻塞点击。
func (a *nativeApp) toastOverlay() {
	if a.toastIn == nil {
		return
	}
	ui.DynamicOn(func() bool { return a.toastIn.Get() > 0.001 }, func(visible bool) {
		if !visible {
			return
		}
		ui.Overlay(func() {
			ui.Row().PassThrough(true).Style(
				mygostyle.Position(mygostyle.Absolute),
				mygostyle.Top(0), mygostyle.Bottom(0), mygostyle.Left(0), mygostyle.Right(0),
				mygostyle.Align(mygostyle.Center),
				mygostyle.Justify(mygostyle.Center),
				mygostyle.ZIndex(999),
			).Children(func() {
				ui.Column().Style(
					mygostyle.Width(232),
					mygostyle.Padding(24, 20, 20, 20),
					mygostyle.Gap(8),
					mygostyle.Align(mygostyle.Center),
					mygostyle.Radius(24),
					mygostyle.Background(a.pal.paper),
					mygostyle.BorderWidth(1),
					mygostyle.BorderColor(a.pal.accent.Mix(a.pal.line, 0.55)),
					mygostyle.Shadow(mygostyle.BoxShadow{Y: 16, Blur: 42, Color: mygostyle.RGBA(0, 0, 0, 0.22)}),
					mygostyle.Dynamic(func() mygostyle.Attr {
						p := a.toastIn.Get()
						out := 1 - p
						alpha := p
						if alpha < 0 {
							alpha = 0
						}
						if alpha > 1 {
							alpha = 1
						}
						return mygostyle.Of(
							mygostyle.Scale(1-0.16*out),
							mygostyle.Opacity(alpha),
						)
					}),
				).Children(func() {
					ui.Dynamic(func() {
						_ = a.rev.Get()
						ui.Box().Style(
							mygostyle.Width(84), mygostyle.Height(84),
							mygostyle.Radius(20),
							mygostyle.Background(a.pal.accentSoft),
							mygostyle.Align(mygostyle.Center),
							mygostyle.Justify(mygostyle.Center),
							mygostyle.Margin(0, 0, 6, 0),
						).Children(func() {
							if bmp := a.iconBitmap(a.currentIconVariant(), 144); bmp != nil {
								ui.Image(bmp).Fit(ui.Contain).Style(mygostyle.Width(72), mygostyle.Height(72))
							}
						})
						ui.Text(a.toastText).Style(mygostyle.FontSize(14.5), mygostyle.FontWeight(mygostyle.Bold), mygostyle.TextColor(a.pal.ink), mygostyle.NoWrap(true))
						if a.toastHint != "" {
							ui.Text(a.toastHint).Style(mygostyle.FontSize(11.5), mygostyle.TextColor(a.pal.muted), mygostyle.NoWrap(true))
						}
					})
				})
			})
		})
	})
}

func (a *nativeApp) settingsIconPage(title, query string) bool {
	if query != "" && !settingsQueryHit(query, title, "青华幼狐", "绮华灵狐", "梦华九尾", "应用图标") {
		return false
	}
	a.optH4(title)
	ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(12), mygostyle.Background(a.pal.surface), mygostyle.BorderWidth(1), mygostyle.BorderColor(a.pal.line), mygostyle.Radius(14), mygostyle.Overflow(mygostyle.Clip)).Children(func() {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(8)).Children(func() {
			for _, variant := range iconVariants {
				value := variant.value
				selected := a.currentIconVariant() == value
				tileAttrs := []mygostyle.Attr{mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Height(110), mygostyle.Padding(10, 5, 10, 5), mygostyle.Radius(14), mygostyle.BorderWidth(1)}
				if selected {
					tileAttrs = append(tileAttrs, mygostyle.Background(a.pal.accentSoft), mygostyle.BorderColor(a.pal.accent))
				} else {
					tileAttrs = append(tileAttrs, mygostyle.Background(a.pal.paper), mygostyle.BorderColor(a.pal.line), mygostyle.Hover(mygostyle.Background(a.pal.hover), mygostyle.BorderColor(a.pal.muted)))
				}
				tile := motionButton().Style(tileAttrs...)
				tile.Children(func() {
					ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(90), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Start)).Children(func() {
						if bmp := a.iconBitmap(value, 128); bmp != nil {
							ui.Image(bmp).Fit(ui.Contain).Style(mygostyle.Width(64), mygostyle.Height(64))
						} else {
							ui.Box().Style(mygostyle.Width(64), mygostyle.Height(64))
						}
						ui.Text(variant.label).Style(mygostyle.FontSize(12), mygostyle.TextColor(a.pal.ink), mygostyle.Margin(5, 0, 0, 0))
					})
				})
				tile.OnClick(func() {
					next := a.settings
					next.IconVariant = value
					toastMsg := ""
					if value == "500609" {
						now := time.Now()
						if !a.iconEggLastAt.IsZero() && now.Sub(a.iconEggLastAt) <= 800*time.Millisecond {
							a.iconEggCount++
						} else {
							a.iconEggCount = 1
						}
						a.iconEggLastAt = now
						if a.iconEggCount >= 5 {
							a.iconEggCount = 0
							next.IconPixel = !next.IconPixel
							if next.IconPixel {
								toastMsg = "您已启用像素小狐狸"
							} else {
								toastMsg = "您已启用高清小狐狸"
							}
						}
					} else {
						a.iconEggCount = 0
					}
					if err := (SettingsService{}).Save(next); err != nil {
						a.settingsError = "保存失败：" + err.Error()
						a.invalidate()
						return
					}
					a.settings = next
					a.settingsError = ""
					if err := a.applySavedIcon(); err != nil {
						a.settingsError = "应用图标失败：" + err.Error()
					}
					if toastMsg != "" {
						hint := "再次连点 5 次可切回高清"
						if next.IconPixel {
							hint = "再次连点 5 次可切回像素风"
						}
						a.showToastWithHint(toastMsg, hint)
						return
					}
					a.invalidate()
				})
			}
		})
		if a.settingsError != "" {
			ui.Text(a.settingsError).Style(mygostyle.FontSize(12), mygostyle.TextColor(a.pal.accent), mygostyle.Margin(8, 0, 0, 0))
		}
	})
	return true
}

func (a *nativeApp) settingsAboutPage(title, query string) bool {
	category := settingsQueryHit(query, title)
	versionTitle := settingsQueryHit(query, "版本与更新")
	gameVersion := "未读取"
	if a.homestead != nil && a.homestead.Version != "" {
		gameVersion = "蓝色星原：旅谣 · " + a.homestead.Version
	} else if a.catalog != nil && a.catalog.Version != "" {
		gameVersion = "蓝色星原：旅谣 · " + a.catalog.Version
	}
	currentShown := query == "" || category || versionTitle || settingsQueryHit(query, "当前版本", a.build.Display)
	gameShown := query == "" || category || versionTitle || settingsQueryHit(query, "游戏版本", "蓝色星原", gameVersion)
	updateShown := query == "" || category || versionTitle || settingsQueryHit(query, "软件更新", "检查更新")
	ghShown := query == "" || category || versionTitle || settingsQueryHit(query, "GitHub Releases", "打开 ↗")
	versionShown := currentShown || gameShown || updateShown || ghShown

	sourceTitle := settingsQueryHit(query, "数据与素材来源")
	sourceAll := query == "" || category || sourceTitle
	starShown := sourceAll || settingsQueryHit(query, "星原档案室", "奇波图鉴", "插画与行情")
	bwikiShown := sourceAll || settingsQueryHit(query, "BWiki", "进化路线", "弗利斯点位")
	sourceShown := starShown || bwikiShown

	stackTitle := settingsQueryHit(query, "技术栈")
	stackShown := query == "" || category || stackTitle || settingsQueryHit(query, "MyGo", "Windows 桌面框架")
	if !versionShown && !sourceShown && !stackShown {
		return false
	}
	a.settingsPageTitle(title)

	if versionShown {
		a.settingsSubheading("版本与更新")
		a.settingsCard(func() {
			first := true
			if currentShown {
				a.settingsInlineRow(first, "当前版本", "小玉工具箱 "+a.build.Display, false, "", nil)
				first = false
			}
			if gameShown {
				a.settingsInlineRow(first, "游戏版本", gameVersion, false, "", nil)
				first = false
			}
			if updateShown {
				a.settingsUpdateRow(first)
				first = false
			}
			if ghShown {
				a.settingsLinkRow(first, "GitHub Releases", "https://github.com/kato-megumi-0923/KogyokuBox/releases/latest")
			}
		})
	}
	if sourceShown {
		a.settingsSubheading("数据与素材来源")
		a.settingsCard(func() {
			first := true
			if starShown {
				a.settingsLinkRow(first, "星原档案室 · 奇波图鉴、插画与行情", "https://promilia.wiki/pet")
				first = false
			}
			if bwikiShown {
				a.settingsLinkRow(first, "BWiki 蓝色星原 · 进化路线与弗利斯点位", "https://wiki.biligame.com/ap/")
			}
		})
		if query == "" || category || sourceTitle {
			ui.Text("图鉴、图标和地图数据已随程序本地打包；仅行情同步和外部详情链接会访问对应站点。").
				Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.muted), mygostyle.Width(mygostyle.Fill), mygostyle.Margin(0, 2, 0, 0), mygostyle.LineHeight(1.6))
		}
	}
	if stackShown {
		a.settingsSubheading("技术栈")
		a.settingsCard(func() {
			a.settingsLinkRow(true, "MyGo · Windows 桌面框架", "https://github.com/egoist/mygo")
		})
	}
	if a.settingsError != "" {
		ui.Text(a.settingsError).Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.accent), mygostyle.Margin(8, 0, 0, 0))
	}
	return true
}

func (a *nativeApp) settingsSubheading(text string) {
	ui.Text(text).Style(mygostyle.FontSize(13), mygostyle.FontWeight(mygostyle.Bold), mygostyle.TextColor(a.pal.muted), mygostyle.Margin(16, 0, 8, 0))
}

func (a *nativeApp) settingsLinkRow(first bool, label, url string) {
	a.settingsRow(first, func() {
		a.settingsLabel(label)
		ui.Box().Style(mygostyle.Grow(1))
		a.settingsAction("打开 ↗", func() {
			if err := (SettingsService{}).OpenExternal(url); err != nil {
				a.settingsError = err.Error()
				a.invalidate()
			}
		})
	})
}

func (a *nativeApp) settingsUpdateRow(first bool) {
	st := a.updateStatus
	actionLabel := "检查更新"
	switch st.State {
	case "downloading":
		actionLabel = "查看详情"
	case "ready":
		actionLabel = "查看更新"
	}

	attrs := []mygostyle.Attr{
		mygostyle.Width(mygostyle.Fill),
		mygostyle.Padding(12, 0),
		mygostyle.Gap(8),
	}
	if !first {
		attrs = append(attrs, mygostyle.BorderWidth(1, 0, 0, 0), mygostyle.BorderColor(a.pal.line))
	}
	ui.Column().Style(attrs...).Children(func() {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(12)).Children(func() {
			a.settingsLabel("软件更新")
			ui.Box().Style(mygostyle.Grow(1))
			a.settingsAction(actionLabel, func() {
				a.startUpdateCheck()
			})
		})

		switch st.State {
		case "checking":
			ui.Text("正在检查新版本…").Style(mygostyle.FontSize(12.5), mygostyle.TextColor(a.pal.muted), mygostyle.Width(mygostyle.Fill))
		case "downloading":
			pct := updateProgressPercent(st)
			title := "正在后台下载新版本…"
			if st.LatestLabel != "" {
				title = "正在后台下载 " + st.LatestLabel
			}
			right := fmt.Sprintf("%d%%", pct)
			if st.Total > 0 {
				right = fmt.Sprintf("%d%% · %s / %s", pct, formatUpdateMB(st.Downloaded), formatUpdateMB(st.Total))
			}
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
				ui.Text(title).Style(mygostyle.FontSize(12.5), mygostyle.TextColor(a.pal.muted), mygostyle.Grow(1), mygostyle.MaxLines(1))
				ui.Text(right).Style(mygostyle.FontSize(12), mygostyle.FontWeight(mygostyle.Bold), mygostyle.TextColor(a.pal.accent), mygostyle.NoWrap(true))
			})
			a.updateProgressBar(pct)
		case "ready":
			title := "新版本已下载完成，下次启动将自动更新"
			if st.LatestLabel != "" {
				title = fmt.Sprintf("新版本 %s 已就绪，下次启动将自动更新", st.LatestLabel)
			}
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Align(mygostyle.Center), mygostyle.Gap(8)).Children(func() {
				ui.Text(title).Style(mygostyle.FontSize(12.5), mygostyle.TextColor(a.pal.muted), mygostyle.Grow(1), mygostyle.MaxLines(1))
				ui.Text("100%").Style(mygostyle.FontSize(12), mygostyle.FontWeight(mygostyle.Bold), mygostyle.TextColor(a.pal.accent), mygostyle.NoWrap(true))
			})
			a.updateProgressBar(100)
		case "applied":
			ui.Text("新版本已就位，请关闭并重新打开程序。").Style(mygostyle.FontSize(12.5), mygostyle.TextColor(a.pal.muted), mygostyle.Width(mygostyle.Fill))
		}
	})
}

func (a *nativeApp) updateProgressBar(pct int) {
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	ui.Box().Label("update-progress-bar").Style(
		mygostyle.Width(mygostyle.Fill), mygostyle.Height(6),
		mygostyle.Background(a.pal.line), mygostyle.Radius(3), mygostyle.Overflow(mygostyle.Clip),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		if pct <= 0 {
			return
		}
		p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * float32(pct) / 100, H: r.H}, a.pal.accent, 3)
	})
}

func (a *nativeApp) settingsUpdateHint() string {
	// 设置页的提示比弹窗短，main 是单独一份文案。
	switch a.updateStatus.State {
	case "downloading":
		return "正在后台下载新版本…"
	case "ready":
		return "新版本已下载完成，下次启动将自动更新。"
	case "applied":
		return "新版本已就位，请关闭并重新打开程序。"
	}
	return ""
}

func updateProgressPercent(st UpdateStatus) int {
	if st.Total <= 0 {
		return 0
	}
	pct := int((st.Downloaded*100 + st.Total/2) / st.Total)
	if pct < 0 {
		return 0
	}
	if pct > 100 {
		return 100
	}
	return pct
}

func formatUpdateMB(bytes int64) string {
	return fmt.Sprintf("%.1f MB", float64(bytes)/(1024*1024))
}

// updateHintFor 是检查更新弹窗的状态句，文案照 main 的 renderUpdateStatus。
func (a *nativeApp) updateHintFor(st UpdateStatus) string {
	switch st.State {
	case "checking":
		return "正在检查 GitHub Releases…"
	case "downloading":
		if st.Total > 0 {
			return fmt.Sprintf("发现新版本，正在静默下载（%d%% · %s / %s）",
				updateProgressPercent(st), formatUpdateMB(st.Downloaded), formatUpdateMB(st.Total))
		}
		return "发现新版本，正在静默下载…"
	case "ready":
		return "新版本已下载完成，下次启动时将自动更新。"
	case "up_to_date":
		return "当前已是最新版本。"
	case "applied":
		return "新版本已替换就位，请手动关闭并重新打开小玉工具箱。"
	case "error":
		return "检查更新未完成。"
	}
	return "点击下方按钮检查新版本。"
}

func updateErrorFor(st UpdateStatus) string {
	switch st.State {
	case "ready", "applied":
		return st.Error
	case "error":
		if st.Error != "" {
			return st.Error
		}
		return "连接 GitHub 失败，请稍后重试。"
	}
	return ""
}

func updateRecheckDisabled(st UpdateStatus) bool {
	return st.State == "checking" || st.State == "downloading" || st.State == "applied"
}

func (a *nativeApp) startUpdateCheck() {
	a.settingsOpen.Set(false)
	a.updateOpen.Set(true)
	if a.updateStatus.State == "ready" || a.updateStatus.State == "applied" {
		a.updateHint = a.updateHintFor(a.updateStatus)
		a.invalidate()
		return
	}
	if a.updateChecking || a.updateStatus.State == "downloading" || a.updateStatus.State == "checking" {
		a.updateHint = a.updateHintFor(a.updateStatus)
		a.invalidate()
		a.pollUpdateProgress()
		return
	}
	a.updateChecking = true
	a.updateStatus.State = "checking"
	a.updateHint = "正在检查 GitHub Releases…"
	a.invalidate()
	a.runUpdateCheck()
}

// initStartupUpdateCheck 照 main 的启动节奏：立刻回显上次状态，2 秒后静默检查。
func (a *nativeApp) initStartupUpdateCheck() {
	go func() {
		status := (UpdateService{}).Status()
		if a.win != nil {
			a.win.Update(func() {
				a.updateStatus = status
				a.updateHint = a.updateHintFor(status)
				a.invalidate()
			})
		}
		if status.State == "downloading" || status.State == "checking" {
			a.pollUpdateProgress()
		}
	}()
	time.AfterFunc(2*time.Second, func() {
		status := (UpdateService{}).Check(false)
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			a.updateStatus = status
			a.updateHint = a.updateHintFor(status)
			a.invalidate()
		})
		if status.State == "downloading" || status.State == "checking" {
			a.pollUpdateProgress()
		}
	})
}

func (a *nativeApp) runUpdateCheck() {
	go func() {
		status := (UpdateService{}).Check(true)
		if a.win == nil {
			return
		}
		a.win.Update(func() {
			a.updateStatus = status
			a.updateHint = a.updateHintFor(status)
			if status.State != "downloading" && status.State != "checking" {
				a.updateChecking = false
			}
			a.invalidate()
		})
		if status.State == "downloading" || status.State == "checking" {
			a.pollUpdateProgress()
		}
	}()
}

func (a *nativeApp) pollUpdateProgress() {
	if a.updatePolling {
		return
	}
	a.updatePolling = true
	go func() {
		defer func() { a.updatePolling = false }()
		ticker := time.NewTicker(400 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			status := (UpdateService{}).Status()
			if a.win == nil {
				return
			}
			done := status.State != "downloading" && status.State != "checking"
			a.win.Update(func() {
				a.updateStatus = status
				a.updateHint = a.updateHintFor(status)
				if done {
					a.updateChecking = false
				}
				a.invalidate()
			})
			if done {
				return
			}
		}
	}()
}

func (a *nativeApp) updateModal() {
	if !a.updateOpen.Get() {
		return
	}
	st := a.updateStatus
	statusText := a.updateHintFor(st)
	if a.updateHint != "" {
		statusText = a.updateHint
	}
	errorText := updateErrorFor(st)
	linkURL := st.ReleaseURL
	if linkURL == "" {
		linkURL = "https://github.com/kato-megumi-0923/KogyokuBox/releases/latest"
	}
	ui.DialogBase(a.updateOpen, func(backdrop, panel ui.Element) {
		a.styleGlassDialogBackdrop(backdrop)
		styleDialogPanelMotion(panel)
		panel.Style(mygostyle.Background(mygostyle.Transparent), mygostyle.Padding(0), mygostyle.BorderWidth(0)).Children(func() {
			shell := ui.Column().Style(mygostyle.Width(540), mygostyle.Padding(20))
			a.applyGlassDialogSurface(shell, 20).Label("update-panel").Children(func() {
				ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(32), mygostyle.Align(mygostyle.Center), mygostyle.Margin(0, 0, 12, 0)).Children(func() {
					ui.Text("检查更新").Style(mygostyle.FontSize(20), mygostyle.FontWeight(mygostyle.Bold))
					ui.Box().Style(mygostyle.Grow(1))
					a.modalCloseButton(func() {
						a.updateOpen.Set(false)
					})
				})

				// 正文照 main 的 .update-body：状态句、版本、进度、更新说明、错误各占一行。
				ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(8)).Children(func() {
					ui.Text(statusText).Style(mygostyle.FontSize(14), mygostyle.FontWeight(mygostyle.Bold), mygostyle.Width(mygostyle.Fill), mygostyle.LineHeight(1.45))
					current := st.CurrentDisplay
					if current == "" {
						current = a.build.Display
					}
					meta := ""
					if current != "" {
						meta = "当前：" + current
					}
					if st.LatestLabel != "" {
						if meta != "" {
							meta += " · 最新：" + st.LatestLabel
						} else {
							meta = "最新：" + st.LatestLabel
						}
					}
					if meta != "" {
						ui.Text(meta).Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.muted), mygostyle.Width(mygostyle.Fill))
					}
					if st.State == "downloading" {
						pct := updateProgressPercent(st)
						ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(6), mygostyle.Background(a.pal.line), mygostyle.Radius(3), mygostyle.Overflow(mygostyle.Clip)).Draw(func(p *ui.Painter, r ui.Rect) {
							if pct <= 0 {
								return
							}
							p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * float32(pct) / 100, H: r.H}, a.pal.accent, 3)
						})
					}
					if st.Notes != "" {
						ui.ScrollView().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MaxHeight(220), mygostyle.MinHeight(0), mygostyle.Margin(4, 0, 0, 0), mygostyle.Padding(10, 12), mygostyle.Background(a.pal.surface), mygostyle.BorderWidth(1), mygostyle.BorderColor(a.pal.line), mygostyle.Radius(10)).Children(func() {
							ui.Text(st.Notes).Style(mygostyle.FontSize(12.5), mygostyle.LineHeight(1.55), mygostyle.Width(mygostyle.Fill))
						})
					}
					if errorText != "" {
						ui.Text(errorText).Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.accent), mygostyle.Width(mygostyle.Fill), mygostyle.LineHeight(1.5), mygostyle.Margin(7, 0, 0, 0))
					}
				})

				ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Margin(16, 0, 0, 0), mygostyle.Padding(13, 0, 0, 0), mygostyle.BorderWidth(1, 0, 0, 0), mygostyle.BorderColor(a.pal.line), mygostyle.Align(mygostyle.Center), mygostyle.Gap(5)).Children(func() {
					link := motionButton().Style(mygostyle.Height(28), mygostyle.Padding(0), mygostyle.Background(mygostyle.Transparent), mygostyle.NoShrink(true), mygostyle.Radius(8)).Children(func() {
						ui.Text("发布页 ↗").Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.muted), mygostyle.Hover(mygostyle.TextColor(a.pal.ink), mygostyle.Underline(true)))
					})
					link.OnClick(func() {
						_ = (SettingsService{}).OpenExternal(linkURL)
					})
					ui.Box().Style(mygostyle.Grow(1))
					disabled := updateRecheckDisabled(st)
					a.updateQuietButton("重新检查", disabled, func() {
						if a.updateChecking {
							return
						}
						a.updateChecking = true
						a.updateStatus.State = "checking"
						a.updateHint = "正在检查 GitHub Releases…"
						a.invalidate()
						a.runUpdateCheck()
					})
					if st.State == "ready" {
						a.updatePrimaryButton("立即重启更新", func() {
							if a.updateChecking {
								return
							}
							a.updateChecking = true
							a.updateHint = "正在重启并应用更新…"
							a.invalidate()
							go func() {
								err := (UpdateService{}).ApplyNow(context.Background())
								if a.win != nil {
									a.win.Update(func() {
										a.updateChecking = false
										if err != nil {
											a.updateStatus.Error = err.Error()
											a.updateHint = a.updateHintFor(a.updateStatus)
											a.invalidate()
											return
										}
										a.updateStatus.State = "applied"
										a.updateHint = a.updateHintFor(a.updateStatus)
										a.invalidate()
									})
								}
							}()
						})
					}
				})
			})
		})
	})
}

// updateQuietButton 照 main 的 .quiet：透明底、灰字；不可用时只压淡，不接点击。
func (a *nativeApp) updateQuietButton(label string, disabled bool, action func()) {
	attrs := []mygostyle.Attr{
		mygostyle.Height(38), mygostyle.Padding(8, 11), mygostyle.Radius(8),
		mygostyle.Background(mygostyle.Transparent), mygostyle.NoShrink(true),
	}
	var b ui.Element
	if disabled {
		attrs = append(attrs, mygostyle.Opacity(0.35), mygostyle.Cursor(mygostyle.CursorDefault))
		b = ui.ButtonBase().Style(attrs...)
	} else {
		attrs = append(attrs, mygostyle.Hover(mygostyle.Background(a.pal.hover)))
		b = motionButton().Style(attrs...)
	}
	b.Children(func() {
		ui.Text(label).Style(mygostyle.FontSize(13.5), mygostyle.TextColor(a.pal.muted))
	})
	if !disabled && action != nil {
		b.OnClick(action)
	}
}

// updatePrimaryButton 照 main 的 .primary：强调色实底、白字。
func (a *nativeApp) updatePrimaryButton(label string, action func()) {
	b := motionButton().Style(mygostyle.Height(38), mygostyle.Padding(10, 15), mygostyle.Radius(8), mygostyle.Background(a.pal.accentFill), mygostyle.NoShrink(true), mygostyle.Hover(mygostyle.Background(primaryButtonHover))).Children(func() {
		ui.Text(label).Style(mygostyle.FontSize(13.5), mygostyle.FontWeight(mygostyle.Bold), mygostyle.TextColor(mygostyle.Hex("#ffffff")))
	})
	if action != nil {
		b.OnClick(action)
	}
}
