package app

import (
	"context"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *nativeApp) petGameDirText() string {
	if dir := strings.TrimSpace(a.settings.PetPluginGameDir); dir != "" {
		return dir
	}
	return "未设置"
}

func (a *nativeApp) petLauncherDirText() string {
	if dir := strings.TrimSpace(a.settings.PetPluginLauncherDir); dir != "" {
		return dir
	}
	return "未设置"
}

// petGameHint 说明游戏目录的用途与游戏侧是否已经写入。
func (a *nativeApp) petGameHint() string {
	if strings.TrimSpace(a.settings.PetPluginGameDir) == "" {
		return "选择 AzurPromilia.exe 所在目录；启用插件时会往该目录写入游戏侧采集组件。"
	}
	if !a.settings.PetPluginEnabled {
		return "游戏目录已设置，启用插件后写入游戏侧组件。"
	}
	if !a.settings.PetPluginGameInstalled {
		return "游戏侧尚未写入，可点「启用」重新安装，或检查插件是否完整。"
	}
	return "游戏侧已写入游戏目录，启动游戏并进入大世界后点「刷新」即可采集。"
}

func (a *nativeApp) petGameSettingsCard() {
	a.settingsCard(func() {
		a.settingsRow(true, func() {
			a.settingsLabel("游戏目录")
			ui.Box().Style(s.Grow(1))
			a.settingsValue(a.petGameDirText(), false)
			a.settingsAction("选择…", a.choosePetGameDir)
			a.settingsAction("检测", a.detectPetGameDir)
		})
		a.settingsRow(false, func() {
			a.settingsLabel("游戏启动器目录")
			ui.Box().Style(s.Grow(1))
			a.settingsValue(a.petLauncherDirText(), false)
			a.settingsAction("选择…", a.choosePetLauncherDir)
		})
	})
	if hint := a.petGameHint(); hint != "" {
		ui.Text(hint).Style(s.FontSize(12.5), s.TextColor(a.pal.muted), s.Width(s.Fill), s.Margin(6, 0, 0, 0))
	}
}

func (a *nativeApp) choosePetGameDir() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:      mygo.CallerWindow(context.Background()),
		Title:       "选择游戏目录",
		ButtonLabel: "选择",
		Message:     "选择 AzurPromilia.exe 所在的文件夹",
		DefaultPath: a.settings.PetPluginGameDir,
		Directory:   true,
	})
	if err != nil || len(paths) == 0 {
		return
	}
	dir := paths[0]
	if resolvePetGameExecutable(dir) == "" {
		a.petPluginMessage = "该目录里没有 AzurPromilia.exe，请选择游戏主程序所在目录"
		a.invalidate()
		return
	}
	a.savePetGameDir(dir)
}

func (a *nativeApp) choosePetLauncherDir() {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:      mygo.CallerWindow(context.Background()),
		Title:       "选择游戏启动器目录",
		ButtonLabel: "选择",
		Message:     "选择游戏启动器所在的文件夹",
		DefaultPath: a.settings.PetPluginLauncherDir,
		Directory:   true,
	})
	if err != nil || len(paths) == 0 {
		return
	}
	a.savePetLauncherDir(paths[0])
}
