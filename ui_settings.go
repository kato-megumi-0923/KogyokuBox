package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/egoist/mygo"
	mygostyle "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	settingsPageData       = "data"
	settingsPageAppearance = "appearance"
	settingsPageIcon       = "icon"
	settingsPageAbout      = "about"
)

var settingsTabs = []struct {
	key   string
	label string
}{
	{settingsPageData, "数据导入"},
	{settingsPageAppearance, "外观"},
	{settingsPageIcon, "程序图标"},
	{settingsPageAbout, "关于"},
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
	a.settingsIconDraft = a.currentIconVariant()
	a.settingsError = ""
	a.refreshSettingsStatus()
	a.settingsOpen = true
}

// refreshSettingsStatus 与 main 的「重新检测」走同一个 Go 入口，检测完顺手
// 把新路径下的库存与奇波数据读进来，避免设置页显示已连接但页面还是旧数据。
func (a *nativeApp) refreshSettingsStatus() {
	status, err := (DataSourceService{}).Probe()
	if err != nil {
		status = emptyStatus("unreadable", "检测数据源失败："+err.Error())
	}
	a.settingsStatus = status
	a.settingsStatusReady = true
	if loaded, loadErr := (SettingsService{}).Load(); loadErr == nil {
		a.settings = loaded
	}
	if status.Path != "" && status.Path != a.petSourcePath {
		a.reloadSettingsData()
	}
}

// reloadSettingsData 在设置页换数据文件后只重读受影响的库存与奇波，
// 不碰主题、图鉴索引这些和路径无关的数据。
func (a *nativeApp) reloadSettingsData() {
	if loaded, err := (SettingsService{}).Load(); err == nil {
		a.settings = loaded
	}
	a.inventory, a.inventoryErr = loadNativeInventory(a.settings.InventoryJSON)
	if path, err := readPetConfig(); err == nil {
		a.petSourcePath = path
		a.pets, a.petsErr = loadNativePets(path)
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
	if !a.settingsOpen {
		return
	}
	// TODO(mygo 1.0): ui.Modal takes a signal in 1.0, not a pointer: keep a.settingsOpen in a *ui.Signal and pass it
	// TODO(mygo 1.0): ui.Modal is gone: use ui.Dialog(open, func(panel ui.Element) { … })
	ui.Modal(&a.settingsOpen, func() {
		// Modal 自带 20px 面板内边距；把内容卡片反向撑满这层内边距，
		// 外观上才会是一张 850×640 的设置卡片，而不是卡里再套一张卡。
		// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(mygostyle.Width(850), mygostyle.Height(640), mygostyle.Margin(-20, -20, -20, -20), mygostyle.Padding(18, 20, 14, 20), mygostyle.Background(a.pal.paper), mygostyle.BorderWidth(1), mygostyle.BorderColor(a.pal.line), mygostyle.Radius(20), mygostyle.Overflow(mygostyle.Clip)).Children(func() {
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(32), mygostyle.Align(mygostyle.Center), mygostyle.Margin(0, 0, 12, 0)).Children(func() {
				ui.Text("设置").Style(mygostyle.FontSize(20), mygostyle.FontWeight(mygostyle.Bold))
				ui.Box().Style(mygostyle.Grow(1))
				a.settingsCloseButton()
			})
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Grow(1), mygostyle.MinHeight(0), mygostyle.Align(mygostyle.Stretch)).Children(func() {
				a.settingsSidebar()
				ui.ScrollView().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.MinHeight(0), mygostyle.Padding(4, 6, 10, 20)).Children(func() {
					ui.Column().Style(mygostyle.Width(mygostyle.Fill)).Children(func() {
						a.settingsPages()
					})
				})
			})
		})
	})
}

func (a *nativeApp) settingsCloseButton() {
	b := ui.ButtonBase().Size(32, 32).Style(mygostyle.Radius(16), mygostyle.Background(mygostyle.RGBA(128, 128, 128, 0.11))).Children(func() {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Icon(iconClose).Size(16, 16).Style(mygostyle.TextColor(a.pal.muted))
	})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(a.pal.hover)
	}
	// TODO(mygo 1.0): this handler changes a.settingsOpen, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
	b.OnClick(func() {
		a.settingsOpen = false
	})
}

func (a *nativeApp) settingsSidebar() {
	// TODO(mygo 1.0): .BorderColor(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.BorderColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(mygostyle.Width(172), mygostyle.Height(mygostyle.Fill), mygostyle.NoShrink(true), mygostyle.Padding(3, 14, 3, 3), mygostyle.Gap(10), mygostyle.BorderColor(a.pal.line), mygostyle.BorderWidth(0, 1, 0, 0)).Children(func() {
		// TODO(mygo 1.0): ui.SearchField takes a signal in 1.0, not a pointer: keep a.settingsQuery in a *ui.Signal and pass it
		ui.SearchField(&a.settingsQuery).Placeholder("搜索设置").Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(34))
		ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(3), mygostyle.Padding(3)).Children(func() {
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, tab := range settingsTabs {
				key := tab.key
				selected := a.settingsQuery == "" && a.settingsTab == key
				b := ui.ButtonBase().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(36), mygostyle.Padding(4, 10), mygostyle.Radius(8), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Start))
				if selected {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					b.Background(a.pal.accentSoft)
				}
				b.Children(func() {
					text := ui.Text(tab.label).Style(mygostyle.FontSize(13))
					if selected {
						// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						text.TextColor(a.pal.accent).Bold()
					} else {
						// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
						text.TextColor(a.pal.muted)
					}
				})
				// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
				if b.Hovered() && !selected {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					b.Background(a.pal.surface)
				}
				// TODO(mygo 1.0): this handler changes a.settingsTab, a.settingsQuery, a.settingsError, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				b.OnClick(func() {
					a.settingsTab = key
					a.settingsQuery = ""
					a.settingsError = ""
				})
			}
		})
	})
}

// settingsPages 按 main 的搜索规则显示页面：没有搜索词时只显示当前分类；
// 有搜索词时把各分类中命中的行一起列出，空卡片和空页面隐藏。
func (a *nativeApp) settingsPages() {
	query := strings.ToLower(strings.TrimSpace(a.settingsQuery))
	anyPage := false
	// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	for _, tab := range settingsTabs {
		if query == "" && tab.key != a.settingsTab {
			continue
		}
		visible := false
		switch tab.key {
		case settingsPageData:
			visible = a.settingsDataPage(tab.label, query)
		case settingsPageAppearance:
			visible = a.settingsAppearancePage(tab.label, query)
		case settingsPageIcon:
			visible = a.settingsIconPage(tab.label, query)
		case settingsPageAbout:
			visible = a.settingsAboutPage(tab.label, query)
		}
		if visible {
			if anyPage {
				ui.Box().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(18))
			}
			anyPage = true
		}
	}
	if !anyPage {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text("没有匹配的设置").Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.muted), mygostyle.Margin(6, 0, 0, 0))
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
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(0, 12, 0, 12), mygostyle.Background(a.pal.surface), mygostyle.BorderWidth(1), mygostyle.BorderColor(a.pal.line), mygostyle.Radius(14), mygostyle.Overflow(mygostyle.Clip)).Children(content)
}

func (a *nativeApp) settingsRow(first bool, content func()) {
	row := ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.MinHeight(48), mygostyle.Padding(4, 2, 4, 2), mygostyle.Gap(10), mygostyle.Align(mygostyle.Center))
	if !first {
		// TODO(mygo 1.0): .BorderColor is an attribute now: put s.BorderColor(…) in the element's Style, given a signal or a function of the state
		// TODO(mygo 1.0): .BorderWidth is an attribute now: put s.BorderWidth(…) in the element's Style, given a signal or a function of the state
		row.BorderWidth(1, 0, 0, 0).BorderColor(a.pal.line)
	}
	row.Children(content)
}

func (a *nativeApp) settingsLabel(label string) {
	ui.Text(label).Style(mygostyle.FontSize(13), mygostyle.MinWidth(0))
}

func (a *nativeApp) settingsValue(value string, accent bool) {
	text := ui.Text(value).Style(mygostyle.FontSize(13), mygostyle.SingleLine(true), mygostyle.Shrink(1))
	if accent {
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		text.TextColor(a.pal.accent)
	} else {
		// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
		text.TextColor(a.pal.muted)
	}
}

func (a *nativeApp) settingsAction(label string, action func()) {
	b := ui.ButtonBase().Style(mygostyle.Height(30), mygostyle.Padding(4, 7), mygostyle.Radius(8), mygostyle.NoShrink(true), mygostyle.Background(mygostyle.Transparent)).
		Children(func() {
			// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(label).Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.accent))
		})
	// TODO(mygo 1.0): Hovered() is gone: style the hover with s.Hover(…), or follow it with .OnHover(func(in bool) { … })
	if b.Hovered() {
		// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
		b.Background(a.pal.hover)
	}
	// TODO(mygo 1.0): Clicked() is gone: run the code in .OnClick(func() { … })
	if b.Clicked() && action != nil {
		action()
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
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if statusShown {
			stateAccent := a.settingsStatus.State == "ready"
			a.settingsRow(first, func() {
				a.settingsLabel("连接状态")
				ui.Row().Style(mygostyle.Grow(1), mygostyle.MinWidth(0), mygostyle.Gap(10), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.End)).Children(func() {
					a.settingsValue(a.settingsStatusSummary(), stateAccent)
					a.settingsAction("重新检测", func() {
						a.refreshSettingsStatus()
					})
				})
			})
			first = false
			if category || query == "" || settingsQueryHit(query, a.settingsStatus.Message) {
				message := a.settingsStatus.Message
				if message == "" {
					message = " "
				}
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(message).Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.muted), mygostyle.Width(mygostyle.Fill), mygostyle.Margin(-4, 2, 4, 2))
			}
		}
		if azurShown {
			a.settingsInlineRow(first, "AzurLua", nativeMaskPath(target), false, "打开 mod 目录", func() {
				if err := (DataSourceService{}).OpenModFolder(); err != nil {
					a.settingsStatus.Message = err.Error()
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
							return
						}
						if chosen != "" {
							a.reloadSettingsData()
							a.refreshSettingsStatus()
						}
					})
				}()
			})
			first = false
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if liveShown {
			a.settingsRow(first, func() {
				a.settingsLabel("实时同步")
				ui.Box().Style(mygostyle.Grow(1))
				on := a.petsState.live
				a.optSwitch(&on)
				if on != a.petsState.live {
					a.setPetsLive(on)
				}
			})
		}
	})
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.settingsError != "" {
		// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(a.settingsError).Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.accent), mygostyle.Margin(8, 0, 0, 0))
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if query == "" || category {
		// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if themeShown {
			theme := a.settings.Theme
			if theme == "" {
				theme = "auto"
			}
			a.settingsRow(first, func() {
				a.settingsLabel("主题")
				ui.Box().Style(mygostyle.Grow(1))
				before := theme
				a.settingsSegmented([]string{"跟随系统", "浅色", "深色"}, []string{"auto", "light", "dark"}, &theme)
				if theme != before {
					a.setThemePreference(theme)
				}
			})
			first = false
		}
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if artShown {
			style := a.settings.PetArtStyle
			if style != "hd" {
				style = "pixel"
			}
			a.settingsRow(first, func() {
				a.settingsLabel("奇波图标风格")
				ui.Box().Style(mygostyle.Grow(1))
				before := style
				a.settingsSegmented([]string{"高清风", "像素风"}, []string{"hd", "pixel"}, &style)
				if style != before {
					a.settings.PetArtStyle = style
					_ = (SettingsService{}).Save(a.settings)
				}
			})
		}
	})
	return true
}

// settingsSegmented 是按 main 的分段控件尺寸复刻的版本：整组由文字撑开，
// 内层 3px 轨道、30px 高，白色滑块只在选中项下面。
func (a *nativeApp) settingsSegmented(labels, values []string, selected *string) {
	ui.Row().Style(mygostyle.Height(30), mygostyle.Padding(3), mygostyle.Radius(15), mygostyle.Gap(0), mygostyle.NoShrink(true), mygostyle.Background(mygostyle.RGBA(0, 0, 0, 0.055))).Children(func() {
		for i, label := range labels {
			value := values[i]
			active := *selected == value
			seg := ui.ButtonBase().Style(mygostyle.Height(24), mygostyle.Padding(4, 9), mygostyle.Radius(12), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Center))
			if active {
				// TODO(mygo 1.0): .Shadow is an attribute now: put s.Shadow(…) in the element's Style, given a signal or a function of the state
				// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
				seg.Background(a.pal.paper).Shadow(0, 1, 4, 0, mygostyle.RGBA(0, 0, 0, 0.16))
			}
			seg.Children(func() {
				text := ui.Text(label).Style(mygostyle.FontSize(12))
				if active {
					// TODO(mygo 1.0): .Bold is an attribute now: put s.Bold(…) in the element's Style, given a signal or a function of the state
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					text.TextColor(a.pal.ink).Bold()
				} else {
					// TODO(mygo 1.0): .TextColor is an attribute now: put s.TextColor(…) in the element's Style, given a signal or a function of the state
					text.TextColor(a.pal.muted)
				}
			})
			// TODO(mygo 1.0): this handler changes *selected, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
			seg.OnClick(func() {
				*selected = value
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
			a.win.Update(func() {})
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

func (a *nativeApp) iconPath(variant string) string {
	if variant == "brand" {
		return "web/icons/brand.png"
	}
	for _, item := range iconVariants {
		if item.value == variant && variant != "brand" {
			return "web/data/art/" + variant + ".png"
		}
	}
	return "web/data/art/500609.png"
}

func (a *nativeApp) currentIconPath() string {
	return a.iconPath(a.currentIconVariant())
}

func (a *nativeApp) applySavedIcon() error {
	png, err := frontend.ReadFile(a.currentIconPath())
	if err != nil {
		return err
	}
	if a.win != nil {
		return a.win.SetIcon(png)
	}
	return nil
}

func (a *nativeApp) settingsIconPage(title, query string) bool {
	if query != "" && !settingsQueryHit(query, title, "青华幼狐", "绮华灵狐", "梦华九尾", "应用图标") {
		return false
	}
	a.settingsPageTitle(title)
	// TODO(mygo 1.0): .Background(a.pal.surface) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Padding(12), mygostyle.Background(a.pal.surface), mygostyle.BorderWidth(1), mygostyle.BorderColor(a.pal.line), mygostyle.Radius(14), mygostyle.Overflow(mygostyle.Clip)).Children(func() {
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Gap(8)).Children(func() {
			tileW := (float32(589) - float32(len(iconVariants)-1)*8) / float32(len(iconVariants))
			// TODO(mygo 1.0): this loop runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			for _, variant := range iconVariants {
				value := variant.value
				selected := a.settingsIconDraft == value
				// TODO(mygo 1.0): .Width(tileW) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Width(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				tile := ui.ButtonBase().Style(mygostyle.Width(tileW), mygostyle.Height(110), mygostyle.NoShrink(true), mygostyle.Padding(10, 5, 10, 5), mygostyle.Radius(14))
				if selected {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					tile.Background(a.pal.accentSoft)
				} else {
					// TODO(mygo 1.0): .Background is an attribute now: put s.Background(…) in the element's Style, given a signal or a function of the state
					tile.Background(a.pal.paper)
				}
				tile.Children(func() {
					ui.Column().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(90), mygostyle.Align(mygostyle.Center), mygostyle.Justify(mygostyle.Start)).Children(func() {
						if bmp := a.assets.bitmap(a.iconPath(value), 128); bmp != nil {
							ui.Image(bmp).Fit(ui.Contain).Size(64, 64)
						} else {
							ui.Box().Size(64, 64)
						}
						// TODO(mygo 1.0): .TextColor(a.pal.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
						ui.Text(variant.label).Style(mygostyle.FontSize(12), mygostyle.TextColor(a.pal.ink), mygostyle.Margin(5, 0, 0, 0))
					})
				})
				// TODO(mygo 1.0): this handler changes a.settingsIconDraft, a.settingsError, which the view now reads once: keep it in a signal (ui.NewSignal) and give the elements showing it the signal or a function
				tile.OnClick(func() {
					a.settingsIconDraft = value
					a.settingsError = ""
				})
			}
		})
		// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
		if a.settingsError != "" {
			// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(a.settingsError).Style(mygostyle.FontSize(12), mygostyle.TextColor(a.pal.accent), mygostyle.Margin(8, 0, 0, 0))
		}
		ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Justify(mygostyle.End), mygostyle.Margin(8, 0, 0, 0)).Children(func() {
			a.settingsAction("应用图标", func() {
				variant := a.settingsIconDraft
				if variant == "" {
					variant = a.currentIconVariant()
				}
				a.settings.IconVariant = variant
				if err := (SettingsService{}).Save(a.settings); err != nil {
					a.settingsError = err.Error()
					return
				}
				go func() {
					err := a.applySavedIcon()
					if a.win == nil {
						return
					}
					a.win.Update(func() {
						if err != nil {
							a.settingsError = err.Error()
							return
						}
						a.settingsOpen = false
					})
				}()
			})
		})
	})
	return true
}

func (a *nativeApp) settingsAboutPage(title, query string) bool {
	category := settingsQueryHit(query, title)
	versionTitle := settingsQueryHit(query, "版本与更新")
	gameVersion := "未读取"
	if a.homestead != nil && a.homestead.Version != "" {
		gameVersion = "蓝色星原：旅谣 · " + a.homestead.Version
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

	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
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
				a.settingsInlineRow(first, "软件更新", "", false, "检查更新", func() {
					a.startUpdateCheck()
				})
				first = false
			}
			if ghShown {
				a.settingsLinkRow(first, "GitHub Releases", "https://github.com/kato-megumi-0923/KogyokuBox/releases/latest")
			}
			if hint := a.settingsUpdateHint(); hint != "" && (query == "" || category || versionTitle) {
				// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(hint).Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.muted), mygostyle.Width(mygostyle.Fill), mygostyle.Margin(0, 2, 8, 2))
			}
		})
	}
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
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
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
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
	// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
	if a.settingsError != "" {
		// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Text(a.settingsError).Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.accent), mygostyle.Margin(8, 0, 0, 0))
	}
	return true
}

func (a *nativeApp) settingsSubheading(text string) {
	// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
	ui.Text(text).Style(mygostyle.FontSize(13), mygostyle.FontWeight(mygostyle.Bold), mygostyle.TextColor(a.pal.muted), mygostyle.Margin(16, 0, 8, 0))
}

func (a *nativeApp) settingsLinkRow(first bool, label, url string) {
	a.settingsRow(first, func() {
		a.settingsLabel(label)
		ui.Box().Style(mygostyle.Grow(1))
		a.settingsAction("打开 ↗", func() {
			if err := (SettingsService{}).OpenExternal(url); err != nil {
				a.settingsError = err.Error()
			}
		})
	})
}

func (a *nativeApp) settingsUpdateHint() string {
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

func (a *nativeApp) startUpdateCheck() {
	a.settingsOpen = false
	a.updateOpen = true
	a.updateHint = "正在检查 GitHub Releases…"
	if a.updateChecking {
		return
	}
	a.updateChecking = true
	go func() {
		status := (UpdateService{}).Check(true)
		if a.win != nil {
			a.win.Update(func() {
				a.updateStatus = status
				a.updateChecking = false
			})
		}
	}()
}

func (a *nativeApp) updateModal() {
	if !a.updateOpen {
		return
	}
	// TODO(mygo 1.0): ui.Modal takes a signal in 1.0, not a pointer: keep a.updateOpen in a *ui.Signal and pass it
	// TODO(mygo 1.0): ui.Modal is gone: use ui.Dialog(open, func(panel ui.Element) { … })
	ui.Modal(&a.updateOpen, func() {
		// TODO(mygo 1.0): .Background(a.pal.paper) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Background(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		// TODO(mygo 1.0): .Border(a.pal.line) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.Border(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
		ui.Column().Style(mygostyle.Width(540), mygostyle.Margin(-20, -20, -20, -20), mygostyle.Padding(20), mygostyle.Background(a.pal.paper), mygostyle.BorderWidth(1), mygostyle.BorderColor(a.pal.line), mygostyle.Radius(20), mygostyle.Overflow(mygostyle.Clip)).Children(func() {
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Height(32), mygostyle.Align(mygostyle.Center), mygostyle.Margin(0, 0, 12, 0)).Children(func() {
				ui.Text("检查更新").Style(mygostyle.FontSize(20), mygostyle.FontWeight(mygostyle.Bold))
				ui.Box().Style(mygostyle.Grow(1))
				a.settingsCloseButton()
			})
			hint := a.updateHint
			if hint == "" {
				hint = "点击下方按钮检查新版本。"
			}
			// TODO(mygo 1.0): .TextColor(a.pal.ink) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(hint).Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.ink), mygostyle.Width(mygostyle.Fill), mygostyle.LineHeight(1.6))
			meta := "当前：" + a.build.Display
			if a.updateStatus.LatestLabel != "" {
				meta += " · 最新：" + a.updateStatus.LatestLabel
			}
			// TODO(mygo 1.0): .TextColor(a.pal.muted) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
			ui.Text(meta).Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.muted), mygostyle.Width(mygostyle.Fill), mygostyle.Margin(4, 0, 0, 0))
			// TODO(mygo 1.0): this if runs once, as the view is made: if it depends on state, use ui.Show, ui.For or ui.Dynamic
			if a.updateStatus.Error != "" {
				// TODO(mygo 1.0): .TextColor(a.pal.accent) became an attribute of a style made once, as the view runs once: if it changes, give the attribute a signal or a function reading signals, s.TextColor(func() … {…}), or the style s.Dynamic(func() s.Attr {…})
				ui.Text(a.updateStatus.Error).Style(mygostyle.FontSize(13), mygostyle.TextColor(a.pal.accent), mygostyle.Width(mygostyle.Fill), mygostyle.Margin(8, 0, 0, 0))
			}
			ui.Row().Style(mygostyle.Width(mygostyle.Fill), mygostyle.Margin(16, 0, 0, 0), mygostyle.Align(mygostyle.Center)).Children(func() {
				a.settingsAction("发布页 ↗", func() {
					_ = (SettingsService{}).OpenExternal("https://github.com/kato-megumi-0923/KogyokuBox/releases/latest")
				})
				ui.Box().Style(mygostyle.Grow(1))
				a.settingsAction("重新检查", func() {
					if a.updateChecking {
						return
					}
					a.updateChecking = true
					a.updateHint = "正在检查 GitHub Releases…"
					go func() {
						status := (UpdateService{}).Check(true)
						if a.win != nil {
							a.win.Update(func() {
								a.updateStatus = status
								a.updateChecking = false
							})
						}
					}()
				})
				if a.updateStatus.State == "ready" {
					a.settingsAction("立即重启更新", func() {
						if a.updateChecking {
							return
						}
						a.updateChecking = true
						a.updateHint = "正在重启并应用更新…"
						go func() {
							err := (UpdateService{}).ApplyNow(context.Background())
							if a.win != nil {
								a.win.Update(func() {
									a.updateChecking = false
									if err != nil {
										a.updateHint = err.Error()
										return
									}
									a.updateStatus.State = "applied"
									a.updateHint = "新版本已替换就位，请手动关闭并重新打开小玉工具箱。"
								})
							}
						}()
					})
				}
			})
		})
	})
}
