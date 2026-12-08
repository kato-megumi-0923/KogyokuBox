package app

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *nativeApp) settingsPluginsPage() {
	a.settingsPageTitle("插件")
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
			if last := a.settings.PetPluginLastRead; last != "" {
				status = "已启用 · 上次采集 " + last
			} else {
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
			a.settingsLabel("数据采集插件")
			ui.Box().Style(s.Grow(1))
			a.settingsValue(status, false)
			switch {
			case a.petPluginBusy:
				a.settingsValue("正在下载…", false)
			case a.petPluginRefreshing:
				a.settingsValue("正在读取…", false)
			case digest == "":
				a.settingsAction("安装", a.installPetPlugin)
			default:
				a.settingsIconAction(iconFolder, "打开插件目录", func() { a.openPetPluginDir(digest) })
				if a.settings.PetPluginEnabled {
					a.settingsAction("停用", func() { a.savePetPlugin(digest, false) })
				} else if err == nil {
					a.settingsAction("启用", func() { a.savePetPlugin(digest, true) })
				}
				a.settingsAction("更新", a.installPetPlugin)
				a.settingsAction("卸载", func() {
					if a.savePetPlugin("", false) {
						a.removePetPluginPackage(digest)
					}
				})
			}
		})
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

// openPetPluginDir 优先打开日志目录，方便按日志定位问题。
func (a *nativeApp) openPetPluginDir(digest string) {
	dir, err := petPluginPackageDir(configRoot(), digest)
	if err != nil {
		a.petPluginMessage = "无法定位插件目录：" + err.Error()
		a.invalidate()
		return
	}
	for _, sub := range []string{filepath.Join("runtime", "logs"), "runtime", ""} {
		path := filepath.Join(dir, sub)
		if info, statErr := os.Stat(path); statErr == nil && info.IsDir() {
			dir = path
			break
		}
	}
	if err := exec.Command("explorer.exe", dir).Start(); err != nil {
		a.petPluginMessage = "打开插件目录失败：" + err.Error()
		a.invalidate()
	}
}

func (a *nativeApp) installPetPlugin() {
	if petPluginReleaseURL == "" {
		a.petPluginMessage = "插件尚未发布，发布后可在这里下载安装。"
		a.invalidate()
		return
	}
	if a.win == nil || a.petPluginBusy || a.petPluginRefreshing {
		return
	}
	a.petPluginBusy = true
	a.petPluginMessage = ""
	a.invalidate()
	root := configRoot()
	go func() {
		digest, err := downloadPetPlugin(updateHTTPClient(time.Minute), petPluginReleaseURL, root)
		a.win.Update(func() {
			a.petPluginBusy = false
			if err != nil {
				a.petPluginMessage = err.Error()
				a.invalidate()
				return
			}
			previous := a.settings.PetPluginPackage
			if a.savePetPlugin(digest, a.settings.PetPluginEnabled && previous != "") && previous != "" && previous != digest {
				a.removePetPluginPackage(previous)
			}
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
			a.recordPetPluginRead()
			a.stopLiveWatcher()
			a.refreshPetSnapshot()
		})
	}()
}
