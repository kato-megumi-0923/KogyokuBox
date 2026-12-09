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

// TestCleanupStalePetBootstrap 覆盖停用后的收尾：还原出来的 ini 指向不存在的宿主时
// 必须删掉，否则游戏目录留着一条永远加载不起来的配置。
func TestCleanupStalePetBootstrap(t *testing.T) {
	game := t.TempDir()
	iniPath := filepath.Join(game, petGameBootstrapName)

	if cleanupStalePetBootstrap(game) {
		t.Fatal("没有 ini 时不该报清理")
	}

	host := filepath.Join(game, "AzurLuaHost.dll")
	if err := os.WriteFile(host, []byte("host"), 0o600); err != nil {
		t.Fatal(err)
	}
	writeBootstrapINI(t, iniPath, host)
	if cleanupStalePetBootstrap(game) {
		t.Fatal("宿主存在时不应删除 ini")
	}
	if _, err := os.Stat(iniPath); err != nil {
		t.Fatal("ini 被误删")
	}

	writeBootstrapINI(t, iniPath, filepath.Join(game, "deleted-package", "AzurLuaHost.dll"))
	if !cleanupStalePetBootstrap(game) {
		t.Fatal("宿主不存在时应当清理 ini")
	}
	if _, err := os.Stat(iniPath); !os.IsNotExist(err) {
		t.Fatal("ini 应当已被删除")
	}
}

func TestPetBootstrapLibrary(t *testing.T) {
	if got := petBootstrapLibrary("Enabled=1\r\nLibrary=E:\\foo\\AzurLuaHost.dll\r\n"); got != `E:\foo\AzurLuaHost.dll` {
		t.Fatalf("library = %q", got)
	}
	if got := petBootstrapLibrary("Enabled=1\r\n"); got != "" {
		t.Fatalf("没有 Library 时应为空，得到 %q", got)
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

	if got := petGameSideState(game, digest); got != petGameSideMissing {
		t.Fatalf("没有注入文件时应为 missing，得到 %s", got)
	}

	writeBootstrapINI(t, filepath.Join(game, petGameBootstrapName), `E:\AzurLuaModLoader\AzurLuaHost.0.2.2.dll`)
	if err := os.WriteFile(filepath.Join(game, petGameProxyName), []byte("proxy"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := petGameSideState(game, digest); got != petGameSideTaken {
		t.Fatalf("注入被接管时应为 taken，得到 %s", got)
	}
	if petGameSideIsLegacyOurs(game, digest) {
		t.Fatal("AzurLua 的注入不应被认成旧版小玉目录")
	}

	writeBootstrapINI(t, filepath.Join(game, petGameBootstrapName), filepath.Join(runtimeDir, petGameHostName))
	if got := petGameSideState(game, digest); got != petGameSideOurs {
		t.Fatalf("固定目录的注入应为 ours，得到 %s", got)
	}

	// 旧版按哈希分目录的注入：不算被接管，启动时迁到固定目录。
	legacy, err := petPluginLegacyDir(configRoot(), digest)
	if err != nil {
		t.Fatal(err)
	}
	writeBootstrapINI(t, filepath.Join(game, petGameBootstrapName), filepath.Join(legacy, "runtime", petGameHostName))
	if got := petGameSideState(game, digest); got != petGameSideTaken {
		t.Fatalf("旧目录注入相对固定目录应为 taken，得到 %s", got)
	}
	if !petGameSideIsLegacyOurs(game, digest) {
		t.Fatal("旧版哈希目录的注入应被认成小玉自己的")
	}
}
