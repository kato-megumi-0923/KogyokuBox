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
