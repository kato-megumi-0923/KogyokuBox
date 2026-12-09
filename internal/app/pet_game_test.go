package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

func writeBootstrapINI(t *testing.T, path, library string) {
	t.Helper()
	text := "[Loader]\r\nEnabled=1\r\nLibrary=" + library + "\r\nLogDirectory=" + filepath.Dir(library) + "\r\nDelayMs=0\r\n"
	units := utf16.Encode([]rune(text))
	out := []byte{0xff, 0xfe}
	for _, unit := range units {
		out = append(out, byte(unit), byte(unit>>8))
	}
	if err := os.WriteFile(path, out, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestPetGameSideState(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	digest := strings.Repeat("a", 64)
	game := t.TempDir()

	if got := petGameSideState(game, digest); got != petGameSideMissing {
		t.Fatalf("空目录应为 missing，得到 %s", got)
	}

	runtimeDir, err := petPluginRuntimeDir(digest)
	if err != nil {
		t.Fatal(err)
	}
	iniPath := filepath.Join(game, petGameBootstrapName)
	proxyPath := filepath.Join(game, petGameProxyName)
	writeBootstrapINI(t, iniPath, filepath.Join(runtimeDir, petGameHostName))
	if err := os.WriteFile(proxyPath, []byte("proxy"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := petGameSideState(game, digest); got != petGameSideOurs {
		t.Fatalf("小玉自己写的注入应为 ours，得到 %s", got)
	}

	// AzurLua「修复注入」：同名 ini 的 Library 指回它自己的宿主。
	writeBootstrapINI(t, iniPath, `E:\AzurLuaModLoader\AzurLuaHost.0.2.2.dll`)
	if got := petGameSideState(game, digest); got != petGameSideTaken {
		t.Fatalf("被 AzurLua 接管应为 taken，得到 %s", got)
	}

	// ini 还是我们的但代理被删：同样等于注入失效。
	writeBootstrapINI(t, iniPath, filepath.Join(runtimeDir, petGameHostName))
	if err := os.Remove(proxyPath); err != nil {
		t.Fatal(err)
	}
	if got := petGameSideState(game, digest); got != petGameSideTaken {
		t.Fatalf("缺代理应为 taken，得到 %s", got)
	}
}

// TestPetGameSideStartupSkipsTakenInjection 覆盖启动路径：注入被 AzurLua 接管时
// 小玉不应在启动时抢回来，否则用户看不到「注入已被接管」的提示。
func TestPetGameSideStartupSkipsTakenInjection(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	digest := strings.Repeat("a", 64)
	game := t.TempDir()
	runtimeDir, err := petPluginRuntimeDir(digest)
	if err != nil {
		t.Fatal(err)
	}

	app := newNativeApp(buildInfo{}, false)
	app.settings.PetPluginPackage = digest
	app.settings.PetPluginEnabled = true
	app.settings.PetPluginGameInstalled = true
	app.settings.PetPluginGameDir = game
	app.settings.PetPluginGameDirInstalled = game

	if !app.petGameSideNeedsInstall() {
		t.Fatal("没有注入文件时启动应当补写")
	}

	writeBootstrapINI(t, filepath.Join(game, petGameBootstrapName), `E:\AzurLuaModLoader\AzurLuaHost.0.2.2.dll`)
	if err := os.WriteFile(filepath.Join(game, petGameProxyName), []byte("proxy"), 0o600); err != nil {
		t.Fatal(err)
	}
	if app.petGameSideNeedsInstall() {
		t.Fatal("注入被接管时启动不应抢回")
	}

	writeBootstrapINI(t, filepath.Join(game, petGameBootstrapName), filepath.Join(runtimeDir, petGameHostName))
	if !app.petGameSideNeedsInstall() {
		t.Fatal("注入还是自己的时候仍应走幂等补写")
	}

	app.settings.PetPluginEnabled = false
	if app.petGameSideNeedsInstall() {
		t.Fatal("插件停用时不应写游戏侧")
	}
}
