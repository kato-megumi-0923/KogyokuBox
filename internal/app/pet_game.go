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

func (a *nativeApp) setPetPluginGameState(installed bool, dir string) {
	next := a.settings
	next.PetPluginGameInstalled = installed
	next.PetPluginGameDirInstalled = ""
	if installed {
		next.PetPluginGameDirInstalled = dir
	}
	if (SettingsService{}).Save(next) != nil {
		return
	}
	a.settings = next
}

// petGameInstalledDir 优先用写入时记下的目录，用户后来改设置也不会漏删旧文件。
func (a *nativeApp) petGameInstalledDir() string {
	if dir := strings.TrimSpace(a.settings.PetPluginGameDirInstalled); dir != "" {
		return dir
	}
	return strings.TrimSpace(a.settings.PetPluginGameDir)
}

// applyPetGameSide 在启用/停用时维护游戏目录里的代理与启动配置。
func (a *nativeApp) applyPetGameSide(enabled bool, digest, oldDigest string) {
	if !enabled {
		if !a.settings.PetPluginGameInstalled {
			return
		}
		gameExe := resolvePetGameExecutable(a.petGameInstalledDir())
		if gameExe == "" {
			a.petPluginMessage = "找不到写入时的游戏目录，游戏侧组件没有移除；重新选择游戏目录后再停用一次即可清理"
			return
		}
		_, entry, err := installedPetPlugin(configRoot(), oldDigest)
		if err != nil {
			a.petPluginMessage = "插件文件已缺失，游戏目录里的采集组件没有移除"
			return
		}
		if err := removePetGameSide(entry, oldDigest, gameExe); err != nil {
			a.petPluginMessage = "游戏侧组件移除失败：" + err.Error()
			return
		}
		a.setPetPluginGameState(false, "")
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
	a.setPetPluginGameState(true, filepath.Dir(gameExe))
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
