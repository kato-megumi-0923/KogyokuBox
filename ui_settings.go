package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/egoist/mygo"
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

func (a *nativeApp) settingsModal(c *ui.Context) {
	if !a.settingsOpen {
		return
	}
	ui.Modal(c, &a.settingsOpen, func() {
		// Modal 自带 20px 面板内边距；把内容卡片反向撑满这层内边距，
		// 外观上才会是一张 850×640 的设置卡片，而不是卡里再套一张卡。
		ui.Column(c).Width(850).Height(640).Margin(-20, -20, -20, -20).Padding(18, 20, 14, 20).
			Background(a.pal.paper).Border(1, a.pal.line).Radius(20).Clip().Children(func() {
			ui.Row(c).FillWidth().Height(32).AlignItems(ui.Center).Margin(0, 0, 12, 0).Children(func() {
				ui.Text(c, "设置").FontSize(20).Bold()
				ui.Box(c).Grow(1)
				a.settingsCloseButton(c)
			})
			ui.Row(c).FillWidth().Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
				a.settingsSidebar(c)
				ui.Scroll(c).Grow(1).MinWidth(0).MinHeight(0).Padding(4, 6, 10, 20).Children(func() {
					ui.Column(c).FillWidth().Children(func() {
						a.settingsPages(c)
					})
				})
			})
		})
	})
}

func (a *nativeApp) settingsCloseButton(c *ui.Context) {
	b := ui.ButtonBase(c).Size(32, 32).Radius(16).Background(ui.RGBA(128, 128, 128, 0.11)).Children(func() {
		ui.Icon(c, iconClose).Size(16, 16).TextColor(a.pal.muted)
	})
	if b.Hovered() {
		b.Background(a.pal.hover)
	}
	if b.Clicked() {
		a.settingsOpen = false
	}
}

func (a *nativeApp) settingsSidebar(c *ui.Context) {
	ui.Column(c).Width(172).FillHeight().Shrink(0).Padding(3, 14, 3, 3).Gap(10).
		BorderWidth(0, 1, 0, 0).BorderColor(a.pal.line).Children(func() {
		ui.SearchField(c, &a.settingsQuery).FillWidth().Height(34).Placeholder("搜索设置")
		ui.Column(c).FillWidth().Gap(3).Padding(3).Children(func() {
			for _, tab := range settingsTabs {
				key := tab.key
				selected := a.settingsQuery == "" && a.settingsTab == key
				b := ui.ButtonBase(c).FillWidth().Height(36).Padding(4, 10).Radius(8).
					AlignItems(ui.Center).Justify(ui.Start)
				if selected {
					b.Background(a.pal.accentSoft)
				}
				b.Children(func() {
					text := ui.Text(c, tab.label).FontSize(13)
					if selected {
						text.TextColor(a.pal.accent).Bold()
					} else {
						text.TextColor(a.pal.muted)
					}
				})
				if b.Hovered() && !selected {
					b.Background(a.pal.surface)
				}
				if b.Clicked() {
					a.settingsTab = key
					a.settingsQuery = ""
					a.settingsError = ""
				}
			}
		})
	})
}

// settingsPages 按 main 的搜索规则显示页面：没有搜索词时只显示当前分类；
// 有搜索词时把各分类中命中的行一起列出，空卡片和空页面隐藏。
func (a *nativeApp) settingsPages(c *ui.Context) {
	query := strings.ToLower(strings.TrimSpace(a.settingsQuery))
	anyPage := false
	for _, tab := range settingsTabs {
		if query == "" && tab.key != a.settingsTab {
			continue
		}
		visible := false
		switch tab.key {
		case settingsPageData:
			visible = a.settingsDataPage(c, tab.label, query)
		case settingsPageAppearance:
			visible = a.settingsAppearancePage(c, tab.label, query)
		case settingsPageIcon:
			visible = a.settingsIconPage(c, tab.label, query)
		case settingsPageAbout:
			visible = a.settingsAboutPage(c, tab.label, query)
		}
		if visible {
			if anyPage {
				ui.Box(c).FillWidth().Height(18)
			}
			anyPage = true
		}
	}
	if !anyPage {
		ui.Text(c, "没有匹配的设置").FontSize(13).TextColor(a.pal.muted).Margin(6, 0, 0, 0)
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

func (a *nativeApp) settingsPageTitle(c *ui.Context, title string) {
	ui.Text(c, title).FontSize(21).Bold().Margin(0, 0, 14, 0)
}

func (a *nativeApp) settingsCard(c *ui.Context, content func()) {
	ui.Column(c).FillWidth().Padding(0, 12, 0, 12).Background(a.pal.surface).
		Border(1, a.pal.line).Radius(14).Clip().Children(content)
}

func (a *nativeApp) settingsRow(c *ui.Context, first bool, content func()) {
	row := ui.Row(c).FillWidth().MinHeight(48).Padding(4, 2, 4, 2).Gap(10).AlignItems(ui.Center)
	if !first {
		row.BorderWidth(1, 0, 0, 0).BorderColor(a.pal.line)
	}
	row.Children(content)
}

func (a *nativeApp) settingsLabel(c *ui.Context, label string) {
	ui.Text(c, label).FontSize(13).MinWidth(0)
}

func (a *nativeApp) settingsValue(c *ui.Context, value string, accent bool) {
	text := ui.Text(c, value).FontSize(13).SingleLine().Shrink(1)
	if accent {
		text.TextColor(a.pal.accent)
	} else {
		text.TextColor(a.pal.muted)
	}
}

func (a *nativeApp) settingsAction(c *ui.Context, label string, action func()) {
	b := ui.ButtonBase(c).Height(30).Padding(4, 7).Radius(8).Shrink(0).Background(ui.Transparent).
		Children(func() {
			ui.Text(c, label).FontSize(13).TextColor(a.pal.accent)
		})
	if b.Hovered() {
		b.Background(a.pal.hover)
	}
	if b.Clicked() && action != nil {
		action()
	}
}

func (a *nativeApp) settingsInlineRow(c *ui.Context, first bool, label, value string, accent bool, actionLabel string, action func()) {
	a.settingsRow(c, first, func() {
		a.settingsLabel(c, label)
		ui.Row(c).Grow(1).MinWidth(0).Gap(10).AlignItems(ui.Center).Justify(ui.End).Children(func() {
			a.settingsValue(c, value, accent)
			if actionLabel != "" {
				a.settingsAction(c, actionLabel, action)
			}
		})
	})
}

func (a *nativeApp) settingsDataPage(c *ui.Context, title, query string) bool {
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

	a.settingsPageTitle(c, title)
	a.settingsCard(c, func() {
		first := true
		if statusShown {
			stateAccent := a.settingsStatus.State == "ready"
			a.settingsRow(c, first, func() {
				a.settingsLabel(c, "连接状态")
				ui.Row(c).Grow(1).MinWidth(0).Gap(10).AlignItems(ui.Center).Justify(ui.End).Children(func() {
					a.settingsValue(c, a.settingsStatusSummary(), stateAccent)
					a.settingsAction(c, "重新检测", func() {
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
				ui.Text(c, message).FontSize(13).TextColor(a.pal.muted).
					FillWidth().Margin(-4, 2, 4, 2)
			}
		}
		if azurShown {
			a.settingsInlineRow(c, first, "AzurLua", nativeMaskPath(target), false, "打开 mod 目录", func() {
				if err := (DataSourceService{}).OpenModFolder(); err != nil {
					a.settingsStatus.Message = err.Error()
				}
			})
			first = false
		}
		if fileShown {
			a.settingsInlineRow(c, first, "数据文件", a.settingsPathLabel(path), false, "选择文件…", func() {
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
		if liveShown {
			a.settingsRow(c, first, func() {
				a.settingsLabel(c, "实时同步")
				ui.Box(c).Grow(1)
				on := a.petsState.live
				a.optSwitch(c, &on)
				if on != a.petsState.live {
					a.setPetsLive(on)
				}
			})
		}
	})
	if a.settingsError != "" {
		ui.Text(c, a.settingsError).FontSize(13).TextColor(a.pal.accent).Margin(8, 0, 0, 0)
	}
	if query == "" || category {
		ui.Text(c, "启动时会自动检测 AzurLua 与 home.inventory 的导出文件。检测不到也可以离线使用图鉴、加工和收益估算；装好 mod 或导出后点「重新检测」。").
			FontSize(13).TextColor(a.pal.muted).FillWidth().Margin(12, 0, 0, 0).LineHeight(1.7)
	}
	return true
}

func (a *nativeApp) settingsAppearancePage(c *ui.Context, title, query string) bool {
	category := settingsQueryHit(query, title)
	themeShown := query == "" || category || settingsQueryHit(query, "主题", "跟随系统", "浅色", "深色")
	artShown := query == "" || category || settingsQueryHit(query, "奇波图标风格", "高清风", "像素风")
	if !themeShown && !artShown {
		return false
	}
	a.settingsPageTitle(c, title)
	a.settingsCard(c, func() {
		first := true
		if themeShown {
			theme := a.settings.Theme
			if theme == "" {
				theme = "auto"
			}
			a.settingsRow(c, first, func() {
				a.settingsLabel(c, "主题")
				ui.Box(c).Grow(1)
				before := theme
				a.settingsSegmented(c, []string{"跟随系统", "浅色", "深色"}, []string{"auto", "light", "dark"}, &theme)
				if theme != before {
					a.setThemePreference(theme)
				}
			})
			first = false
		}
		if artShown {
			style := a.settings.PetArtStyle
			if style != "hd" {
				style = "pixel"
			}
			a.settingsRow(c, first, func() {
				a.settingsLabel(c, "奇波图标风格")
				ui.Box(c).Grow(1)
				before := style
				a.settingsSegmented(c, []string{"高清风", "像素风"}, []string{"hd", "pixel"}, &style)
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
func (a *nativeApp) settingsSegmented(c *ui.Context, labels, values []string, selected *string) {
	ui.Row(c).Height(30).Padding(3).Radius(15).Gap(0).Shrink(0).
		Background(ui.RGBA(0, 0, 0, 0.055)).Children(func() {
		for i, label := range labels {
			value := values[i]
			active := *selected == value
			seg := ui.ButtonBase(c).Height(24).Padding(4, 9).Radius(12).
				AlignItems(ui.Center).Justify(ui.Center)
			if active {
				seg.Background(a.pal.paper).Shadow(0, 1, 4, 0, ui.RGBA(0, 0, 0, 0.16))
			}
			seg.Children(func() {
				text := ui.Text(c, label).FontSize(12)
				if active {
					text.TextColor(a.pal.ink).Bold()
				} else {
					text.TextColor(a.pal.muted)
				}
			})
			if seg.Clicked() {
				*selected = value
			}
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

func (a *nativeApp) settingsIconPage(c *ui.Context, title, query string) bool {
	if query != "" && !settingsQueryHit(query, title, "青华幼狐", "绮华灵狐", "梦华九尾", "应用图标") {
		return false
	}
	a.settingsPageTitle(c, title)
	ui.Column(c).FillWidth().Padding(12).Background(a.pal.surface).
		Border(1, a.pal.line).Radius(14).Clip().Children(func() {
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			tileW := (float32(589) - float32(len(iconVariants)-1)*8) / float32(len(iconVariants))
			for _, variant := range iconVariants {
				value := variant.value
				selected := a.settingsIconDraft == value
				tile := ui.ButtonBase(c).Width(tileW).Height(110).Shrink(0).Padding(10, 5, 10, 5).Radius(14)
				if selected {
					tile.Background(a.pal.accentSoft)
				} else {
					tile.Background(a.pal.paper)
				}
				tile.Children(func() {
					ui.Column(c).FillWidth().Height(90).AlignItems(ui.Center).Justify(ui.Start).Children(func() {
						if bmp := a.assets.bitmap(a.iconPath(value), 128); bmp != nil {
							ui.Image(c, bmp).Size(64, 64).Fit(ui.Contain)
						} else {
							ui.Box(c).Size(64, 64)
						}
						ui.Text(c, variant.label).FontSize(12).TextColor(a.pal.ink).Margin(5, 0, 0, 0)
					})
				})
				if tile.Clicked() {
					a.settingsIconDraft = value
					a.settingsError = ""
				}
			}
		})
		if a.settingsError != "" {
			ui.Text(c, a.settingsError).FontSize(12).TextColor(a.pal.accent).Margin(8, 0, 0, 0)
		}
		ui.Row(c).FillWidth().Justify(ui.End).Margin(8, 0, 0, 0).Children(func() {
			a.settingsAction(c, "应用图标", func() {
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

func (a *nativeApp) settingsAboutPage(c *ui.Context, title, query string) bool {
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
	a.settingsPageTitle(c, title)

	if versionShown {
		a.settingsSubheading(c, "版本与更新")
		a.settingsCard(c, func() {
			first := true
			if currentShown {
				a.settingsInlineRow(c, first, "当前版本", "小玉工具箱 "+a.build.Display, false, "", nil)
				first = false
			}
			if gameShown {
				a.settingsInlineRow(c, first, "游戏版本", gameVersion, false, "", nil)
				first = false
			}
			if updateShown {
				a.settingsInlineRow(c, first, "软件更新", "", false, "检查更新", func() {
					a.startUpdateCheck()
				})
				first = false
			}
			if ghShown {
				a.settingsLinkRow(c, first, "GitHub Releases", "https://github.com/kato-megumi-0923/KogyokuBox/releases/latest")
			}
			if hint := a.settingsUpdateHint(); hint != "" && (query == "" || category || versionTitle) {
				ui.Text(c, hint).FontSize(13).TextColor(a.pal.muted).FillWidth().Margin(0, 2, 8, 2)
			}
		})
	}
	if sourceShown {
		a.settingsSubheading(c, "数据与素材来源")
		a.settingsCard(c, func() {
			first := true
			if starShown {
				a.settingsLinkRow(c, first, "星原档案室 · 奇波图鉴、插画与行情", "https://promilia.wiki/pet")
				first = false
			}
			if bwikiShown {
				a.settingsLinkRow(c, first, "BWiki 蓝色星原 · 进化路线与弗利斯点位", "https://wiki.biligame.com/ap/")
			}
		})
		if query == "" || category || sourceTitle {
			ui.Text(c, "图鉴、图标和地图数据已随程序本地打包；仅行情同步和外部详情链接会访问对应站点。").
				FontSize(13).TextColor(a.pal.muted).FillWidth().Margin(0, 2, 0, 0).LineHeight(1.6)
		}
	}
	if stackShown {
		a.settingsSubheading(c, "技术栈")
		a.settingsCard(c, func() {
			a.settingsLinkRow(c, true, "MyGo · Windows 桌面框架", "https://github.com/egoist/mygo")
		})
	}
	if a.settingsError != "" {
		ui.Text(c, a.settingsError).FontSize(13).TextColor(a.pal.accent).Margin(8, 0, 0, 0)
	}
	return true
}

func (a *nativeApp) settingsSubheading(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(13).Bold().TextColor(a.pal.muted).Margin(16, 0, 8, 0)
}

func (a *nativeApp) settingsLinkRow(c *ui.Context, first bool, label, url string) {
	a.settingsRow(c, first, func() {
		a.settingsLabel(c, label)
		ui.Box(c).Grow(1)
		a.settingsAction(c, "打开 ↗", func() {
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

func (a *nativeApp) updateModal(c *ui.Context) {
	if !a.updateOpen {
		return
	}
	ui.Modal(c, &a.updateOpen, func() {
		ui.Column(c).Width(540).Margin(-20, -20, -20, -20).Padding(20).
			Background(a.pal.paper).Border(1, a.pal.line).Radius(20).Clip().Children(func() {
			ui.Row(c).FillWidth().Height(32).AlignItems(ui.Center).Margin(0, 0, 12, 0).Children(func() {
				ui.Text(c, "检查更新").FontSize(20).Bold()
				ui.Box(c).Grow(1)
				a.settingsCloseButton(c)
			})
			hint := a.updateHint
			if hint == "" {
				hint = "点击下方按钮检查新版本。"
			}
			ui.Text(c, hint).FontSize(13).TextColor(a.pal.ink).FillWidth().LineHeight(1.6)
			meta := "当前：" + a.build.Display
			if a.updateStatus.LatestLabel != "" {
				meta += " · 最新：" + a.updateStatus.LatestLabel
			}
			ui.Text(c, meta).FontSize(13).TextColor(a.pal.muted).FillWidth().Margin(4, 0, 0, 0)
			if a.updateStatus.Error != "" {
				ui.Text(c, a.updateStatus.Error).FontSize(13).TextColor(a.pal.accent).FillWidth().Margin(8, 0, 0, 0)
			}
			ui.Row(c).FillWidth().Margin(16, 0, 0, 0).AlignItems(ui.Center).Children(func() {
				a.settingsAction(c, "发布页 ↗", func() {
					_ = (SettingsService{}).OpenExternal("https://github.com/kato-megumi-0923/KogyokuBox/releases/latest")
				})
				ui.Box(c).Grow(1)
				a.settingsAction(c, "重新检查", func() {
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
					a.settingsAction(c, "立即重启更新", func() {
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
