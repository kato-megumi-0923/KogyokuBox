package app

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"kogyokubox/internal/netproxy"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *nativeApp) settingsPluginsPage() {
	a.settingsPageTitle("插件（实验性）")
	a.hudSettingsCard()
	a.petGameSettingsCard()
	digest := a.settings.PetPluginPackage
	manifest, _, err := installedPetPlugin(configRoot(), digest)
	status := "未安装"
	if digest != "" {
		status = "安装不完整"
	}
	if err == nil {
		status = "已安装 · 未启用"
		if a.settings.PetPluginEnabled {
			// 插件是一次一进程，没有长连接可探活：这里展示"上次采集成功"，
			// 而不是假装知道当前是否连上游戏。
			switch {
			case a.settings.PetPluginGameInstalled &&
				petGameSideState(a.petGameInstalledDir(), a.settings.PetPluginPackage) != petGameSideOurs:
				status = "已启用 · 注入被接管"
			case a.settings.PetPluginLastRead != "":
				status = "已启用 · 上次采集 " + a.settings.PetPluginLastRead
			default:
				status = "已启用 · 等待运行时"
			}
		}
		// 版本号后面带上安装包的短哈希：同名 0.1.0 覆盖发布时，只有它能区分是哪一版。
		build := digest
		if len(build) > 8 {
			build = build[:8]
		}
		status += " · " + manifest.Version + "(" + build + ")"
	}
	a.settingsCard(func() {
		a.settingsRow(true, func() {
			a.pluginHeaderButton(digest)
			ui.Box().Style(s.Grow(1))
			a.settingsValue(status, false)
			switch {
			case a.petPluginBusy:
				a.settingsValue("正在处理…", false)
			case a.petPluginRefreshing:
				a.settingsValue("正在读取…", false)
			case digest == "":
				a.settingsAction("安装", a.installPetPlugin)
				a.settingsAction("本地安装…", a.installPetPluginFromFile)
			default:
				a.settingsIconAction(iconFolder, "打开插件目录", func() { a.openPetPluginDir(digest) })
				if a.settings.PetPluginEnabled {
					a.settingsAction("停用", func() { a.savePetPlugin(digest, false) })
				} else if err == nil {
					a.settingsAction("启用", func() { a.savePetPlugin(digest, true) })
				}
				a.settingsAction("更新", a.installPetPlugin)
				a.settingsAction("本地安装…", a.installPetPluginFromFile)
				a.settingsAction("卸载", func() {
					if a.savePetPlugin("", false) {
						a.removePetPluginPackage(digest)
					}
				})
			}
		})
		if digest != "" && a.pluginModsOpen {
			a.pluginModRows(digest)
		}
	})
	message := a.petPluginMessage
	if message == "" && petPluginReleaseURL == "" {
		message = "插件尚未发布，发布后可在这里下载安装。"
	}
	if hint := a.petBridgeHint(); hint != "" {
		if message == "" {
			message = hint
		} else {
			message = hint + " " + message
		}
	}
	if message != "" {
		ui.Text(message).Style(s.FontSize(13), s.TextColor(a.pal.muted), s.Width(s.Fill), s.Margin(8, 0, 0, 0))
	}
}

func (a *nativeApp) hudSettingsCard() {
	a.settingsCard(func() {
		a.settingsRow(true, func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text("游戏 HUD").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.ink))
				ui.Text("贴在游戏画面顶部正中，显示雷达与特殊奇波指引").Style(s.FontSize(11.5), s.TextColor(a.pal.muted))
			})
			a.pluginSwitch("hud-enabled", a.hudEnabled(), true, func(on bool) {
				a.setHUDEnabled(on)
			})
		})
		a.settingsRow(false, func() {
			ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
				ui.Text("HUD 热键").Style(s.FontSize(13), s.TextColor(a.pal.ink))
				ui.Text("游戏内也能用，默认 F8").Style(s.FontSize(11.5), s.TextColor(a.pal.muted))
			})
			if a.hud != nil && a.hud.hotkeySig != nil {
				sig := a.hud.hotkeySig
				rec := ui.ShortcutRecorder(sig)
				rec.Label("HUD 热键")
				rec.Placeholder("F8")
				rec.Style(s.Width(132), s.Height(28))
				rec.OnRecording(func(recording bool) { a.pauseHUDHotkey(recording) })
				ui.Effect(func() {
					key := sig.Get()
					acc := key.Accelerator()
					if acc == "" {
						if old, err := ui.ParseKeyShortcut(a.hudHotkey()); err == nil {
							sig.Set(old)
						}
						return
					}
					if acc != a.hud.hotkey {
						if !a.setHUDHotkey(acc) {
							if old, err := ui.ParseKeyShortcut(a.hud.hotkey); err == nil {
								sig.Set(old)
							}
						}
					}
				})
			}
		})
	})
	ui.Text("HUD 只在 AzurPromilia 运行时显示；关掉上面的开关，或按 F8 临时隐藏。插件启停与模组配置仍在下方。").Style(
		s.FontSize(11.5), s.TextColor(a.pal.muted), s.Width(s.Fill), s.Margin(6, 4, 12, 4))
}

func (a *nativeApp) savePetPlugin(digest string, enabled bool) bool {
	next := a.settings
	next.PetPluginPackage = digest
	next.PetPluginEnabled = enabled
	if err := (SettingsService{}).Save(next); err != nil {
		a.petPluginMessage = "无法保存插件设置：" + err.Error()
		a.invalidate()
		return false
	}
	previous := a.settings
	previousDigest := previous.PetPluginPackage
	a.settings = next
	a.petPluginMessage = ""
	if !enabled || previousDigest != digest {
		a.stopPetBridge()
		if a.petPluginSnapshot {
			a.reloadPets(a.petSourcePath)
		}
		a.startLiveWatcher()
	}
	a.syncPetBridge()
	a.applyPetGameSide(enabled, digest, previousDigest)
	a.invalidate()
	return true
}

// recordPetPluginRead 记下本次插件采集成功的时间，供设置页展示。
func (a *nativeApp) recordPetPluginRead() {
	next := a.settings
	next.PetPluginLastRead = time.Now().Format("01-02 15:04")
	if err := (SettingsService{}).Save(next); err != nil {
		return
	}
	a.settings = next
}

// petModInfo 是包内可单独启停的模组。
type petModInfo struct {
	ID      string
	Name    string
	Version string
	Desc    string
	Enabled bool
}

// pluginHeaderButton 是插件卡片左侧的标题按钮：点击展开/收起包内模组。
func (a *nativeApp) pluginHeaderButton(digest string) {
	caret := "▸"
	if a.pluginModsOpen {
		caret = "▾"
	}
	b := motionButton().Style(s.Height(30), s.Padding(4, 6), s.Radius(8), s.NoShrink(true),
		s.Background(s.Transparent), s.Hover(s.Background(a.pal.hover)), s.Gap(6), s.Align(s.Center)).
		Children(func() {
			ui.Text("通用插件").Style(s.FontSize(13), s.FontWeight(s.Bold), s.TextColor(a.pal.ink))
			ui.Text(caret).Style(s.FontSize(11), s.TextColor(a.pal.muted))
		})
	b.Label("展开模组列表")
	if digest == "" {
		return
	}
	b.OnClick(func() {
		a.pluginModsOpen = !a.pluginModsOpen
		a.invalidate()
	})
}

// loadPetPluginMods 读取包内模组与各自的启停状态（带缓存，切换后失效）。
func (a *nativeApp) loadPetPluginMods(digest string) []petModInfo {
	if a.pluginModsDigest == digest && a.pluginModsReady {
		return a.pluginModsCache
	}
	a.pluginModsCache = readPetPluginMods(digest)
	a.pluginModsDigest = digest
	a.pluginModsReady = true
	return a.pluginModsCache
}

func readPetPluginMods(digest string) []petModInfo {
	dir, err := petPluginPackageDir(configRoot(), digest)
	if err != nil {
		return nil
	}
	runtimeDir := filepath.Join(dir, "runtime")
	enabled := readEnabledMods(filepath.Join(runtimeDir, "enabled.ini"))
	entries, err := os.ReadDir(filepath.Join(runtimeDir, "mods"))
	if err != nil {
		return nil
	}
	var mods []petModInfo
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		ini := readModIni(filepath.Join(runtimeDir, "mods", entry.Name(), "mod.ini"))
		id := ini["id"]
		if id == "" {
			id = entry.Name()
		}
		on, ok := enabled[id]
		if !ok {
			on = ini["enabled"] == "true" || ini["enabled"] == "1"
		}
		mods = append(mods, petModInfo{ID: id, Name: ini["name"], Version: ini["version"], Desc: ini["description"], Enabled: on})
	}
	// 顺序跟 manifest 的声明一致（采集在前、雷达在后），manifest 没写才按 id 排。
	order := map[string]int{}
	if raw, err := os.ReadFile(filepath.Join(dir, "manifest.json")); err == nil {
		var manifest struct {
			Mods []string `json:"mods"`
		}
		if json.Unmarshal(raw, &manifest) == nil {
			for i, id := range manifest.Mods {
				order[id] = i
			}
		}
	}
	sort.SliceStable(mods, func(i, j int) bool {
		ai, aok := order[mods[i].ID]
		bi, bok := order[mods[j].ID]
		if aok && bok {
			return ai < bi
		}
		if aok != bok {
			return aok
		}
		return mods[i].ID < mods[j].ID
	})
	return mods
}

// setPetPluginModEnabled 改写 enabled.ini；运行时每 0.5 秒重读，游戏内即时启停。
func (a *nativeApp) setPetPluginModEnabled(digest, id string, on bool) {
	dir, err := petPluginPackageDir(configRoot(), digest)
	if err != nil {
		a.petPluginMessage = "无法定位插件目录：" + err.Error()
		a.invalidate()
		return
	}
	path := filepath.Join(dir, "runtime", "enabled.ini")
	states := readEnabledMods(path)
	if states == nil {
		states = map[string]bool{}
	}
	states[id] = on
	// 未出现过的模组保持默认开，显式写全，避免宿主回落到 mod.ini。
	for _, mod := range a.pluginModsCache {
		if _, ok := states[mod.ID]; !ok {
			states[mod.ID] = mod.Enabled
		}
	}
	var ids []string
	for key := range states {
		ids = append(ids, key)
	}
	sort.Strings(ids)
	var b strings.Builder
	b.WriteString("[mods]\r\n")
	for _, key := range ids {
		value := "0"
		if states[key] {
			value = "1"
		}
		b.WriteString(key + "=" + value + "\r\n")
	}
	if err := os.WriteFile(path, []byte(b.String()), 0600); err != nil {
		a.petPluginMessage = "写入模组开关失败：" + err.Error()
		a.invalidate()
		return
	}
	a.pluginModsReady = false
	a.loadPetPluginMods(digest)
	label := "已关闭"
	if on {
		label = "已启用"
	}
	// 运行时每 0.5 秒重读 enabled.ini 并做差量启停，不用重启游戏。
	a.petPluginMessage = id + " " + label + "，约 0.5 秒内生效。"
	// 这里不整页重建：开关的滑动动画正靠组件自己的帧循环推进，重建会打断它；
	// 状态文案由 Signal 立即更新，随后 refreshPluginRuntimeSoon 再校正一次。
	a.refreshPluginRuntimeSoon()
}

// readEnabledMods 解析 [mods] 段，没有文件时返回 nil。
func readEnabledMods(path string) map[string]bool {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	states := map[string]bool{}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		if line == "" || strings.HasPrefix(line, "[") || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		states[strings.TrimSpace(key)] = strings.TrimSpace(value) == "1"
	}
	return states
}

// readModIni 读取 mod.ini 的键值（只取 id/name/version/enabled）。
func readModIni(path string) map[string]string {
	values := map[string]string{}
	raw, err := os.ReadFile(path)
	if err != nil {
		return values
	}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(strings.TrimPrefix(line, "\ufeff"))
		if line == "" || strings.HasPrefix(line, "[") || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		values[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return values
}

// openPetPluginDir 打开已安装的插件包目录（exe、manifest 和 runtime 都在这里）。
func (a *nativeApp) openPetPluginDir(digest string) {
	dir, err := petPluginPackageDir(configRoot(), digest)
	if err != nil {
		a.petPluginMessage = "无法定位插件目录：" + err.Error()
		a.invalidate()
		return
	}
	if err := exec.Command("explorer.exe", dir).Start(); err != nil {
		a.petPluginMessage = "打开插件目录失败：" + err.Error()
		a.invalidate()
	}
}

func formatPetPluginInstallError(err error) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if strings.Contains(msg, "timeout awaiting response headers") ||
		strings.Contains(msg, "context deadline exceeded") ||
		strings.Contains(msg, "Client.Timeout") {
		return msg + "（连接 GitHub 超时，请检查代理或使用「本地安装…」导入插件压缩包）"
	}
	return msg
}

func (a *nativeApp) installPetPlugin() {
	if petPluginReleaseURL == "" {
		a.petPluginMessage = "插件尚未发布，发布后可在这里下载安装。"
		a.invalidate()
		return
	}
	a.runPetPluginInstall(func(root string) (string, error) {
		return downloadPetPlugin(netproxy.HTTPClient(time.Minute), petPluginReleaseURL, root)
	})
}

func (a *nativeApp) installPetPluginFromFile() {
	if a.win == nil || a.petPluginBusy || a.petPluginRefreshing {
		return
	}
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent:      a.win,
			Title:       "选择插件安装包",
			ButtonLabel: "安装",
			Message:     "选择 KogyokuPetPlugin 插件压缩包（.zip）",
			Filters:     []mygo.FileFilter{{Name: "插件安装包", Extensions: []string{"zip"}}},
		})
		a.win.Update(func() {
			if err != nil {
				a.petPluginMessage = "打开文件选择器失败：" + err.Error()
				a.invalidate()
				return
			}
			if len(paths) == 0 || strings.TrimSpace(paths[0]) == "" {
				return
			}
			chosen := paths[0]
			a.runPetPluginInstall(func(root string) (string, error) {
				return installPetPluginLocalZip(chosen, root)
			})
		})
	}()
}

func (a *nativeApp) runPetPluginInstall(install func(root string) (string, error)) {
	if a.win == nil || a.petPluginBusy || a.petPluginRefreshing {
		return
	}
	a.petPluginBusy = true
	a.petPluginMessage = ""
	a.invalidate()
	root := configRoot()
	digest := a.settings.PetPluginPackage
	gameDir := a.petGameInstalledDir()
	sideState := petGameSideMissing
	if digest != "" && a.settings.PetPluginEnabled && a.settings.PetPluginGameInstalled {
		sideState = petGameSideState(gameDir, digest)
	}
	gameSideWasOurs := sideState == petGameSideOurs
	legacySide := sideState == petGameSideTaken && digest != "" && petGameSideIsLegacyOurs(gameDir, digest)
	// 先停采集桥：它正占用 KogyokuPetPlugin.exe，不停掉新包写不进去。
	a.stopPetBridge()
	go func() {
		next, err := install(root)
		a.win.Update(func() {
			a.petPluginBusy = false
			if err != nil {
				a.petPluginMessage = formatPetPluginInstallError(err)
				a.syncPetBridge()
				a.invalidate()
				return
			}
			if !a.savePetPlugin(next, a.settings.PetPluginEnabled) {
				a.syncPetBridge()
				a.invalidate()
				return
			}
			if legacySide {
				a.petPluginMessage = "已更新；游戏侧已改指固定插件目录，重启游戏一次后生效，之后更新采集脚本不用再重启。"
				a.invalidate()
				return
			}
			if !gameSideWasOurs {
				a.invalidate()
				return
			}
			if a.petPluginMessage == "" {
				a.petPluginMessage = "已更新；游戏内模组正在重载…"
			}
			a.invalidate()
			go func() {
				reloadErr := a.reloadPetPluginMods()
				a.win.Update(func() {
					if reloadErr != nil {
						a.petPluginMessage = "已更新，但游戏内模组重载失败：" + reloadErr.Error()
					} else {
						a.petPluginMessage = "已更新，游戏内模组已重新加载。"
					}
					a.invalidate()
				})
			}()
		})
	}()
}

func (a *nativeApp) removePetPluginPackage(digest string) {
	dir, err := petPluginPackageDir(configRoot(), digest)
	if err == nil {
		err = os.RemoveAll(dir)
	}
	if err != nil {
		a.petPluginMessage = "无法移除插件文件：" + err.Error()
		a.invalidate()
	}
}

func (a *nativeApp) refreshMyPets() {
	a.syncPetBridge()
	_, entry, err := installedPetPlugin(configRoot(), a.settings.PetPluginPackage)
	if err != nil {
		a.loadLocalData()
		a.startLiveWatcher()
		a.finishRefresh(true, nil)
		return
	}
	a.petPluginRefreshing = true
	waitBridge := a.petBridge != nil
	go func() {
		if waitBridge {
			a.waitPetBridgeEndpoint(800 * time.Millisecond)
		}
		snapshot, err := readPetPluginSnapshot(entry)
		if errors.Is(err, errPetPluginWaitingRuntime) {
			a.finishRefresh(true, func() {
				a.loadLocalData()
				a.startLiveWatcher()
			})
			return
		}
		if err != nil {
			a.finishRefresh(true, nil)
			return
		}
		a.finishRefresh(false, func() {
			a.pets, a.petsErr = snapshot.Pets, nil
			if snapshot.Inventory != nil {
				a.inventory, a.inventoryErr = snapshot.Inventory, nil
				a.syncCookPlotsFromInventory()
				a.buildCookIndexes()
				a.buildStorageRows()
				a.buildStorageGroups()
			}
			a.petPluginSnapshot = true
			a.petPluginCachedAt = ""
			_ = writePetPluginCache(snapshot, time.Now())
			a.recordPetPluginRead()
			a.stopLiveWatcher()
			a.refreshPetSnapshot()
		})
	}()
}
