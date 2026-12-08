package app

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// 游戏侧运行时随插件包一起下发，解压后留在小玉自己的目录里；
// 游戏目录只写 xinput 代理和一份指向本目录宿主的启动配置。
const petGameExecutable = "AzurPromilia.exe"

func petPluginRuntimeDir(digest string) (string, error) {
	dir, err := petPluginPackageDir(configRoot(), digest)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "runtime"), nil
}

func resolvePetGameExecutable(dir string) string {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return ""
	}
	exe := filepath.Join(dir, petGameExecutable)
	if info, err := os.Stat(exe); err == nil && info.Mode().IsRegular() {
		return exe
	}
	return ""
}

type petGameToolReply struct {
	OK    bool   `json:"ok"`
	Error string `json:"error"`
	Game  string `json:"game"`
	INI   string `json:"ini"`
}

func runPetPluginTool(entry string, args ...string) (petGameToolReply, error) {
	var reply petGameToolReply
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, entry, args...)
	cmd.Dir = filepath.Dir(entry)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.WaitDelay = time.Second
	var out petPluginOutput
	cmd.Stdout = &out
	waitErr := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return reply, fmt.Errorf("插件工具执行超时")
	}
	if waitErr != nil {
		return reply, waitErr
	}
	if err := json.Unmarshal(out.Bytes(), &reply); err != nil {
		return reply, fmt.Errorf("插件工具返回无效结果")
	}
	if !reply.OK {
		if reply.Error == "" {
			reply.Error = "插件工具执行失败"
		}
		return reply, fmt.Errorf("%s", reply.Error)
	}
	return reply, nil
}

// installPetGameSide 把代理写进游戏目录并生成启动配置；重复执行是幂等的。
func installPetGameSide(entry, digest, gameExe string) error {
	runtimeDir, err := petPluginRuntimeDir(digest)
	if err != nil {
		return err
	}
	if info, statErr := os.Stat(filepath.Join(runtimeDir, "AzurLuaHost.dll")); statErr != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("插件包缺少游戏侧运行时，请先重新安装插件")
	}
	_, err = runPetPluginTool(entry, "--install-game", "--game", gameExe, "--runtime", runtimeDir)
	return err
}

func removePetGameSide(entry, digest, gameExe string) error {
	runtimeDir, err := petPluginRuntimeDir(digest)
	if err != nil {
		return err
	}
	_, err = runPetPluginTool(entry, "--remove-game", "--game", gameExe, "--runtime", runtimeDir)
	return err
}

// findPetGameExecutable 让插件读运行中游戏进程的完整路径，自动填游戏目录。
func findPetGameExecutable(entry string) (string, error) {
	reply, err := runPetPluginTool(entry, "--find-game")
	if err != nil {
		return "", err
	}
	if reply.Game == "" {
		return "", fmt.Errorf("当前没有运行中的游戏")
	}
	return reply.Game, nil
}

func (a *nativeApp) setPetPluginGameInstalled(installed bool) {
	if a.settings.PetPluginGameInstalled == installed {
		return
	}
	next := a.settings
	next.PetPluginGameInstalled = installed
	if err := (SettingsService{}).Save(next); err != nil {
		return
	}
	a.settings = next
}

// applyPetGameSide 在启用/停用时维护游戏目录里的代理与启动配置。
func (a *nativeApp) applyPetGameSide(enabled bool, digest, oldDigest string) {
	if !enabled {
		if !a.settings.PetPluginGameInstalled {
			return
		}
		if gameExe := resolvePetGameExecutable(a.settings.PetPluginGameDir); gameExe != "" && oldDigest != "" {
			if _, entry, err := installedPetPlugin(configRoot(), oldDigest); err == nil {
				_ = removePetGameSide(entry, oldDigest, gameExe)
			}
		}
		a.setPetPluginGameInstalled(false)
		return
	}
	gameExe := resolvePetGameExecutable(a.settings.PetPluginGameDir)
	if gameExe == "" {
		a.petPluginMessage = "先在插件页选择游戏目录（目录里要有 AzurPromilia.exe）"
		return
	}
	_, entry, err := installedPetPlugin(configRoot(), digest)
	if err != nil {
		return
	}
	if err := installPetGameSide(entry, digest, gameExe); err != nil {
		a.petPluginMessage = "游戏侧安装失败：" + err.Error()
		return
	}
	a.setPetPluginGameInstalled(true)
	a.petPluginMessage = ""
}

func (a *nativeApp) savePetGameDir(dir string) {
	next := a.settings
	next.PetPluginGameDir = strings.TrimSpace(dir)
	if err := (SettingsService{}).Save(next); err != nil {
		a.petPluginMessage = "无法保存游戏目录：" + err.Error()
		a.invalidate()
		return
	}
	a.settings = next
	a.petPluginMessage = ""
	if a.settings.PetPluginEnabled {
		a.applyPetGameSide(true, a.settings.PetPluginPackage, a.settings.PetPluginPackage)
	}
	a.invalidate()
}

func (a *nativeApp) savePetLauncherDir(dir string) {
	next := a.settings
	next.PetPluginLauncherDir = strings.TrimSpace(dir)
	if err := (SettingsService{}).Save(next); err != nil {
		a.petPluginMessage = "无法保存启动器目录：" + err.Error()
		a.invalidate()
		return
	}
	a.settings = next
	a.invalidate()
}

// detectPetGameDir 从运行中的游戏进程反推目录，失败时保留手动选择的结果。
func (a *nativeApp) detectPetGameDir() {
	_, entry, err := installedPetPlugin(configRoot(), a.settings.PetPluginPackage)
	if err != nil {
		a.petPluginMessage = "请先安装插件，再自动检测游戏目录"
		a.invalidate()
		return
	}
	go func() {
		exe, err := findPetGameExecutable(entry)
		a.win.Update(func() {
			if err != nil {
				a.petPluginMessage = err.Error()
				a.invalidate()
				return
			}
			dir := filepath.Dir(exe)
			if strings.TrimSpace(a.settings.PetPluginLauncherDir) == "" {
				// 启动器一般是游戏根目录下的版本文件夹，这里只做提示，不猜路径。
				_ = dir
			}
			a.savePetGameDir(dir)
		})
	}()
}
